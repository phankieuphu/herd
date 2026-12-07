package ui

import (
	"context"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/phankieuphu/herd/internal/config"
	"github.com/phankieuphu/herd/internal/core"
	"github.com/phankieuphu/herd/internal/notify"
)

// Run starts the sidebar and blocks until it exits.
func Run(eng *core.Engine, cfg *config.Store) error {
	p := tea.NewProgram(New(eng, cfg), tea.WithAltScreen(), tea.WithMouseCellMotion())
	if stop, err := config.Watch(func(c *config.Config, err error) {
		p.Send(ConfigMsg{Cfg: c, Err: err})
	}); err == nil {
		defer stop()
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	push := cfg.Get().Notify.Push
	if push.Enabled && push.Provider == "telegram" && push.TelegramInteractive &&
		push.TelegramToken != "" && push.TelegramChatID != "" {
		bot := &notify.TelegramBot{
			Token:   push.TelegramToken,
			ChatID:  push.TelegramChatID,
			Handler: &tgEngineHandler{eng: eng, cfg: cfg},
		}
		go bot.Run(ctx)
	}

	_, err := p.Run()
	return err
}
