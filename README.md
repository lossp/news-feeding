# Macro Alert

Macro Alert is a lightweight Go service for tracking important US macroeconomic events, asking an external AI provider for a concise Chinese interpretation, and pushing alerts to Telegram.

The first version is intentionally simple:

- read upcoming/released events from a source
- prevent duplicate notifications with a local state file
- generate a Chinese summary with AI when an API key is configured
- send Telegram messages when bot credentials are configured
- run locally, in Docker, or on a VPS via systemd/Docker Compose

## Quick Start

```bash
cp .env.example .env
go run ./cmd/server
```

Without Telegram or AI credentials, the service logs messages locally and uses a deterministic fallback summary. This makes the skeleton safe to run before secrets are configured.

For VPS setup, Docker/systemd commands, and log settings, see [docs/deployment.md](docs/deployment.md).

## Configuration

| Variable | Purpose |
| --- | --- |
| `TELEGRAM_BOT_TOKEN` | Telegram bot token from BotFather |
| `TELEGRAM_CHAT_ID` | Target chat/channel/user ID |
| `AI_API_KEY` | External AI API key |
| `AI_MODEL` | AI model name |
| `AI_BASE_URL` | AI endpoint, defaulting to OpenAI Responses API |
| `EVENTS_FILE` | JSON event file for the current source implementation |
| `STATE_FILE` | JSON file used to avoid duplicate notifications |
| `POLL_INTERVAL_SECONDS` | Poll interval for event checks |
| `DAILY_DIGEST_HOUR` | Local hour for daily digest |

## Current Shape

```text
cmd/server          entrypoint
internal/config     environment configuration
internal/scheduler  polling and daily digest loop
internal/sources    macro event source interface + JSON source
internal/ai         AI interpretation client + fallback
internal/notify     Telegram notifier + log fallback
internal/store      JSON notification state
```

## Next Steps

1. Replace the JSON source with real sources such as BLS, BEA, Census, FRED, or a paid economic-calendar provider.
2. Add release-time high-frequency polling for selected events.
3. Add consensus/forecast data if the selected provider allows it.
4. Add a small web dashboard after Telegram alerts are stable.
