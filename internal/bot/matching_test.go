package bot

import (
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
	text string
}

func (client *fakeTelegram) Do(request *http.Request) (*http.Response, error) {
	client.text = request.FormValue("text")
	return &http.Response{
		StatusCode: 200,
		Body:       io.NopCloser(strings.NewReader(`{"ok":true,"result":{}}`)),
	}, nil
}

func TestSubscriptionMatchingFlow(t *testing.T) {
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
	var updates int
	var active []config.RSSEntry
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
		if !reflect.DeepEqual(active, saved.RSS) {
			t.Fatalf("active entries %+v differ from saved entries %+v", active, saved.RSS)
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
	input("VPS&&日本 vps&&日本")
	check(4, "all", "C++&&入门", "VPS&&日本")
	b.handleDelAll(id, id)
	input("VPS && 日本")
	check(5, "all", "C++&&入门")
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
	api, err := tgbotapi.NewBotAPIWithClient("test", tgbotapi.APIEndpoint, &fakeTelegram{})
	if err != nil {
		t.Fatal(err)
	}
	api.StopReceivingUpdates() // Run startup without polling for Telegram updates.
	b := &Bot{api: api, config: cfg, configFile: path}
	var active []config.RSSEntry
	b.SetUpdateRSSHandler(func(entries []config.RSSEntry) { active = entries })
	b.Start()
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
	if err := changeScope("typo"); err == nil || active[0].MatchScope != "all" {
		t.Fatalf("invalid config replaced the last working rules: %v", err)
	}
}
