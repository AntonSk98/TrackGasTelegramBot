package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	telegrambot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func newTestBot(t *testing.T, server *httptest.Server, client *http.Client) *bot {
	t.Helper()
	b := &bot{client: client, snapURL: server.URL + "/snap", chatID: 42}
	var err error
	b.telegram, err = telegrambot.New(
		"test-token",
		telegrambot.WithDefaultHandler(b.handle),
		telegrambot.WithHTTPClient(25*time.Second, client),
		telegrambot.WithServerURL(server.URL),
		telegrambot.WithSkipGetMe(),
		telegrambot.WithNotAsyncHandlers(),
	)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestHandlesOnlyAuthorizedSnap(t *testing.T) {
	snaps := 0
	var replies []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/snap":
			snaps++
		case "/bottest-token/sendMessage":
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Error(err)
			}
			replies = append(replies, r.FormValue("chat_id")+":"+r.FormValue("text"))
			fmt.Fprint(w, `{"ok":true,"result":{}}`)
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer server.Close()
	b := newTestBot(t, server, server.Client())
	for _, message := range []*models.Message{
		{Chat: models.Chat{ID: 42}, Text: "/snap"},
		{Chat: models.Chat{ID: 99}, Text: "/snap"},
		{Chat: models.Chat{ID: 42}, Text: "/other"},
	} {
		b.telegram.ProcessUpdate(context.Background(), &models.Update{Message: message})
	}
	if snaps != 1 || len(replies) != 1 || replies[0] != "42:Current gas meter reading requested. The value will be delivered to you by email." {
		t.Fatalf("snaps=%d replies=%v", snaps, replies)
	}
}

func TestSnapFailureIsReported(t *testing.T) {
	reply := ""
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/snap" {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Error(err)
		}
		reply = r.FormValue("text")
		fmt.Fprint(w, `{"ok":true,"result":{}}`)
	}))
	defer server.Close()
	b := newTestBot(t, server, server.Client())
	b.telegram.ProcessUpdate(context.Background(), &models.Update{
		Message: &models.Message{Chat: models.Chat{ID: 42}, Text: "/snap"},
	})
	if reply != "Could not request the current gas meter reading." {
		t.Fatalf("unexpected reply: %q", reply)
	}
}

func TestConfiguration(t *testing.T) {
	t.Setenv("HOST", "192.168.68.116")
	t.Setenv("PORT", "8080")
	t.Setenv("BOT_TOKEN", "test-token")
	t.Setenv("CHAT_ID", strconv.Itoa(42))
	b, err := newBot()
	if err != nil || b.snapURL != "http://192.168.68.116:8080/snap" {
		t.Fatalf("bot=%v error=%v", b, err)
	}
	t.Setenv("PORT", "99999")
	if _, err := newBot(); err == nil || !strings.Contains(err.Error(), "PORT") {
		t.Fatalf("expected invalid PORT error, got %v", err)
	}
}
