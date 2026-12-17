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
		`keywords: ["VPS&& &&优惠"]`, `keywords: ["VPS&&!!!"]`,
		`keywords: ['/VPS[/i']`, `keywords: ['好价&&/VPS/g']`,
		`keywords: ['香港&&!/[/']`, `keywords: ['香港', '!机场']`} {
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

func TestRegexInput(t *testing.T) {
	want := []string{
		"搬瓦工", "VPS&&优惠", "/VPS.*(日本|香港)/i", `/年付\s+[0-9]{1,3}美元/`, `/A && B\/C, D/&&补货`,
		"出&&!出口", `香港&&!/New York && A\/B[0-9]{1,3}/i&&!求购`,
	}
	got, err := ParseBotKeywords(`搬瓦工 VPS && 优惠 /VPS.*(日本|香港)/i /年付\s+[0-9]{1,3}美元/ /A && B\/C, D/ && 补货
出 && !出口 香港 && !/New York && A\/B[0-9]{1,3}/i && !求购`)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("Bot rules = %q, %v", got, err)
	}

	for i := 2; i <= 10; i++ {
		t.Setenv(fmt.Sprintf("RSS_URLS_%d", i), "")
	}
	t.Setenv("RSS_URLS_1", "https://example.org/feed")
	t.Setenv("RSS_MATCH_SCOPE_1", "title")
	t.Setenv("RSS_KEYWORDS_1", strings.Join(want, ", "))
	t.Setenv("TELEGRAM_BOT_TOKEN", "test")
	t.Setenv("TELEGRAM_USERS", "1")
	cfg := LoadFromEnv()
	if err := cfg.ValidateAndClean(); err != nil || !reflect.DeepEqual(cfg.RSS[0].Keywords, want) {
		t.Fatalf("env rules = %q, %v", cfg.RSS[0].Keywords, err)
	}
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := cfg.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	if err != nil || !reflect.DeepEqual(loaded.RSS[0].Keywords, want) {
		t.Fatalf("YAML round trip failed, %v", err)
	}
	for _, invalid := range []string{"//", "//i", "/ /", "/abc", "/abc/g", "/(/i", "/[/", `/abc\/`, "a&&/[/i", "/vps/&&", "VPS /未结束"} {
		if got, err := ParseBotKeywords(invalid); err == nil || got != nil {
			t.Errorf("%q: expected an error and no rules, got %q, %v", invalid, got, err)
		}
	}
}

func TestExcludedKeywordInput(t *testing.T) {
	for _, text := range []string{"!机场", "!/机场/", "!机场&&!流量", "香港 !机场", "出&&!", "出&&!!出口",
		"出&&!/出口", "香港&&!//", "香港&&!/[/i", "VPS 香港&&!/HK/g"} {
		if got, err := ParseBotKeywords(text); err == nil || got != nil {
			t.Errorf("%q: expected an error and no rules, got %q, %v", text, got, err)
		}
	}
	if got := KeywordKey(`VPS&&!SALE&&!/A && \D/i`); got != `vps&&!sale&&!/A && \D/i` {
		t.Errorf("wrong rule key %q", got)
	}
}
