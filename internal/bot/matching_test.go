package bot

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"rss2tg/internal/config"
)

// Capture Bot API requests in memory. No network or real token is needed.
type fakeTelegram struct {
	text, notice, commands string
	keyboard               tgbotapi.InlineKeyboardMarkup
	messageID, answers     int
}

func (client *fakeTelegram) Do(request *http.Request) (*http.Response, error) {
	result := "{}"
	switch filepath.Base(request.URL.Path) {
	case "sendMessage", "editMessageText":
		if strings.HasSuffix(request.URL.Path, "/sendMessage") {
			client.messageID++
		}
		client.text = request.FormValue("text")
		client.keyboard = tgbotapi.InlineKeyboardMarkup{}
		if raw := request.FormValue("reply_markup"); raw != "" {
			if err := json.Unmarshal([]byte(raw), &client.keyboard); err != nil {
				return nil, err
			}
		}
		result = fmt.Sprintf(`{"message_id":%d}`, client.messageID)
	case "answerCallbackQuery":
		client.notice = request.FormValue("text")
		client.answers++
	case "setMyCommands":
		client.commands = request.FormValue("commands")
	}
	return &http.Response{
		StatusCode: 200,
		Body:       io.NopCloser(strings.NewReader(`{"ok":true,"result":` + result + `}`)),
	}, nil
}

func newMatchingBot(t *testing.T) (*Bot, *fakeTelegram) {
	t.Helper()
	client := &fakeTelegram{}
	api, err := tgbotapi.NewBotAPIWithClient("test", tgbotapi.APIEndpoint, client)
	if err != nil {
		t.Fatal(err)
	}
	const id = 42
	b := &Bot{
		api: api, users: []int64{id}, userState: make(map[int64]string),
		config: &config.Config{}, configFile: filepath.Join(t.TempDir(), "config.yaml"),
	}
	b.config.Telegram.BotToken = "test"
	b.config.Telegram.Users = []string{"42"}
	b.config.Webhook.Timeout = 10
	b.config.Webhook.RetryCount = 3
	return b, client
}

