# herd

**Zero-daemon tmux command center for AI coding agents.**

Run **Claude Code, Codex, Gemini CLI, OpenCode, and Aider** side by side in isolated git worktrees — race multiple agents on the same task, auto-approve safe commands with guardrails, approve risky ones from **Telegram**, track live cost per agent, and ship PRs with one key.

All state lives in tmux options (`@herd_*`). No database, no background server, no Electron app. Works in any terminal (Ghostty, iTerm2, Alacritty, Warp) and over SSH from your phone.

![herd demo: race agents, approve from Telegram, ship PRs in one key](docs/images/demo.gif)

> **Video downloads for sharing:** [16:9 HD MP4](docs/images/demo.mp4) · [9:16 Vertical MP4](docs/images/demo-vertical.mp4) · Re-record locally anytime with `vhs docs/demo.tape`.

---

## Why herd?

| Feature | **herd** | `ccmux` | `dmux` | `claude --worktree --tmux` |
|---|---|---|---|---|
| **Architecture** | **Single Go binary, zero daemon** (state in tmux) | Background daemon + TUI | Node/TS wrapper | Single-agent CLI flag |
| **Multi-agent built-in** | Claude, Codex, Gemini, OpenCode, Aider + custom regex | Claude / Codex | Multiple | Claude only |
| **2-way Phone Approval** | **Telegram inline buttons (`Allow` / `Deny` / `Diff` / `Screen`) + `/msg`** | Desktop only | Desktop only | No |
| **Multi-agent Race Mode** | **`herd race -a claude,codex,gemini "…"`** | No | No | No |
| **Auto-pilot Guardrails** | **Rule-based `auto_allow` & `auto_deny` (deny always wins)** | No | No | CLI flags only |
| **Live Cost HUD** | **Built-in JSONL transcript token & USD cost** | No | No | No |
| **One-key Ship** | **`P` open PR · `M` merge worktree & clean up** | Manual | Manual | Manual |
| **Background Subagent Detection** | **Parses Claude JSONL transcripts** (`◐ bg 2`) | Screen/hook | Screen | Built-in |
| **Survives crashes & SSH** | **Yes** — panes never restart (`swap-pane`) | Needs daemon | Partial | Manual tmux |

---

## What it does

- **Agent states at a glance.** Each row shows working (spinner), **needs you** (`◆`), done (`✓`), background subagents/shells still running (`◐`), exited (`○`), or set aside (`☾`), plus an unread dot (`•`).
- **2-way Telegram remote control.** When you step away (`away_after`), herd sends the agent's last screen lines to Telegram with **`[✅ Allow]` `[❌ Deny]` `[👀 Diff]` `[📸 Screen]`** buttons — plus `/status` and `/msg <agent> <text>` commands, strictly locked to your `chat_id`.
- **Race mode (`herd race`).** Throw one prompt at 2–3 agents/models in parallel isolated git worktrees (`herd race -a claude,codex,gemini "fix auth"`), compare diffs with `d`, merge the winner with `M`, and drop the rest.
- **Auto-pilot guardrails.** Automatically approve safe commands (`git status`, `go test`, `npm test`) and automatically block dangerous ones (`rm -rf`, `git push --force`, `DROP TABLE`) — `auto_deny` always takes precedence over `auto_allow`.
- **One-key Ship (`P` / `M`).** Press `d` to review the diff, `P` to push the branch and open a GitHub PR (`gh pr create --fill`), or `M` to merge a clean worktree into your main branch, remove the worktree, and close the agent in one step.
- **Built-in Cost & Token HUD.** Reads agent transcripts in the background and shows estimated USD cost right on each row (`claude · herd/fix-auth +42 −8 · $0.38`) and total spend in the header.
- **One key to answer locally.** Press `a` to allow, `A` to deny, or `m` to send a message without leaving the sidebar.
- **Skill & path tab completion.** Autocomplete `.claude/skills`, `.codex/skills`, and folder paths directly in the new-agent and message dialogs.
- **Works over SSH & any agent.** Built-in support for `claude`, `codex`, `gemini`, `opencode`, `aider`, and `shell`, plus regex rules in `settings.toml` for any custom CLI.

![herd: tab completes skills in the new agent form](docs/images/skill-completion.png)

---

## Install

With Homebrew (macOS or Linux, also installs `tmux`):

```sh
brew install phankieuphu/tap/herd
```

Or with Go 1.24+:

```sh
go install github.com/phankieuphu/herd/cmd/herd@latest
```

