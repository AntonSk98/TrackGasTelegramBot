# TrackGasTelegramBot

Send `/snap` in the configured Telegram chat and the bot sends `GET http://HOST:PORT/snap` to a user-configured endpoint. The endpoint can trigger any action, such as photographing a gas meter; the bot's reply only confirms whether the HTTP request succeeded.

## Setup

1. Create a Telegram bot with [BotFather](https://core.telegram.org/bots#how-do-i-create-a-bot) and send it a message. Find the numeric chat ID in the `message.chat.id` field returned by the [getUpdates API](https://core.telegram.org/bots/api#getupdates). For a group, use the group's ID (usually negative). Anyone in the configured chat can invoke the command.
2. Set up an HTTP endpoint at `/snap` and ensure it is reachable from the server.
3. Copy `compose.yaml` to the home server and create a `.env` file next to it:

   ```dotenv
   HOST=192.168.68.116
   PORT=8080
   BOT_TOKEN=your-telegram-bot-token
   CHAT_ID=your-numeric-chat-id
   # Optional: bridge (default) or host
   NETWORK_MODE=bridge
   ```

4. Run `docker compose pull` and `docker compose up -d`. Send `/snap` in the configured chat.

Keep `.env` private and never commit it. The bot uses Telegram long polling, so run only one instance per token and remove any existing Telegram webhook. If the GHCR package is private, authenticate Docker to GHCR before pulling.

Docker's default bridge network can normally reach LAN addresses without publishing a port. If the server's networking requires it, set `NETWORK_MODE=host` in `.env` (host networking depends on the Docker platform; on Linux it shares the server's network namespace). Verify the endpoint's address from the server and check firewall rules if the request fails.

## Image builds

The module targets Go 1.27 and uses [`go-telegram/bot`](https://github.com/go-telegram/bot) for Telegram polling and API calls.

A push to the `release` branch tests the bot and builds and publishes `ghcr.io/antonsk98/trackgastelegrambot:latest` using GitHub Actions and `GITHUB_TOKEN`. Allow the workflow to write packages in repository settings if necessary. Forks publish under their own repository name and should update `compose.yaml`.

`HOST`, `PORT`, `BOT_TOKEN`, `CHAT_ID`, and `NETWORK_MODE` are **runtime** settings. GitHub Actions cannot apply its secrets or network settings to a separately managed home server: put them in the server's `.env`, not in the image. No bot credentials are needed by the image-building workflow.