func TestSubscriptionMatchingFlow(t *testing.T) {
	const id = 42
	b, client := newMatchingBot(t)
	var updates int
	var active []config.RSSEntry
	var wantGlobal []string
	b.SetUpdateRSSHandler(func(entries []config.RSSEntry) {
		updates++
		active = entries
	})
	input := func(messages ...string) {
		for _, text := range messages {
			b.handleUserInput(&tgbotapi.Message{Chat: &tgbotapi.Chat{ID: id}, From: &tgbotapi.User{ID: id}, Text: text})
		}
	}
	check := func(wantUpdates int, scope string, keywords ...string) {
		t.Helper()
		saved, err := config.Load(b.configFile)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(saved.GlobalKeywords, wantGlobal) || !reflect.DeepEqual(active, saved.EffectiveRSS()) {
			t.Fatalf("saved globals %q, want %q, active entries %+v", saved.GlobalKeywords, wantGlobal, active)
		}
		entry := saved.RSS[0]
		if updates != wantUpdates || entry.MatchScope != scope || !reflect.DeepEqual(entry.Keywords, keywords) {
			t.Fatalf("got %d updates, %+v, want %d updates, %s %q", updates, entry, wantUpdates, scope, keywords)
		}
	}

	b.handleAdd(id, id)
	input("https://example.org/rss", "300", "VPS&&")
	if updates != 0 || b.userState[id] != "add_keywords" || !strings.Contains(client.text, "无效") {
		t.Fatal("incomplete rule did not prompt for correction")
	}
	input("VPS && 优惠 甲骨文", "资讯", "9")
	if updates != 0 || b.userState[id] != "add_match_scope" {
		t.Fatal("invalid scope did not prompt for correction")
	}
	input("1", "1")
	check(1, "title", "VPS&&优惠", "甲骨文")
	b.handleList(id)
	if !strings.Contains(client.text, "仅标题") || !strings.Contains(client.text, "VPS&&优惠") {
		t.Fatalf("missing scope or rule in list: %q", client.text)
	}

	// Keep existing settings except for the scope, then change just the keywords.
	b.handleEdit(id, id)
	input("1", "1", "1", "1", "1", "3")
	if active[0].MatchScope != "title" {
		t.Fatal("scope changed before the last prompt")
	}
	// An unchanged file must not reset the selected scope before the last prompt.
	if err := b.reloadConfig(); err != nil {
		t.Fatal(err)
	}
	input("3")
	check(2, "all", "VPS&&优惠", "甲骨文")
	b.handleEdit(id, id)
	input("1", "1", "1", "C++&&入门", "1", "4", "2")
	check(3, "all", "C++&&入门")
	b.handleConfig(id)
	if !strings.Contains(client.text, "全部") || !strings.Contains(client.text, `C\+\+&&入门`) || b.config.RSS[0].AllowPartMatch {
		t.Fatalf("unexpected configuration: %q", client.text)
	}

	b.handleAddAll(id, id)
	input(`VPS&&日本 vps&&日本 VPS&&!日本 vps&&!日本 VPS&&!/\D/ vps&&!/\d/`)
	wantGlobal = []string{"VPS&&日本", "VPS&&!日本", `VPS&&!/\D/`, `vps&&!/\d/`}
	check(4, "all", "C++&&入门")
	b.handleDelAll(id, id)
	input(`VPS && 日本 vps && !日本 VPS&&!/\d/`)
	wantGlobal = []string{`VPS&&!/\D/`}
	check(5, "all", "C++&&入门")

	// Telegram may mark the start of a regex as a command.
	command := func(text string, length int) {
		b.handleMessage(&tgbotapi.Message{
			Chat: &tgbotapi.Chat{ID: id}, From: &tgbotapi.User{ID: id}, Text: text,
			Entities: []tgbotapi.MessageEntity{{Type: "bot_command", Length: length}},
		})
	}
	b.handleEdit(id, id)
	input("1", "1", "1")
	for _, invalid := range []string{"/VPS", "/VPS[/i", "/VPS/i&&!/[/"} {
		command(invalid, 4)
		if b.userState[id] != "edit_keywords_0" || !strings.Contains(client.text, "正则") {
			t.Fatalf("invalid regex %s did not prompt for correction: %q", invalid, client.text)
		}
	}
	input("!出口&&!广告")
	if b.userState[id] != "edit_keywords_0" || !strings.Contains(client.text, "包含条件") {
		t.Fatal("all-negative compound rule did not prompt for correction")
	}
	check(5, "all", "C++&&入门")
	command(`/VPS.*(日本|香港)/i&&!求购 出&&!出口 香港&&!/(机场|流量)/ /年付\s+[0-9]+美元/ !广告 !/sale/i`, 4)
	input("1", "4", "3")
	edited := []string{"/VPS.*(日本|香港)/i&&!求购", "出&&!出口", "香港&&!/(机场|流量)/", `/年付\s+[0-9]+美元/`, "!广告", "!/sale/i"}
	check(6, "all", edited...)
	b.handleList(id)
	if !strings.Contains(client.text, `出&&\!出口`) || !strings.Contains(client.text, `香港&&\!/\(机场\|流量\)/`) ||
		!strings.Contains(client.text, "包含关键词：/VPS") || !strings.Contains(client.text, "排除关键词：广告 /sale/i") {
		t.Fatalf("list lost exclusions or Markdown escaping: %q", client.text)
	}

	command("/add_all", 8)
	input("test /[/")
	if b.userState[id] != "add_all_keywords" || !strings.Contains(client.text, "正则") {
		t.Fatalf("invalid global regex was not rejected: %q", client.text)
	}
	check(6, "all", edited...)
	command(`/edit/ /VPS/ /vps/ /VPS/ /\D/ /\d/`, 5)
	wantGlobal = append(wantGlobal, "/edit/", "/VPS/", "/vps/", `/\D/`, `/\d/`)
	check(7, "all", edited...)
	command("/del_all", 8)
	command(`/vps/ /\d/ /edit/`, 4)
	wantGlobal = []string{`VPS&&!/\D/`, "/VPS/", `/\D/`}
	check(8, "all", edited...)

	b.handleAdd(id, id)
	input("https://example.org/other", "300")
	command("/test/i", 5)
	input("新闻", "1", "1")
	if updates != 9 || len(active) != 2 || !reflect.DeepEqual(active[1].Keywords, append(wantGlobal, "/test/i")) {
		t.Fatalf("new subscription did not inherit compound and regex rules: %+v", active)
	}
}

