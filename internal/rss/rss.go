package rss

import (
    "log"
    "net/http"
    "strings"
    "sync"
    "time"
    "unicode"

    "github.com/mmcdole/gofeed"
    "rss2tg/internal/config"
    "rss2tg/internal/storage"
)
 
type MessageHandler func(title, url, group string, pubDate time.Time, matchedKeywords []string) error

type Manager struct {
    feeds          []*Feed
    db             *storage.Storage
    messageHandler MessageHandler
    mu             sync.Mutex
}

type Feed struct {
    URLs            []string
    Interval        time.Duration
    Keywords        []string
    MatchScope      string
    Group           string
    AllowPartMatch  bool      // 是否允许部分匹配
    Enabled         bool      // 是否启用此订阅
    ticker          *time.Ticker
    stopChan        chan struct{}
}

// Config 与启动和热重载共用同一份订阅定义。
type Config = config.RSSEntry

func NewManager(configs []Config, db *storage.Storage) *Manager {
    manager := &Manager{
        db: db,
    }
    manager.UpdateFeeds(configs)
    return manager
}

func (m *Manager) SetMessageHandler(handler MessageHandler) {
    m.messageHandler = handler
}

func (m *Manager) UpdateFeeds(configs []Config) {
    m.mu.Lock()
    defer m.mu.Unlock()

    // 停止所有现有的feed轮询器
    for _, feed := range m.feeds {
        if feed.stopChan != nil {
            close(feed.stopChan)
        }
    }

    // 创建新的feeds
    m.feeds = make([]*Feed, len(configs))
    for i, config := range configs {
        m.feeds[i] = &Feed{
            URLs:           config.URLs,
            Interval:       time.Duration(config.Interval) * time.Second,
            Keywords:       config.Keywords,
            MatchScope:     config.MatchScope,
            Group:          config.Group,
            AllowPartMatch: config.AllowPartMatch,  // 添加部分匹配配置
            Enabled:        config.Enabled,         // 添加启用状态配置
            stopChan:       make(chan struct{}),
        }
    }

    // 启动新的feed轮询器（仅启用的订阅）
    for _, feed := range m.feeds {
        if feed.Enabled {
            go m.pollFeed(feed)
        } else {
            log.Printf("订阅已禁用，跳过启动轮询器: %v", feed.URLs)
        }
    }
}

func (m *Manager) Start() {
    log.Println("RSS管理器已启动")
}

func (m *Manager) pollFeed(feed *Feed) {
    feed.ticker = time.NewTicker(feed.Interval)
    defer feed.ticker.Stop()

    for {
        select {
        case <-feed.ticker.C:
            if !feed.Enabled {
                log.Printf("订阅已禁用，跳过轮询: %v", feed.URLs)
                continue
            }
            for _, url := range feed.URLs {
                m.checkFeed(feed, url)
            }
        case <-feed.stopChan:
            log.Printf("停止feed轮询器: %v", feed.URLs)
            return
        }
    }
}

