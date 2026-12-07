package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// TelegramHandler handles actions triggered remotely from Telegram.
type TelegramHandler interface {
	Approve(paneID string) (string, error)
	Deny(paneID string) (string, error)
	Diff(paneID string) (string, error)
	Screen(paneID string) (string, error)
	Status() (string, error)
	SendMessage(agentQuery, text string) (string, error)
}

// TelegramBot long-polls Telegram's Bot API for inline button clicks and
// slash commands from a single authorized chat ID.
type TelegramBot struct {
	Token   string
	ChatID  string
	Handler TelegramHandler
	APIBase string
	Client  *http.Client
	offset  int64
}

type tgUpdatesResp struct {
	OK     bool       `json:"ok"`
	Result []tgUpdate `json:"result"`
}

type tgUpdate struct {
	UpdateID      int64            `json:"update_id"`
	Message       *tgMessage       `json:"message"`
	CallbackQuery *tgCallbackQuery `json:"callback_query"`
}

type tgMessage struct {
	MessageID int64  `json:"message_id"`
	Chat      tgChat `json:"chat"`
	Text      string `json:"text"`
}

type tgChat struct {
	ID int64 `json:"id"`
}

type tgCallbackQuery struct {
	ID      string     `json:"id"`
	Data    string     `json:"data"`
	Message *tgMessage `json:"message"`
}

func (b *TelegramBot) base() string {
	if b.APIBase != "" {
		return strings.TrimRight(b.APIBase, "/")
	}
	return strings.TrimRight(TelegramAPIBase, "/")
}

func (b *TelegramBot) client() *http.Client {
	if b.Client != nil {
		return b.Client
	}
	return &http.Client{Timeout: 35 * time.Second}
}

// Run polls Telegram until ctx is cancelled.
func (b *TelegramBot) Run(ctx context.Context) {
	if b.Token == "" || b.ChatID == "" || b.Handler == nil {
		return
	}
	for {
		if ctx.Err() != nil {
			return
		}
		if err := b.PollOnce(ctx, 25); err != nil {
			select {
			case <-ctx.Done():
				return
			case <-time.After(3 * time.Second):
			}
		}
	}
}

// PollOnce performs a single getUpdates call and dispatches authorized updates.
func (b *TelegramBot) PollOnce(ctx context.Context, timeoutSec int) error {
	u := fmt.Sprintf("%s/bot%s/getUpdates?offset=%d&timeout=%d&allowed_updates=[\"callback_query\",\"message\"]",
		b.base(), b.Token, b.offset, timeoutSec)
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return err
	}
	resp, err := b.client().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("telegram getUpdates: %s", resp.Status)
	}
	var out tgUpdatesResp
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return err
	}
	for _, upd := range out.Result {
		if upd.UpdateID >= b.offset {
			b.offset = upd.UpdateID + 1
		}
		b.HandleUpdate(ctx, upd)
	}
	return nil
}

// HandleUpdate dispatches one update after verifying the sender's chat_id.
func (b *TelegramBot) HandleUpdate(ctx context.Context, upd tgUpdate) {
	if upd.CallbackQuery != nil {
		cq := upd.CallbackQuery
		if cq.Message == nil || strconv.FormatInt(cq.Message.Chat.ID, 10) != b.ChatID {
			return
		}
		b.handleCallback(ctx, cq)
		return
	}
	if upd.Message != nil {
		msg := upd.Message
		if strconv.FormatInt(msg.Chat.ID, 10) != b.ChatID {
			return
		}
		b.handleMessage(ctx, msg)
	}
}

