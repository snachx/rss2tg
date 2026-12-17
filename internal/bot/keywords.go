package bot

import (
	"fmt"
	"log"
	"net/url"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"rss2tg/internal/config"
)

const (
	keywordCallbackPrefix = "kw:"
	keywordAddInput       = "keyword_append"
	keywordReplaceInput   = "keyword_replace"
	globalTarget          = -1
	keywordPageSize       = 8
	expiredMenu           = "菜单已过期，请重新发送 /keywords。"
)

// 每个管理员只保留最新页面的按钮。按钮只携带编号，长正则和订阅地址不会进入回调数据。
type keywordMenu struct {
	bot            *Bot
	userID, chatID int64
	messageID      int
	target         int
	scopePage      int
	actions        map[string]func()
}

type keywordButton struct {
	label string
	click func()
}

type keywordRow []keywordButton

func (b *Bot) closeKeywordMenu(userID int64) {
	delete(b.keywordMenus, userID)
	if state := b.userState[userID]; state == keywordAddInput || state == keywordReplaceInput {
		delete(b.userState, userID)
	}
}

func (b *Bot) handleKeywords(chatID, userID int64) {
	if !b.isAdmin(userID) {
		b.sendMessage(chatID, "您不是系统管理员，无法操作")
		return
	}
	delete(b.userState, userID)
	delete(b.rssDrafts, userID)
	menu := &keywordMenu{bot: b, userID: userID, chatID: chatID}
	menu.choose(0)
}

func (b *Bot) handleKeywordCallback(q *tgbotapi.CallbackQuery) {
	var click func()
	notice := expiredMenu
	if q.From != nil && q.Message != nil && q.Message.Chat != nil {
		id := q.From.ID
		menu := b.keywordMenus[id]
		if !b.isAdmin(id) {
			notice = "仅管理员可以管理关键词。"
		} else if menu != nil && menu.chatID == q.Message.Chat.ID && menu.messageID == q.Message.MessageID {
			click = menu.actions[q.Data]
			if click != nil {
				notice = ""
				b.closeKeywordMenu(id)
			}
		}
	}
	if _, err := b.api.Request(tgbotapi.NewCallback(q.ID, notice)); err != nil {
		log.Printf("回应关键词按钮失败: %v", err)
	}
	if click != nil {
		click()
	}
}

// 只在添加和替换时接收文字。输入错误后保留输入状态和返回按钮。
func (b *Bot) handleKeywordInput(chatID, userID int64, text string) {
	menu := b.keywordMenus[userID]
	if menu == nil || !b.isAdmin(userID) {
		b.closeKeywordMenu(userID)
		b.sendMessage(chatID, expiredMenu)
		return
	}
	if menu.chatID != chatID {
		return
	}
	replace := b.userState[userID] == keywordReplaceInput
	// 用户发来文字后，在新消息里显示结果，便于继续编辑。
	menu.messageID = 0
	words, err := config.ParseBotKeywords(text)
	if err != nil || len(words) == 0 {
		hint := "请输入至少一条规则。"
		if err != nil {
			hint = err.Error()
		}
		menu.prompt(replace, hint)
		return
	}
	b.closeKeywordMenu(userID)
	if replace {
		menu.saveRules(config.MergeKeywords(words))
	} else {
		menu.saveRules(config.MergeKeywords(menu.rules(), words))
	}
}

func (m *keywordMenu) show(text string, rows ...keywordRow) {
	// 按字符分页，为表情和页码留出空间，完整保留长正则。
	const size = 2000
	chars := []rune(text)
	if len(chars) <= size {
		m.render(text, rows)
		return
	}
	state := m.bot.userState[m.userID]
	var showPage func(int)
	showPage = func(page int) {
		end := (page + 1) * size
		var nav keywordRow
		if page > 0 {
			nav = append(nav, keywordButton{"‹ 上段", func() { showPage(page - 1) }})
		}
		if end < len(chars) {
			nav = append(nav, keywordButton{"下段 ›", func() { showPage(page + 1) }})
		} else {
			end = len(chars)
		}
		if state != "" {
			m.bot.userState[m.userID] = state
		}
		body := fmt.Sprintf("%d / %d\n%s", page+1, (len(chars)+size-1)/size, string(chars[page*size:end]))
		m.render(body, append([]keywordRow{nav}, rows...))
	}
	showPage(0)
}

