package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/x/term"

	"github.com/phankieuphu/herd/internal/config"
	"github.com/phankieuphu/herd/internal/core"
	"github.com/phankieuphu/herd/internal/install"
)

func onboardMarkerPath() string {
	return filepath.Join(config.Dir(), ".onboarded")
}

func detectInstalledAgents() []string {
	var found []string
	for _, bin := range []string{"claude", "codex", "gemini", "opencode", "aider"} {
		if _, err := exec.LookPath(bin); err == nil {
			found = append(found, bin)
		}
	}
	return found
}

// maybeFirstRunSetup offers a one-question interactive onboarding flow on the
// very first run of `herd` so new users don't have to remember install-hooks
// and init-config.
func maybeFirstRunSetup(eng *core.Engine) {
	if !term.IsTerminal(os.Stdin.Fd()) || !term.IsTerminal(os.Stdout.Fd()) {
		return
	}
	if _, err := os.Stat(onboardMarkerPath()); err == nil {
		return
	}
	// If the user already configured settings.toml or hooks, silently mark done.
	_, cfgErr := os.Stat(config.Path())
	if cfgErr == nil || install.ClaudeInstalled() || install.CodexInstalled() {
		markOnboarded()
		return
	}
	_ = runSetupWizard(eng, false)
}

func cmdSetup(eng *core.Engine) error {
	return runSetupWizard(eng, true)
}

func runSetupWizard(eng *core.Engine, explicit bool) error {
	found := detectInstalledAgents()
	fmt.Println("Welcome to herd — zero-daemon tmux command center for AI coding agents.")
	if len(found) > 0 {
		fmt.Printf("Detected agent CLIs: %s\n", strings.Join(found, ", "))
	} else {
		fmt.Println("No agent CLIs detected on PATH yet (claude, codex, gemini, opencode, aider).")
	}

	if !explicit {
		fmt.Print("\nInstall agent hooks & create ~/.herd/settings.toml now? [Y/n] ")
		r := bufio.NewReader(os.Stdin)
		ans, _ := r.ReadString('\n')
		ans = strings.ToLower(strings.TrimSpace(ans))
		markOnboarded()
		if ans != "" && ans != "y" && ans != "yes" {
			fmt.Println("Skipped. You can run 'herd setup' anytime.")
			return nil
		}
	} else {
		markOnboarded()
	}

	hasClaude := false
	hasCodex := false
	for _, b := range found {
		if b == "claude" {
			hasClaude = true
		}
		if b == "codex" {
			hasCodex = true
		}
	}
	if hasClaude || hasCodex {
		args := []string{
			fmt.Sprintf("-claude=%v", hasClaude),
			fmt.Sprintf("-codex=%v", hasCodex),
		}
		if err := cmdInstall(eng, args); err != nil {
			fmt.Fprintf(os.Stderr, "herd setup: hooks warning: %v\n", err)
		}
	}
	if _, err := os.Stat(config.Path()); os.IsNotExist(err) {
		if err := initConfig(); err != nil {
			fmt.Fprintf(os.Stderr, "herd setup: config warning: %v\n", err)
		}
	}
	fmt.Println("Setup complete! Starting herd…")
	return nil
}

func markOnboarded() {
	_ = os.MkdirAll(config.Dir(), 0o755)
	_ = os.WriteFile(onboardMarkerPath(), []byte("1\n"), 0o644)
}
