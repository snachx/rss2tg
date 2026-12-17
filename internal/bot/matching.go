package bot

import (
	"strings"

	"rss2tg/internal/config"
)

const (
	keywordHelp = "规则用空格分隔，任意一条命中就推送。用 && 连接同一条规则的条件。\n" +
		"每条规则至少包含一个要匹配的词或正则。用 ! 排除普通词或正则，排除只对本条规则生效。\n" +
		"/正则/ 区分大小写，/正则/i 忽略大小写。\n" +
		"例如 出&&!出口 香港&&VPS&&!/(机场|流量)/"
	scopePrompt     = "请选择关键词匹配范围\n1 仅标题\n2 标题和摘要（默认）\n3 全部（标题、摘要和 RSS 正文）"
	partMatchPrompt = "请选择普通词的匹配方式。此设置不影响正则。\n1 允许部分匹配（go 可以匹配 golang）\n2 仅匹配完整词"
)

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