func (m *Manager) checkFeed(feed *Feed, url string) {
    // 开始检查Feed的日志
    log.Printf("🔍 开始检查Feed: %s", url)
    
    fp := gofeed.NewParser()
    
    // 创建自定义的 HTTP 客户端
    client := &http.Client{
        Timeout: 30 * time.Second,
    }
    
    // 创建自定义的请求
    req, err := http.NewRequest("GET", url, nil)
    if err != nil {
        log.Printf("❌ 创建请求失败 %s: %v", url, err)
        return
    }
    
    // 添加浏览器标识和其他必要的头信息
    req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
    req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
    req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
    req.Header.Set("Connection", "keep-alive")
    req.Header.Set("Upgrade-Insecure-Requests", "1")
    
    // 使用自定义客户端解析 Feed
    fp.Client = client
    parsedFeed, err := fp.ParseURL(url)
    if err != nil {
        log.Printf("❌ 解析Feed失败 %s: %v", url, err)
        return
    }

    // 统计信息
    totalArticles := len(parsedFeed.Items)
    newArticles := 0
    matchedArticles := 0
    
    log.Printf("📊 Feed包含 %d 篇文章", totalArticles)
    
    if totalArticles == 0 {
        log.Printf("📝 Feed检查完成: %s - 无新文章", url)
        return
    }

    for _, item := range parsedFeed.Items {
        matchedKeywords := m.matchKeywords(item, feed)
        
        // 如果文章未曾发送过，说明是新文章
        if !m.db.WasSent(item.Link) {
            newArticles++
        }
        
        // 修改判断逻辑：如果没有配置关键词或者匹配到了关键词，就发送消息
        if len(matchedKeywords) > 0 {
            matchedArticles++
            
            // 根据URL获取简短的RSS源名称用于日志
            var logMessage string
            var keywordInfo string
            
            if matchedKeywords[0] == "__NO_KEYWORDS__" {
                logMessage = "✅ 发现新文章"
                keywordInfo = "无关键词过滤"
                // 使用空数组，这样在消息中就不会显示关键词
                matchedKeywords = []string{}
            } else {
                logMessage = "🎯 发现匹配文章"
                keywordInfo = strings.Join(matchedKeywords, ", ")
            }
            
            log.Printf("%s: [%s] 标题: %s | 匹配关键词: %s", logMessage, url, item.Title, keywordInfo)
            
            // 部分 RSS 条目没有发布时间，优先使用更新时间，其次使用本次发现时间。
            pubDate := time.Now()
            if item.PublishedParsed != nil {
                pubDate = *item.PublishedParsed
            } else if item.UpdatedParsed != nil {
                pubDate = *item.UpdatedParsed
            }
            if err := m.messageHandler(item.Title, item.Link, feed.Group, pubDate, matchedKeywords); err != nil {
                log.Printf("❌ 发送消息失败: %v", err)
            } else {
                log.Printf("✅ 消息发送成功: %s", item.Title)
                m.db.MarkAsSent(item.Link)
            }
        } else {
            // 如果是新文章但未匹配关键词
            if !m.db.WasSent(item.Link) {
                log.Printf("📄 新文章未匹配关键词: [%s] %s", url, item.Title)
            }
        }
    }
    
    // 输出Feed检查摘要
    log.Printf("📝 Feed检查完成: %s | 总文章: %d, 新文章: %d, 匹配文章: %d", 
        url, totalArticles, newArticles, matchedArticles)
}

// normalizeText 标准化文本，处理特殊字符和空白
func normalizeText(text string) string {
    // 1. 转换为小写
    text = strings.ToLower(text)
    
    // 2. 替换常见的特殊字符组合
    replacements := map[string]string{
        "c++": "cpp",
        "c#": "csharp",
        ".net": "dotnet",
    }
    
    for old, new := range replacements {
        text = strings.ReplaceAll(text, old, new)
    }
    
    // 3. 清理特殊字符，保留字母、数字和空格
    var result strings.Builder
    for _, ch := range text {
        if unicode.IsLetter(ch) || unicode.IsNumber(ch) || unicode.IsSpace(ch) {
            result.WriteRune(ch)
        } else {
            // 用空格替换特殊字符
            result.WriteRune(' ')
        }
    }
    
    // 4. 规范化空白字符
    return strings.Join(strings.Fields(result.String()), " ")
}

// 组合词中的每个条件都要在同一篇文章中命中，允许分布在不同字段。
func matchesKeyword(fields []string, keyword string, partial bool) bool {
    for _, part := range strings.Split(keyword, config.KeywordAnd) {
        term := normalizeText(part)
        if term == "" {
            return false
        }
        if !partial {
            term = " " + term + " "
        }

        found := false
        for _, field := range fields {
            if strings.Contains(field, term) {
                found = true
                break
            }
        }
        if !found {
            return false
        }
    }
    return true
}

// contains 检查字符串切片是否包含特定字符串
func contains(slice []string, str string) bool {
    for _, v := range slice {
        if v == str {
            return true
        }
    }
    return false
}

func (m *Manager) matchKeywords(item *gofeed.Item, feed *Feed) []string {
    if m.db.WasSent(item.Link) {
        return nil
    }

    if len(feed.Keywords) == 0 {
        // 如果没有配置关键词，返回一个特殊标记
        return []string{"__NO_KEYWORDS__"}
    }

    fields := []string{normalizeText(item.Title)}
    if feed.MatchScope != config.MatchScopeTitle {
        fields = append(fields, normalizeText(item.Description))
    }
    if feed.MatchScope == config.MatchScopeAll {
        fields = append(fields, normalizeText(item.Content))
    }
    if !feed.AllowPartMatch {
        // 标准化后以空格作为词边界，短语不能跨字段拼接。
        for i, field := range fields {
            fields[i] = " " + field + " "
        }
    }

    var matched []string
    for _, keyword := range feed.Keywords {
        if matchesKeyword(fields, keyword, feed.AllowPartMatch) && !contains(matched, keyword) {
            matched = append(matched, keyword)
        }
    }
    return matched
}
