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

// KeywordKey 只折叠普通词的大小写。正则中的 \d 和 \D 等转义含义不同。
func KeywordKey(value string) string {
	parts := splitKeywords(value, KeywordAnd)
	for i, part := range parts {
		if !strings.HasPrefix(part, "/") {
			parts[i] = strings.ToLower(part)
		}
	}
	return strings.Join(parts, KeywordAnd)
}

type KeywordTerm struct {
	Text    string
	Pattern *regexp.Regexp
}

// CompileKeyword 解析一条规则，普通条件保留原文供 RSS 匹配器标准化。
func CompileKeyword(value string) ([]KeywordTerm, error) {
	var terms []KeywordTerm
	for _, part := range splitKeywords(value, KeywordAnd) {
		term := KeywordTerm{Text: part}
		if strings.HasPrefix(part, "/") {
			end := regexEnd(part)
			if end < 0 || (part[end+1:] != "" && part[end+1:] != "i") {
				return nil, fmt.Errorf("正则 %s 无效，请使用 /表达式/ 或 /表达式/i", part)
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
				return nil, fmt.Errorf("正则 %s 无效，%w", part, err)
			}
			term.Pattern = pattern
		} else if strings.IndexFunc(part, func(r rune) bool {
			return unicode.IsLetter(r) || unicode.IsNumber(r)
		}) < 0 {
			return nil, fmt.Errorf("关键词 %q 无效，每个普通条件都需包含文字或数字，例如 VPS&&优惠", value)
		}
		terms = append(terms, term)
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
		}
		keywords = append(keywords, strings.Join(parts, KeywordAnd))
	}
	return keywords, nil
}
