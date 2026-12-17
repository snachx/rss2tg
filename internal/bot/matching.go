package bot

import (
	"strings"

	"rss2tg/internal/config"
)

const (
	keywordHelp = "用空格分隔规则。香港 美国 !广告 !/求购/ 表示匹配香港或美国，整条订阅排除广告和求购。\n" +
		"只填排除词时，推送其余所有文章。全局排除始终生效。\n" +
		"用 && 连接同一条规则的条件，如 出&&!出口 只对「出」排除「出口」。\n" +
		"/正则/ 区分大小写，/正则/i 忽略大小写。"
	allKeywordsHelp = "独立的 !广告 !/sale/i 作用于所有现有和未来的订阅。正则末尾加 i 忽略大小写。\n" +
		"普通规则和组合规则（如 香港 出&&!出口）只批量修改现有订阅。用空格分隔。"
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
	words := b.config.GlobalExclusions
	if len(words) == 0 {
		return "当前没有全局排除词。"
	}
	return "当前全局排除\n!" + strings.Join(words, " !")
}

// 批量编辑使用完整的规则作为键。普通词忽略大小写，正则保留原文。
func editKeywordList(current, change []string, remove bool) []string {
	if len(change) == 0 {
		return current
	}
	keys := make(map[string]bool)
	var result []string
	if remove {
		for _, word := range change {
			keys[config.KeywordKey(word)] = true
		}
		for _, word := range current {
			if !keys[config.KeywordKey(word)] {
				result = append(result, word)
			}
		}
		return result
	}
	result = append(result, current...)
	for _, word := range current {
		keys[config.KeywordKey(word)] = true
	}
	for _, word := range change {
		key := config.KeywordKey(word)
		if !keys[key] {
			keys[key] = true
			result = append(result, word)
		}
	}
	return result
}

func (b *Bot) editAllKeywords(chatID int64, keywords []string, remove bool) {
	rules, exclusions := config.SplitKeywordGroups(keywords)
	next := *b.config
	next.GlobalExclusions = editKeywordList(next.GlobalExclusions, exclusions, remove)
	if len(rules) != 0 {
		next.RSS = append([]config.RSSEntry(nil), next.RSS...)
		for i := range next.RSS {
			next.RSS[i].Keywords = editKeywordList(next.RSS[i].Keywords, rules, remove)
		}
	}
	if next.Equal(b.config) {
		b.sendMessage(chatID, "关键词没有变化。\n"+b.globalKeywordPrompt())
		return
	}
	if err := next.Save(b.configFile); err != nil {
		b.sendMessage(chatID, "保存配置失败，关键词未更改。")
		return
	}
	b.config = &next
	b.applyRSS()
	action := "已添加"
	if remove {
		action = "已删除"
	}
	var lines []string
	if len(exclusions) != 0 {
		lines = append(lines, b.globalKeywordPrompt())
	}
	if len(rules) != 0 {
		lines = append(lines, "现有订阅"+action+"的规则："+keywordList(rules))
	}
	b.sendMessage(chatID, strings.Join(lines, "\n"))
}

func awaitingKeywords(state string) bool {
	return state == "add_keywords" || strings.HasPrefix(state, "edit_keywords_") ||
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
