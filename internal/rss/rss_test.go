package rss

import (
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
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
	var sent []string
	m.SetMessageHandler(func(_, url, _ string, _ time.Time, matched []string) error {
		if !reflect.DeepEqual(matched, []string{"VPS&&优惠"}) {
			t.Fatalf("unexpected keyword labels %q", matched)
		}
		sent = append(sent, url)
		return nil
	})
	entry := config.RSSEntry{
		URLs: []string{server.URL}, Enabled: true, Interval: 3600,
		Keywords: []string{"VPS&&优惠"}, AllowPartMatch: true,
	}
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
}
