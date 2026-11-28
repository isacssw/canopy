# Changelog

Notable changes to Canopy, newest first. Canopy follows [Semantic Versioning](https://semver.org); until 1.0, a minor version may change the config format, and such changes are called out here.

A `feat` or `fix` PR adds a line under **Unreleased** describing the change from a user's point of view. At release, **Unreleased** becomes the new version's heading.

## Unreleased

- `canopy --help` and the setup wizard no longer describe Canopy as a Claude Code tool: it runs any terminal coding agent. Setup names `claude`, `codex` and `aider` as examples and points other agents to `idle_timeout_secs` for waiting detection.

## 0.7.0 (2026-04-13)

- Pressing `e` in the diff view opens the file at the changed line in VS Code (`code`, `code-insiders`, `codium`) or Cursor when `EDITOR` names one of them. Terminal editors such as vim and nvim work as before. (#29)

## 0.6.2 (2026-04-10)

- Fixed: low contrast in themes, especially `light`, and unclear selected rows. New `output_colors` setting: `preserve` keeps the agent's ANSI colours, `plain` strips them, `adaptive` remaps them into the theme palette (the default for `light`). (#28)

## 0.6.1 (2026-04-10)

- Fixed: attaching to an agent (`a`) from inside an existing tmux session. (#25)
- Fixed: running `canopy` inside one of its own agent sessions reconnected to itself and drew a recursive UI. It now exits with a message instead. (#26)
- Fixed: the diff view's file list and patch title wrapped and broke the layout when crowded; they're now truncated. (#27)
- Fixed: the worktree list broke its borders with many worktrees. It now scrolls, follows the cursor, and supports the mouse wheel. (#24)

## 0.6.0 (2026-03-27)

- New `tmux_prefix` setting gives Canopy's tmux sessions their own prefix key (for example `C-Space`), so you don't need a double prefix when Canopy runs inside tmux. The help overlay (`?`) shows it. (#23)
- The diff view lists untracked files, shows their full content as additions, and shows a `[N/M]` position when the file list scrolls. (#22)

## 0.5.0 (2026-03-24)

- `canopy --version` includes the commit hash, so a stale binary is easy to spot. (#17)
- Fixed: agent sessions and the main worktree were sometimes not found when Canopy started from a linked worktree. (#16)
- Fixed: opening a file from the diff view with `e` in nvim now opens it reliably, from the worktree's directory, after closing Canopy's float. (#15, #18, #19)

Versions before 0.5.0 are listed on the [releases page](https://github.com/isacssw/canopy/releases).
