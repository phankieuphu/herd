# herd Launch Kit (Show HN · X/Twitter · Reddit · Newsletters)

Everything you need to launch **herd** across developer communities. Each post is tailored to the culture of that platform — avoid copy-pasting the same blurb everywhere.

---

## 1. Pre-launch Checklist (15 minutes)

- [ ] Record a 15–20s GIF/MP4 demo (`vhs docs/demo.tape` or Screen Studio) and embed it at the very top of `README.md`.
- [ ] Record a 15s phone clip showing Telegram `[✅ Allow]` / `[👀 Diff]` approving a live Claude Code prompt while away from the laptop.
- [ ] Tag a clean release (`git tag v0.2.0 && git push --tags`) so `brew install phankieuphu/tap/herd` and GitHub Releases are up to date.
- [ ] Double-check `herd doctor` passes cleanly on macOS & Linux.

---

## 2. Hacker News (`Show HN`)

**Best timing:** Tuesday–Thursday, 8:00–10:00 AM US Eastern (19:00–21:00 VN time).

**Title (pick one):**
1. `Show HN: Herd – Zero-daemon tmux command center for Claude Code, Codex, and Gemini CLI`
2. `Show HN: Herd – Manage parallel AI coding agents in tmux with all state in tmux options`

**Top-level comment (post immediately after submitting):**

> Hey HN, I built `herd` because running 5–8 coding agents (Claude Code, Codex, Gemini CLI) in parallel turned into terminal tab chaos — and I didn't want another Electron app or background daemon to babysit.
>
> A few engineering choices I'm proud of:
>
> 1. **Zero daemon, zero database:** Every piece of state (`@herd_title`, `@herd_group`, `@herd_view`, worktree metadata) lives in tmux pane/server options. Showing an agent is just `tmux swap-pane` with a tiny placeholder pane holding its home session. You can kill or self-update the sidebar (`herd update`) while 8 agents keep coding untouched.
> 2. **Dual-source state detection + transcript parsing:** Claude/Codex hooks write exact state to `$TMUX_PANE`, while 1s screen scraping catches permission prompts before hooks fire. On `Stop`, herd also parses Claude's JSONL transcript to count still-running background shells/subagents (so it doesn't prematurely say "done") and to display live token/USD cost per agent.
> 3. **2-way Telegram remote control & guardrails:** When I step away from my desk, herd sends the last screen lines to Telegram with `[Allow]`, `[Deny]`, `[Diff]`, and `[Screen]` buttons (locked to my `chat_id`), plus rule-based `[autopilot]` where `auto_deny` always beats `auto_allow`.
> 4. **Full git worktree lifecycle:** `herd race -a claude,codex,gemini "fix auth"` spawns isolated worktrees in parallel; `d` reviews diffs; `P` opens a PR via `gh`; `M` merges a clean worktree and cleans up.
>
> Single Go binary, MIT licensed, works over SSH from a phone. Would love feedback from fellow tmux users!

---

## 3. X (Twitter) Thread

**Tweet 1 (Attach 20s video of Telegram approval + `herd race`):**
> I got tired of babysitting 6 AI coding agents across terminal tabs — and I didn't want another Electron app.
>
> So I built `herd`: a zero-daemon tmux command center for Claude Code, Codex, Gemini CLI, OpenCode & Aider.
>
> • Race 3 agents on the same bug in isolated git worktrees
> • Approve prompts from Telegram while grabbing coffee
> • Live USD cost per agent
> • 1-key PR & worktree merge
>
> Open source (single Go binary, MIT): https://github.com/phankieuphu/herd

**Tweet 2 (Architecture flex):**
> The secret sauce: **zero daemon, zero DB.**
>
> Every piece of state lives in tmux pane options (`@herd_*`). Switching agents is just `tmux swap-pane` — nothing ever restarts, scrollback never disappears, and it works over SSH from your phone.

**Tweet 3 (Killer feature — `herd race`):**
> Not sure whether Claude, Codex, or Gemini handles a gnarly bug better?
>
> Run:
> `herd race -a claude,codex,gemini "fix login race condition"`
>
> Each gets its own git worktree & branch. Hit `d` to compare diffs, `M` to merge the winner and auto-clean the worktree.

**Tweet 4 (Install CTA):**
> Try it in 10 seconds:
>
> `brew install phankieuphu/tap/herd && herd`
>
> First run auto-detects your installed CLIs and offers to wire up hooks for you.
>
> Stars & PRs welcome: https://github.com/phankieuphu/herd

---

## 4. Reddit Posts (Tailored per Subreddit)

### `r/ClaudeAI`
- **Title:** *I built an open-source tmux sidebar to run Claude Code + Codex + Gemini side by side, race them on the same bug, and approve prompts from Telegram*
- **Angle:** Focus on approval fatigue (`[autopilot]` guardrails), Telegram `[Allow]`/`[Deny]`/`[Diff]` when AFK, live USD cost parsed from Claude's JSONL transcript, and accurate detection of background subagents.

### `r/tmux`
- **Title:** *Using tmux pane options as a zero-daemon database + swap-pane stage to orchestrate parallel AI coding agents (open-source Go TUI)*
- **Angle:** Focus on the tmux architecture (`@herd_*` options, `list-panes -a -F` single-call snapshots, `Batch` command chaining, `swap-pane` + placeholder invariant, `status-right` segment).

### `r/golang`
- **Title:** *herd: A single-binary Go + Bubble Tea tmux command center for AI coding agents (with private tmux server integration tests)*
- **Angle:** Focus on clean Go architecture (`cmd/herd` acting as CLI, Bubble Tea TUI, placeholder, and zero-config hook binary; atomic config hot-reload; table-driven tests + isolated `HERD_TMUX_SOCKET` integration tests).

---

## 5. High-Leverage Directories & Newsletters

Submit PRs or tips to:
- `awesome-claude-code`
- `awesome-tmux`
- `awesome-go` (Command Line / Dev Tools)
- [Console.dev](https://console.dev) (developer tools newsletter — loves clean CLI/TUI tools)
- [TLDR Dev](https://tldr.tech) / [Bytes.dev](https://bytes.dev)
- Product Hunt (optional Wave 2 launch after gathering 200+ GitHub stars & user testimonials)