func (b *TelegramBot) handleCallback(ctx context.Context, cq *tgCallbackQuery) {
	action, pane, ok := strings.Cut(cq.Data, ":")
	if !ok || pane == "" {
		_ = b.answerCallback(ctx, cq.ID, "invalid action")
		return
	}
	switch action {
	case "allow":
		info, err := b.Handler.Approve(pane)
		if err != nil {
			_ = b.answerCallback(ctx, cq.ID, "Error: "+err.Error())
			return
		}
		_ = b.answerCallback(ctx, cq.ID, "✅ Allowed "+info)
		_ = b.sendText(ctx, "✅ Allowed <b>"+html.EscapeString(info)+"</b>")
	case "deny":
		info, err := b.Handler.Deny(pane)
		if err != nil {
			_ = b.answerCallback(ctx, cq.ID, "Error: "+err.Error())
			return
		}
		_ = b.answerCallback(ctx, cq.ID, "❌ Denied "+info)
		_ = b.sendText(ctx, "❌ Denied <b>"+html.EscapeString(info)+"</b>")
	case "diff":
		diff, err := b.Handler.Diff(pane)
		if err != nil {
			_ = b.answerCallback(ctx, cq.ID, "Error: "+err.Error())
			return
		}
		_ = b.answerCallback(ctx, cq.ID, "Diff sent")
		if strings.TrimSpace(diff) == "" {
			diff = "(no diff yet)"
		}
		if len(diff) > 3500 {
			diff = diff[:3500] + "\n…(truncated)"
		}
		_ = b.sendText(ctx, "<pre>"+html.EscapeString(diff)+"</pre>")
	case "screen":
		scr, err := b.Handler.Screen(pane)
		if err != nil {
			_ = b.answerCallback(ctx, cq.ID, "Error: "+err.Error())
			return
		}
		_ = b.answerCallback(ctx, cq.ID, "Screen sent")
		scr = trimPreview(scr, 25, 3500)
		if scr == "" {
			scr = "(empty screen)"
		}
		_ = b.sendText(ctx, "<pre>"+html.EscapeString(scr)+"</pre>")
	default:
		_ = b.answerCallback(ctx, cq.ID, "unknown action")
	}
}

func (b *TelegramBot) handleMessage(ctx context.Context, msg *tgMessage) {
	text := strings.TrimSpace(msg.Text)
	if text == "" {
		return
	}
	switch {
	case text == "/status" || text == "/ls" || strings.HasPrefix(text, "/status@"):
		st, err := b.Handler.Status()
		if err != nil {
			_ = b.sendText(ctx, "Error: "+html.EscapeString(err.Error()))
			return
		}
		_ = b.sendText(ctx, "<pre>"+html.EscapeString(st)+"</pre>")
	case strings.HasPrefix(text, "/msg "):
		rest := strings.TrimSpace(strings.TrimPrefix(text, "/msg "))
		agent, body, ok := strings.Cut(rest, " ")
		if !ok || strings.TrimSpace(body) == "" {
			_ = b.sendText(ctx, "Usage: <code>/msg &lt;agent&gt; &lt;message&gt;</code>")
			return
		}
		info, err := b.Handler.SendMessage(agent, strings.TrimSpace(body))
		if err != nil {
			_ = b.sendText(ctx, "Error: "+html.EscapeString(err.Error()))
			return
		}
		_ = b.sendText(ctx, "💬 Sent to <b>"+html.EscapeString(info)+"</b>")
	case text == "/help" || text == "/start":
		_ = b.sendText(ctx, "<b>herd remote commands</b>\n• <code>/status</code> — list all agents\n• <code>/msg &lt;agent&gt; &lt;text&gt;</code> — send a message to an agent\n• Tap Allow / Deny / Diff / Screen on notifications")
	}
}

func (b *TelegramBot) answerCallback(ctx context.Context, id, text string) error {
	return b.postJSON(ctx, "answerCallbackQuery", map[string]any{
		"callback_query_id": id,
		"text":              text,
	})
}

func (b *TelegramBot) sendText(ctx context.Context, htmlText string) error {
	return b.postJSON(ctx, "sendMessage", map[string]any{
		"chat_id":    b.ChatID,
		"text":       htmlText,
		"parse_mode": "HTML",
	})
}

func (b *TelegramBot) postJSON(ctx context.Context, method string, payload map[string]any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, "POST",
		fmt.Sprintf("%s/bot%s/%s", b.base(), b.Token, method),
		bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := b.client().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("telegram %s: %s", method, resp.Status)
	}
	return nil
}
