# canopy

**canopy** is a terminal UI for developers running multiple AI coding agents in parallel. One view. All your agents.

![Go version](https://img.shields.io/github/go-mod/go-version/isacssw/canopy)
[![Go Report Card](https://goreportcard.com/badge/github.com/isacssw/canopy)](https://goreportcard.com/report/github.com/isacssw/canopy)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
![Platform](https://img.shields.io/badge/platform-macOS%20%7C%20Linux-blue)

## Table of Contents

- [Why canopy?](#why-canopy)
- [Status](#status)
- [Demo](#demo)
- [Requirements](#requirements)
- [Install](#install)
- [Updating](#updating)
- [Uninstall](#uninstall)
- [Usage](#usage)
- [Keybinds](#keybinds)
- [Supported agents](#supported-agents)
- [How it works](#how-it-works)
- [Config](#config)
- [Editor Integration](#editor-integration)
- [Contributing](#contributing)
- [License](#license)

![Canopy dashboard](assets/hero.gif)

Each worktree gets a dedicated **tmux session** so your agent runs in a real terminal with full PTY support. Canopy sits above all of them: monitor every agent at a glance and drop in when you need to.

## Why canopy?

Managing 3–5 parallel AI agents across separate terminals is chaotic. You have no overview of what's running, you're constantly switching windows, and there's no signal for when an agent needs your input. Canopy gives you one persistent view: see every agent's state, catch anything waiting for you, and drop in when needed.

## Status

Canopy is pre-1.0 and maintained by one person. It runs on macOS and Linux (not Windows). Until 1.0 a minor release may change the config format; such changes are called out in the [changelog](CHANGELOG.md).

**What it does:** creates and deletes git worktrees, runs your agent command in a tmux session per worktree, shows each agent's live output and state, flags agents that are waiting for you, and shows each worktree's diff.

**What it doesn't do:** it doesn't talk to any AI provider, read your agent's API keys, or change how the agent works. It doesn't merge, push or open PRs for you, and quitting Canopy doesn't stop your agents.

## Demo

### Creating a worktree

![New worktree](assets/new-worktree.gif)

## Requirements

- [tmux](https://github.com/tmux/tmux) (any modern version)
- An AI coding agent on your PATH (e.g. [Claude Code](https://claude.ai/code), [Codex](https://github.com/openai/codex), [Aider](https://aider.chat))
- A git repository

## Install

**Quick install (Linux & macOS):**
```bash
curl -fsSL https://raw.githubusercontent.com/isacssw/canopy/main/install.sh | sh
```

**Homebrew:**
```bash
brew install isacssw/tap/canopy
```

**With Go:**
```bash
go install github.com/isacssw/canopy/cmd/canopy@latest
```

## Updating

Use the same method you installed with:

```bash
brew update && brew upgrade isacssw/tap/canopy                                     # Homebrew
curl -fsSL https://raw.githubusercontent.com/isacssw/canopy/main/install.sh | sh  # installer: rerun it
go install github.com/isacssw/canopy/cmd/canopy@latest                             # Go
```

`canopy --version` shows the version and commit you're running. Updating doesn't stop running agents; quit and reopen Canopy to switch to the new version, and it reconnects to them.

## Uninstall

```bash
brew uninstall canopy                    # Homebrew
rm ~/.local/bin/canopy                   # installer (or $INSTALL_DIR/canopy if you set it)
rm "$(go env GOPATH)/bin/canopy"         # Go
```

Then, if you want everything gone:

- Config: `rm -r ~/.config/canopy`
- Agent sessions keep running after Canopy exits. List them with `tmux ls | grep '^canopy_'` and stop one with `tmux kill-session -t <name>`.
- Worktrees Canopy created are ordinary git worktrees and are left alone. Remove them with `git worktree remove <path>` when you're done with them.

## Usage

Run from anywhere inside your git repo:

```bash
canopy
```

The first run asks one question, which agent command to run (prefilled with the first of `claude`, `codex`,
`aider` or `gemini` on your PATH), then opens the dashboard. Press `?` for the
guide, or `ctrl+p` (or `:`) for a searchable list of every command. `t` changes the theme.

The core loop: `n` names a worktree for a task and starts your agent in it → the list shows `▲` when it needs
you (`w` jumps to the next one) → `i` replies or `⏎` attaches → `d` shows the diff right in the output pane →
`D` deletes the worktree when you're done.

```bash
canopy --help      # show keybinds and usage
canopy --version   # print version
canopy status      # print worktree and agent status as JSON, then exit
```

`canopy status` is for scripts and editor plugins (it's what [canopy.nvim](https://github.com/isacssw/canopy.nvim) reads). Run it inside a git repo; it needs tmux on your PATH but doesn't start or change anything. Each worktree has its `path`, `branch`, `is_main`, `base_branch` and an `agent` with its tmux `session`, `status` (`idle`, `running`, `waiting`, `done` or `error`) and `active`. A `summary` counts agents per status.

Config is saved to `~/.config/canopy/config.json`.

## Keybinds

Each action has one short label, used the same way in the footer, the command palette (`ctrl+p` or `:`) and
the `?` guide. The guide shows only the core keys and `canopy --help` lists every key; the palette has every
command and says why one doesn't apply right now.

| Key | Action |
|-----|--------|
| `k/↑` `j/↓` | Move through worktrees |
| `w` | Next agent that's waiting for you |
| `J/pgdn` `K/pgup` | Scroll the agent output (the footer shows `↑ 40%` while you're scrolled back) |
| `G` | Back to the live end of the output |
| `tab` | In a window narrower than 60 columns, switch between the list and the agent output |
| `⏎` | Attach to a running agent, or run one if the worktree is idle or its agent has exited |
| `1–9` | Pick an option when a waiting agent shows a numbered menu (the footer shows the range, e.g. `1–3 answer`) |
| `r` | Run an agent (shows a picker when several are configured) |
| `a` | Attach to the agent's tmux session (also an exited one, to inspect it) |
| `i` | Reply to a waiting agent: a one-line prompt in the footer, the question stays in view |
| `x` | Stop the agent |
| `n` | New worktree: type a branch, `⏎` creates it from the main branch and starts the agent (`tab` picks another base) |
| `d` | Review the worktree's diff in the output pane |
| `o` | Open the worktree in your editor (see [Editor integration](#editor-integration)) |
| `D` | Delete the worktree, with 5 seconds to undo (the footer warns if it will stop a running agent) |
| `u` | Undo a pending delete (`esc` works too); other keys keep working during the countdown |
| `R` | Refresh the worktree list |
| `ctrl+p` | Command palette (`:` works too) |
| `t` | Change theme (live preview; `⏎` saves it to the config) |
| `?` | Guide |
| `q` | Quit (agents keep running in tmux) |

While the diff is showing (the worktree list stays; `j/k` moves to the next worktree's diff, and any other
dashboard key such as `i` or `⏎` closes the diff and does its usual thing):

| Key | Action |
|-----|--------|
| `[ ]` | Previous / next file |
| `J/K` | Scroll the patch half a page |
| `g` `G` | Top / bottom of the patch |
| `e` | Edit the selected file at its first change |
| `D` | Delete the worktree (clean up straight from review) |
| `esc` | Back to the output (`q` and `d` work too) |

### Mouse support

Click any worktree in the left panel to select it. Use the scroll wheel to scroll the list or the output panel.

### Small terminals

Canopy fits any terminal from 44×10 up. Below 60 columns it shows one pane at a time and `tab` switches between
the list and the agent output; below 44×10 it asks for a bigger window instead of drawing a broken layout.

### Attaching to an agent

Press `⏎` (or `a`) to drop into the agent's tmux session and interact with it directly. Canopy suspends while you're attached. Press `Ctrl+b d` to detach and return to canopy.

> **Nested tmux sessions:** If you're already running inside a tmux session, canopy opens a nested session. To detach from the inner (canopy) session, press `Ctrl+b` twice then `d`. The first `Ctrl+b` is consumed by your outer session, so you need a second one to reach the inner session. To avoid the double-prefix, set `"tmux_prefix": "C-Space"` (or any other key) in your config — canopy's sessions will use that prefix instead.

## Agent states

| Icon | State | Meaning |
|------|-------|---------|
| `○` | idle | No agent running |
| `●` | running | Agent working; its output streams into the right panel |
| `▲` | waiting | Agent needs your input: `1–9` picks a menu option, `i` replies, `⏎` attaches |
| `✓` | done | Agent finished cleanly |
| `✗` | error | Agent exited with an error; `a` shows its session |

Each state has its own symbol as well as its colour, so it never depends on colour alone; the guide (`?`) has the
legend. When an agent starts **waiting**, Canopy rings the terminal bell and its row
turns `▲`. If a waiting agent is out of view (a long list, or a narrow window showing the output), the header
says `▲ 2  w`; `w` jumps to the next waiting agent. Rows keep their order, so nothing moves under the cursor.

### Idle timeout

With `idle_timeout_secs` set, any agent that has produced no new output for that many seconds is automatically promoted from **running** to **waiting**. This is a useful fallback for agents that don't emit standard input-prompt patterns. Set to `0` (the default) to disable.

## Supported agents

Canopy runs any command that works in a terminal, so any CLI coding agent works. What differs is how Canopy knows the agent is **waiting** for you:

| Agent | Waiting detection |
|-------|-------------------|
| [Claude Code](https://claude.ai/code) (`claude`) | Built in: Canopy recognises its prompts and confirmations. |
| [Codex](https://github.com/openai/codex) (`codex`) | Built in: Canopy recognises its approval prompts. |
| Anything else ([Aider](https://aider.chat), Gemini CLI, your own script…) | Canopy tries the same prompt patterns, which may or may not match. Set [`idle_timeout_secs`](#idle-timeout) so an agent that goes quiet is shown as waiting. |

Canopy picks the detection from the agent's command (for example `claude --dangerously-skip-permissions` or `npx codex`). **done** and **error** work for every agent: they come from the command's exit code.

## How it works

When you press `r` (or `enter` on an idle worktree), canopy creates a detached tmux session named `canopy_<repo-hash>_<branch>` and launches your agent command inside it. The output panel shows a live snapshot of the tmux pane, refreshed every 500ms.

Session names include a short hash of the repo root, so branches with the same name across different repos never collide.

Agents keep running after you quit canopy. They're just tmux sessions. You can reattach at any time with `tmux attach -t <session-name>` or by reopening canopy and pressing `a`.

## Config

`~/.config/canopy/config.json`:

```json
{
  "agents": [
    { "name": "claude", "command": "claude" },
    { "name": "claude-yolo", "command": "claude --dangerously-skip-permissions" },
    { "name": "codex", "command": "codex" }
  ],
  "theme": "canopy",
  "editor": "nvim",
  "editor_mode": "suspend",
  "output_colors": "adaptive",
  "idle_timeout_secs": 0,
  "tmux_prefix": "C-Space",
  "reduce_motion": false
}
```

With a single agent configured, pressing `r` starts it immediately. With two or more, a picker appears so you can choose which profile to run.

| Field | Default | Description |
|-------|---------|-------------|
| `agents` | — | List of agent profiles. Each entry has a `name` (label shown in the picker) and a `command` (executable + flags). |
| `agent_command` | — | **Legacy.** Single agent command, used when `agents` is not set. Existing configs continue to work without any changes. |
| `left_panel_width` | about a third of the window | Width of the worktree list in columns. Minimum `20`. Omit to size it to the window. |
| `theme` | `"canopy"` | UI theme, see [Themes](#themes). `t` changes it at runtime and saves it here. |
| `editor` | — | Editor command for `o` and `e`, with flags (e.g. `"nvim"`, `"code --wait"`). Overrides `$VISUAL` and `$EDITOR`. |
| `editor_mode` | `"suspend"` | How terminal editors open: `"suspend"` hands them the terminal and brings Canopy back as it was when they exit; `"tmux-window"` or `"tmux-split"` open them next to Canopy when it runs inside tmux. |
| `reduce_motion` | `false` | Turns off spinners and the blinking cursor. The `CANOPY_REDUCE_MOTION=1` environment variable does the same. |
| `terminal_background` | `false` | Keep your terminal's background instead of painting the theme's. |
| `output_colors` | theme-dependent | Agent output colour handling. Options: `"preserve"` to keep raw ANSI colours from tmux, `"plain"` to strip ANSI and render output with the current theme text colour, or `"adaptive"` to remap ANSI colours into the active theme palette. Defaults to `"adaptive"`, so agent output follows the theme; `"plain"` when `NO_COLOR` is set, and `"preserve"` with `terminal_background` on a dark theme. |
| `idle_timeout_secs` | `0` | Seconds of no new agent output before status is promoted from **running** to **waiting**. `0` disables the timeout. Useful for agents other than Claude Code and Codex, whose prompts Canopy doesn't recognise. |
| `tmux_prefix` | — | Custom prefix key for canopy's tmux sessions (e.g. `"C-Space"`, `"C-a"`). Avoids double-prefix when running inside an existing tmux. Omit to use tmux's default (`C-b`). |

### Themes

| Name | Description |
|------|-------------|
| `canopy` | Default. Dark, with Canopy's leaf-green accent |
| `canopy-light` | Light version of the default, for light terminals |
| `catppuccin` | Catppuccin Mocha |
| `tokyo-night` | Tokyo Night |
| `gruvbox` | Gruvbox dark |
| `nord` | Nord |

Every theme uses the same roles (text, muted, accent, success, info, warning, error, border, focus), and every text
colour has at least 4.5:1 contrast on the theme's background and on the selected row (a test checks this). Canopy
paints the theme's background, so a theme looks the same on a light or dark terminal; set
`"terminal_background": true` to keep your own. Older
names keep working: `github-dark` is now `canopy` and `light` is `canopy-light`. On 256- or 16-colour terminals the
colours map to the nearest available ones. With [`NO_COLOR`](https://no-color.org) set, Canopy draws no colour and
marks the selection with reverse video and a `▌` rail, keys in bold, and the focused pane with `▸`.

### Soft delete

Pressing `D` on a worktree starts a 5-second countdown: the row turns red and counts down (`4s`), with `u undo` in the footer. There's no confirmation step: the countdown is the safety net. Press `u` or `esc` during the countdown to cancel; everything else keeps working. Quitting during the countdown asks you to press `q` again, and cancels the delete. The delete only executes when the timer reaches zero.

## Editor Integration

`o` opens the selected worktree in your editor from the dashboard or the diff view; `e` in the diff view opens the
selected file at its first changed line. Canopy picks the editor in this order: `editor` in the config, `$VISUAL`,
`$EDITOR`, then `nvim`, then `vi`. If the editor it picks isn't installed, the footer says so and how to fix it.

- **Terminal editors** (nvim, vim, helix, nano, …) take over the terminal; when you quit them Canopy comes back with
  the same selection and view, and reloads the diff. Set `"editor_mode": "tmux-window"` or `"tmux-split"` to open
  them in a tmux window or split next to Canopy instead (when Canopy runs inside tmux).
- **Neovim, first class:** when Canopy runs inside a Neovim terminal (`$NVIM` is set, as with
  [canopy.nvim](https://github.com/isacssw/canopy.nvim)), the file opens in that Neovim instead of a nested one:
  Canopy's window closes if it isn't the only one, and the tab's directory (`:tcd`) moves to the worktree.
- **Helix and micro** get `file:line`; vim, nvim, nano, kakoune and emacs get `+line file`.
- **VS Code, Cursor, VSCodium, Windsurf** open at the line with `--goto` and keep Canopy running; Zed, Sublime Text
  and other GUI editors open `file:line` in the background.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Contributions, bug reports, and feature requests are welcome.

## License

MIT, see [LICENSE](LICENSE)