func (m *keywordMenu) render(text string, rows []keywordRow) {
	b := m.bot
	var keyboard tgbotapi.InlineKeyboardMarkup
	m.actions = make(map[string]func())
	for _, row := range rows {
		var buttons []tgbotapi.InlineKeyboardButton
		for _, button := range row {
			b.keywordButtonID++
			id := keywordCallbackPrefix + strconv.FormatUint(b.keywordButtonID, 36)
			m.actions[id] = button.click
			buttons = append(buttons, tgbotapi.NewInlineKeyboardButtonData(button.label, id))
		}
		keyboard.InlineKeyboard = append(keyboard.InlineKeyboard, buttons)
	}

	// 使用纯文本保留正则的反斜杠和标点。按钮导航直接更新原消息。
	if m.messageID != 0 {
		edit := tgbotapi.NewEditMessageTextAndMarkup(m.chatID, m.messageID, text, keyboard)
		edit.DisableWebPagePreview = true
		if _, err := b.api.Request(edit); err != nil {
			log.Printf("更新关键词菜单失败，改发新消息: %v", err)
			m.messageID = 0
		}
	}
	if m.messageID == 0 {
		msg := tgbotapi.NewMessage(m.chatID, text)
		msg.DisableWebPagePreview = true
		msg.ReplyMarkup = keyboard
		sent, err := b.api.Send(msg)
		if err != nil {
			log.Printf("发送关键词菜单失败: %v", err)
			b.closeKeywordMenu(m.userID)
			return
		}
		m.messageID = sent.MessageID
	}
	if b.keywordMenus == nil {
		b.keywordMenus = make(map[int64]*keywordMenu)
	}
	b.keywordMenus[m.userID] = m
}

func keywordPreview(text string, limit int) string {
	runes := []rune(text)
	if len(runes) > limit {
		return string(runes[:limit]) + "…"
	}
	return text
}

func keywordNavigation(page, count int, goTo func(int)) keywordRow {
	var row keywordRow
	if page > 0 {
		row = append(row, keywordButton{"‹ 上一页", func() { goTo(page - 1) }})
	}
	if (page+1)*keywordPageSize < count {
		row = append(row, keywordButton{"下一页 ›", func() { goTo(page + 1) }})
	}
	return row
}

func (m *keywordMenu) title(index int) string {
	if index == globalTarget {
		return "🌐 全局关键词"
	}
	entry := m.bot.config.RSS[index]
	name := entry.Group
	if len(entry.URLs) > 0 {
		if u, err := url.Parse(entry.URLs[0]); err == nil && u.Hostname() != "" {
			name += " · " + u.Hostname()
		}
	}
	return fmt.Sprintf("📡 %d. %s", index+1, keywordPreview(name, 52))
}

func (m *keywordMenu) choose(page int) {
	m.scopePage = page
	count := len(m.bot.config.RSS)
	choose := func(i int) keywordRow {
		return keywordRow{{m.title(i), func() {
			m.target = i
			m.home()
		}}}
	}
	rows := []keywordRow{choose(globalTarget)}
	for i := page * keywordPageSize; i < count && i < (page+1)*keywordPageSize; i++ {
		rows = append(rows, choose(i))
	}
	if nav := keywordNavigation(page, count, m.choose); len(nav) > 0 {
		rows = append(rows, nav)
	}
	text := "🔑 关键词管理\n请选择全局关键词或一个订阅。"
	if count == 0 {
		text = "🔑 关键词管理\n尚未添加订阅。可以先设置全局关键词，新增订阅会自动继承。"
	}
	m.show(text, rows...)
}

func (m *keywordMenu) rules() []string {
	if m.target == globalTarget {
		return m.bot.config.GlobalKeywords
	}
	return m.bot.config.RSS[m.target].Keywords
}

func (m *keywordMenu) home() { m.details("") }

func (m *keywordMenu) details(notice string) {
	text := m.title(m.target)
	if notice != "" {
		text += "\n" + notice
	}
	words := m.rules()
	add := keywordButton{"➕ 添加", func() { m.prompt(false, "") }}
	replace := keywordButton{"✏️ 替换", func() { m.prompt(true, "") }}
	rows := []keywordRow{{add, replace}}
	if len(words) > 0 {
		include, exclude := config.SplitKeywordGroups(words)
		text += "\n\n🔑 包含关键词\n" + keywordList(include) + "\n\n🚫 排除关键词\n" + keywordList(exclude)
		rows = []keywordRow{
			{add, {"➖ 删除", func() { m.selectDelete(0, make(map[int]bool)) }}},
			{replace, {"🗑 清空", m.confirmClear}},
		}
	} else if m.target == globalTarget {
		text += "\n\n当前没有全局关键词。"
	} else {
		text += "\n\n此订阅没有单独设置关键词。"
	}
	if m.target == globalTarget {
		text += "\n\n所有现有和新增订阅都会继承这些规则。"
	} else {
		entry := m.bot.config.RSS[m.target]
		text += "\n\n🌐 继承的全局关键词（只读）\n" + keywordList(m.bot.config.GlobalKeywords)
		text += "\n\n" + scopeName(entry.MatchScope) + " · " + partMatchName(entry.AllowPartMatch)
		rows = append(rows, keywordRow{{"⚙️ 匹配设置", m.settings}})
	}
	rows = append(rows, keywordRow{{"🔙 返回", func() { m.choose(m.scopePage) }}})
	m.show(text, rows...)
}

