package core

import (
	"errors"
	"fmt"
	"strings"

	"github.com/phankieuphu/herd/internal/gitwt"
)

// RaceOpts configures a multi-agent race on the same prompt across isolated worktrees.
type RaceOpts struct {
	Agents []string // e.g. ["claude", "codex", "gemini"]
	Dir    string
	Name   string // race label; used for group "race/<slug>" and agent names
	Prompt string
}

// RaceResult lists every agent started for a race.
type RaceResult struct {
	Group  string
	Agents []NewResult
}

// Race spawns multiple agents in parallel git worktrees with the same prompt
// and places them together in a shared "race/<slug>" group.
func (e *Engine) Race(o RaceOpts) (RaceResult, error) {
	if strings.TrimSpace(o.Prompt) == "" {
		return RaceResult{}, errors.New("race requires a prompt")
	}
	cfg := e.Cfg.Get()
	agents := o.Agents
	if len(agents) == 0 {
		agents = []string{"claude", "codex"}
	}
	if len(agents) < 2 {
		return RaceResult{}, errors.New("race needs at least 2 agents (e.g. -a claude,codex)")
	}
	for _, k := range agents {
		if _, ok := cfg.Agents[k]; !ok {
			return RaceResult{}, fmt.Errorf("unknown agent %q", k)
		}
	}
	slug := gitwt.Slug(o.Name)
	if strings.TrimSpace(o.Name) == "" {
		slug = gitwt.Slug(o.Prompt)
	}
	group := "race/" + slug

	// Disambiguate duplicate agent kinds (e.g. claude,claude -> claude-1, claude-2)
	totals := map[string]int{}
	for _, k := range agents {
		totals[k]++
	}
	seen := map[string]int{}

	res := RaceResult{Group: group}
	for _, k := range agents {
		seen[k]++
		label := slug + "-" + k
		if totals[k] > 1 {
			label = fmt.Sprintf("%s-%s-%d", slug, k, seen[k])
		}
		nr, err := e.NewAgent(NewOpts{
			Kind:     k,
			Dir:      o.Dir,
			Name:     label,
			Prompt:   o.Prompt,
			Group:    group,
			Worktree: true,
		})
		if err != nil {
			return res, fmt.Errorf("starting %s: %w", label, err)
		}
		res.Agents = append(res.Agents, nr)
	}
	return res, nil
}
