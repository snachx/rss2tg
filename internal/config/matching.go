package config

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	MatchScopeTitle            = "title"
	MatchScopeTitleDescription = "title_description"
	MatchScopeAll              = "all"
	KeywordAnd                 = "&&"
)

func matchScope(value string) string {
	scope := strings.ToLower(strings.TrimSpace(value))
	if scope == "" {
		return MatchScopeTitleDescription
	}
	return scope
}

// regexEnd 返回闭合斜杠的位置，跳过表达式内转义的斜杠和反斜杠。
func regexEnd(s string) int {
	for i := 1; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '/':
			return i
		}
	}
	return -1
}

// splitKeywords 只在正则外分隔规则。Bot 用空白，环境变量用逗号，
// 单条规则再用 && 分隔条件。保留正则中的空格、逗号（如 {1,3}）和 &&。
func splitKeywords(text, separator string) []string {
	var parts []string
	start := 0
	termStart := true
	for i := 0; i < len(text); {
		// ! 仍属于当前条件，后面的正则也需要跳过内部的分隔符。
		if termStart && text[i] == '!' {
			i++
			continue
		}
		if termStart && text[i] == '/' {
			end := regexEnd(text[i:])
			if end < 0 {
				break // 保留未闭合的表达式，交给 CompileKeyword 报错。
			}
			i += end + 1
			termStart = false
			continue
		}
		if strings.HasPrefix(text[i:], KeywordAnd) {
			if separator == KeywordAnd {
				parts = append(parts, strings.TrimSpace(text[start:i]))
				start = i + len(KeywordAnd)
			}
			i += len(KeywordAnd)
			termStart = true
			continue
		}
		r, size := utf8.DecodeRuneInString(text[i:])
		if unicode.IsSpace(r) {
			next := len(text) - len(strings.TrimLeftFunc(text[i:], unicode.IsSpace))
			if separator == " " && !termStart && !strings.HasPrefix(text[next:], KeywordAnd) {
				parts = append(parts, strings.TrimSpace(text[start:i]))
				start = next
				termStart = true
			}
			i = next
			continue
		}
		if separator == "," && r == ',' {
			parts = append(parts, strings.TrimSpace(text[start:i]))
			start = i + size
			termStart = true
		} else {
			termStart = false
		}
		i += size
	}
	return append(parts, strings.TrimSpace(text[start:]))
}

func ParseBotKeywords(text string) ([]string, error) {
	return CleanKeywords(splitKeywords(text, " "))
}

// SplitKeywordGroups 将已清理的规则分成包含规则和独立排除词（去掉 !）。
// !广告&&香港 仍是包含规则，!/A&&B/ 中的 && 则属于正则。
func SplitKeywordGroups(keywords []string) (include, exclude []string) {
	for _, rule := range keywords {
		if strings.HasPrefix(rule, "!") && len(splitKeywords(rule, KeywordAnd)) == 1 {
			exclude = append(exclude, rule[1:])
		} else {
			include = append(include, rule)
		}
	}
	return include, exclude
}

func splitExclusion(part string) (string, bool) {
	if strings.HasPrefix(part, "!") {
		return strings.TrimSpace(part[1:]), true
	}
	return part, false
}

// KeywordKey 只折叠普通词的大小写。正则中的 \d 和 \D 等转义含义不同。
func KeywordKey(value string) string {
	parts := splitKeywords(value, KeywordAnd)
	for i, part := range parts {
		body, _ := splitExclusion(part)
		if !strings.HasPrefix(body, "/") {
			parts[i] = strings.ToLower(part)
		}
	}
	return strings.Join(parts, KeywordAnd)
}

type KeywordTerm struct {
	Text    string
	Pattern *regexp.Regexp
	Exclude bool
}

