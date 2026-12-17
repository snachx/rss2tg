package bot

import (
	"strings"

	"rss2tg/internal/config"
)

const (
	keywordHelp     = "规则之间用空格分隔，命中任意一条就推送。\n例如 VPS&&优惠 甲骨文 表示同时出现「VPS」和「优惠」，或出现「甲骨文」。"
	scopePrompt     = "请选择关键词匹配范围\n1 仅标题\n2 标题和摘要（默认）\n3 全部（标题、摘要和 RSS 正文）"
	partMatchPrompt = "请选择每个词的匹配方式。用 && 连接的词仍须全部命中。\n1 允许部分匹配（go 可以匹配 golang）\n2 仅匹配完整词"
)

// 允许在 && 两侧留空格，其余空格仍分隔独立的关键词。
func (b *Bot) readKeywords(chatID int64, text string) ([]string, bool) {
	parts := strings.Split(text, config.KeywordAnd)
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	keywords, err := config.CleanKeywords(strings.Fields(strings.Join(parts, config.KeywordAnd)))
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