func TestGlobalAndSubscriptionKeywords(t *testing.T) {
	b, client := newMatchingBot(t)
	const id = 42
	var active []config.RSSEntry
	b.SetUpdateRSSHandler(func(entries []config.RSSEntry) { active = entries })
	input := func(messages ...string) {
		for _, text := range messages {
			b.handleMessage(&tgbotapi.Message{Chat: &tgbotapi.Chat{ID: id}, From: &tgbotapi.User{ID: id}, Text: text})
		}
	}
	// An administrator can set both kinds of rules before the first subscription.
	b.handleAddAll(id, id)
	if !strings.HasPrefix(client.text, "当前没有全局关键词。") {
		t.Fatalf("wrong empty prompt: %s", client.text)
	}
	input("香港 /VPS/i !广告 !SALE !sale !/A && B/i !/A && B/i")
	if !strings.Contains(client.text, "当前全局关键词\n包含关键词：香港 /VPS/i\n排除关键词：广告 SALE /A && B/i") {
		t.Fatalf("missing grouped global keywords: %s", client.text)
	}
	b.handleAdd(id, id)
	input("https://example.org/rss", "300", "香港 美国 !广告 !/求购/", "论坛", "1", "1")
	b.handleAdd(id, id)
	input("https://example.org/news", "300", "!推广", "资讯", "3", "1")
	want := []string{"香港", "/VPS/i", "!广告", "!SALE", "!/A && B/i", "美国", "!/求购/"}
	if len(active) != 2 || !reflect.DeepEqual(active[0].Keywords, want) ||
		!reflect.DeepEqual(active[1].Keywords, []string{"香港", "/VPS/i", "!广告", "!SALE", "!/A && B/i", "!推广"}) {
		t.Fatalf("new subscriptions did not inherit global rules: %+v", active)
	}
	b.handleList(id)
	if !strings.Contains(client.text, "当前全局关键词\n包含关键词：香港 /VPS/i\n排除关键词：广告 SALE /A && B/i") ||
		!strings.Contains(client.text, "包含关键词：香港 美国") || !strings.Contains(client.text, "排除关键词：广告 /求购/") {
		t.Fatalf("wrong scope in list: %s", client.text)
	}
	b.handleDelAll(id, id)
	input("香港 /VPS/i !广告 !sale !/A && B/")
	saved, err := config.Load(b.configFile)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(saved.GlobalKeywords, []string{"!/A && B/i"}) ||
		!reflect.DeepEqual(saved.RSS[0].Keywords, []string{"香港", "美国", "!广告", "!/求购/"}) ||
		!reflect.DeepEqual(saved.RSS[1].Keywords, []string{"!推广"}) {
		t.Fatalf("global deletion leaked into local rules: %q %+v", saved.GlobalKeywords, saved.RSS)
	}
	b.handleAddAll(id, id)
	input("!新词 出&&!出口 !/[/")
	if b.userState[id] != "add_all_keywords" || !saved.Equal(b.config) {
		t.Fatal("invalid regex partially applied changes")
	}
	input("!新词 出&&!出口 !求购&&香港")
	if !reflect.DeepEqual(active[1].Keywords, []string{"!/A && B/i", "!新词", "出&&!出口", "!求购&&香港", "!推广"}) {
		t.Fatalf("mixed global add lost scope: %+v", active)
	}
	b.handleDelAll(id, id)
	input("!/A && B/i !新词 出&&!出口 !求购&&香港")
	if len(b.config.GlobalKeywords) != 0 || !reflect.DeepEqual(active, saved.RSS) ||
		!strings.Contains(client.text, "当前没有全局关键词。") {
		t.Fatal("deleting global rules did not restore local rules")
	}

	// A global-only file edit must reload even when there are no subscription changes.
	saved.GlobalKeywords = []string{"美国", "!求购", "!/sale/i"}
	if err := saved.Save(b.configFile); err != nil {
		t.Fatal(err)
	}
	if err := b.reloadConfig(); err != nil || !reflect.DeepEqual(active[1].Keywords, []string{"美国", "!求购", "!/sale/i", "!推广"}) {
		t.Fatalf("global reload failed: %v, %+v", err, active)
	}
	b.handleEdit(id, id)
	input("2", "1", "1", "2", "1", "4", "3")
	if !reflect.DeepEqual(active[1].Keywords, saved.GlobalKeywords) {
		t.Fatal("clearing subscription filters also cleared global rules")
	}
	saved.GlobalKeywords = []string{"/[/"}
	if err := saved.Save(b.configFile); err != nil {
		t.Fatal(err)
	}
	if err := b.reloadConfig(); err == nil || !reflect.DeepEqual(active[1].Keywords, []string{"美国", "!求购", "!/sale/i"}) {
		t.Fatal("malformed global regex replaced active rules")
	}
}

