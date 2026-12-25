# Performance, slop and CI audit

Base: `ddf78d8` (0.8.0). Seven code commits, local only; nothing was pushed.

**Setup:** Apple M5, macOS, Go 1.24.13, tmux 3.6a, git 2.50.1. The machine was busy (load average about 7), so
treat gaps under about 10% as noise. tmux measurements used a private server.

- Drawing an agent update is **8.8x faster on average (9.7x at the median)** on a recorded 550-frame workload.
  That is short of 10x. The committed benchmark shows 12.7x, on a smaller synthetic input.
- One crash, several wrong-session and lost-reply bugs, and several diff bugs were reproduced, fixed and tested.
- **No 2x-4x CI win was proven.** The best candidate needs a run on GitHub, so it is a proposal, not a commit.
- The most serious problem still open: Canopy never notices that an agent has exited (finding 1).

## Implemented, ranked by win and risk

| # | Commit | Win | Before | After | Risk |
|---|---|---|---|---|---|
| 1 | `db00dbf` draw only visible output | Agent update, mean | 1088-1110 µs | 121-126 µs | Medium: largest change |
| 2 | `1dfc7f4` look up agents side by side | Agent output visible after launch, 12 worktrees | 549 ms | 66 ms | Low |
| | | `canopy status`, 12 worktrees | 139.8 ms | 37.8 ms | |
| 3 | `4bde9c6` exact tmux targets, one call per poll | Killing `feat/login` also kills `feat/login2` | yes | no | Low |
| | | One poll of one agent | 6.39-6.72 ms | 3.55-3.78 ms | |
| 4 | `c20b18c` colour mapping | Crash on `38;5;0` or truecolor with red 0 | panic | mapped | Low |
| 5 | `ebf8387` diff parsing | Correct under any git config | no | yes | Low |
| | | Load a 42-file diff | 52-54 ms | 21.6-23.9 ms | |
| 6 | `1e5efb3` explicit `output_colors` | `plain` and `adaptive` take effect | no | yes | Low |
| 7 | `d475f8d` remove unread code | Lines changed | | +44 / -109 | Low |

### Drawing in detail

Recorded workload: 200x50 terminal, 12 worktrees, median 28 KB of output; 3 runs of 2,750 frames. The totals
include the colour fix, which alone took the mean to about 1,000 µs.

| Metric | Before | After | Ratio |
|---|---|---|---|
| Mean | 1088-1110 µs | 121-126 µs | 8.8x |
| p50 | 1104-1120 µs | 114-116 µs | 9.7x |
| p99 | 1.40-1.46 ms | 0.24-0.28 ms | 5-6x |
| Allocations per frame | 10,881 | 492 | 22x |
| Memory per frame | 1,305 KB | 220 KB | 5.9x |
| `BenchmarkAgentUpdate` (from after the colour fix) | 882-947 µs | 71-72 µs | 12.7x |
| Open a 5,000-line patch | 7.10 ms | 0.32 ms | 22x |
| Open a 50,000-line patch | 68.4 ms | 1.61 ms | 42x |

Whole program, 12 agents, CPU over 20 s, three runs each. The gain is real but much smaller than the drawing gain:

| | Before | After |
|---|---|---|
| Busy agents, % of a core | 21.3 / 19.9 / 23.3 | 10.4 / 11.1 / 20.5 |
| Idle agents, % of a core | 12.0 / 10.4 / 10.2 | 8.4 / 9.9 / 8.3 |
| First frame | 32 ms | 32 ms |
| Peak memory | 14-15 MiB | 14-15 MiB |

**Does it draw the same thing?** All 550 workload frames look identical, compared cell by cell with the version
just before the change. In a 28,560-frame matrix of themes, colour modes, sizes and screens, about 1,300 look
different. The sampled ones fall into three groups, all corrections:

- a stray `…` column under `NO_COLOR` is gone (about 820 frames);
- lines with tabs near the right edge are no longer wrapped and cut;
- a leftover text colour no longer leaks with `canopy-light` and `terminal_background`.

### Bugs fixed

Each was reproduced on the old code first.

- **Colours:** `remapSGR` read the wrong slice. It crashed on some valid colours, chose wrong ones for others, and
  turned `4:3` (curly underline) into `4;3`.
- **tmux:** a session name also matched longer names that start with it. Replies starting with `-` were dropped
  while the toast said sent. A trailing `;` was lost. A session that vanished stayed "running".
- **Diffs:** broken under `diff.mnemonicPrefix`, `diff.noprefix`, `color.ui=always` and external diff tools.
  Untracked files with non-ASCII names were left out. A changed line containing `diff --git` split a file in two.
  The new counts match `git --numstat` for 2,385 files in 744 commits.
