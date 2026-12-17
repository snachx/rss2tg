package config

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestMatchSettingsYAML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	write := func(rss string) {
		t.Helper()
		data := "telegram: {bot_token: test, users: ['1']}\nrss:\n" + rss
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(`  - url: https://example.org/rss
    keywords: [" VPS && 优惠 ", "New York"]
  - urls: [https://example.org/news]
    match_scope: title
    allow_part_match: false
    enabled: false
  - urls: [https://example.org/blog]
    match_scope: all
`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	first := cfg.RSS[0]
	if first.MatchScope != "title_description" || !first.AllowPartMatch || !first.Enabled ||
		!reflect.DeepEqual(first.Keywords, []string{"VPS&&优惠", "New York"}) {
		t.Fatalf("unexpected defaults or keywords: %+v", first)
	}
	second := cfg.RSS[1]
	if second.MatchScope != "title" || second.AllowPartMatch || second.Enabled || cfg.RSS[2].MatchScope != "all" {
		t.Fatalf("explicit settings lost: %+v", cfg.RSS)
	}
	if err := cfg.Save(path); err != nil {
		t.Fatal(err)
	}
	saved, err := Load(path)
	if err != nil || !cfg.Equal(saved) {
		t.Fatalf("round trip failed: %v", err)
	}
	saved.RSS[0].MatchScope = "title"
	if cfg.Equal(saved) {
		t.Error("scope change would not be reloaded")
	}
	saved.RSS[0].MatchScope = first.MatchScope
	saved.RSS[0].AllowPartMatch = false
	if cfg.Equal(saved) {
		t.Error("partial match change would not be reloaded")
	}

	for _, invalid := range []string{"match_scope: typo", `keywords: ["VPS&&"]`, `keywords: ["&&VPS"]`,
		`keywords: ["VPS&& &&优惠"]`, `keywords: ["VPS&&!!!"]`} {
		write("  - url: https://example.org/rss\n    " + invalid + "\n")
		if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "RSS #1") {
			t.Errorf("expected RSS validation error for %s, got %v", invalid, err)
		}
	}
}

func TestMatchSettingsEnv(t *testing.T) {
	t.Setenv("TELEGRAM_BOT_TOKEN", "test")
	t.Setenv("TELEGRAM_USERS", "1")
	for i := 1; i <= 10; i++ {
		t.Setenv(fmt.Sprintf("RSS_URLS_%d", i), "")
	}
	t.Setenv("RSS_URLS", "https://example.org/old")
	t.Setenv("RSS_MATCH_SCOPE_0", "title")
	t.Setenv("RSS_KEYWORDS_0", "日本&&VPS")
	t.Setenv("RSS_URLS_3", "https://example.org/new")
	t.Setenv("RSS_MATCH_SCOPE_3", "all")
	t.Setenv("RSS_KEYWORDS_3", " VPS && 优惠 , C++ ,")
	t.Setenv("RSS_ALLOW_PART_MATCH_3", "false")

	check := func(scope string, want []string) {
		t.Helper()
		fromEnv := LoadFromEnv()
		if err := fromEnv.ValidateAndClean(); err != nil {
			t.Fatal(err)
		}
		fromFile, err := Load(filepath.Join(t.TempDir(), "config.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(fromEnv.RSS, fromFile.RSS) || len(fromEnv.RSS) != 1 {
			t.Fatalf("inconsistent entries: %+v and %+v", fromEnv.RSS, fromFile.RSS)
		}
		entry := fromEnv.RSS[0]
		if entry.MatchScope != scope || !reflect.DeepEqual(entry.Keywords, want) {
			t.Fatalf("got %+v, want %s %q", entry, scope, want)
		}
	}
	check("all", []string{"VPS&&优惠", "C++"})
	t.Setenv("RSS_URLS_3", "")
	check("title", []string{"日本&&VPS"})
	t.Setenv("RSS_MATCH_SCOPE_0", "")
	check("title_description", []string{"日本&&VPS"})

	t.Setenv("RSS_MATCH_SCOPE_0", "unknown")
	if err := LoadFromEnv().ValidateAndClean(); err == nil {
		t.Error("expected invalid scope to fail on startup")
	}
	path := filepath.Join(t.TempDir(), "config.yaml")
	if _, err := Load(path); err == nil {
		t.Error("expected invalid scope to fail on reload")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("invalid configuration was saved")
	}
}
