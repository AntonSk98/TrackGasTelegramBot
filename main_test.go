package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestPollHandlesOnlyAuthorizedSnap(t *testing.T) {
	snaps := 0
	var replies []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/getUpdates":
			fmt.Fprint(w, `{"ok":true,"result":[{"update_id":1,"message":{"chat":{"id":42},"text":"/snap"}},{"update_id":2,"message":{"chat":{"id":99},"text":"/snap"}},{"update_id":3,"message":{"chat":{"id":42},"text":"/other"}}]}`)
		case "/snap":
			snaps++
		case "/sendMessage":
			if err := r.ParseForm(); err != nil {
				t.Fatal(err)
			}
			replies = append(replies, r.Form.Get("chat_id")+":"+r.Form.Get("text"))
			fmt.Fprint(w, `{"ok":true,"result":{}}`)
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer server.Close()
	b := &bot{client: server.Client(), telegramURL: server.URL + "/", snapURL: server.URL + "/snap", chatID: 42}
	if err := b.poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if snaps != 1 || len(replies) != 1 || replies[0] != "42:Photo request sent." || b.offset != 4 {
		t.Fatalf("snaps=%d replies=%v offset=%d", snaps, replies, b.offset)
	}
}

func TestSnapFailureIsReported(t *testing.T) {
	reply := ""
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/snap" {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
		r.ParseForm()
		reply = r.Form.Get("text")
		fmt.Fprint(w, `{"ok":true,"result":{}}`)
	}))
	defer server.Close()
	b := &bot{client: server.Client(), telegramURL: server.URL + "/", snapURL: server.URL + "/snap", chatID: 42}
	var u update
	u.Message = &struct {
		Chat struct {
			ID int64 `json:"id"`
		} `json:"chat"`
		Text string `json:"text"`
	}{}
	u.Message.Chat.ID = 42
	u.Message.Text = "/snap"
	b.handle(context.Background(), u)
	if reply != "Could not send photo request." {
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
