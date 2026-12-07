package notify

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/phankieuphu/herd/internal/config"
)

type fakeTGHandler struct {
	approved []string
	denied   []string
	sent     [][2]string
}

func (f *fakeTGHandler) Approve(paneID string) (string, error) {
	f.approved = append(f.approved, paneID)
	return "fix-auth", nil
}
func (f *fakeTGHandler) Deny(paneID string) (string, error) {
	f.denied = append(f.denied, paneID)
	return "fix-auth", nil
}
func (f *fakeTGHandler) Diff(paneID string) (string, error)   { return "+10 -2 main.go", nil }
func (f *fakeTGHandler) Screen(paneID string) (string, error) { return "Do you want to proceed?", nil }
func (f *fakeTGHandler) Status() (string, error)              { return "fix-auth: needs_you", nil }
func (f *fakeTGHandler) SendMessage(q, text string) (string, error) {
	f.sent = append(f.sent, [2]string{q, text})
	return q, nil
}

func TestTelegramInteractivePushAndCallbacks(t *testing.T) {
	var methods []string
	var lastPayload map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(r.URL.Path, "/")
		method := parts[len(parts)-1]
		methods = append(methods, method)
		if r.Method == "POST" {
			_ = json.NewDecoder(r.Body).Decode(&lastPayload)
			w.WriteHeader(200)
			_, _ = w.Write([]byte(`{"ok":true}`))
			return
		}
		// getUpdates response with 1 unauthorized + 2 authorized updates
		_, _ = w.Write([]byte(`{"ok":true,"result":[
			{"update_id":10,"callback_query":{"id":"c0","data":"allow:%9","message":{"message_id":1,"chat":{"id":999}}}},
			{"update_id":11,"callback_query":{"id":"c1","data":"allow:%12","message":{"message_id":2,"chat":{"id":12345}}}},
			{"update_id":12,"message":{"message_id":3,"chat":{"id":12345},"text":"/msg fix-auth run tests"}}
		]}`))
	}))
	defer srv.Close()

	prev := TelegramAPIBase
	TelegramAPIBase = srv.URL
	defer func() { TelegramAPIBase = prev }()

	// 1. Test interactive push includes inline_keyboard and preview
	err := Push(context.Background(), config.Push{
		Enabled:             true,
		Provider:            "telegram",
		TelegramToken:       "tok",
		TelegramChatID:      "12345",
		TelegramInteractive: true,
	}, Event{
		Title:   "fix-auth",
		Body:    "needs you",
		State:   "needs_you",
		Pane:    "%12",
		Preview: "Do you want to run:\n  go test ./...",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := lastPayload["reply_markup"]; !ok {
		t.Fatalf("expected reply_markup in telegram push: %+v", lastPayload)
	}
	if txt, _ := lastPayload["text"].(string); !strings.Contains(txt, "go test") {
		t.Fatalf("expected preview in telegram text, got %q", txt)
	}

	// 2. Test PollOnce enforces chat_id and dispatches allow + /msg
	h := &fakeTGHandler{}
	bot := &TelegramBot{Token: "tok", ChatID: "12345", Handler: h, APIBase: srv.URL}
	if err := bot.PollOnce(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	if len(h.approved) != 1 || h.approved[0] != "%12" {
		t.Fatalf("approved = %v, want [%%12] (unauthorized chat 999 must be ignored)", h.approved)
	}
	if len(h.sent) != 1 || h.sent[0][0] != "fix-auth" || h.sent[0][1] != "run tests" {
		t.Fatalf("sent = %v", h.sent)
	}
	if bot.offset != 13 {
		t.Fatalf("offset = %d, want 13", bot.offset)
	}
}
