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
