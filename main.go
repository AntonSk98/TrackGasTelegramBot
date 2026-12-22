package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
)

type bot struct {
	client      *http.Client
	telegramURL string
	snapURL     string
	chatID      int64
	offset      int64
}

type update struct {
	ID      int64 `json:"update_id"`
	Message *struct {
		Chat struct {
			ID int64 `json:"id"`
		} `json:"chat"`
		Text string `json:"text"`
	} `json:"message"`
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
	return &bot{
		client:      &http.Client{Timeout: 40 * time.Second},
		telegramURL: "https://api.telegram.org/bot" + token + "/",
		snapURL:     (&url.URL{Scheme: "http", Host: net.JoinHostPort(host, port), Path: "/snap"}).String(),
		chatID:      chatID,
	}, nil
}

func (b *bot) telegram(ctx context.Context, method string, values url.Values, result any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, b.telegramURL+method, strings.NewReader(values.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := b.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return errors.New("Telegram returned an HTTP error")
	}
	var response struct {
		OK     bool            `json:"ok"`
		Result json.RawMessage `json:"result"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&response); err != nil {
		return err
	}
	if !response.OK {
		return errors.New("Telegram returned an API error")
	}
	if result != nil {
		return json.Unmarshal(response.Result, result)
	}
	return nil
}

func (b *bot) handle(ctx context.Context, u update) {
	if u.Message == nil || u.Message.Chat.ID != b.chatID || strings.TrimSpace(u.Message.Text) != "/snap" {
		return
	}
	text := "Photo request sent."
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, b.snapURL, nil)
	if err == nil {
		var resp *http.Response
		resp, err = b.client.Do(req)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode < 200 || resp.StatusCode >= 300 {
				err = errors.New("MacroDroid returned an HTTP error")
			}
		}
	}
	if err != nil {
		text = "Could not send photo request."
	}
	if err := b.telegram(ctx, "sendMessage", url.Values{
		"chat_id": {strconv.FormatInt(b.chatID, 10)},
		"text":    {text},
	}, nil); err != nil && ctx.Err() == nil {
		log.Print("could not send Telegram reply")
	}
}

func (b *bot) poll(ctx context.Context) error {
	var updates []update
	err := b.telegram(ctx, "getUpdates", url.Values{
		"offset":          {strconv.FormatInt(b.offset, 10)},
		"timeout":         {"25"},
		"allowed_updates": {`["message"]`},
	}, &updates)
	if err != nil {
		return err
	}
	for _, u := range updates {
		b.offset = u.ID + 1
		b.handle(ctx, u)
	}
	return nil
}

func main() {
	b, err := newBot()
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	log.Print("bot started")
	for ctx.Err() == nil {
		if err := b.poll(ctx); err != nil && ctx.Err() == nil {
			log.Print("could not receive Telegram updates; retrying")
			select {
			case <-time.After(5 * time.Second):
			case <-ctx.Done():
			}
		}
	}
	fmt.Println("bot stopped")
}
