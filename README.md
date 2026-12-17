# RSS to Telegram Bot 使用文档

## [English](#english-version) | [简体中文](#rss-to-telegram-bot-使用文档)

## 🏷 简介

**_简称 rss2tg，用于将自定义 RSS 地址，字段，刷新时间里的相关帖子即时发送到自定义 TG 用户或频道，省去你刷帖子的时间_**

**_支持 AMD64/ARM64_**

**——By [drfyup](https://hstz.com)**

## 📝 版本历史

<details>
<summary><strong>v3.0-25.07.18</strong> (2025年7月18日) - 🔄 RSS订阅开关功能  </summary>

- ✨ **RSS订阅开关**：添加RSS订阅启用/禁用开关功能
- 🔧 **菜单优化**：在编辑菜单中添加"🔄 订阅开关"选项
- 🎯 **用户体验**：支持通过序号快速切换订阅状态
- 📊 **状态显示**：订阅列表显示🟢启用/🔴禁用状态图标
- ⚙️ **配置管理**：自动保存启用状态到配置文件


</details>

<details>
<summary><strong>v3.0-25.05.24</strong> (2025年5月24日) - 🌐 多平台推送</summary>

- 🌐 **多平台推送**：完整集成message-pusher多平台推送功能
- 📡 **多Webhook支持**：支持最多10个webhook并发推送
- 🔄 **零侵入设计**：完全不影响现有Telegram功能
- 📝 **链接预览优化**：添加优化的消息格式
- ⏱️ **独立配置**：支持独立的超时和重试配置
- 🔧 **环境变量支持**：完善环境变量和YAML配置支持
- 📖 **详细文档**：新增配置文档和四种推送方案
- 🔄 **热重载**：支持配置热重载和向后兼容性
- 🐳 **Docker部署**：添加完整的Docker部署示例和故障排除指南

</details>

<details>
<summary><strong>v3.0-25.03.04</strong> (2025年3月4日) - 🔑 关键词设置优化</summary>

- 🔧 **功能改进**：优化RSS订阅关键词设置流程
- 🎯 **操作优化**：增加更多关键词操作选项
- 📖 **文档完善**：详细说明新的关键词设置方法
- 💡 **用户体验**：优化代码逻辑，提升使用体验

</details>

<details>
<summary><strong>v3.0-25.02.18</strong> (2025年2月18日) - 📚 文档结构优化</summary>

- 📝 **文档改进**：更新README.md文件结构
- 🏷️ **内容组织**：添加"简介"章节标题
- ✨ **格式优化**：调整文档开头格式，提高可读性

</details>

<details>
<summary><strong>v3.0-25.02.14</strong> (2025年2月14日) - 🐛 Markdown解析修复</summary>

- 🔧 **Bug修复**：修复Markdown解析中的特殊字符问题
- ⚡ **功能改进**：在escapeURL函数中添加对"-"字符的转义
- 💬 **消息优化**：在sendMessage函数中添加文本Markdown转义处理
- 📖 **帮助完善**：更新handleStart函数中的帮助文本格式

</details>

<details>
<summary><strong>v3.0-25.01.09</strong> (2025年1月9日) - 🔢 版本号统一</summary>

- 📦 **版本管理**：统一项目版本号
- 🔄 **版本更新**：从3.0-24.12.18更新到3.0-25.01.09
- ✅ **一致性保证**：确保项目版本一致性

</details>

<details>
<summary><strong>v3.0-24.12.18</strong> (2024年12月18日) - ⚙️ 发布流程</summary>

- 🚀 **CI/CD**：更新release.yml发布配置

</details>

<details>
<summary><strong>v2.3-24.12.18</strong> (2024年12月18日) - 🎯 初始发布</summary>

- 🚀 **项目初始化**：创建release.yml自动发布流程
- 📦 **基础功能**：RSS到Telegram机器人核心功能

</details>

## 📋 目录

- [简介](#🏷-简介)
- [版本历史](#📝-版本历史)
- [部署方法](#1-部署方法)
- [程序使用说明](#2-程序使用说明)
- [配置详解](#配置详解)
- [Webhook 集成](#webhook-集成)
- [命令说明](#命令说明)
- [故障排查](#4-故障排查)
- [在中国大陆服务器上使用](#5-在中国大陆服务器上使用)

## 1. 部署方法

### 1.1 使用 Podman Compose 或 Docker Compose（推荐）

推送代码到 `main` 或在 `main` 上手动运行[镜像工作流](https://github.com/snachx/rss2tg/actions/workflows/main.yml)后，GitHub Actions 在测试通过后构建 AMD64 和 ARM64 镜像，并发布到 GitHub Container Registry（GHCR）。每次发布生成 `latest` 和 `sha-<完整提交号>` 两个标签。PR 只做验证。服务器拉取新镜像并重建容器后才会更新。

**首次使用 GHCR**　[公开镜像可直接拉取](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry)。若镜像为私有，先执行 `podman login ghcr.io` 或 `docker login ghcr.io`，用户名填 GitHub 账号，密码提示处输入有 `read:packages` 权限的 GitHub 个人访问令牌（classic）。GitHub Actions 发布使用内置的 `GITHUB_TOKEN`。

1. 在服务器的部署目录准备 `config/config.yaml` 和 `data/`。已有部署请保留这两项并做好备份。首次部署可参考[配置文件示例](#21-配置文件)，将 Bot Token 和接收用户 ID 填在 `config/config.yaml` 中。启动前确认它是一个可写的文件。
2. 使用仓库中的 [docker-compose.yml](docker-compose.yml)。如果原来在服务器上构建源码，备份原 Compose 文件，将 `build:` 改为下面的 `image:`，保留原有挂载。

```yaml
services:
  rss2tg:
    image: ghcr.io/snachx/rss2tg:${RSS2TG_TAG:-latest}
    volumes:
      - ./config/config.yaml:/app/config/config.yaml
      - ./data:/app/data
    restart: unless-stopped
```

3. 在同一目录运行对应命令。首次启动和以后更新均可使用这组命令。

**Podman Compose**

```bash
podman-compose pull && podman-compose up -d --force-recreate
podman-compose logs --tail=50 rss2tg
```

**Docker Compose**

```bash
docker compose pull && docker compose up -d
docker compose logs --tail=50 rss2tg
```

**固定版本或回滚**　将 `RSS2TG_TAG=sha-<完整的 40 位提交号>` 写入部署目录的 `.env`，再运行上述更新命令。请选择已成功发布镜像的提交。移除这一行即可恢复跟随 `latest`。

### 1.2 使用 Docker Run

准备好同样的配置文件和数据目录后运行以下命令。

```bash
docker run -d --pull=always --name rss2tg \
  -v "$PWD/config/config.yaml:/app/config/config.yaml" \
  -v "$PWD/data:/app/data" \
  --restart unless-stopped \
  ghcr.io/snachx/rss2tg:latest
```

## 2. 程序使用说明

### 2.1 配置文件

程序支持通过 YAML 配置文件或环境变量进行配置。配置文件位于 `/app/config/config.yaml`。如果该文件不存在，程序将使用环境变量进行初始配置。
通过配置文件启动时，可以用环境变量补充缺失的配置。

配置文件示例：

```yaml
telegram:
  bot_token: "your_bot_token_here"
  users:
    - "user_id_1"
    - "user_id_2"
  channels:
    - "@channel_1"
    - "@channel_2"
  adminuser: # 管理员用户配置（可选）
    - "admin_id_1"
    - "admin_id_2"

global_keywords: ['香港', '!广告', '!/sold out/i']

rss:
  - urls:
      - "https://example.com/feed1.xml"
      - "https://example.com/feed2.xml"
    interval: 300
    match_scope: title
    keywords:
      - "VPS&&优惠"
      - "甲骨文"
      - '!求购'
      - '!/推广|抽奖/'
      - '出&&!出口'
      - '香港&&!/(机场|流量)/'
      - '/VPS.*(日本|香港)/i'
      - '年付&&/[0-9]{1,3}\s*美元/'
    group: "Group1"
    allow_part_match: true
```

## 配置详解

### 环境变量命名规则

#### 基础配置

| 环境变量 | 必填 | 说明 | 示例 |
|----------|------|------|------|
| `TELEGRAM_BOT_TOKEN` | ✅ | Telegram Bot 的 API Token | `110201543:AAHdqTcvCH1vGWJxfSeofSAs0K5PALDsaw` |
| `TELEGRAM_USERS` | ✅ | 接收消息的用户 ID，多个用逗号分隔 | `123456789,987654321` |
| `TELEGRAM_CHANNELS` | ❌ | 接收消息的频道，多个用逗号分隔 | `@channel1,@channel2` |
| `TELEGRAM_ADMIN_USERS` | ❌ | 管理员用户 ID，多个用逗号分隔 | `123456789,987654321` |
| `TELEGRAM_API_URL` | ❌ | 自定义 Telegram API 服务器地址 | `http://fyapi.deno.dev/telegram` |
| `TZ` | ❌ | 时区设置 | `Asia/Shanghai` |

#### RSS 配置命名规则

**新格式（推荐）**：使用数字后缀，从 1 开始

```bash
# 全局关键词适用于所有 RSS 源
RSS_GLOBAL_KEYWORDS='香港,!广告,!/sold out/i'

# 第一个 RSS 源
RSS_URLS_1=https://example1.com/rss,https://example2.com/rss
RSS_MATCH_SCOPE_1=title
RSS_KEYWORDS_1='VPS&&优惠,甲骨文,!求购,!/推广|抽奖/,出&&!出口,香港&&!/(机场|流量)/,年付&&/[0-9]{1,3}\s*美元/'
RSS_GROUP_1=技术资讯
RSS_INTERVAL_1=300
RSS_ALLOW_PART_MATCH_1=true

# 第二个 RSS 源
RSS_URLS_2=https://news.example.com/rss
RSS_MATCH_SCOPE_2=all
RSS_KEYWORDS_2=新闻,热点
RSS_GROUP_2=新闻资讯
RSS_INTERVAL_2=600
RSS_ALLOW_PART_MATCH_2=false

# 第三个 RSS 源（最多支持 10 个）
RSS_URLS_3=https://tech.example.com/feed
RSS_GROUP_3=科技动态
RSS_INTERVAL_3=900
# 不设置订阅关键词时仍应用全局关键词
```

**旧格式（兼容）**：使用分号分隔多个 RSS 组

```bash
RSS_URLS='https://example1.com/rss,https://example2.com/rss;https://news.example.com/rss'
RSS_MATCH_SCOPE_0=title
RSS_KEYWORDS_0=关键词1,关键词2  # 对应第一组
RSS_KEYWORDS_1=新闻,热点       # 对应第二组
RSS_GROUP_0=技术资讯
RSS_GROUP_1=新闻资讯
```

#### Webhook 配置命名规则

**单个 Webhook（向后兼容）**：

```bash
WEBHOOK_ENABLED=true
WEBHOOK_URL=http://your-message-pusher:3000/webhook/your_webhook_id
WEBHOOK_TIMEOUT=10
WEBHOOK_RETRY_COUNT=3
```

**多个 Webhooks（推荐）**：使用数字后缀，从 1 开始

```bash
# 第一个 webhook
WEBHOOK_URL_1=http://server1:3000/webhook/webhook_id_1
WEBHOOK_NAME_1=message-pusher-1
WEBHOOK_ENABLED_1=true
WEBHOOK_TIMEOUT_1=10
WEBHOOK_RETRY_COUNT_1=3

# 第二个 webhook
WEBHOOK_URL_2=http://server2:3000/webhook/webhook_id_2
WEBHOOK_NAME_2=message-pusher-2
WEBHOOK_ENABLED_2=true
WEBHOOK_TIMEOUT_2=15
WEBHOOK_RETRY_COUNT_2=2

# 第三个 webhook（可选，最多支持 10 个）
WEBHOOK_URL_3=http://backup:3000/webhook/backup_id
WEBHOOK_NAME_3=backup-webhook
WEBHOOK_ENABLED_3=false  # 可以暂时禁用
WEBHOOK_TIMEOUT_3=5
WEBHOOK_RETRY_COUNT_3=1
```

### 配置优先级说明

1. **环境变量优先级最高**：如果设置了环境变量，将覆盖配置文件中的相应设置
2. **配置文件次之**：如果没有对应的环境变量，使用配置文件中的设置
3. **默认值最低**：如果既没有环境变量也没有配置文件设置，使用程序默认值

### 配置文件格式

详细配置请参考 `config/config.yaml.example`：

```yaml
# Telegram 配置
telegram:
  bot_token: "your_telegram_bot_token"
  users:
    - "123456789"
  channels:
    - "@your_channel"
  adminuser:
    - "123456789"

# 单个 Webhook 配置（向后兼容）
webhook:
  enabled: false
  url: "http://your-message-pusher:3000/webhook/your_webhook_id"
  timeout: 10
  retry_count: 3

# 多个 Webhooks 配置（推荐使用）
webhooks:
  - name: "message-pusher-1"
    enabled: true
    url: "http://server1:3000/webhook/webhook_id_1"
    timeout: 10
    retry_count: 3
  - name: "message-pusher-2"
    enabled: true
    url: "http://server2:3000/webhook/webhook_id_2"
    timeout: 15
    retry_count: 2
  - name: "backup-webhook"
    enabled: false  # 可以暂时禁用某个 webhook
    url: "http://backup:3000/webhook/backup_id"
    timeout: 5
    retry_count: 1

# RSS 订阅配置
rss:
  - urls:
      - "https://example.com/rss"
      - "https://example2.com/feed"
    interval: 300  # 检查间隔（秒）
    keywords:
      - "关键词1"
      - "关键词2"
    group: "技术资讯"
    allow_part_match: true  # 是否允许部分匹配
```

## Webhook 集成

现在支持通过 webhook 将消息推送到 [message-pusher](https://github.com/songquanpeng/message-pusher)，实现多平台消息推送：

- 📧 邮件推送
- 💬 企业微信推送
- 📱 钉钉推送
- 🔔 飞书推送
- 🎯 Bark 推送
- 📢 Discord 推送
- 以及更多平台...

### 新特性

✅ **多 Webhook 支持**：可以同时配置多个 webhook 地址，实现多平台并发推送  
✅ **向后兼容**：完全兼容原有的单个 webhook 配置  
✅ **优化链接预览**：改进消息格式，更好地支持链接预览功能  
✅ **独立配置**：每个 webhook 可以有独立的超时时间和重试次数  
✅ **灵活控制**：可以单独启用/禁用某个 webhook

### 快速配置

#### 1. 部署 message-pusher

参考 [message-pusher 官方文档](https://github.com/songquanpeng/message-pusher) 部署服务。

#### 2. 配置 message-pusher webhook

**详细配置请参考**：[📖 Message-Pusher 接口配置规则](docs/message-pusher-config.md)

**快速配置**：
1. 登录 message-pusher 后台
2. 进入"产品配置" -> "webhook 配置"
3. 点击"新建 webhook 通道"
4. 配置提取规则：
```json
{
  "title": "title",
  "description": "description", 
  "content": "content",
  "url": "url",
  "group": "group",
  "keywords": "keywords",
  "timestamp": "timestamp"
}
```
5. 配置构建规则（推荐）：
```json
{
  "content": "$content"
}
```
6. 复制生成的 webhook URL

#### 3. 配置 rss2tg

**环境变量方式**：
```bash
# 单个 webhook
WEBHOOK_ENABLED=true
WEBHOOK_URL=http://your-message-pusher:3000/webhook/your_webhook_id

# 多个 webhooks
WEBHOOK_URL_1=http://server1:3000/webhook/webhook_id_1
WEBHOOK_NAME_1=message-pusher-1
WEBHOOK_URL_2=http://server2:3000/webhook/webhook_id_2
WEBHOOK_NAME_2=message-pusher-2
```

**配置文件方式**：
```yaml
webhooks:
  - name: "message-pusher-1"
    enabled: true
    url: "http://server1:3000/webhook/webhook_id_1"
    timeout: 10
    retry_count: 3
  - name: "message-pusher-2"
    enabled: true
    url: "http://server2:3000/webhook/webhook_id_2"
    timeout: 15
    retry_count: 2
```

### Docker 部署示例

#### 基础部署（仅 Telegram 推送）
```bash
docker run -d \
  --name rss2tg \
  -e TELEGRAM_BOT_TOKEN=your_bot_token \
  -e TELEGRAM_USERS=123456789 \
  -e RSS_URLS_1=https://example.com/rss \
  -e RSS_KEYWORDS_1=关键词1,关键词2 \
  -e RSS_GROUP_1=技术资讯 \
  -v /path/to/data:/app/data \
  -v /path/to/config:/app/config \
  ghcr.io/snachx/rss2tg:latest
```

#### 单个 webhook 部署
```bash
docker run -d \
  --name rss2tg \
  -e TELEGRAM_BOT_TOKEN=your_bot_token \
  -e TELEGRAM_USERS=123456789 \
  -e RSS_URLS_1=https://example.com/rss \
  -e RSS_KEYWORDS_1=关键词1,关键词2 \
  -e RSS_GROUP_1=技术资讯 \
  -e WEBHOOK_ENABLED=true \
  -e WEBHOOK_URL=http://your-message-pusher:3000/webhook/your_webhook_id \
  -v /path/to/data:/app/data \
  -v /path/to/config:/app/config \
  ghcr.io/snachx/rss2tg:latest
```

#### 多个 webhook 部署
```bash
docker run -d \
  --name rss2tg \
  -e TELEGRAM_BOT_TOKEN=your_bot_token \
  -e TELEGRAM_USERS=123456789 \
  -e RSS_URLS_1=https://example.com/rss \
  -e RSS_KEYWORDS_1=关键词1,关键词2 \
  -e RSS_GROUP_1=技术资讯 \
  -e WEBHOOK_URL_1=http://server1:3000/webhook/webhook_id_1 \
  -e WEBHOOK_NAME_1=message-pusher-1 \
  -e WEBHOOK_URL_2=http://server2:3000/webhook/webhook_id_2 \
  -e WEBHOOK_NAME_2=message-pusher-2 \
  -v /path/to/data:/app/data \
  -v /path/to/config:/app/config \
  ghcr.io/snachx/rss2tg:latest
```

### 消息格式

#### Telegram 消息格式（保持不变）
```
📰 **文章标题**

🌐 **链接:** https://example.com/article

🔍 **关键词:** #关键词1 #关键词2

🏷️ **分组:** 技术资讯

🕒 **时间:** 2024-01-20 15:30:45
```

#### Webhook 消息格式
发送到 message-pusher 的数据格式：
```json
{
  "title": "文章标题",
  "description": "分组: 技术资讯 | 关键词: 关键词1, 关键词2 | 时间: 2024-01-20 15:30:45",
  "content": "### 📰 【技术资讯】RSS推送\n\n**标题：** 文章标题\n\nhttps://example.com/article\n\n**关键词：** #关键词1 #关键词2\n\n**时间：** 2024-01-20 15:30:45",
  "url": "https://example.com/article",
  "group": "技术资讯",
  "keywords": "关键词1, 关键词2",
  "timestamp": "2024-01-20 15:30:45"
}
```

## 命令说明

### 2.2 配置项说明

#### 2.2.1 配置文件字段说明

| 配置项                 | 类型       | 必填 | 说明                      | 示例                                           |
| ---------------------- | ---------- | ---- | ------------------------- | ---------------------------------------------- |
| telegram.bot_token     | 字符串     | 是   | Telegram Bot 的 API Token | "110201543:AAHdqTcvCH1vGWJxfSeofSAs0K5PALDsaw" |
| telegram.users         | 字符串数组 | 是   | 接收消息的用户 ID 列表    | ["123456789", "987654321"]                     |
| telegram.channels      | 字符串数组 | 否   | 接收消息的频道列表        | ["@channel1", "@channel2"]                     |
| telegram.adminuser     | 字符串数组 | 否   | 管理员用户 ID 列表        | ["123456789"]                                  |
| global_keywords        | 字符串数组 | 否   | 所有订阅共用的包含和排除规则 | `['香港', '/VPS/i', '!广告', '!/sold out/i']` |
| rss[].urls             | 字符串数组 | 是   | RSS 订阅地址列表          | ["https://example.com/feed1.xml"]              |
| rss[].interval         | 整数       | 是   | 更新间隔（秒）            | 300                                            |
| rss[].keywords         | 字符串数组 | 否   | 包含规则和此订阅的独立排除词 | `['香港', '出&&!出口', '!求购', '!/sale/i']` |
| rss[].match_scope      | 字符串     | 否   | 匹配范围，默认 `title_description` | `title`、`title_description`、`all` |
| rss[].group            | 字符串     | 否   | 分组名称                  | "科技新闻"                                     |
| rss[].allow_part_match | 布尔值     | 否   | 是否允许普通词部分匹配 | true |

#### 2.2.2 配置注意事项

1. **优先级说明**

   - 环境变量提供了完整的 Bot Token 和用户列表时，程序从环境变量启动。
   - 读取 YAML 时，未配置全局列表才会从 `RSS_GLOBAL_KEYWORDS` 补充。显式填写 `global_keywords: []` 可清空全局关键词。
   - 旧版 `global_exclusions` 和 `RSS_GLOBAL_EXCLUSIONS` 中的词会自动转为带 `!` 的规则，与同一来源的全局关键词合并。下次保存时只写入 `global_keywords`。

2. **配置更新机制**

   - 系统每分钟自动检测配置文件变化
   - 配置文件变更后无需重启，自动生效

3. **关键词设置说明**

   每个订阅可以单独设置 `match_scope`。例如订阅关键词是 `VPS&&优惠`，文章标题是「日本 VPS」，摘要为空，RSS 正文包含「限时优惠」。

   | `match_scope` | 检查的字段 | 示例文章是否命中 |
   | --- | --- | --- |
   | `title` | 仅标题 | 否 |
   | `title_description`（默认） | 标题、摘要 | 否 |
   | `all` | 标题、摘要、RSS 提供的正文 | 是 |

   **全局和订阅的包含规则按 OR 匹配，独立排除词优先。** 例如全局设置 `香港 !广告`，某个订阅设置 `美国 !求购`。只含「香港」或只含「美国」的文章都能推送，「香港求购」和「美国广告」都会被跳过。两组规则都使用该订阅的匹配范围和普通词匹配方式。

   | 作用范围 | Bot 输入方式 | 效果 |
   | --- | --- | --- |
   | 全局关键词 | `/add_all` 后输入 `香港 /VPS/i !广告 !/sold out/i` | 所有现有和新增订阅都会继承这四条规则 |
   | 订阅关键词 | 编辑订阅时输入 `美国 !求购 !/推广/` | 此订阅额外匹配「美国」，排除「求购」和「推广」 |
   | 单条规则 | 编辑订阅时输入 `香港 出&&!出口` | 「出口」只影响「出」这条规则，「香港出口」仍能命中「香港」 |

   - 独立的 `!出口` 会拦截整个订阅中的「出口」。例如 `香港 出 !出口` 会跳过「香港出口」。在 YAML 的 `keywords` 中将每一条规则写成独立的一项，以 `!` 开头的项需加引号。
   - 留空或省略订阅的 `keywords` 时，仅应用全局关键词。全局和订阅两处都没有包含规则时，推送通过排除检查的所有新文章。
   - 一条规则可以包含多个条件，例如 `日本&&VPS&&优惠`。条件顺序不限，可以分布在同一篇文章的不同选定字段中。机器人不会访问文章链接抓取额外正文。
   - 组合规则至少要有一个包含条件。`香港&&VPS&&!求购&&!/(机场|流量)/` 要求同时包含「香港」和「VPS」，并对这条规则排除「求购」「机场」「流量」。多个独立排除词请用空格分隔，如 `!广告 !求购`。
   - 普通词忽略大小写。`allow_part_match` 只影响普通词，默认 `true` 时 `go` 可以命中 `Golang`，设为 `false` 则按完整词匹配。
   - 排除条件沿用相同的大小写和部分匹配设置。`VPS&&!/SALE/` 只排除大写的 `SALE`，`VPS&&!/SALE/i` 也排除 `sale`。中文连续文本建议允许部分匹配，也可以用 `/出/&&!/出口/` 直接匹配原文。匹配字面上的感叹号可写 `/!通知/`。
   - 正则使用 [Go 正则语法](https://pkg.go.dev/regexp/syntax)。`/VPS/` 区分大小写，`/VPS/i` 也能命中 `vps` 和 `Vps`。每条正则在选定字段的原文中分别查找，保留标点和空白。`/VPS.*优惠/` 要求两个词在同一字段中依次出现。`/VPS/i&&优惠` 允许顺序不同，也可以跨字段。
   - 以 `/` 开头的条件按正则解析。正则内的斜杠写作 `\/`，如 `/GB\/月/`。Bot 用空白分隔规则，环境变量用英文逗号分隔，正则内的空格、逗号和 `&&` 会保留。YAML 和 Shell 中建议用单引号保留反斜杠，例如 `RSS_KEYWORDS_1='VPS&&优惠,/年付\s+[0-9]{1,3}美元/'`。
   - 正则有误时，Bot 会提示重新输入。配置文件热重载失败时，程序会继续使用上一份有效配置。每个订阅会复用编译好的正则，只需要检查标题时可选 `title` 以减少扫描量。

4. **安全建议**
   - 不要在公开环境中暴露 bot_token
   - 建议设置 adminuser 限制管理权限
   - 定期更新和检查用户权限

### 2.3 权限说明

系统实现了基本的权限控制机制：

1. 管理员权限：

   - 如果未配置 `adminuser`，所有在 `users` 列表中的用户都具有管理员权限
   - 如果配置了 `adminuser`，则只有在该列表中的用户才具有管理员权限
   - 管理员可以执行所有操作，包括添加/删除用户、管理 RSS 订阅等

2. 普通用户权限：
   - 可以查看所有信息（配置、订阅列表、用户列表等）
   - 不能执行管理操作（添加/删除用户、管理 RSS 订阅）
   - 尝试执行管理操作时会收到提示："您不是系统管理员，无法操作"

### 2.4 命令说明

机器人支持以下命令：

主要命令：

- `/start` - 开始使用机器人并查看帮助信息
- `/keywords` - 管理全局和订阅关键词（需要管理员权限）
- `/view` - 查看类命令合集
- `/users` - 用户管理命令合集
- `/edit` - 编辑类命令合集

查看类命令（使用 `/view` 查看）：

- `/config` - 查看当前配置
- `/list` - 列出所有 RSS 订阅
- `/stats` - 查看推送统计
- `/version` - 获取当前版本信息

用户管理命令（使用 `/users` 查看）：

- `/add_user` - 添加用户（需要管理员权限）
- `/del_user` - 删除用户（需要管理员权限）
- `/list_users` - 查看用户列表

编辑类命令（使用 `/edit` 查看）：

- `/add` - 添加 RSS 订阅（需要管理员权限）
- `/edit` - 编辑 RSS 订阅（需要管理员权限）
- `/delete` - 删除 RSS 订阅（需要管理员权限）
- `/add_all` - 添加全局关键词（需要管理员权限）
- `/del_all` - 删除全局关键词（需要管理员权限）

### 2.5 用户管理

1. 添加用户（需要管理员权限）：

   - 使用 `/add_user` 命令
   - 输入要添加的用户 ID（多个 ID 用空格分隔）
   - 新添加的用户默认为普通用户权限

2. 删除用户（需要管理员权限）：

   - 使用 `/del_user` 命令
   - 查看当前用户列表
   - 输入要删除的用户编号

3. 查看用户列表：

   - 使用 `/list_users` 命令
   - 显示所有已添加的用户 ID

4. 设置管理员：
   - 在配置文件中添加 `adminuser` 字段
   - 或通过环境变量 `TELEGRAM_ADMIN_USERS` 设置
   - 多个管理员 ID 用逗号分隔

注意：如果未设置管理员，所有用户都具有管理员权限。建议在生产环境中明确设置管理员用户。

### 2.6 Bot 使用方法及命令

Bot 支持以下命令：

- `/start` - 开始使用机器人
- `/help` - 获取帮助信息
- `/config` - 查看当前配置
- `/keywords` - 管理关键词和匹配设置
- `/add` - 添加 RSS 订阅
- `/edit` - 编辑 RSS 订阅
- `/delete` - 删除 RSS 订阅
- `/list` - 列出所有 RSS 订阅
- `/stats` - 查看推送统计

### 2.7 添加 RSS 订阅

#### 方式一：通过 Bot 命令

1. 发送 `/add` 命令给 Bot。
2. 按提示输入 RSS 订阅的 URL。
3. 输入更新间隔（秒）。
4. 输入关键词，例如 `搬瓦工 VPS&&优惠&&!求购 /VPS.*(日本|香港)/i !/售罄/`。输入 `2` 仅应用全局关键词。
5. 输入组名。
6. 选择匹配范围，`1` 仅标题，`2` 标题和摘要，`3` 全部。
7. 选择普通词的匹配方式，`1` 允许部分匹配，`2` 仅匹配完整词。只使用正则时任选即可。

#### 方式二：配置文件

在当前 config 目录下新建 config.yaml，填入以下内容。

```yaml
# Telegram 配置
telegram:
  bot_token: "your_telegram_bot_token"
  users:
    - "123456789"
  channels:
    - "@your_channel"
  adminuser:
    - "123456789"

# 单个 Webhook 配置（向后兼容）
webhook:
  enabled: false
  url: "http://your-message-pusher:3000/webhook/your_webhook_id"
  timeout: 10
  retry_count: 3

# 多个 Webhooks 配置（推荐使用）
webhooks:
  - name: "message-pusher-1"
    enabled: true
    url: "http://server1:3000/webhook/webhook_id_1"
    timeout: 10
    retry_count: 3
  - name: "message-pusher-2"
    enabled: true
    url: "http://server2:3000/webhook/webhook_id_2"
    timeout: 15
    retry_count: 2
  - name: "backup-webhook"
    enabled: false  # 可以暂时禁用某个 webhook
    url: "http://backup:3000/webhook/backup_id"
    timeout: 5
    retry_count: 1

# RSS 订阅配置
rss:
  - urls:
      - "https://rss.nodeseek.com"
    interval: 30
    keywords:
      - "vps"
      - "甲骨文"
      - "免费"
    group: "NS论坛"
    allow_part_match: true
  - urls:
      - "https://linux.do/latest.rss"
    interval: 30
    keywords:
      - "vps"
      - "甲骨文"
      - "免费"
      - "龟壳"
    group: "LC论坛"
    allow_part_match: true
```

**_两种方式都可以，系统会每 1 分钟自动检测，即使动态更改生效。_**

### 2.8 编辑 RSS 订阅

#### 快速管理关键词

管理员发送 `/keywords`，或在 `/edit` 中点击「关键词管理」，选择「全局关键词」或一个订阅。订阅页分别显示本订阅的包含词、排除词和继承的全局规则。修改全局规则时，请返回范围列表，选择「全局关键词」。

| 操作 | 使用方法 |
| --- | --- |
| 添加 | 发送需要追加的规则，例如 `香港 美国 出&&!出口 !广告 !/sold out/i`。保留原有规则，自动跳过重复项。 |
| 删除 | 点选一条或多条规则，再点「删除已选」。可以跨页选择，再点一次取消选中。 |
| 替换 | 发送完整的新规则列表，替换当前范围的全部规则。 |
| 清空 | 点「确认清空」后清除当前范围的规则。清空订阅关键词后，仍会继承全局关键词。 |
| 匹配设置 | 在订阅页选择标题、标题和摘要或全部字段，也可以切换普通词的部分匹配和完整词匹配。 |

保存后立即生效，菜单回到刚才的管理页面，方便继续修改。添加和替换时可以点「取消」放弃输入。此处的 `1` 和 `2` 都按普通关键词处理。其他管理员修改配置或文件重载使菜单过期时，重新发送 `/keywords` 即可。

#### 完整编辑订阅

1. 发送 `/edit` 命令，点击「编辑RSS订阅」并输入订阅编号。
2. 按提示修改 URL、更新间隔、关键词和组名。这四项均可输入 `1` 保持原值。
3. 选择匹配范围和部分匹配设置。要保持原值，匹配范围输入 `4`，部分匹配输入 `3`。
4. 用 `/list` 或 `/config` 查看保存后的范围和关键词。

在关键词提示处输入整组新规则，例如 `出&&!出口 香港 !求购 !/(机场|流量)/`。输入 `2` 可清空本订阅的包含和排除规则，全局关键词继续生效。

管理员可以在 `/edit` 中选择「添加全局关键词」或「删除全局关键词」，也可直接使用 `/add_all` 或 `/del_all`。按提示输入 `香港 出&&!出口 !广告 !/sold out/i` 即可增删全局规则。删除时保留 `!`、正则大小写和标志。全局增删只修改全局列表，订阅内单独设置的同名规则会保留。

**从旧版升级**时，之前用 `/add_all` 批量添加的包含规则已保存在各订阅里，无法区分来源，升级后仍按订阅规则生效。需要让新增订阅也继承这些规则时，用 `/add_all` 添加一次即可。同一条规则命中时只显示一次。

### 2.9 删除 RSS 订阅

1. 发送 `/delete` 命令给 Bot。
2. 输入要删除的 RSS 订阅编号。

### 2.10 查看订阅列表

发送 `/list` 命令给 Bot，查看当前所有 RSS 订阅。

### 2.11 查看推送统计

发送 `/stats` 命令给 Bot，查看今日和本周的推送数量。

## 3. 注意事项

- 确保 Docker 容器有足够的权限访问 `config` 和 `data` 目录。
- 修改 YAML 中的订阅匹配规则后，程序会在下一次配置检查时自动加载。
- 推送统计数据保存在 `/app/data/stats.yaml` 文件中。
- 已发送的项目记录保存在 `/app/data/sent_items.txt` 文件中。

## 4. 故障排查

### 基础问题

- 如果 Bot 无响应，请检查 Telegram Bot Token 是否正确。
- 如果无法接收消息，请确保已将您的用户 ID 添加到配置中。
- 在部署目录中查看 Compose 服务日志。使用 Podman 时，将下文的 `docker compose` 替换为 `podman-compose`。

```bash
docker compose logs --tail=50 rss2tg
```

### Webhook 相关问题

#### Webhook 推送失败
1. **检查 webhook URL 是否正确**
   ```bash
   # 检查日志中的错误信息
   docker compose logs rss2tg | grep -i webhook
   ```

2. **确认 message-pusher 服务是否正常运行**
   ```bash
   # 测试 message-pusher 服务连通性
   curl -I http://your-message-pusher:3000/health
   ```

3. **检查 message-pusher 配置**
   - 确保构建规则只使用了 `content` 和 `description` 字段
   - 详细配置请参考：[📖 Message-Pusher 接口配置规则](docs/message-pusher-config.md)

#### 配置不生效
1. **检查环境变量是否正确设置**
   ```bash
   # 仅列出变量名，避免输出令牌
   docker compose exec rss2tg env | cut -d= -f1 | grep -E "^(WEBHOOK|RSS|TELEGRAM)"
   ```

2. **确认容器可以读写配置文件**
   ```bash
   docker compose exec rss2tg sh -c 'test -f /app/config/config.yaml && test -r /app/config/config.yaml && test -w /app/config/config.yaml'
   ```

3. **重启容器使配置生效**
   ```bash
   docker compose restart rss2tg
   ```

#### 多 Webhook 配置问题
1. **环境变量命名错误**
   - 确保使用正确的命名格式：`WEBHOOK_URL_1`, `WEBHOOK_URL_2` 等
   - 数字从 1 开始，最多支持 10 个 webhook

2. **部分 webhook 失败**
   - 查看日志中每个 webhook 的推送结果
   - 每个 webhook 独立处理，一个失败不影响其他

#### 链接预览问题
1. **链接预览不显示**
   - 使用推荐的配置方案，将链接单独放在一行
   - 参考：[📖 Message-Pusher 接口配置规则](docs/message-pusher-config.md)

2. **格式显示异常**
   - 检查 Markdown 语法是否正确
   - 根据目标平台调整格式

如有其他问题，请参考项目的 GitHub 页面或提交 issue。

# 贴上一张效果图<br>

![image](https://github.com/user-attachments/assets/4e9ac180-5eb1-40a8-98e1-03b9fa68b691)

# English Version

# RSS to Telegram Bot usage documentation

#

[!TIP]
**_Referred to as rss2tg, it is used to instantly send related posts in custom RSS addresses, fields, and refresh times to custom TG users or channels, eliminating the time for you to swipe posts._**

**_Support AMD64/ARM64_**

**——By [drfyup](https://hstz.com)**

#

## 1. Deployment method

### 1.1 Podman Compose or Docker Compose (recommended)

[GitHub Actions](https://github.com/snachx/rss2tg/actions/workflows/main.yml) tests changes and publishes `ghcr.io/snachx/rss2tg:latest` and `sha-<full commit SHA>` for Linux AMD64 and ARM64 from `main`. Pull requests only run checks. Pulling the image and recreating the container updates the server.

Public GHCR images allow anonymous pulls. For a private image, run `podman login ghcr.io` or `docker login ghcr.io` and enter your GitHub username and a classic personal access token with `read:packages` at the prompts.

Place [docker-compose.yml](docker-compose.yml) in your deployment directory. Keep your existing `config/config.yaml` and `data/`. For a new installation, create `data/` and a writable `config/config.yaml` with your Telegram settings before starting the container. When migrating from a local build, replace `build:` with the `image:` setting in the example and keep your bind mounts.

**Podman Compose**

```bash
podman-compose pull && podman-compose up -d --force-recreate
podman-compose logs --tail=50 rss2tg
```

**Docker Compose**

```bash
docker compose pull && docker compose up -d
docker compose logs --tail=50 rss2tg
```

To pin or roll back to a published build, set `RSS2TG_TAG=sha-<full 40-character commit SHA>` in `.env` and run the update commands again. Remove that line to track `latest`.

### 1.2 Docker Run

```bash
docker run -d --pull=always --name rss2tg \
  -v "$PWD/config/config.yaml:/app/config/config.yaml" \
  -v "$PWD/data:/app/data" \
  --restart unless-stopped \
  ghcr.io/snachx/rss2tg:latest
```

## 2. Program instructions

### 2.1 Configuration file

The program supports configuration through YAML configuration files or environment variables.The configuration file is located in`/app/config/config.yaml`.If the file does not exist, the program will use environment variables for initial configuration.
The reading priority of environment variables is higher than that of configuration files.

Configuration file example：

```yaml
telegram:
  bot_token: "your_bot_token_here"
  users:
    - "user_id_1"
    - "user_id_2"
  channels:
    - "@channel_1"
    - "@channel_2"
  adminuser: # 管理员用户配置（可选）
    - "admin_id_1"
    - "admin_id_2"

rss:
  - urls:
      - "https://example.com/feed1.xml"
      - "https://example.com/feed2.xml"
    interval: 300
    match_scope: title
    keywords:
      - "VPS&&sale"
      - "Oracle"
    group: "Group1"
    allow_part_match: true
```

Each feed can search just the title (`title`), the title and description (`title_description`, the default), or those fields plus content supplied by the feed (`all`). The example matches either “Oracle” or both “VPS” and “sale” in any order. Terms joined by `&&` can appear in different selected fields of the same article. Plain terms ignore case and follow `allow_part_match`.

Use `/add_all` followed by `VPS !spam !/sold out/i` to add rules for current and future feeds. Remove global rules with `/del_all` and the same input. Per-feed rules stay intact. In YAML, set `global_keywords: ['VPS', '!spam', '!/sold out/i']` at the top level. The environment variable is `RSS_GLOBAL_KEYWORDS='VPS,!spam,!/sold out/i'`. Existing `global_exclusions` values are imported as exclusions.

The bot combines global and feed-specific positive rules with OR. A global `VPS` and a feed-specific `Oracle` match either term. A standalone exclusion in either list vetoes the article. To restrict an exclusion to one rule, use `VPS&&!expired`. Both lists follow the feed's selected fields and plain-term settings. With no positive rules in either list, all remaining articles pass. Quote YAML entries that start with `!`.

Use `/VPS/` for a case-sensitive [Go regular expression](https://pkg.go.dev/regexp/syntax) or `/VPS/i` to ignore case. Each expression searches the original text of one field at a time. You can mix conditions, as in `sale&&/VPS/i`. Escape a literal slash as `\/`. Use single quotes in YAML or the shell to preserve backslashes. For example, set `RSS_MATCH_SCOPE_1=title` and `RSS_KEYWORDS_1='VPS&&sale,Oracle,/USD\s+[0-9]{1,3}/i'`.

### 2.2 How to use Bot and commands

The Bot supports the following commands：

-`/start`-Start using the robot -`/help`-Get help information -`/config`-View current configuration -`/add`-add RSS subscription -`/edit`-edit RSS feed -`/delete`-delete RSS feed -`/list`-list all RSS feeds -`/statistics`-View push statistics

### 2.3 Add RSS feed

#### Method One

1. Send the `/add' command to the Bot.
2. Press the prompt to enter the URL of the RSS subscription.
3. Enter the update interval (seconds).
4. Separate rules with spaces, for example `VPS&&sale Oracle /USD\s+[0-9]+/i`. Enter `2` to receive all new articles.
5. Enter the group name.
6. Choose the scope with `1` for title, `2` for title and description or `3` for all fields.
7. Enter `1` for partial matches or `2` for whole words. This setting only affects plain terms.

#### Method Two

Create a new config in the current config directory.ymal, fill in the following.

```yaml
# Telegram 配置
telegram:
  bot_token: "your_telegram_bot_token"
  users:
    - "123456789"
  channels:
    - "@your_channel"
  adminuser:
    - "123456789"

# 单个 Webhook 配置（向后兼容）
webhook:
  enabled: false
  url: "http://your-message-pusher:3000/webhook/your_webhook_id"
  timeout: 10
  retry_count: 3

# 多个 Webhooks 配置（推荐使用）
webhooks:
  - name: "message-pusher-1"
    enabled: true
    url: "http://server1:3000/webhook/webhook_id_1"
    timeout: 10
    retry_count: 3
  - name: "message-pusher-2"
    enabled: true
    url: "http://server2:3000/webhook/webhook_id_2"
    timeout: 15
    retry_count: 2
  - name: "backup-webhook"
    enabled: false  # 可以暂时禁用某个 webhook
    url: "http://backup:3000/webhook/backup_id"
    timeout: 5
    retry_count: 1

# RSS 订阅配置
rss:
  - urls:
      - "https://rss.nodeseek.com"
    interval: 30
    keywords:
      - "vps"
      - "甲骨文"
      - "免费"
    group: "NS论坛"
    allow_part_match: true
  - urls:
      - "https://linux.do/latest.rss"
    interval: 30
    keywords:
      - "vps"
      - "甲骨文"
      - "免费"
      - "龟壳"
    group: "LC论坛"
    allow_part_match: true
```

**_两种方式都可以，系统会每 1 分钟自动检测，即使动态更改生效。_**

### 2.4 Edit RSS feed

For quick edits, send `/keywords` and choose global rules or a feed. Add rules, select several to delete, replace the list, or confirm a clear. Feed pages show inherited global rules as read-only and provide matching settings. Each change takes effect immediately and returns you to the same page.

1. Send the `/edit' command to the Bot.
2. Enter the RSS subscription number you want to edit.
3. Enter `1` to keep the URL, interval, keywords or group name at each prompt. Enter `4` to keep the current scope and `3` to keep the partial matching setting.

### 2.5 Delete RSS feed

1. Send the `/delete' command to the Bot.
2. Enter the RSS subscription number you want to delete.

### 2.6 View subscription list

Send the `/list' command to the Bot to view all current RSS feeds.

### 2.7 View push statistics

Send the `/statistics' command to the Bot to check the number of pushes for today and this week.

## 3. Precautions

-Make sure that the Docker container has sufficient permissions to access the 'config` and'data` directories.
- The bot checks for changes to RSS matching rules in the YAML file every minute.
-Push statistics are saved in`/app/data/statistics.In the yaml' file.
-The sent project records are saved in`/app/data/sent_items.txt` file.

## 4. Troubleshooting

-If the Bot is unresponsive, please check whether the Telegram Bot token is correct.
-If the message cannot be received, please make sure that your user ID has been added to the configuration.
-View the Docker container log for more information：

```bash
docker compose logs --tail=50 rss2tg
```

If you have other questions, please refer to the project's GitHub page or submit an issue.

# Paste a rendering <br>![image](https://github.com/user-attachments/assets/4e9ac180-5eb1-40a8-98e1-03b9fa68b691)

## 5. 在中国大陆服务器上使用

在中国大陆服务器上部署 RSS2TG 机器人时，由于网络限制，可能无法直接访问 Telegram 官方 API。为了解决这个问题，本项目支持通过自定义 API URL 使用代理服务进行通信。

### 5.1 使用代理

1. 设置环境变量 `TELEGRAM_API_URL`，指向可用的代理服务地址，例如：
   ```bash
   TELEGRAM_API_URL=http://fyapi.deno.dev/telegram
   ```

2. 在 docker-compose.yml 中配置：
   ```yaml
   environment:
     - TELEGRAM_BOT_TOKEN=your_bot_token_here
     - TELEGRAM_USERS=user_id_1,user_id_2
     - TELEGRAM_API_URL=http://fyapi.deno.dev/telegram
     - TZ=Asia/Shanghai
   ```

3. 应用重启后，机器人将通过配置的代理地址与 Telegram 进行通信。

### 5.2 注意事项

- 确保代理服务稳定可靠，否则可能导致消息发送失败
- 定期检查日志，确保通信正常
- 可能需要根据代理服务的要求进行额外设置

如果您使用 `http://fyapi.deno.dev/telegram` 作为代理，通常无需额外配置即可使用。

## 5. Using in Mainland China

When deploying RSS2TG bot on servers in mainland China, due to network restrictions, direct access to the official Telegram API might be unavailable. To solve this issue, this project supports using a proxy service through a custom API URL.

### 5.1 Using a Proxy

1. Set the environment variable `TELEGRAM_API_URL` pointing to an available proxy service address, for example:
   ```bash
   TELEGRAM_API_URL=http://fyapi.deno.dev/telegram
   ```

2. Configure in docker-compose.yml:
   ```yaml
   environment:
     - TELEGRAM_BOT_TOKEN=your_bot_token_here
     - TELEGRAM_USERS=user_id_1,user_id_2
     - TELEGRAM_API_URL=http://fyapi.deno.dev/telegram
     - TZ=Asia/Shanghai
   ```

3. After restarting the application, the bot will communicate with Telegram through the configured proxy address.

### 5.2 Important Notes

- Ensure the proxy service is stable and reliable, otherwise message delivery may fail
- Regularly check logs to ensure communication is normal
- Additional configuration may be required depending on the proxy service's requirements

If you use `http://fyapi.deno.dev/telegram` as a proxy, typically no additional configuration is needed.

## 技术特性

- ✅ **零侵入性**：完全不影响现有 Telegram 推送功能
- ✅ **异步推送**：webhook 推送失败不影响 Telegram 推送
- ✅ **自动重试**：支持配置重试次数和超时时间
- ✅ **热重载**：支持配置文件和环境变量热重载
- ✅ **统一格式**：所有平台接收相同格式的消息内容
- ✅ **多平台支持**：通过 message-pusher 支持邮件、企业微信、钉钉等多种推送方式
- ✅ **并发推送**：多个 webhook 同时推送，互不影响
- ✅ **独立配置**：每个 webhook 可以有独立的超时时间和重试次数

## 许可证

MIT License