// CompileKeyword 解析一条规则，普通条件保留原文供 RSS 匹配器标准化。
func CompileKeyword(value string) ([]KeywordTerm, error) {
	var terms []KeywordTerm
	hasInclude := false
	for _, raw := range splitKeywords(value, KeywordAnd) {
		part, exclude := splitExclusion(raw)
		if exclude && (part == "" || strings.HasPrefix(part, "!")) {
			return nil, fmt.Errorf("排除条件 %q 无效，请使用单个 ! 加上普通词或正则，例如 出&&!出口 或 香港&&!/机场/", raw)
		}
		if !exclude {
			hasInclude = true
		}
		term := KeywordTerm{Text: part, Exclude: exclude}
		if strings.HasPrefix(part, "/") {
			end := regexEnd(part)
			if end < 0 || (part[end+1:] != "" && part[end+1:] != "i") {
				return nil, fmt.Errorf("正则 %s 无效，请使用 /表达式/ 或 /表达式/i", raw)
			}
			expr := part[1:end]
			if strings.TrimSpace(expr) == "" {
				return nil, fmt.Errorf("正则表达式不能为空")
			}
			if part[end+1:] == "i" {
				expr = "(?i)" + expr
			}
			pattern, err := regexp.Compile(expr)
			if err != nil {
				return nil, fmt.Errorf("正则 %s 无效，%w", raw, err)
			}
			term.Pattern = pattern
		} else if strings.IndexFunc(part, func(r rune) bool {
			return unicode.IsLetter(r) || unicode.IsNumber(r)
		}) < 0 {
			return nil, fmt.Errorf("关键词 %q 无效，每个普通条件都需包含文字或数字，例如 VPS&&优惠", value)
		}
		terms = append(terms, term)
	}
	if !hasInclude && len(terms) > 1 {
		return nil, fmt.Errorf("组合规则 %q 缺少包含条件，请将排除词分开填写，例如 !广告 !求购", value)
	}
	return terms, nil
}

// CleanKeywords 统一配置文件、环境变量和 Bot 中的组合词写法，保留短语内部的空格。
func CleanKeywords(values []string) ([]string, error) {
	var keywords []string
	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			continue
		}
		terms, err := CompileKeyword(value)
		if err != nil {
			return nil, err
		}
		parts := make([]string, len(terms))
		for i, term := range terms {
			parts[i] = term.Text
			if term.Exclude {
				parts[i] = "!" + term.Text
			}
		}
		keywords = append(keywords, strings.Join(parts, KeywordAnd))
	}
	return keywords, nil
}

// 旧版 global_exclusions 的每一项都表示排除，原文可能已经带有 ! 前缀。
func convertGlobalExclusions(values []string) ([]string, error) {
	var exclusions []string
	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			continue
		}
		terms, err := CompileKeyword(value)
		if err != nil {
			return nil, err
		}
		if len(terms) != 1 {
			return nil, fmt.Errorf("全局排除项 %q 只能包含一个普通词或正则", value)
		}
		exclusions = append(exclusions, "!"+terms[0].Text)
	}
	return exclusions, nil
}

// MergeKeywords 按首次出现的顺序合并规则。普通词忽略大小写，正则和排除标记保留原意。
func MergeKeywords(lists ...[]string) []string {
	var merged []string
	seen := make(map[string]bool)
	for _, list := range lists {
		for _, rule := range list {
			key := KeywordKey(rule)
			if !seen[key] {
				seen[key] = true
				merged = append(merged, rule)
			}
		}
	}
	return merged
}

// EffectiveRSS 仅在运行时合并全局和订阅规则，增删全局关键词不会修改订阅自身的列表。
func (c *Config) EffectiveRSS() []RSSEntry {
	if len(c.GlobalKeywords) == 0 {
		return c.RSS
	}
	entries := append([]RSSEntry(nil), c.RSS...)
	for i, entry := range entries {
		entries[i].Keywords = MergeKeywords(c.GlobalKeywords, entry.Keywords)
	}
	return entries
}
