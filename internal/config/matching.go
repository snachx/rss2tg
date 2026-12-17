package config

import (
	"fmt"
	"strings"
	"unicode"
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

// CleanKeywords 统一配置文件、环境变量和 Bot 中的组合词写法，保留短语内部的空格。
func CleanKeywords(values []string) ([]string, error) {
	var keywords []string
	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			continue
		}
		parts := strings.Split(value, KeywordAnd)
		for i, part := range parts {
			parts[i] = strings.TrimSpace(part)
			// 匹配时标点会被清除，空条件不能参与部分匹配。
			if strings.IndexFunc(part, func(r rune) bool {
				return unicode.IsLetter(r) || unicode.IsNumber(r)
			}) < 0 {
				return nil, fmt.Errorf("关键词 %q 无效，每个条件都需包含文字或数字，例如 VPS&&优惠", value)
			}
		}
		keywords = append(keywords, strings.Join(parts, KeywordAnd))
	}
	return keywords, nil
}
