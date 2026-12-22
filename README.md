# TrackGasTelegramBot

Telegram bot that listens for `/snap` in a configured chat and sends `GET http://HOST:PORT/snap` to a configured endpoint that reads the gas smart meter value.

## Run with Docker Compose

1. Copy `compose.yaml` to the server and create `.env` next to it:
   ```dotenv
   HOST=192.168.68.116
   PORT=8080
   BOT_TOKEN=your-telegram-bot-token
   CHAT_ID=your-numeric-chat-id
   NETWORK_MODE=bridge
   ```
2. Start the bot:
   ```bash
   docker compose pull
   docker compose up -d
   ```
3. Send `/snap` in the configured chat to trigger a gas meter reading.

## Run locally

Requires Go 1.27+.

```bash
export HOST=192.168.68.116
export PORT=8080
export BOT_TOKEN=your-telegram-bot-token
export CHAT_ID=your-numeric-chat-id
go run .
```

Then send `/snap` in the configured chat.
