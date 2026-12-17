package config

import (
    "fmt"
    "io/ioutil"
    "log"
    "net/url"
    "os"
    "strconv"
    "strings"
    "path/filepath"

    "gopkg.in/yaml.v2"
)

// Config 定义了整个应用的配置结构
type Config struct {
    Telegram struct {
        BotToken    string   `yaml:"bot_token"`
        Users       []string `yaml:"users"`
        Channels    []string `yaml:"channels"`
        AdminUsers  []string `yaml:"adminuser,omitempty"`  // 管理员用户ID列表
    } `yaml:"telegram"`
    Webhook struct {
        Enabled    bool   `yaml:"enabled"`      // 是否启用 webhook 推送（向后兼容）
        URL        string `yaml:"url"`          // webhook 地址（向后兼容）
        Timeout    int    `yaml:"timeout"`      // 请求超时时间（秒）（向后兼容）
        RetryCount int    `yaml:"retry_count"`  // 失败重试次数（向后兼容）
    } `yaml:"webhook"`
    Webhooks []WebhookEntry `yaml:"webhooks,omitempty"` // 多个 webhook 配置
    GlobalKeywords []string `yaml:"global_keywords"` // 所有订阅共用的包含和排除规则
    LegacyGlobalExclusions []string `yaml:"global_exclusions,omitempty"` // 旧配置，仅在加载时转换
    RSS []RSSEntry `yaml:"rss"`
}

// RSSEntry 定义RSS配置项
type RSSEntry struct {
    URLs           []string `yaml:"urls,omitempty"`     // 新版本：支持多个URL
    URL            string   `yaml:"url,omitempty"`      // 旧版本：单个URL
    Interval       int      `yaml:"interval"`           // 更新间隔（秒）
    Keywords       []string `yaml:"keywords"`           // 关键词列表
    MatchScope     string   `yaml:"match_scope"`        // 关键词匹配范围
    Group          string   `yaml:"group"`              // 分组名称
    AllowPartMatch bool     `yaml:"allow_part_match"`   // 是否允许部分匹配
    Enabled        bool     `yaml:"enabled"`            // 是否启用此订阅
}

// WebhookEntry 定义单个 webhook 配置项
type WebhookEntry struct {
    Name       string `yaml:"name"`         // webhook 名称
    Enabled    bool   `yaml:"enabled"`      // 是否启用此 webhook
    URL        string `yaml:"url"`          // webhook 地址
    Timeout    int    `yaml:"timeout"`      // 请求超时时间（秒）
    RetryCount int    `yaml:"retry_count"`  // 失败重试次数
}

// UnmarshalYAML 实现自定义的YAML解析逻辑，支持新旧两种格式
func (r *RSSEntry) UnmarshalYAML(unmarshal func(interface{}) error) error {
    // 用独立类型避免递归调用 UnmarshalYAML，显式配置的 false 会覆盖默认值。
    type entry RSSEntry
    temp := entry{AllowPartMatch: true, Enabled: true}
    if err := unmarshal(&temp); err != nil {
        return err
    }
    *r = RSSEntry(temp)
    r.MatchScope = matchScope(r.MatchScope)

    // 如果存在旧版本的单个URL，将其转换为URLs数组
    if r.URL != "" {
        if len(r.URLs) == 0 {
            r.URLs = []string{r.URL}
        }
        r.URL = "" // 清空旧字段
    }

    return nil
}