Or download a binary from [Releases](https://github.com/phankieuphu/herd/releases).

Requirements: **tmux 3.2+** and **git**. On macOS, `brew install terminal-notifier` makes clicking desktop notifications jump straight to your terminal.

---

## Quick start

```sh
herd
```

On the first run, `herd` automatically detects installed CLIs (`claude`, `codex`, `gemini`, `opencode`, `aider`) and offers to install hooks and create `~/.herd/settings.toml` in one step. (You can re-run it anytime with `herd setup`.)

In the sidebar:
- Press `n` to start an agent (or `N` for a preset).
- Press `tab` to jump to the next agent that needs you.
- Press `a` / `A` to allow / deny, `d` to review diff, `P` to open a PR, `M` to merge & clean up.
- Press `q` to detach (every agent keeps running in tmux).

### Start or race agents from any shell

```sh
# Start one agent in its own git worktree
herd new -a claude -d ~/code/api -n "fix auth" -p "fix the login bug"

# Race Claude, Codex, and Gemini on the same issue in parallel worktrees
herd race -a claude,codex,gemini -n "fix-auth" "fix the login race condition and add tests"

# List agents or check status bar segment
herd ls
herd status --tmux
```

---

## Keys

| Key | Action |
|---|---|
| `↑↓` / `j k` | move |
| `⏎` | open the agent (keyboard goes to it) |
| `space` / `l` | show the agent, stay in the sidebar |
| `tab` / `shift+tab` | next / previous agent that needs you |
| `n` / `N` | new agent / new agent from a preset |
| `tab` in folder / prompt | complete folder path or agent skills (`/name`, `$name`) |
| `a` / `A` | allow / deny (only when it needs you) |
| `m` | send a message to the agent |
| `r` | rename the agent or group |
| `g` | move to a group (`tab` completes) |
| `J` / `K` | move the agent or group down / up |
| `⏎` on a group | fold / unfold |
| `z` | set aside (moon): mute notifications, keep in list |
| `u` | mark read / unread |
| `d` | review the diff in a popup |
| `P` | push branch & open GitHub PR (`gh pr create`) |
| `M` | merge clean worktree into main repo, remove worktree & close agent |
| `D` | remove the agent's worktree |
| `x` | close the agent |
| `/` | filter |
| `p` | show / hide the live preview |
| `q` | detach (agents keep running) |
| `Q` | close the herd window (agents keep running) |
| `?` | help |

Two tmux keys are bound by default (customizable in `[integrations.tmux]`):
- `prefix C-h` — focus sidebar
- `prefix C-j` — jump to the next agent that needs you

---

## 2-Way Telegram Remote Control

Step away from your desk and keep your agents moving from your phone:

```toml
[notify.push]
enabled = true
provider = "telegram"
telegram_token = "123456:ABC-DEF..."
telegram_chat_id = "987654321"
telegram_interactive = true
away_after = "2m"
```

When an agent needs permission and you've been idle for `away_after`:
1. herd sends the last lines of the agent's screen to your Telegram chat with **`[✅ Allow]`**, **`[❌ Deny]`**, **`[👀 Diff]`**, and **`[📸 Screen]`** buttons.
2. Tap **Allow** or **Deny** — herd injects the keystroke into that tmux pane and confirms back in Telegram.
3. Send `/status` anytime to check the whole herd, or `/msg fix-auth run the integration tests` to steer an agent remotely.

*(Security: herd strictly ignores any Telegram callback or message whose `chat_id` does not match `telegram_chat_id`.)*

---

## Auto-Pilot Guardrails

Stop clicking "Allow" on `git status` and `go test` across 8 agents while keeping risky commands blocked:

```toml
[autopilot]
enabled = true
auto_allow = ["git (status|diff|log)", "go test", "npm test", "pytest"]
auto_deny  = ["rm -rf", "git push.*--force", "DROP TABLE"]
```

`auto_deny` is always evaluated first. Anything that matches neither list still prompts you normally (and notifies you).

---

## Settings

herd reads `~/.herd/settings.toml` and hot-reloads on save. Run `herd init-config` to generate a commented template.

```toml
[sidebar]
session = "herd"
width = 34
poll = "1s"
preview = true
preview_lines = 8
compact = false

[defaults]
agent = "claude"                 # claude | codex | gemini | opencode | aider | shell
worktree = true
worktree_dir = "~/.herd/worktrees"
branch_prefix = "herd/"

[notify]
desktop = true
tmux = true
on = ["needs_you", "done"]

[autopilot]
enabled = false
auto_allow = ["git (status|diff|log)", "go test", "npm test"]
auto_deny  = ["rm -rf", "git push.*--force", "DROP TABLE"]

[integrations.tmux]
bind_keys = true
focus_key = "prefix C-h"
jump_key = "prefix C-j"
```

### Status bar segment

```tmux
set -g status-right '#(herd status --tmux) %H:%M'
set -g status-interval 2
```

---

## Commands

```
herd                      open the herd window (runs first-run setup if needed)
herd new [flags]          start an agent (-a -d -n -p -g --preset --no-worktree --show)
herd race [flags]         race multiple agents in parallel worktrees (-a claude,codex,gemini)
herd ls                   list agents
herd attach [name]        attach to an agent's own session (great over SSH)
herd show <name>          show an agent in the herd window
herd jump                 show the next agent that needs you
herd status [--tmux|--json]
herd setup                interactive first-run setup (detect CLIs, install hooks & config)
herd install-hooks        [--claude] [--codex] [--dry-run]
herd uninstall-hooks
herd init-config
herd doctor               check your setup
herd quit                 close the herd window (agents keep running)
herd update [ref]         self-update to latest release or build a git ref
herd version
```

---

## How it works

![The herd window: sidebar and stage in the herd session, next to one tmux session per agent](docs/images/how-it-works.png)

- Every agent runs in its own tmux session (`herd-<slug>`).
- Showing an agent swaps its pane into the stage (`tmux swap-pane`) with a tiny `herd placeholder` holding its home slot — nothing restarts and scrollback is never lost.
- Every piece of state lives in tmux options (`@herd_title`, `@herd_group`, `@herd_view`, ...). Kill or upgrade the sidebar anytime and it picks up seamlessly.
- State detection merges **Claude/Codex hooks**, **1s screen scraping**, **2s flicker debouncing**, and **JSONL transcript inspection** (for background subagents and USD cost).

See [docs/architecture.md](docs/architecture.md) for the full design.

## Development

```sh
go test ./...        # unit tests + integration tests on a private tmux server
make build           # ./herd with version stamped from git describe
```

## License

MIT