- **Settings:** an explicit `output_colors` was ignored. Colour opened above the visible area was lost.

## Remaining findings, ranked by win and risk

| # | Finding | Evidence | Suggested change | Win / risk |
|---|---|---|---|---|
| 1 | An agent's exit is never detected. The agent is typed into a shell that outlives it, so Canopy keeps saying "running". The README says done and error come from the exit code. | Real tmux: `true`, `false` and `exit 3` all stay "running" | Run the agent as the pane's process, or report `$?` | High / medium. Needs a decision on keeping the shell |
| 2 | CI installs Go twice: 1.24.2 from the `go` line, then the 1.24.13 toolchain. The cache restore then collides with it. | See CI below | `actions/setup-go@v6`, which reads the `toolchain` line | High / low. **After-time not measured** |
| 3 | One tmux process per agent on every poll | Prototype, 12 agents: 50.3 to 14.7 ms wall, 29.1 to 3.1 ms client CPU | Poll all agents in one call | High / medium. Changes the per-agent polling design |
| 4 | Ordinary text is read as "waiting": "Yes, there is no need to change the API.", a suggested prompt while working (Claude), "Would you like to know more? done." (Codex) | Reproduced with `detectStatus` | Tighten patterns using real captures | Medium / medium |
| 5 | `history-limit 5000` does nothing, because it is set after the pane exists | Real tmux: stays at 2000 | Set it before creating the session, or drop it | Low / low |
| 6 | Session names are cut at 64 characters and map `/` to `_`, so branches can collide | Code reading | Add a short hash | Medium / high. Names are a public contract |
| 7 | CI and Security do not cancel superseded runs; CI has no `permissions` or `timeout-minutes` | Code reading | Add them | Low / low |
| 8 | Starting an agent runs about nine tmux commands on the UI thread | Code reading, not measured | Move to a command | Unknown / low |
| 9 | Untracked files are read whole into memory for a diff | Code reading, not measured | Cap the size | Unknown / low |
| 10 | An agent killed by a signal may show as done; tabs are drawn as four spaces, not tab stops | Code reading | Handle each case | Low / low |

## Slop: the second pass

Every candidate was checked for callers, then argued for as if it were needed.

**Removed:** `worktree.Diff`, `ThemeAliasNames`, `nextThemeName` and its test, four unread style fields,
`semanticColor.name`, the `unread` flag, `toast.path`, `killDoneMsg.wtPath`, a redundant Codex regexp, duplicate
y/n alternatives and stale comments.

**Kept, because the defence held:**

- the first pass in `detectAgentFlavor`: needed for commands like `codex ... claude`;
- `NewWithState`: tests use it;
- the command `title`: palette search reads it.

**Undecided:** `Theme.Surface`, `Theme.Border` and `editorChoice.Source` have no production reader. They are
harmless and look like deliberate vocabulary, so they were left in.

## CI and tests

**Tests are not the bottleneck, and they did not get faster.** `go test -race -count=1 ./...`, three runs:

| | Before | After |
|---|---|---|
| Wall time | 3.10 / 1.99 / 1.97 s | 2.39 / 2.39 / 2.41 s |

The first "before" run was a warm-up. The suite is about 0.4 s slower because of the new regression tests. The
slowest is the `canopy status` JSON contract test (0.5-0.8 s).

- **Flakes:** none in 30 shuffled runs with the race detector.
- **Useless tests:** only `nextThemeName`'s, which tested unused code. Removed.
- **Weakest coverage:** `cmd/canopy` 4.7%, `config` 51.6%, `agent` 63.3%.

**GitHub, last 8 successful runs (read only):** CI takes 32-56 s, median 45.5 s. `setup-go` is 10-16 s of that,
tests 3-17 s, build 1-10 s, lint 2-5 s. Security has a median of 40.5 s, of which govulncheck is 15-21 s.

**Why `setup-go` is slow:** in one cached run, installing 1.24.2 took 4.4 s, the next 3.4 s went by before the
1.24.13 download began, and the download plus cache restore took 5.3 s. That restore printed 10,769 "File exists"
errors and failed. CI and Security also share a cache key, so the smaller cache can win.

**Step order, tried locally with a cold cache (two runs each):**

| Variant | Time | Verdict |
|---|---|---|
| Today's order | 9.8 / 10.9 s | |
| Without `go build ./...` | 9.9 / 10.7 s | No win: the cost moves to vet |
| Tests alongside vet and lint | 8.0 / 8.8 s | About 1.2x; not worth the harder logs |

## Checks

On the last code commit, `make check` reports 0 issues and `go test -race ./...` passes. Fuzzing found no colour
mapping panic in 4.9M runs and no width mismatch in 3.4M. Not tested: Linux, and real Claude Code or Codex sessions.
