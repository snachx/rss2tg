package rss

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mmcdole/gofeed"

	"rss2tg/internal/config"
	"rss2tg/internal/storage"
)

func TestMatchKeywords(t *testing.T) {
	m := NewManager(nil, storage.NewStorage(filepath.Join(t.TempDir(), "sent.txt")))
	item := &gofeed.Item{
		Title:       "限时优惠 | 日本 vPs, C++ 和 Golang",
		Description: "补货 New York",
		Content:     "年付 99",
		Link:        "https://example.org/notakeyword",
	}

	tests := []struct {
		name     string
		scope    string
		partial  bool
		keywords []string
		want     []string
	}{
		{"title ignores other fields", "title", true, []string{"补货", "年付", "VPS&&补货"}, nil},
		{"title unordered", "title", true, []string{"VPS&&优惠&&日本"}, []string{"VPS&&优惠&&日本"}},
		{"legacy scope", "", true, []string{"VPS&&补货", "年付"}, []string{"VPS&&补货"}},
		{"title and description", "title_description", true, []string{"VPS&&补货&&年付", "补货"}, []string{"补货"}},
		{"all fields", "all", true, []string{"年付&&VPS&&补货", "notakeyword"}, []string{"年付&&VPS&&补货"}},
		{"missing term", "all", true, []string{"VPS&&美国&&优惠"}, nil},
		{"alternatives and duplicates", "all", true, []string{"VPS&&美国", "年付", "C++&&补货", "年付"}, []string{"年付", "C++&&补货"}},
		{"partial per term", "title", true, []string{"C++&&Go", "Go&&缺货"}, []string{"C++&&Go"}},
		{"whole words per term", "title", false, []string{"C++&&Go", "VPS&&优惠", "日本&&C++"}, []string{"日本&&C++"}},
		{"phrase in one field", "all", false, []string{"New York&&99", "York 年付", "new yor"}, []string{"New York&&99"}},
		{"empty term cannot match", "all", true, []string{"VPS&&", "&&", "VPS&&!!"}, nil},
		{"no filter", "title", false, nil, []string{"__NO_KEYWORDS__"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			feed := &Feed{MatchScope: tt.scope, AllowPartMatch: tt.partial, Keywords: tt.keywords}
			if got := m.matchKeywords(item, feed); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestExcludedKeywords(t *testing.T) {
	m := NewManager(nil, storage.NewStorage(filepath.Join(t.TempDir(), "sent.txt")))
	tests := []struct {
		name, scope, title, summary, content string
		partial                              bool
		rules, want                          []string
	}{
		{"plain", "title", "【出】香港 VPS", "", "", true,
			[]string{"出&&!出口"}, []string{"出&&!出口"}},
		{"exclude anywhere in title", "title", "出香港出口服务器", "", "", true,
			[]string{"出&&!出口", "出&&!/出口/"}, nil},
		{"missing required term", "title", "香港", "", "", true,
			[]string{"香港&&VPS&&!求购"}, nil},
		{"independent rules", "title", "香港机场和新加坡", "", "", true,
			[]string{"香港&&!机场", "新加坡", "香港&&!/(机场|流量)/"}, []string{"新加坡"}},
		{"title only", "title", "香港 VPS", "求购", "机场", true,
			[]string{"香港&&vps&&!求购&&!/机场/"}, []string{"香港&&vps&&!求购&&!/机场/"}},
		{"summary excludes", "title_description", "香港 VPS", "求购", "机场", true,
			[]string{"香港&&vps&&!求购", "香港&&!/机场/"}, []string{"香港&&!/机场/"}},
		{"body excludes", "all", "香港", "vPs", "流量", true,
			[]string{"香港&&VPS&&!机场&&!流量", "/VPS/i&&!/(机场|流量)/", "香港&&!求购"}, []string{"香港&&!求购"}},
		{"case and original punctuation", "title", "VPS sale C++", "", "", true,
			[]string{"VPS&&!SALE", "VPS&&!/SALE/", "VPS&&!/SALE/i", `/VPS/&&!/C\+\+/`}, []string{"VPS&&!/SALE/"}},
		{"whole words", "title", "VPS Golang", "", "", false,
			[]string{"VPS&&!go", "VPS&&!/go/i", "VPS&&!golang"}, []string{"VPS&&!go"}},
		{"negation first and literal bang", "title", "!HK VPS", "", "", true,
			[]string{"!求购&&/!HK/", "VPS&&!/!HK/"}, []string{"!求购&&/!HK/"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			feed := &Feed{MatchScope: tt.scope, AllowPartMatch: tt.partial, Keywords: tt.rules}
			item := &gofeed.Item{Title: tt.title, Description: tt.summary, Content: tt.content}
			if got := m.matchKeywords(item, feed); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestStandaloneExclusions(t *testing.T) {
	m := NewManager(nil, storage.NewStorage(filepath.Join(t.TempDir(), "sent.txt")))
	item := &gofeed.Item{
		Title: "香港美国出口 VPS sale", Description: "求购 Golang", Content: "机场 A&&B",
	}
	for _, tt := range []struct {
		name, scope string
		partial     bool
		rules, want []string
	}{
		{"any positive", "title", true, []string{"香港", "日本", "!广告"}, []string{"香港"}},
		{"no positive hit", "title", true, []string{"日本", "!广告"}, nil},
		{"all positives vetoed", "title", true, []string{"香港", "美国", "!广告", "!出口"}, nil},
		{"compound stays local", "title", true, []string{"!出口&&出", "香港", "!广告"}, []string{"香港"}},
		{"ignore summary", "title", true, []string{"香港", "!求购", "!/机场/"}, []string{"香港"}},
		{"summary veto", "title_description", true, []string{"香港", "!求购", "!/机场/"}, nil},
		{"body veto", "all", true, []string{"香港", "!/机场|流量/"}, nil},
		{"standalone regex containing &&", "all", true, []string{"!/A&&B/"}, nil},
		{"only exclusions", "title", true, []string{"!求购", "!/SALE/"}, []string{noKeywords}},
		{"only exclusions veto", "title", true, []string{"!求购", "!/SALE/i"}, nil},
		{"plain case insensitive", "title", true, []string{"!SALE"}, nil},
		{"whole word", "all", false, []string{"VPS", "!go"}, []string{"VPS"}},
		{"partial", "all", true, []string{"VPS", "!go"}, nil},
		{"malformed filter never allows all", "title", true, []string{"!其他", "!/[/"}, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			feed := &Feed{MatchScope: tt.scope, AllowPartMatch: tt.partial, Keywords: tt.rules}
			if got := m.matchKeywords(item, feed); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGlobalAndSubscriptionKeywordMatching(t *testing.T) {
	cfg := config.Config{
		GlobalKeywords: []string{"香港", "/VPS/i", "出&&!出口", "!广告", "!/sale/i"},
		RSS: []config.RSSEntry{
			{Keywords: []string{"美国", "!求购"}, MatchScope: "title", AllowPartMatch: true},
			{MatchScope: "all", AllowPartMatch: true},
		},
	}
	m := NewManager(cfg.EffectiveRSS(), storage.NewStorage(filepath.Join(t.TempDir(), "sent.txt")))
	for _, tt := range []struct {
		feed           int
		title, summary string
		want           []string
	}{
		{0, "香港", "", []string{"香港"}},
		{0, "美国", "", []string{"美国"}},
		{0, "日本", "", nil},
		{0, "香港美国", "", []string{"香港", "美国"}},
		{0, "美国广告", "", nil},
		{0, "香港求购", "", nil},
		{0, "美国 SALE", "", nil},
		{0, "美国", "广告", []string{"美国"}},
		{0, "香港出口", "", []string{"香港"}},
		{0, "出口", "", nil},
		{1, "香港求购", "", []string{"香港"}},
		{1, "日本", "vps", []string{"/VPS/i"}},
		{1, "香港", "广告", nil},
		{1, "美国", "", nil},
	} {
		item := &gofeed.Item{Title: tt.title, Description: tt.summary}
		if got := m.matchKeywords(item, m.feeds[tt.feed]); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("feed %d, title %q, summary %q: matched %q, want %q", tt.feed, tt.title, tt.summary, got, tt.want)
		}
	}
}

func TestCheckFeedExclusions(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		io.WriteString(w, `<rss version="2.0"><channel><title>Test</title>
			<item><title>香港广告</title><link>https://example.org/1</link></item>
			<item><title>美国 SALE</title><link>https://example.org/2</link></item>
			<item><title>香港求购</title><link>https://example.org/3</link></item>
			<item><title>香港出口</title><link>https://example.org/4</link></item>
			<item><title>美国</title><link>https://example.org/5</link><description>机场</description></item>
			<item><title>日本</title><link>https://example.org/6</link></item>
			<item><title>香港</title><link>https://example.org/7</link></item>
			<item><title>美国</title><link>https://example.org/8</link></item>
		</channel></rss>`)
	}))
	defer server.Close()
	rules := []string{"美国", "出&&!出口", "!求购", "!/机场/"}
	cfg := config.Config{
		GlobalKeywords: []string{"香港", "!广告", "!/sale/i"},
		RSS: []config.RSSEntry{{
			Enabled: true, Interval: 3600,
			URLs: []string{server.URL}, MatchScope: "all", AllowPartMatch: true,
			Keywords: append(rules, "!出口"),
		}},
	}
	m := NewManager(cfg.EffectiveRSS(), storage.NewStorage(filepath.Join(t.TempDir(), "sent.txt")))
	defer m.UpdateFeeds(nil)
	var sent []string
	m.SetMessageHandler(func(title, _, _ string, _ time.Time, labels []string) error {
		sent = append(sent, title+"|"+strings.Join(labels, ","))
		return nil
	})
	check := func(want ...string) {
		t.Helper()
		sent = nil
		m.checkFeed(m.feeds[0], server.URL)
		if !reflect.DeepEqual(sent, want) {
			t.Fatalf("sent %q, want %q", sent, want)
		}
	}
	// A global or subscription match is sufficient, but a standalone exclusion vetoes both.
	check("香港|香港", "美国|美国")
	cfg.RSS[0].Keywords = rules
	m.UpdateFeeds(cfg.EffectiveRSS())
	check("香港出口|香港")
	cfg.RSS[0].Keywords = []string{"!求购", "!/机场/"}
	m.UpdateFeeds(cfg.EffectiveRSS())
	check()
	cfg.GlobalKeywords = []string{"!广告", "!/sale/i"}
	m.UpdateFeeds(cfg.EffectiveRSS())
	check("日本|")
	cfg.RSS[0].Keywords = nil
	m.UpdateFeeds(cfg.EffectiveRSS())
	check("香港求购|", "美国|")
	cfg.GlobalKeywords = nil
	m.UpdateFeeds(cfg.EffectiveRSS())
	check("香港广告|", "美国 SALE|")
	check()
}

func TestExclusionReloadDuringFetch(t *testing.T) {
	cfg := config.Config{RSS: []config.RSSEntry{{AllowPartMatch: true, Enabled: true, Interval: 3600}}}
	m := NewManager(cfg.EffectiveRSS(), storage.NewStorage(filepath.Join(t.TempDir(), "sent.txt")))
	defer m.UpdateFeeds(nil)
	old := m.feeds[0]
	m.SetMessageHandler(func(title, _, _ string, _ time.Time, _ []string) error {
		t.Errorf("sent with outdated rules: %q", title)
		return nil
	})
	// Reload after the fetch starts but before the HTTP response arrives.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		cfg.GlobalKeywords = []string{"!广告"}
		m.UpdateFeeds(cfg.EffectiveRSS())
		w.Header().Set("Content-Type", "application/rss+xml")
		io.WriteString(w, `<rss version="2.0"><channel><title>Test</title>
			<item><title>香港广告</title><link>https://example.org/late</link></item>
		</channel></rss>`)
	}))
	defer server.Close()
	m.checkFeed(old, server.URL)
}

func TestCheckFeedScopeChange(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		io.WriteString(w, `<rss version="2.0" xmlns:content="http://purl.org/rss/1.0/modules/content/">
		<channel><title>Test</title>
			<item><title>VPS 优惠</title><link>https://example.org/1</link>
				<pubDate>Fri, 02 Jan 2026 15:04:05 GMT</pubDate></item>
			<item><title>VPS</title><link>https://example.org/2</link>
				<description>日本</description><content:encoded>优惠</content:encoded></item>
			<item><title>VPS</title><link>https://example.org/3</link>
				<pubDate>Fri, 02 Jan 2026 15:04:05 GMT</pubDate></item>
		</channel></rss>`)
	}))
	defer server.Close()

	m := NewManager(nil, storage.NewStorage(filepath.Join(t.TempDir(), "sent.txt")))
	defer m.UpdateFeeds(nil)
	entry := config.RSSEntry{
		URLs: []string{server.URL}, Enabled: true, Interval: 3600,
		Keywords: []string{"VPS&&优惠"}, AllowPartMatch: true,
	}
	var sent []string
	m.SetMessageHandler(func(_, url, _ string, _ time.Time, matched []string) error {
		if !reflect.DeepEqual(matched, entry.Keywords) {
			t.Fatalf("unexpected keyword labels %q", matched)
		}
		sent = append(sent, url)
		return nil
	})
	for _, scope := range []string{"title", "title_description", "all"} {
		entry.MatchScope = scope
		m.UpdateFeeds([]config.RSSEntry{entry})
		m.checkFeed(m.feeds[0], server.URL)
		want := []string{"https://example.org/1"}
		if scope == "all" {
			want = append(want, "https://example.org/2")
		}
		if !reflect.DeepEqual(sent, want) {
			t.Fatalf("%s: sent %q, want %q", scope, sent, want)
		}
	}

	// Reload only the regex flag. Already delivered links must stay suppressed.
	for _, rule := range []string{"/vps/", "/vps/i"} {
		entry.Keywords = []string{rule}
		m.UpdateFeeds([]config.RSSEntry{entry})
		m.checkFeed(m.feeds[0], server.URL)
		want := []string{"https://example.org/1", "https://example.org/2"}
		if rule == "/vps/i" {
			want = append(want, "https://example.org/3")
		}
		if !reflect.DeepEqual(sent, want) {
			t.Fatalf("%s: sent %q, want %q", rule, sent, want)
		}
	}
}

func TestRegexKeywords(t *testing.T) {
	m := NewManager(nil, storage.NewStorage(filepath.Join(t.TempDir(), "sent.txt")))
	item := &gofeed.Item{
		Title:       "vPs 日本 C++ 2.50 USD",
		Description: "特惠 New York / A&&B",
		Content:     "年付 99美元",
	}
	tests := []struct {
		name    string
		scope   string
		partial bool
		rules   []string
		want    []string
	}{
		{"case and mixed rules", "title", true,
			[]string{"VPS&&日本", "/VPS/", "/vPs/", "/VPS.*(日本|香港)/i", "/VPS.*(日本|香港)/i"},
			[]string{"VPS&&日本", "/vPs/", "/VPS.*(日本|香港)/i"}},
		{"raw punctuation and word setting", "title", false,
			[]string{`/^vPs\s+日本/`, `/C\+\+\s+2\.50/`, "/cpp/i", "us", "/us/i", "/USD$/"},
			[]string{`/^vPs\s+日本/`, `/C\+\+\s+2\.50/`, "/us/i", "/USD$/"}},
		{"no summary in title mode", "title", true, []string{"/特惠/", "/年付/"}, nil},
		{"boundaries and literal separators", "title_description", true,
			[]string{`/New York \/ A&&B/`, "/USD.*特惠/", "/年付/", "日本&&/new york/i"},
			[]string{`/New York \/ A&&B/`, "日本&&/new york/i"}},
		{"body and compound", "all", true,
			[]string{"/年付.*[0-9]+美元/", "/VPS/i&&/年付/&&特惠", "/VPS/&&特惠", "香港&&/年付/"},
			[]string{"/年付.*[0-9]+美元/", "/VPS/i&&/年付/&&特惠"}},
		{"invalid is not plain text", "title", true, []string{"/vPs[/i"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			feed := &Feed{Keywords: tt.rules, MatchScope: tt.scope, AllowPartMatch: tt.partial}
			for i := 0; i < 2; i++ {
				if got := m.matchKeywords(item, feed); !reflect.DeepEqual(got, tt.want) {
					t.Fatalf("got %q, want %q", got, tt.want)
				}
			}
		})
	}
}

// Test the steady-state cost of scanning every selected field without a match.
func BenchmarkMatchKeywords(b *testing.B) {
	m := NewManager(nil, storage.NewStorage(filepath.Join(b.TempDir(), "sent.txt")))
	item := &gofeed.Item{
		Title:       "日本东京 VPS 补货通知 2 核 4 GB",
		Description: "VPS 月付，支持年付优惠",
		Content:     strings.Repeat("VPS monthly, Tokyo: 2 CPU cores, 4 GB RAM, 100 GB NVMe storage. ", 128),
	}
	for _, scope := range []string{"title", "all"} {
		for _, tc := range []struct{ name, format string }{
			{"plain", "VPS&&Zone%03d"},
			{"regex", "/VPS.*Zone%03d/"},
			{"regex-i", "/VPS.*Zone%03d/i"},
		} {
			for _, count := range []int{10, 100} {
				b.Run(fmt.Sprintf("%s/%s/%d", scope, tc.name, count), func(b *testing.B) {
					feed := &Feed{MatchScope: scope, AllowPartMatch: true}
					for i := 0; i < count; i++ {
						feed.Keywords = append(feed.Keywords, fmt.Sprintf(tc.format, i))
					}
					if got := m.matchKeywords(item, feed); len(got) != 0 || len(feed.rules) != count {
						b.Fatalf("expected %d non-matching rules, loaded %d, matched %q", count, len(feed.rules), got)
					}
					b.ReportAllocs()
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						if len(m.matchKeywords(item, feed)) != 0 {
							b.Fatal("unexpected match")
						}
					}
				})
			}
		}
	}
}