func (c *Config) Equal(other *Config) bool {
    if c.Telegram.BotToken != other.Telegram.BotToken {
        return false
    }
    if !stringSliceEqual(c.Telegram.Users, other.Telegram.Users) {
        return false
    }
    if !stringSliceEqual(c.Telegram.AdminUsers, other.Telegram.AdminUsers) {
        return false
    }
    if !stringSliceEqual(c.Telegram.Channels, other.Telegram.Channels) {
        return false
    }
    // 检查 webhook 配置
    if c.Webhook.Enabled != other.Webhook.Enabled ||
       c.Webhook.URL != other.Webhook.URL ||
       c.Webhook.Timeout != other.Webhook.Timeout ||
       c.Webhook.RetryCount != other.Webhook.RetryCount {
        return false
    }
    // 检查 webhooks 配置
    if len(c.Webhooks) != len(other.Webhooks) {
        return false
    }
    for i := range c.Webhooks {
        if c.Webhooks[i].Name != other.Webhooks[i].Name ||
           c.Webhooks[i].Enabled != other.Webhooks[i].Enabled ||
           c.Webhooks[i].URL != other.Webhooks[i].URL ||
           c.Webhooks[i].Timeout != other.Webhooks[i].Timeout ||
           c.Webhooks[i].RetryCount != other.Webhooks[i].RetryCount {
            return false
        }
    }
    if !stringSliceEqual(c.GlobalKeywords, other.GlobalKeywords) || len(c.RSS) != len(other.RSS) {
        return false
    }
    for i := range c.RSS {
        if !stringSliceEqual(c.RSS[i].URLs, other.RSS[i].URLs) {
            return false
        }
        if c.RSS[i].Interval != other.RSS[i].Interval ||
           c.RSS[i].Group != other.RSS[i].Group ||
           c.RSS[i].MatchScope != other.RSS[i].MatchScope ||
           c.RSS[i].AllowPartMatch != other.RSS[i].AllowPartMatch ||
           c.RSS[i].Enabled != other.RSS[i].Enabled ||
           !stringSliceEqual(c.RSS[i].Keywords, other.RSS[i].Keywords) {
            return false
        }
    }
    return true
}

func stringSliceEqual(a, b []string) bool {
    if len(a) != len(b) {
        return false
    }
    for i := range a {
        if a[i] != b[i] {
            return false
        }
    }
    return true
}

