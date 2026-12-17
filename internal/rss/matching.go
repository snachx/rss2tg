package rss

import (
	"log"
	"strings"

	"github.com/mmcdole/gofeed"

	"rss2tg/internal/config"
)

type keywordRule struct {
	label string
	terms []config.KeywordTerm
}

// 每次重载都会创建新的 Feed。每个订阅只需准备一次正则和普通词。
func (feed *Feed) prepareKeywords() {
	seen := make(map[string]bool)
	for _, label := range feed.Keywords {
		if seen[label] {
			continue
		}
		seen[label] = true
		terms, err := config.CompileKeyword(label)
		if err != nil {
			log.Printf("无法加载关键词规则：%v", err)
			feed.rules = nil
			return
		}
		for i := range terms {
			if terms[i].Pattern == nil {
				terms[i].Text = normalizeText(terms[i].Text)
				if !feed.AllowPartMatch {
					terms[i].Text = " " + terms[i].Text + " "
				}
			}
		}
		feed.rules = append(feed.rules, keywordRule{label, terms})
	}
}

// 正则始终读取原始字段，只有普通条件需要标准化，并且同一字段最多处理一次。
type matchField struct {
	raw, normalized string
	ready           bool
}

func (field *matchField) matches(term config.KeywordTerm, partial bool) bool {
	if field.raw == "" {
		return false
	}
	if term.Pattern != nil {
		return term.Pattern.MatchString(field.raw)
	}
	if !field.ready {
		field.normalized = normalizeText(field.raw)
		if !partial {
			field.normalized = " " + field.normalized + " "
		}
		field.ready = true
	}
	return strings.Contains(field.normalized, term.Text)
}

// 包含条件至少要命中一个选定字段，排除条件在任意选定字段命中都会否决本条规则。
func (rule keywordRule) matches(fields []matchField, partial bool) bool {
	for _, term := range rule.terms {
		found := false
		for i := range fields {
			if fields[i].matches(term, partial) {
				found = true
				break
			}
		}
		if found == term.Exclude {
			return false
		}
	}
	return true
}

func (feed *Feed) match(item *gofeed.Item) []string {
	var fields [3]matchField
	fields[0].raw = item.Title
	if feed.MatchScope != config.MatchScopeTitle {
		fields[1].raw = item.Description
	}
	if feed.MatchScope == config.MatchScopeAll {
		fields[2].raw = item.Content
	}
	var matched []string
	for _, rule := range feed.rules {
		if rule.matches(fields[:], feed.AllowPartMatch) {
			matched = append(matched, rule.label)
		}
	}
	return matched
}