func TestMatchingStartupAndReload(t *testing.T) {
	sample, err := os.ReadFile(filepath.Join("..", "..", "config", "config.yaml.example"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, sample, 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	client := &fakeTelegram{}
	api, err := tgbotapi.NewBotAPIWithClient("test", tgbotapi.APIEndpoint, client)
	if err != nil {
		t.Fatal(err)
	}
	api.StopReceivingUpdates() // Run startup without polling for Telegram updates.
	b := &Bot{api: api, config: cfg, configFile: path}
	var active []config.RSSEntry
	b.SetUpdateRSSHandler(func(entries []config.RSSEntry) { active = entries })
	b.Start()
	if !strings.Contains(client.commands, `"command":"keywords"`) {
		t.Fatalf("missing /keywords command: %s", client.commands)
	}
	if len(active) == 0 || !active[0].Enabled || active[0].MatchScope != "title" {
		t.Fatalf("missing initial subscription: %+v", active)
	}

	changeScope := func(scope string) error {
		external, err := config.Load(path)
		if err != nil {
			t.Fatal(err)
		}
		external.RSS[0].MatchScope = scope
		if err := external.Save(path); err != nil {
			t.Fatal(err)
		}
		return b.reloadConfig()
	}
	if err := changeScope("all"); err != nil || active[0].MatchScope != "all" {
		t.Fatalf("scope-only change did not take effect: %v", err)
	}
	for _, rule := range []string{"/vps/i", "/VPS/", "香港&&/VPS/", "香港&&!/VPS/", "香港&&!/[/"} {
		external, err := config.Load(path)
		if err != nil {
			t.Fatal(err)
		}
		external.RSS[0].Keywords = []string{rule}
		if err := external.Save(path); err != nil {
			t.Fatal(err)
		}
		err = b.reloadConfig()
		if rule == "香港&&!/[/" {
			if err == nil || active[0].Keywords[0] != "香港&&!/VPS/" {
				t.Fatal("invalid regex replaced active rules")
			}
			if err := b.config.Save(path); err != nil {
				t.Fatal(err)
			}
		} else if err != nil || active[0].Keywords[0] != rule {
			t.Fatalf("failed to reload %s: %v", rule, err)
		}
	}
	if err := changeScope("typo"); err == nil || active[0].MatchScope != "all" {
		t.Fatalf("invalid config replaced the last working rules: %v", err)
	}
}