func Load(path string) (*Config, error) {
    log.Printf("正在加载配置文件: %s", path)
    
    var config Config
    
    // 尝试读取配置文件
    data, err := ioutil.ReadFile(path)
    if err != nil {
        if !os.IsNotExist(err) {
            return nil, fmt.Errorf("读取配置文件失败: %v", err)
        }
        // 如果文件不存在，创建一个空的配置
        config = Config{}
    } else {
        // 解析已存在的配置文件
        if err := yaml.Unmarshal(data, &config); err != nil {
            return nil, fmt.Errorf("解析配置文件失败: %v", err)
        }
    }

    // 从环境变量补充缺失的配置
    configChanged := false

    // 检查并补充 Telegram 配置
    if config.Telegram.BotToken == "" {
        if token := os.Getenv("TELEGRAM_BOT_TOKEN"); token != "" {
            config.Telegram.BotToken = token
            configChanged = true
        }
    }

    if len(config.Telegram.Users) == 0 {
        if users := os.Getenv("TELEGRAM_USERS"); users != "" {
            config.Telegram.Users = strings.Split(users, ",")
            configChanged = true
        }
    }

    if len(config.Telegram.Channels) == 0 {
        if channels := os.Getenv("TELEGRAM_CHANNELS"); channels != "" {
            config.Telegram.Channels = strings.Split(channels, ",")
            configChanged = true
        }
    }

    // 检查并补充管理员配置
    if len(config.Telegram.AdminUsers) == 0 {
        if adminUsers := os.Getenv("TELEGRAM_ADMIN_USERS"); adminUsers != "" {
            config.Telegram.AdminUsers = strings.Split(adminUsers, ",")
            configChanged = true
        }
    }

    // 检查并补充 Webhook 配置
    if config.Webhook.URL == "" {
        if webhookURL := os.Getenv("WEBHOOK_URL"); webhookURL != "" {
            config.Webhook.URL = webhookURL
            configChanged = true
        }
    }
    
    if !config.Webhook.Enabled {
        if webhookEnabled := os.Getenv("WEBHOOK_ENABLED"); webhookEnabled != "" {
            if webhookEnabled == "true" || webhookEnabled == "1" {
                config.Webhook.Enabled = true
                configChanged = true
            }
        }
    }
    
    if config.Webhook.Timeout == 0 {
        if webhookTimeout := os.Getenv("WEBHOOK_TIMEOUT"); webhookTimeout != "" {
            if timeout, err := strconv.Atoi(webhookTimeout); err == nil && timeout > 0 {
                config.Webhook.Timeout = timeout
                configChanged = true
            }
        }
        // 设置默认超时时间
        if config.Webhook.Timeout == 0 {
            config.Webhook.Timeout = 10
        }
    }
    
    if config.Webhook.RetryCount == 0 {
        if webhookRetryCount := os.Getenv("WEBHOOK_RETRY_COUNT"); webhookRetryCount != "" {
            if retryCount, err := strconv.Atoi(webhookRetryCount); err == nil && retryCount >= 0 {
                config.Webhook.RetryCount = retryCount
                configChanged = true
            }
        }
        // 设置默认重试次数
        if config.Webhook.RetryCount == 0 {
            config.Webhook.RetryCount = 3
        }
    }

    // 检查并补充多个 Webhooks 配置
    if len(config.Webhooks) == 0 {
        // 扫描环境变量，查找 WEBHOOK_URL_1, WEBHOOK_URL_2 等
        webhookEntries := make([]WebhookEntry, 0)
        
        for i := 1; i <= 10; i++ { // 最多支持10个webhook
            urlEnvKey := fmt.Sprintf("WEBHOOK_URL_%d", i)
            if webhookURL := os.Getenv(urlEnvKey); webhookURL != "" {
                entry := WebhookEntry{
                    Name:       fmt.Sprintf("webhook-%d", i),
                    Enabled:    true,
                    URL:        webhookURL,
                    Timeout:    10, // 默认10秒
                    RetryCount: 3,  // 默认重试3次
                }
                
                // 加载对应的名称
                if name := os.Getenv(fmt.Sprintf("WEBHOOK_NAME_%d", i)); name != "" {
                    entry.Name = name
                }
                
                // 加载对应的启用状态
                if enabled := os.Getenv(fmt.Sprintf("WEBHOOK_ENABLED_%d", i)); enabled != "" {
                    if enabled == "false" || enabled == "0" {
                        entry.Enabled = false
                    }
                }
                
                // 加载对应的超时时间
                if timeout := os.Getenv(fmt.Sprintf("WEBHOOK_TIMEOUT_%d", i)); timeout != "" {
                    if parsedTimeout, err := strconv.Atoi(timeout); err == nil && parsedTimeout > 0 {
                        entry.Timeout = parsedTimeout
                    }
                }
                
                // 加载对应的重试次数
                if retryCount := os.Getenv(fmt.Sprintf("WEBHOOK_RETRY_COUNT_%d", i)); retryCount != "" {
                    if parsedRetryCount, err := strconv.Atoi(retryCount); err == nil && parsedRetryCount >= 0 {
                        entry.RetryCount = parsedRetryCount
                    }
                }
                
                webhookEntries = append(webhookEntries, entry)
            }
        }
        
        if len(webhookEntries) > 0 {
            config.Webhooks = webhookEntries
            configChanged = true
        }
    }

    // 检查并补充 RSS 配置
    // 显式的空列表表示已清空，避免 Bot 删除后又从环境变量恢复。
    if config.GlobalKeywords == nil && config.LegacyGlobalExclusions == nil {
        config.loadGlobalKeywordsFromEnv()
        if len(config.GlobalKeywords) > 0 || len(config.LegacyGlobalExclusions) > 0 {
            configChanged = true
        }
    }
    if len(config.RSS) == 0 {
        config.RSS = rssFromEnv()
        if len(config.RSS) > 0 {
            configChanged = true
        }
    }

    // 先校验，避免将错误的匹配规则写回配置文件。
    if err := config.ValidateAndClean(); err != nil {
        return nil, fmt.Errorf("配置验证失败: %v", err)
    }

    // 如果配置有变化，保存到文件
    if configChanged {
        log.Println("从环境变量补充了配置信息，正在保存到配置文件")
        if err := config.Save(path); err != nil {
            log.Printf("警告：保存补充的配置到文件失败: %v", err)
        }
    }

    log.Printf("成功加载配置文件")
    return &config, nil
}

