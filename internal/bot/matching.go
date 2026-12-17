package bot

import (
	"strings"

	"rss2tg/internal/config"
)

const (
	keywordHelp = "用空格分隔规则，例如 香港 美国 !广告 !/求购/。\n" +
		"全局和订阅的包含规则命中任意一条即可，独立的 ! 排除词命中任意一个就跳过。两处都没有包含规则时，推送其余所有文章。\n" +
		"用 && 连接同一条规则的条件，如 出&&!出口 只对「出」排除「出口」。\n" +
		"/正则/ 区分大小写，/正则/i 忽略大小写。"
	allKeywordsHelp = "所有现有和新增订阅都会继承全局关键词。\n" + keywordHelp
	scopePrompt     = "请选择关键词匹配范围\n1 仅标题\n2 标题和摘要（默认）\n3 全部（标题、摘要和 RSS 正文）"
	partMatchPrompt = "请选择普通词的匹配方式。此设置不影响正则。\n1 允许部分匹配（go 可以匹配 golang）\n2 仅匹配完整词"
)

func keywordList(words []string) string {
	if len(words) == 0 {
		return "无"
	}
	return strings.Join(words, " ")
}

func (b *Bot) globalKeywordPrompt() string {
	words := b.config.GlobalKeywords
	if len(words) == 0 {
		return "当前没有全局关键词。"
	}
	include, exclude := config.SplitKeywordGroups(words)
	return "当前全局关键词\n包含关键词：" + keywordList(include) + "\n排除关键词：" + keywordList(exclude)
}

func removeKeywords(current, remove []string) []string {
	keys := make(map[string]bool, len(remove))
	for _, rule := range remove {
		keys[config.KeywordKey(rule)] = true
	}
	var result []string
	for _, rule := range current {
		if !keys[config.KeywordKey(rule)] {
			result = append(result, rule)
		}
	}
	return result
}

func (b *Bot) editAllKeywords(chatID int64, keywords []string, remove bool) {
	next := *b.config
	if remove {
		next.GlobalKeywords = removeKeywords(next.GlobalKeywords, keywords)
	} else {
		next.GlobalKeywords = config.MergeKeywords(next.GlobalKeywords, keywords)
	}
	changed, err := b.saveRSSConfig(&next)
	if err != nil {
		b.sendMessage(chatID, "保存配置失败，关键词未更改。")
	} else if !changed {
		b.sendMessage(chatID, "关键词没有变化。\n"+b.globalKeywordPrompt())
	} else {
		b.sendMessage(chatID, "全局关键词已更新。\n"+b.globalKeywordPrompt())
	}
}

func (b *Bot) saveRSSConfig(next *config.Config) (bool, error) {
	if next.Equal(b.config) {
		return false, nil
	}
	if err := next.Save(b.configFile); err != nil {
		return false, err
	}
	b.config = next
	b.applyRSS()
	return true, nil
}

func awaitingKeywords(state string) bool {
	return state == keywordAddInput || state == keywordReplaceInput ||
		state == "add_keywords" || strings.HasPrefix(state, "edit_keywords_") ||
		state == "add_all_keywords" || state == "del_all_keywords"
}

func (b *Bot) readKeywords(chatID int64, text string) ([]string, bool) {
	keywords, err := config.ParseBotKeywords(text)
	if err != nil {
		b.sendMessage(chatID, err.Error())
		return nil, false
	}
	if len(keywords) == 0 {
		b.sendMessage(chatID, "请输入至少一个关键词。")
		return nil, false
	}
	return keywords, true
}

func (b *Bot) setKeywords(chatID int64, entry *config.RSSEntry, text string) bool {
	switch text {
	case "1":
		return true
	case "2":
		entry.Keywords = nil
	default:
		keywords, ok := b.readKeywords(chatID, text)
		if !ok {
			return false
		}
		entry.Keywords = keywords
	}
	return true
}

func scopeName(scope string) string {
	switch scope {
	case config.MatchScopeTitle:
		return "仅标题"
	case config.MatchScopeAll:
		return "全部（标题、摘要和 RSS 正文）"
	default:
		return "标题和摘要"
	}
}

func setMatchScope(entry *config.RSSEntry, text string) bool {
	switch strings.TrimSpace(text) {
	case "1", config.MatchScopeTitle:
		entry.MatchScope = config.MatchScopeTitle
	case "2", config.MatchScopeTitleDescription:
		entry.MatchScope = config.MatchScopeTitleDescription
	case "3", config.MatchScopeAll:
		entry.MatchScope = config.MatchScopeAll
	default:
		return false
	}
	return true
}
