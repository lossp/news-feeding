# 部署手册

这份手册用于把 Macro Alert 部署到 VPS。服务本身是一个后台 Go 进程，日志输出到 stdout，方便 Docker Compose 或 systemd 统一收集。

## 1. 准备 Telegram

先在 Telegram 里找 `@BotFather` 创建 bot，并保存 bot token。

获取 `chat_id`：

1. 给你的 bot 发一条消息。
2. 打开 `https://api.telegram.org/bot<YOUR_BOT_TOKEN>/getUpdates`。
3. 在返回 JSON 里复制 `message.chat.id`。

## 2. 拉取项目

```bash
git clone git@github.com:lossp/news-feeding.git
cd news-feeding
cp .env.example .env
```

编辑 `.env`：

```env
APP_ENV=production
TZ=Asia/Shanghai
LOG_LEVEL=info
LOG_FORMAT=json

TELEGRAM_BOT_TOKEN=your_bot_token
TELEGRAM_CHAT_ID=your_chat_id

AI_API_KEY=your_ai_api_key
AI_MODEL=gpt-4.1-mini

EVENTS_FILE=data/events.sample.json
STATE_FILE=data/state.json
POLL_INTERVAL_SECONDS=60
DAILY_DIGEST_HOUR=8
```

不要提交 `.env`，这里会放 Telegram token 和 AI key。

## 3. 用 Docker Compose 部署

VPS 安装 Docker 和 Docker Compose 后运行：

```bash
docker compose up -d --build
```

查看日志：

```bash
docker compose logs -f
```

重启：

```bash
docker compose restart
```

停止：

```bash
docker compose down
```

`data/` 目录会挂载进容器，所以 `data/state.json` 在重启后仍然保留，用于防止重复推送。

## 4. 用 systemd 部署

如果不想用 Docker，可以直接编译二进制：

```bash
go build -o macro-alert ./cmd/server
```

复制文件到服务器目录：

```bash
sudo mkdir -p /opt/macro-alert/data
sudo cp macro-alert /opt/macro-alert/
sudo cp .env /opt/macro-alert/.env
sudo cp data/events.sample.json /opt/macro-alert/data/events.sample.json
sudo cp deployments/macro-alert.service /etc/systemd/system/macro-alert.service
```

启动服务：

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now macro-alert
```

查看日志：

```bash
journalctl -u macro-alert -f
```

重启：

```bash
sudo systemctl restart macro-alert
```

## 5. 定时拉取逻辑

服务启动后会一直运行：

```text
Scheduler 定时触发
-> Source Adapter 读取宏观事件
-> 判断 release_time 和 actual
-> State Store 检查是否已经发过
-> AI 生成中文解读
-> Telegram Bot API 发送消息
```

当前数据源仍是本地示例：

```text
data/events.sample.json
```

后面可以新增 adapter 去调用真实数据源，例如 BLS、BEA、Census、FRED，或者付费经济日历 API。

## 6. 日志配置

日志通过环境变量控制：

```env
LOG_LEVEL=debug|info|warn|error
LOG_FORMAT=text|json
```

生产环境推荐：

```env
LOG_LEVEL=info
LOG_FORMAT=json
```

排查定时拉取时可以临时改成：

```env
LOG_LEVEL=debug
```

这样可以看到每次 tick、读取到多少事件、是否跳过重复推送等细节。

## 7. 本地冒烟测试

不配置 Telegram 也可以先启动：

```bash
go run -mod=readonly ./cmd/server
```

如果没有配置 Telegram，服务会把消息打印到日志，不会真的发送。

要测试“数据公布后推送”，可以编辑 `data/events.sample.json`：

```json
"release_time": "2026-07-03T15:00:00+08:00",
"actual": "3.4%"
```

然后重启服务。服务应该会检测到已公布事件，生成摘要，发送或打印消息，并写入 `data/state.json`。
