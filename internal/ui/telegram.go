package ui

import (
	"fmt"
	"strings"

	"github.com/phankieuphu/herd/internal/config"
	"github.com/phankieuphu/herd/internal/core"
	"github.com/phankieuphu/herd/internal/gitwt"
	"github.com/phankieuphu/herd/internal/model"
)

type tgEngineHandler struct {
	eng *core.Engine
	cfg *config.Store
}

func (h *tgEngineHandler) findPane(paneID string) (*model.Pane, error) {
	s, err := h.eng.Snapshot()
	if err != nil {
		return nil, err
	}
	p := s.Find(paneID)
	if p == nil || !p.IsAgent() {
		return nil, fmt.Errorf("agent %s not found", paneID)
	}
	return p, nil
}

func (h *tgEngineHandler) Approve(paneID string) (string, error) {
	p, err := h.findPane(paneID)
	if err != nil {
		return "", err
	}
	ac := h.cfg.Get().Agents[p.Kind]
	if err := h.eng.SendKeys(p.ID, ac.ApproveKeys); err != nil {
		return "", err
	}
	return p.Name(), nil
}

func (h *tgEngineHandler) Deny(paneID string) (string, error) {
	p, err := h.findPane(paneID)
	if err != nil {
		return "", err
	}
	ac := h.cfg.Get().Agents[p.Kind]
	if err := h.eng.SendKeys(p.ID, ac.DenyKeys); err != nil {
		return "", err
	}
	return p.Name(), nil
}

func (h *tgEngineHandler) Diff(paneID string) (string, error) {
	p, err := h.findPane(paneID)
	if err != nil {
		return "", err
	}
	dir := p.Worktree
	if dir == "" {
		dir = p.Repo
	}
	if dir == "" {
		dir = p.Dir
	}
	return gitwt.DiffText(dir, p.Base)
}

func (h *tgEngineHandler) Screen(paneID string) (string, error) {
	if _, err := h.findPane(paneID); err != nil {
		return "", err
	}
	screens := h.eng.Capture([]string{paneID})
	return screens[paneID], nil
}

func (h *tgEngineHandler) Status() (string, error) {
	s, err := h.eng.Snapshot()
	if err != nil {
		return "", err
	}
	agents := s.Ordered()
	if len(agents) == 0 {
		return "No active agents.", nil
	}
	var b strings.Builder
	c := core.Count(agents)
	fmt.Fprintf(&b, "herd: ◆%d needs you · ●%d working · ✓%d unread\n\n", c.NeedsYou, c.Working, c.Unread)
	for _, a := range agents {
		icon := "•"
		switch a.View {
		case model.NeedsYou:
			icon = "◆"
		case model.Working:
			icon = "●"
		case model.Done:
			icon = "✓"
		case model.Background:
			icon = "◐"
		case model.Exited:
			icon = "○"
		}
		fmt.Fprintf(&b, "%s %s (%s · %s)\n", icon, a.Name(), a.Kind, a.View)
	}
	return strings.TrimSpace(b.String()), nil
}

func (h *tgEngineHandler) SendMessage(agentQuery, text string) (string, error) {
	s, err := h.eng.Snapshot()
	if err != nil {
		return "", err
	}
	q := strings.ToLower(strings.TrimSpace(agentQuery))
	var match *model.Pane
	for i := range s.Panes {
		p := &s.Panes[i]
		if !p.IsAgent() {
			continue
		}
		if strings.ToLower(p.Name()) == q || p.ID == agentQuery {
			match = p
			break
		}
		if match == nil && strings.Contains(strings.ToLower(p.Name()), q) {
			match = p
		}
	}
	if match == nil {
		return "", fmt.Errorf("agent %q not found", agentQuery)
	}
	if err := h.eng.SendText(match.ID, text); err != nil {
		return "", err
	}
	return match.Name(), nil
}