func (config *Config) ValidateAndClean() error {
    // 验证Telegram配置
    if config.Telegram.BotToken == "" {
        return fmt.Errorf("未设置bot_token")
    }
    if len(config.Telegram.Users) == 0 {
        return fmt.Errorf("未设置用户列表")
    }

    global, err := CleanKeywords(config.GlobalKeywords)
    if err != nil {
        return fmt.Errorf("global_keywords: %w", err)
    }
    legacy, err := convertGlobalExclusions(config.LegacyGlobalExclusions)
    if err != nil {
        return fmt.Errorf("global_exclusions: %w", err)
    }
    config.GlobalKeywords = MergeKeywords(global, legacy)
    config.LegacyGlobalExclusions = nil

    // 验证和清理RSS配置
    for i := range config.RSS {
        // 验证URLs
        if len(config.RSS[i].URLs) == 0 {
            return fmt.Errorf("RSS #%d: URLs为空", i+1)
        }
        
        // 验证每个URL的格式
        for j, urlStr := range config.RSS[i].URLs {
            urlStr = strings.TrimSpace(urlStr)
            if urlStr == "" {
                return fmt.Errorf("RSS #%d: URL #%d 为空", i+1, j+1)
            }
            
            if _, err := url.Parse(urlStr); err != nil {
                return fmt.Errorf("RSS #%d: URL #%d 格式无效: %v", i+1, j+1, err)
            }
            config.RSS[i].URLs[j] = urlStr // 保存清理后的URL
        }

        // 设置默认间隔时间
        if config.RSS[i].Interval <= 0 {
            config.RSS[i].Interval = 300 // 默认5分钟
        }

        // 设置默认分组
        if config.RSS[i].Group == "" {
            config.RSS[i].Group = "默认分组"
        }

        entry := &config.RSS[i]
        switch entry.MatchScope {
        case "":
            entry.MatchScope = MatchScopeTitleDescription
        case MatchScopeTitle, MatchScopeTitleDescription, MatchScopeAll:
        default:
            return fmt.Errorf("RSS #%d: match_scope %q 无效，可选 title、title_description 或 all", i+1, entry.MatchScope)
        }
        keywords, err := CleanKeywords(entry.Keywords)
        if err != nil {
            return fmt.Errorf("RSS #%d: %w", i+1, err)
        }
        entry.Keywords = keywords
    }

    return nil
}

func LoadFromEnv() *Config {
    config := &Config{}
    
    // 加载Telegram配置
    config.Telegram.BotToken = os.Getenv("TELEGRAM_BOT_TOKEN")
    if users := os.Getenv("TELEGRAM_USERS"); users != "" {
        config.Telegram.Users = strings.Split(users, ",")
    }
    if channels := os.Getenv("TELEGRAM_CHANNELS"); channels != "" {
        config.Telegram.Channels = strings.Split(channels, ",")
    }
    if adminUsers := os.Getenv("TELEGRAM_ADMIN_USERS"); adminUsers != "" {
        config.Telegram.AdminUsers = strings.Split(adminUsers, ",")
    }

    // 加载 Webhook 配置
    if webhookEnabled := os.Getenv("WEBHOOK_ENABLED"); webhookEnabled != "" {
        if webhookEnabled == "true" || webhookEnabled == "1" {
            config.Webhook.Enabled = true
        }
    }
    
    if webhookURL := os.Getenv("WEBHOOK_URL"); webhookURL != "" {
        config.Webhook.URL = webhookURL
    }
    
    if webhookTimeout := os.Getenv("WEBHOOK_TIMEOUT"); webhookTimeout != "" {
        if timeout, err := strconv.Atoi(webhookTimeout); err == nil && timeout > 0 {
            config.Webhook.Timeout = timeout
        }
    }
    // 设置默认超时时间
    if config.Webhook.Timeout == 0 {
        config.Webhook.Timeout = 10
    }
    
    if webhookRetryCount := os.Getenv("WEBHOOK_RETRY_COUNT"); webhookRetryCount != "" {
        if retryCount, err := strconv.Atoi(webhookRetryCount); err == nil && retryCount >= 0 {
            config.Webhook.RetryCount = retryCount
        }
    }
    // 设置默认重试次数
    if config.Webhook.RetryCount == 0 {
        config.Webhook.RetryCount = 3
    }

    // 加载多个 Webhooks 配置
    webhookEntries := make([]WebhookEntry, 0)
    
    for i := 1; i <= 10; i++ { // 最多支持10个webhook
        urlEnvKey := fmt.Sprintf("WEBHOOK_URL_%d", i)
        if webhookURL := os.Getenv(urlEnvKey); webhookURL != "" {
            entry := WebhookEntry{
                Name:       fmt.Sprintf("webhook-%d", i),
                Enabled:    true,
                URL:        webhookURL,
                Timeout:    10, // 默认10秒
                RetryCount: 3,  // 默认重试3次
            }
            
            // 加载对应的名称
            if name := os.Getenv(fmt.Sprintf("WEBHOOK_NAME_%d", i)); name != "" {
                entry.Name = name
            }
            
            // 加载对应的启用状态
            if enabled := os.Getenv(fmt.Sprintf("WEBHOOK_ENABLED_%d", i)); enabled != "" {
                if enabled == "false" || enabled == "0" {
                    entry.Enabled = false
                }
            }
            
            // 加载对应的超时时间
            if timeout := os.Getenv(fmt.Sprintf("WEBHOOK_TIMEOUT_%d", i)); timeout != "" {
                if parsedTimeout, err := strconv.Atoi(timeout); err == nil && parsedTimeout > 0 {
                    entry.Timeout = parsedTimeout
                }
            }
            
            // 加载对应的重试次数
            if retryCount := os.Getenv(fmt.Sprintf("WEBHOOK_RETRY_COUNT_%d", i)); retryCount != "" {
                if parsedRetryCount, err := strconv.Atoi(retryCount); err == nil && parsedRetryCount >= 0 {
                    entry.RetryCount = parsedRetryCount
                }
            }
            
            webhookEntries = append(webhookEntries, entry)
        }
    }
    
    if len(webhookEntries) > 0 {
        config.Webhooks = webhookEntries
    }

    config.loadGlobalKeywordsFromEnv()
    config.RSS = rssFromEnv()
    return config
}