func (m *keywordMenu) prompt(replace bool, hint string) {
	text := m.title(m.target) + "\n\n"
	if hint != "" {
		text += keywordPreview(hint, 180) + "\n"
	}
	state := keywordAddInput
	if replace {
		state = keywordReplaceInput
		text += "当前规则\n" + keywordList(m.rules()) + "\n\n发送整组新规则，替换以上内容。\n"
	} else {
		text += "发送要添加的关键词，已有规则会保留，重复项会跳过。\n"
	}
	m.bot.userState[m.userID] = state
	m.show(text+keywordHelp, keywordRow{{"取消", m.home}})
}

func (m *keywordMenu) selectDelete(page int, selected map[int]bool) {
	words := m.rules()
	var rows []keywordRow
	var longRules strings.Builder
	for i := page * keywordPageSize; i < len(words) && i < (page+1)*keywordPageSize; i++ {
		index := i
		label := "⬜️ "
		if selected[index] {
			label = "✅ "
		}
		preview := keywordPreview(words[index], 32)
		if preview != words[index] {
			fmt.Fprintf(&longRules, "\n\n%d. %s", index+1, words[index])
		}
		label += fmt.Sprintf("%d. %s", index+1, preview)
		rows = append(rows, keywordRow{{label, func() {
			if selected[index] {
				delete(selected, index)
			} else {
				selected[index] = true
			}
			m.selectDelete(page, selected)
		}}})
	}
	if nav := keywordNavigation(page, len(words), func(p int) { m.selectDelete(p, selected) }); len(nav) > 0 {
		rows = append(rows, nav)
	}
	if len(selected) > 0 {
		rows = append(rows, keywordRow{{fmt.Sprintf("删除已选（%d）", len(selected)), func() {
			var kept []string
			for i, rule := range words {
				if !selected[i] {
					kept = append(kept, rule)
				}
			}
			m.saveRules(kept)
		}}})
	}
	rows = append(rows, keywordRow{{"取消", m.home}})
	m.show(m.title(m.target)+"\n\n点选要删除的规则，可多选。再次点击取消选中。"+longRules.String(), rows...)
}

func (m *keywordMenu) confirmClear() {
	effect := "各订阅自己设置的关键词会保留。没有包含规则的订阅将推送所有未被排除的新文章。"
	if m.target != globalTarget {
		effect = "清空后只应用继承的全局关键词。"
		if len(m.bot.config.GlobalKeywords) == 0 {
			effect = "当前没有全局关键词，清空后将推送此订阅的所有新文章。"
		}
	}
	text := fmt.Sprintf("%s\n\n确认清空这里的 %d 条规则吗？%s", m.title(m.target), len(m.rules()), effect)
	m.show(text, keywordRow{{"取消", m.home}, {"确认清空", func() { m.saveRules(nil) }}})
}

func partMatchName(partial bool) string {
	if partial {
		return "允许部分匹配"
	}
	return "仅匹配完整词"
}

func (m *keywordMenu) settings() {
	entry := m.bot.config.RSS[m.target]
	selected := func(current bool, name string) string {
		if current {
			return "✓ " + name
		}
		return name
	}
	var rows []keywordRow
	for _, value := range []string{config.MatchScopeTitle, config.MatchScopeTitleDescription, config.MatchScopeAll} {
		scope := value
		rows = append(rows, keywordRow{{selected(entry.MatchScope == scope, scopeName(scope)), func() {
			entry.MatchScope = scope
			m.saveEntry(entry)
		}}})
	}
	var row keywordRow
	for _, value := range []bool{true, false} {
		partial := value
		row = append(row, keywordButton{selected(entry.AllowPartMatch == partial, partMatchName(partial)), func() {
			entry.AllowPartMatch = partial
			m.saveEntry(entry)
		}})
	}
	rows = append(rows, row, keywordRow{{"🔙 返回", m.home}})
	m.show(m.title(m.target)+"\n\n⚙️ 匹配设置\n点击选项立即保存。范围适用于本订阅和继承的全局规则，部分匹配仅影响普通词。", rows...)
}

func (m *keywordMenu) saveRules(words []string) {
	if m.target == globalTarget {
		next := *m.bot.config
		next.GlobalKeywords = words
		m.save(&next)
		return
	}
	entry := m.bot.config.RSS[m.target]
	entry.Keywords = words
	m.saveEntry(entry)
}

func (m *keywordMenu) saveEntry(entry config.RSSEntry) {
	next := *m.bot.config
	next.RSS = append([]config.RSSEntry(nil), next.RSS...)
	next.RSS[m.target] = entry
	m.save(&next)
}

func (m *keywordMenu) save(next *config.Config) {
	changed, err := m.bot.saveRSSConfig(next)
	switch {
	case err != nil:
		m.details("保存失败，原设置仍然生效。")
	case !changed:
		m.details("设置没有变化。")
	default:
		m.details("✓ 已保存并生效")
	}
}
