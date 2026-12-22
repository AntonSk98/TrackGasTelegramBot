package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	telegrambot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

type bot struct {
	client   *http.Client
	telegram *telegrambot.Bot
	snapURL  string
	chatID   int64
}

func newBot() (*bot, error) {
	host := strings.TrimSpace(os.Getenv("HOST"))
	port := os.Getenv("PORT")
	token := strings.TrimSpace(os.Getenv("BOT_TOKEN"))
	chatID, err := strconv.ParseInt(os.Getenv("CHAT_ID"), 10, 64)
	if host == "" || strings.ContainsAny(host, "/?# \t\r\n") || token == "" || err != nil {
		return nil, errors.New("HOST, PORT, BOT_TOKEN and numeric CHAT_ID must be configured")
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return nil, errors.New("PORT must be a number between 1 and 65535")
	}
	b := &bot{
		client:  &http.Client{Timeout: 40 * time.Second},
		snapURL: (&url.URL{Scheme: "http", Host: net.JoinHostPort(host, port), Path: "/snap"}).String(),
		chatID:  chatID,
	}
	b.telegram, err = telegrambot.New(
		token,
		telegrambot.WithDefaultHandler(b.handle),
		telegrambot.WithHTTPClient(25*time.Second, b.client),
		telegrambot.WithSkipGetMe(),
		telegrambot.WithAllowedUpdates(telegrambot.AllowedUpdates{"message"}),
	)
	if err != nil {
		return nil, err
	}
	return b, nil
}

func (b *bot) handle(ctx context.Context, telegram *telegrambot.Bot, u *models.Update) {
	if u.Message == nil || u.Message.Chat.ID != b.chatID || strings.TrimSpace(u.Message.Text) != "/snap" {
		return
	}
	text := "Current gas meter reading requested. The value will be delivered to you by email."
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, b.snapURL, nil)
	if err == nil {
		var resp *http.Response
		resp, err = b.client.Do(req)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode < 200 || resp.StatusCode >= 300 {
				err = errors.New("endpoint returned an HTTP error")
			}
		}
	}
	if err != nil {
		text = "Could not request the current gas meter reading."
	}
	if _, err := telegram.SendMessage(ctx, &telegrambot.SendMessageParams{
		ChatID: b.chatID,
		Text:   text,
	}); err != nil && ctx.Err() == nil {
		log.Print("could not send Telegram reply")
	}
}

func main() {
	b, err := newBot()
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	log.Print("bot started")
	b.telegram.Start(ctx)
	fmt.Println("bot stopped")
}