func (c *Config) loadGlobalKeywordsFromEnv() {
    if value := os.Getenv("RSS_GLOBAL_KEYWORDS"); value != "" {
        c.GlobalKeywords = splitKeywords(value, ",")
    }
    if value := os.Getenv("RSS_GLOBAL_EXCLUSIONS"); value != "" {
        c.LegacyGlobalExclusions = splitKeywords(value, ",")
    }
}

// 直接从环境变量启动和补充 YAML 配置共用同一套 RSS 规则。
func rssFromEnv() []RSSEntry {
    var entries []RSSEntry
    for i := 1; i <= 10; i++ {
        if urls := os.Getenv(fmt.Sprintf("RSS_URLS_%d", i)); urls != "" {
            entries = append(entries, rssEntryFromEnv(i, urls))
        }
    }

    // 旧格式 RSS_URLS 用分号分组，对应的配置从 0 开始编号。
    if urls := os.Getenv("RSS_URLS"); len(entries) == 0 && urls != "" {
        for i, group := range strings.Split(urls, ";") {
            entries = append(entries, rssEntryFromEnv(i, group))
        }
    }
    return entries
}

func rssEntryFromEnv(index int, urls string) RSSEntry {
    get := func(key string) string {
        return os.Getenv(fmt.Sprintf("RSS_%s_%d", key, index))
    }
    entry := RSSEntry{
        URLs:           strings.Split(strings.TrimSpace(urls), ","),
        Interval:       300,
        Group:          "默认分组",
        MatchScope:     matchScope(get("MATCH_SCOPE")),
        AllowPartMatch: true,
        Enabled:        true,
    }
    if interval, err := strconv.Atoi(get("INTERVAL")); err == nil && interval > 0 {
        entry.Interval = interval
    }
    if keywords := get("KEYWORDS"); keywords != "" {
        entry.Keywords = splitKeywords(keywords, ",")
    }
    if group := get("GROUP"); group != "" {
        entry.Group = group
    }
    if value := get("ALLOW_PART_MATCH"); value == "false" || value == "0" {
        entry.AllowPartMatch = false
    }
    if value := get("ENABLED"); value == "false" || value == "0" {
        entry.Enabled = false
    }
    return entry
}

func (c *Config) Save(filename string) error {
    // 确保目录存在
    dir := filepath.Dir(filename)
    if err := os.MkdirAll(dir, 0755); err != nil {
        return fmt.Errorf("创建配置目录失败: %v", err)
    }
    
    data, err := yaml.Marshal(c)
    if err != nil {
        return fmt.Errorf("序列化配置失败: %v", err)
    }
    return ioutil.WriteFile(filename, data, 0644)
}
