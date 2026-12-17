package bot

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"rss2tg/internal/config"
)

// Drive the serialized buttons captured by the fake Telegram client.
type keywordUI struct {
	t       *testing.T
	b       *Bot
	client  *fakeTelegram
	active  []config.RSSEntry
	updates int
}

func newKeywordUI(t *testing.T) *keywordUI {
	t.Helper()
	b, client := newMatchingBot(t)
	ui := &keywordUI{t: t, b: b, client: client}
	b.config.GlobalKeywords = []string{"香港", "!广告"}
	b.config.RSS = []config.RSSEntry{{
		URLs: []string{"https://example.org/rss?key=private"}, Group: "论坛", Interval: 300, Enabled: true,
		Keywords: []string{"美国", "出&&!出口", "!求购"}, MatchScope: "title", AllowPartMatch: true,
	}}
	if err := b.config.Save(b.configFile); err != nil {
		t.Fatal(err)
	}
	b.SetUpdateRSSHandler(func(entries []config.RSSEntry) { ui.active = entries; ui.updates++ })
	b.applyRSS()
	ui.input("/keywords")
	return ui
}

func (u *keywordUI) input(text string) {
	u.t.Helper()
	msg := &tgbotapi.Message{Chat: &tgbotapi.Chat{ID: 42}, From: &tgbotapi.User{ID: 42}, Text: text}
	if strings.HasPrefix(text, "/") {
		length := len(text)
		if i := strings.IndexAny(text[1:], " /."); i >= 0 {
			length = i + 1
		}
		msg.Entities = []tgbotapi.MessageEntity{{Type: "bot_command", Length: length}}
	}
	u.b.handleMessage(msg)
}

func (u *keywordUI) button(label string) *tgbotapi.CallbackQuery {
	u.t.Helper()
	for _, row := range u.client.keyboard.InlineKeyboard {
		for _, button := range row {
			if strings.Contains(button.Text, label) {
				data := *button.CallbackData
				if !strings.HasPrefix(data, keywordCallbackPrefix) || len(data) > 64 {
					u.t.Fatalf("invalid callback %q", data)
				}
				return &tgbotapi.CallbackQuery{ID: "test", Data: data, From: &tgbotapi.User{ID: 42},
					Message: &tgbotapi.Message{MessageID: u.client.messageID, Chat: &tgbotapi.Chat{ID: 42}}}
			}
		}
	}
	u.t.Fatalf("missing button %q on %q", label, u.client.text)
	return nil
}

func (u *keywordUI) click(labels ...string) {
	u.t.Helper()
	for _, label := range labels {
		before := u.client.answers
		u.b.handleKeywordCallback(u.button(label))
		if u.client.answers != before+1 || u.client.notice != "" {
			u.t.Fatalf("callback %q not accepted: %q", label, u.client.notice)
		}
	}
}

func (u *keywordUI) check(updates int, globals, own []string) {
	u.t.Helper()
	saved, err := config.Load(u.b.configFile)
	if err != nil {
		u.t.Fatal(err)
	}
	if u.updates != updates || !saved.Equal(u.b.config) || !reflect.DeepEqual(saved.EffectiveRSS(), u.active) ||
		!reflect.DeepEqual(saved.GlobalKeywords, globals) || !reflect.DeepEqual(saved.RSS[0].Keywords, own) {
		u.t.Fatalf("got %d updates, global %q, local %q, active %+v", u.updates, saved.GlobalKeywords, saved.RSS[0].Keywords, u.active)
	}
}

func TestKeywordMenuSubscription(t *testing.T) {
	u := newKeywordUI(t)
	globals := []string{"香港", "!广告"}
	own := []string{"美国", "出&&!出口", "!求购"}
	u.click("论坛")
	for _, text := range []string{"包含关键词\n美国 出&&!出口", "排除关键词\n求购", "继承的全局关键词（只读）\n香港 !广告"} {
		if !strings.Contains(u.client.text, text) || strings.Contains(u.client.text, "private") {
			t.Fatalf("unexpected detail page %q", u.client.text)
		}
	}
	u.click("添加")
	u.input("新加坡 !/[/")
	if !strings.Contains(u.client.text, "正则") || u.b.userState[42] != keywordAddInput {
		t.Fatalf("invalid rule did not prompt for correction: %q", u.client.text)
	}
	u.check(1, globals, own)
	u.input(`/edit.*/i VPS vps 美国 !/sold out/i`)
	own = append(own, "/edit.*/i", "VPS", "!/sold out/i")
	u.check(2, globals, own)
	u.click("添加")
	u.input("vps")
	u.check(2, globals, own)

	u.click("删除", "美国", "!求购")
	if strings.Contains(fmt.Sprint(u.client.keyboard.InlineKeyboard), "香港") {
		t.Fatal("global rule is editable in subscription")
	}
	u.check(2, globals, own)
	u.click("取消", "删除", "美国", "出&&!出口", "美国", "!求购", "删除已选（2）")
	own = []string{"美国", "/edit.*/i", "VPS", "!/sold out/i"}
	u.check(3, globals, own)
	u.click("替换")
	u.input("日本 !/sale/i")
	own = []string{"日本", "!/sale/i"}
	u.check(4, globals, own)
	u.click("匹配设置", "全部", "匹配设置", "仅匹配完整词")
	u.check(6, globals, own)
	entry := u.active[0]
	if entry.AllowPartMatch || entry.MatchScope != "all" || entry.Interval != 300 || entry.Group != "论坛" || !entry.Enabled ||
		entry.URLs[0] != "https://example.org/rss?key=private" {
		t.Fatalf("incorrect matching or unrelated fields changed: %+v", entry)
	}
	u.click("清空", "取消", "清空")
	u.check(6, globals, own)
	u.click("确认清空")
	u.check(7, globals, nil)
	u.click("返回", "论坛")
	if !strings.Contains(u.client.text, "香港 !广告") || !reflect.DeepEqual(u.active[0].Keywords, globals) {
		t.Fatal("clearing a subscription removed inherited rules")
	}
}

