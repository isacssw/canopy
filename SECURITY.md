# Security policy

Canopy runs the agent command from your config in tmux sessions on your machine, creates and deletes git worktrees, and is often installed with `curl | sh`. Please report anything that lets someone get more out of it than the README promises.

## Reporting a vulnerability

Report privately through GitHub: **Security → Report a vulnerability** on this repository (a private security advisory). Please don't open a public issue. Include what you did, what happened, and the output of `canopy --version`. Never include real tokens or private repository contents.

You should get an answer within a week. Canopy is maintained in spare time, so there is no bounty and no SLA.

## Supported versions

Only the latest release gets fixes. Update with the steps in the README.

## In scope

- `install.sh`: installing anything other than the checksum-verified release archive for your platform, or writing outside the install directory.
- Command building: a branch name, worktree path, config value or file name making Canopy run a different command, or pass extra arguments, to tmux, git, your editor or the agent.
- Session and path handling: Canopy attaching to, killing or reading a tmux session or worktree that isn't its own, or deleting files outside the worktree you confirmed.
- `canopy status` or the UI revealing anything beyond the repo's worktrees and Canopy's own sessions.
- Release artifacts that don't match `checksums.txt`.

## Out of scope

- What your agent does inside its worktree. Canopy runs the command you configured with your permissions; flags like `--dangerously-skip-permissions` are your choice. Limit the agent with its own settings.
- Someone who can already edit your `~/.config/canopy/config.json` or run commands as you.
- Vulnerabilities in tmux, git, Go, your editor or the agents themselves; report those to their projects.