func TestKeywordMenuGlobal(t *testing.T) {
	u := newKeywordUI(t)
	own := []string{"美国", "出&&!出口", "!求购"}
	u.click("全局关键词", "添加")
	u.input("美国 /VPS/i !求购")
	u.check(2, []string{"香港", "!广告", "美国", "/VPS/i", "!求购"}, own)
	u.click("删除", "美国", "!广告", "删除已选")
	u.check(3, []string{"香港", "/VPS/i", "!求购"}, own)
	u.click("替换", "取消", "替换")
	u.input("1 2 !/sold out/i 日本&&VPS")
	u.check(4, []string{"1", "2", "!/sold out/i", "日本&&VPS"}, own)
	u.click("清空", "确认清空")
	u.check(5, nil, own)
	if !strings.Contains(u.client.text, "当前没有全局关键词。") {
		t.Fatal(u.client.text)
	}
	u.click("添加")
	u.input("!广告")
	u.check(6, []string{"!广告"}, own)
}

func TestKeywordMenuScopePages(t *testing.T) {
	u := newKeywordUI(t)
	for i := 2; i <= 9; i++ {
		entry := u.b.config.RSS[0]
		entry.Group = fmt.Sprintf("分组%d", i)
		u.b.config.RSS = append(u.b.config.RSS, entry)
	}
	u.b.applyRSS()
	u.input("/keywords")
	u.click("下一页", "分组9", "替换")
	u.input("仅此订阅")
	if !reflect.DeepEqual(u.b.config.RSS[8].Keywords, []string{"仅此订阅"}) || u.b.config.RSS[0].Keywords[0] != "美国" {
		t.Fatal("edited the wrong subscription")
	}
	u.click("返回", "全局关键词", "返回", "上一页", "论坛")
	u.b.config.RSS = nil
	u.b.applyRSS()
	u.input("/keywords")
	u.click("全局关键词", "添加")
	u.input("美国")
	if len(u.b.config.RSS) != 0 || !reflect.DeepEqual(u.b.config.GlobalKeywords, []string{"香港", "!广告", "美国"}) {
		t.Fatal("global edit requires an existing subscription")
	}
}

func TestKeywordMenuGuards(t *testing.T) {
	u := newKeywordUI(t)
	u.b.handleKeywords(88, 88)
	if !strings.Contains(u.client.text, "管理员") || u.b.keywordMenus[88] != nil {
		t.Fatal("non-admin opened keyword menu")
	}
	u.input("/keywords")
	u.click("论坛", "清空")
	confirm := u.button("确认清空")
	confirm.From.ID = 88
	u.b.handleKeywordCallback(confirm)
	confirm.From.ID = 42
	confirm.Message.Chat.ID = 43
	u.b.handleKeywordCallback(confirm)
	confirm.Message.Chat.ID = 42
	u.click("取消")
	u.b.handleKeywordCallback(confirm)
	if u.updates != 1 || u.client.notice == "" {
		t.Fatal("other user, wrong chat or cancelled button changed rules")
	}
	u.click("清空")
	stale := u.button("确认清空")
	external, err := config.Load(u.b.configFile)
	if err != nil {
		t.Fatal(err)
	}
	external.RSS[0].Keywords = []string{"改后"}
	if err := external.Save(u.b.configFile); err != nil {
		t.Fatal(err)
	}
	if err := u.b.reloadConfig(); err != nil {
		t.Fatal(err)
	}
	u.b.handleKeywordCallback(stale)
	u.check(2, []string{"香港", "!广告"}, []string{"改后"})
	u.input("/keywords")
	u.click("论坛", "添加")
	u.input("/edit")
	u.input("不应添加")
	u.check(2, []string{"香港", "!广告"}, []string{"改后"})
	u.input("/keywords")
	u.click("论坛", "替换")
	path := u.b.configFile
	u.b.configFile = t.TempDir()
	u.input("无法写入")
	u.b.configFile = path
	if !strings.Contains(u.client.text, "保存失败") {
		t.Fatal(u.client.text)
	}
	u.check(2, []string{"香港", "!广告"}, []string{"改后"})
}

func TestKeywordMenuPagingAndDrafts(t *testing.T) {
	u := newKeywordUI(t)
	u.b.handleAdd(42, 42)
	u.input("https://draft.example.org/feed")
	u.input("/keywords")
	u.click("论坛", "添加")
	u.input("新闻")
	u.b.handleEdit(42, 42)
	u.input("1")
	u.input("https://draft.example.org/change")
	u.input("/keywords")
	u.click("论坛", "替换")
	long := "/" + strings.Repeat("abc", 70) + "/i"
	u.input("A B C D E F G H I " + long)
	u.click("删除", "1. A", "下一页", "10. /abc", "删除已选（2）")
	u.check(4, []string{"香港", "!广告"}, strings.Fields("B C D E F G H I"))
	if len(u.active) != 1 || !strings.HasPrefix(u.active[0].URLs[0], "https://example.org/") {
		t.Fatal("saved an unfinished subscription change")
	}
	u.click("替换")
	u.input(strings.Repeat("词", 2200))
	u.click("下段", "上段", "替换", "下段")
	u.input("新")
	u.check(6, []string{"香港", "!广告"}, []string{"新"})
}
