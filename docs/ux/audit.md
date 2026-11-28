# Canopy UX audit and council log

Captures are real: the TUI runs in a private tmux server against a placeholder repo (`/tmp/project`-style demo,
branches `feat/retry-backoff`, `fix/login-timeout`, `feat/dark-mode`, `chore/deps`) with a fake agent script that
produces each state. `tmux capture-pane -e -N` → `.ans` → PNG with freeze. Round N captures live in
`docs/ux/captures/round-N/` on the working machine only: `docs/` is gitignored and CONTRIBUTING.md asks for
screenshots in the PR description rather than the repo, so they aren't committed.

## Round 0: baseline audit (main @ 644c911)

Captures: `docs/ux/captures/round-0/` (01 dashboard, 01b waiting output, 02 help, 03 diff, 04 new worktree,
05 agent picker, 06 80×24, 07 60×18, 08 light, 09 NO_COLOR, 10 empty repo, 11–12 first run).

### Findings

**Layout and resize**
- At 120 columns the status bar (10 key hints + counts) wraps to two lines, so the view is taller than the
  terminal and the **top border of both panels scrolls off** (01, 06). At 80×24 it wraps into three fragments.
- At 60×18 the fixed 38-column list leaves a ~20-column output pane; nothing adapts to small sizes.
- The diff view also loses its top border.

**Visual hierarchy**
- Each worktree row repeats the branch name (`feat/x` then `main ← feat/x`), and the state word sits on a third
  line: three lines per row, so only 5–6 agents fit in a 34-row terminal.
- Panel titles start with two odd leading spaces (`"  worktrees"`); there's no app identity in the main view.
- Output panel content touches the left border (no padding).
- The selected row's icon colour switches to the accent colour, so an error row loses its red when selected (01).

**Colour and themes**
- Colours are named by hue (`Green`, `Yellow`, `Purple`) not role; welcome/setup use a separate hard-coded
  "forest" palette that no theme controls.
- Only four themes; no Tokyo Night/Gruvbox; theme can't be changed at runtime.
- `NO_COLOR=1`: Lip Gloss drops colour, but the selected row then has no visible focus apart from the `┃` rail; key
  hints lose their chips (09).
- Light theme: OK contrast, but the "light" name doesn't say which palette it is.

**Commands and discoverability**
- Keys are hard-coded string switches in five places (handler, status bar, help overlay, `--help`, README). They
  have drifted: the overlay's main section doesn't mention `e`; `--help` doesn't mention `u`, `tab`, `J/K`.
- No command palette; no way to discover actions that aren't in the (overflowing) status bar.
- The footer is the same in every state; it advertises `i` (send input) even when the agent isn't waiting, then
  silently does nothing on press.
- Keys that don't apply give no feedback (`i` on a non-waiting agent, `a` without a session says something, `x`
  on an idle agent says "killing…").

**Guide and empty states**
- `?` is a flat key list, no explanation of the core loop or what the state icons mean.
- Empty states are terse: "no output yet — press r to run agent" (also shown for a **done/error** agent whose pane
  was never polled after reconnect: 01, chore/deps shows nothing although its pane has output).
- First run prints the logo to stdout and then shows the same logo again inside the wizard; the wizard says
  "step 1 / 3" but has two input steps; the agent description wraps mid-sentence ("for\nother").
- Errors are a yellow `error: …` string in the status bar right side, easily lost and never cleared.

**Editor handoff**
- Only reachable from the diff view; no "open this worktree in my editor". `$VISUAL` ignored; no config override;
  a missing editor yields a raw `exec: "nvim": executable file not found` error.

**Accessibility**
- Fully keyboard-driven already. No reduced-motion option (no animation exists yet, so low risk). States carry an
  icon + word (good), but the unread badge `●` is the same glyph as "running" and only differs by colour.

### Council round 0

Scores per round are summarised under each round and in the table at the end.

#### Round 0 scores

| Member | Score | Top blockers |
|---|---|---|
| Claude (claude-opus-5-5) | 5/10 | footer wraps and clips the top border; overlays blank the app and help overflows; keys hand-written in 5 places and drifted; selection hides state colour, unread `●` = running `●`; contrast failures (nord/catppuccin muted, light hierarchy) and no Canopy palette; no small-screen layout; `> >` prompt and setup wrap/step-count bugs; errors opaque, editor diff-only |
| Gemini (gemini-4-neon) | 4.5/10 | same footer overflow + fixed 38-col list; no keyboard output scrolling, no "next waiting" jump, silent no-op keys; no palette, keymap drift, gaps in footer chips; a11y: selection overrides state colours, diff focus colour-only, NO_COLOR keycaps vanish, muted contrast, no reduce_motion; editor diff-only, ignores `$VISUAL`/config, no tmux modes; theme identity split from setup, no runtime switching; onboarding bugs and status-blind empty states; `> >`, misaligned selection, stuck status messages |

Both agree on: one-line footer + exact frame height, single keymap feeding footer/help/palette/`--help`, keep state
colour on selection and distinct unread glyph, Canopy-branded palettes with tested contrast, responsive left
panel, status-aware empty/error states, editor from the dashboard with `$VISUAL`/config resolution, and fixing
the setup wizard defects.

## Round 1 (build 1: themes, palette, guide, editor handoff, layout)

Captures: `docs/ux/captures/round-1/` (28 screens).

| Member | Score | Top blockers |
|---|---|---|
| Claude | 7/10 | theme `Bg` never painted, so light themes on dark terminals (and vice versa) are unreadable; toasts push `ctrl+p`/`?` out of the footer and the waiting toast goes stale; `Subtle` used for real text (~2.7:1); palette: disabled rows colour-only, >10 rows hidden, Stop offered for exited agents; `$NVIM` `:close` fails in a single window; no output below 60 cols; guide overflows 120×34; `n` during the delete countdown silently undoes |
| Gemini | 7.5/10 | same `Bg`/light-theme legibility; same stale toast/footer priority; same `Subtle` contrast; NO_COLOR loses keycap/backdrop/picker cues; dead hints (`ctrl+p` in guide, `a` in reply card), `i` reason ignores state, diff palette unscoped; adaptive output leaves faint text washed out on light; single pane hides output; Helix needs `FILE:LINE`, `View()` calls `LookPath` |

**Steer from Isac after round 1:** high-end means *less*: cut on-screen text, 3–5 footer keys, one focal point,
fewer borders, one accent, compact symbols instead of sentences, one-screen onboarding, progressive disclosure.
From round 2 both members score **clarity / visual noise / cognitive load** explicitly and penalise clutter.

## Round 2 (build 2: declutter per Isac's steer, painted theme background, round-1 blockers)

Captures: `docs/ux/captures/round-2/`. From this round the PNGs are rendered from the `.ans` through a normaliser
that resolves tmux's carried-over SGR state (earlier PNGs were re-rendered the same way for a fair comparison).

| Member | Score | Clarity | Top blockers |
|---|---|---|---|
| Claude | 8/10 | 8/10 | one waiting event shown four times (count, ▲, `new`, toast); empty states repeat the footer and mix "run"/"start"; output title repeats the selected row, ragged right edge, raw `status 1`; delete countdown shown twice; guide still scrolls one line at 120×34 and repeats itself; diff shows git plumbing and `?`; palette padded with 6 `Theme:` rows, cursor on placeholder; info toasts brighter than the selection |
| Gemini | 8/10 | 8/10 | divider runs into the footer, header/title insets off by one; countdown hides quit/`D` warnings; guide overflow and `D done` wording; `paintTheme` misses compound SGR resets, placeholders still `Subtle`; reply card clips the question, input cards lack key hints; diff focus colour-only, rail stays lit; palette theme duplicates, no `↑` cue, blank rows; `FirstRun` toast never expires, stale CHANGELOG line |

## Round 3 (build 3: one signal per event, quiet empty states and diff, guide fits one screen)

Captures: `docs/ux/captures/round-3/` (now `capture-pane -e -N`, so background-only cells survive).

| Member | Score | Clarity | Top blockers |
|---|---|---|---|
| Claude | 8.5/10 | 8.5/10 | hunk header shares the accent/added green; output title repeats the selected row (two-pane) yet lacks state where it's the only context (single pane); `exit 1` reads as a header subtitle; wrong-key messages repeat footer keys; reply card repeats the pane behind it; `w waiting` reads as a state; `y delete` coloured as safe; `▲` reused for "not on PATH" |
| Gemini | 8.5/10 | 8.5/10 | no gap under the header, right inset off by one; patch title double-indented; compound SGR (`0;32`) restore overwrites the agent's own colour; diff palette shows `q` for Quit though `q` closes the diff; reply card glues earlier tool output to the prompt; countdown hides info messages; single-pane output has no state; pickers lack the full-width selection bar |

## Round 4 (build 4: shared baseline, quieter messages, SGR/palette fixes)

Captures: `docs/ux/captures/round-4/`.

| Member | Score | Clarity | Top blockers |
|---|---|---|---|
| Claude | 8.5/10 | 9/10 | delete countdown: footer still offers actions for the row being deleted, undo hint hidden by any toast, the delete closes open views, stale timers; theme picker cuts output text mid-word; accent = success green on keycaps, rail, `✓` and `+`; agent output keeps raw ANSI on dark themes; empty states float and move; guide still dense; header counts repeat the list; setup's `not on PATH` went grey |
| Gemini | 8.5/10 | 9/10 | `↓ N more` clipped on even-height terminals; guide columns 22 vs 14 lines; `▸` touches the divider, right labels double-padded; overlays from the diff switch the footer to dashboard keys, diff keys bypass the command table and ignore `u`; delete card keys skip `key()` under NO_COLOR; exit code gone in two-pane; single-pane output has no right margin and scroll hint leaks to the list |

## Round 5 (build 5, final: safe delete countdown, diff keys via the command table, quieter colour)

Captures: `docs/ux/captures/round-5/` (as reviewed) and `docs/ux/captures/final/` (after the post-review fixes).

| Member | Score | Clarity | Top blockers |
|---|---|---|---|
| Claude | 8.5/10 | 9/10 | **regression:** `…` down the diff's right edge; agent green mapped to the accent, two greens for "done"; guide still the densest screen; labels differ across footer/palette/guide; pending delete shown twice when the cursor is elsewhere; `exit 1` red after a red error line |
| Gemini | 8.5/10 | 8.5/10 | same diff `…` regression; theme switch from the diff left the patch in the old colours; countdown/undo hidden in the diff view and narrow output, actions still ran on the deleting row; ANSI green → accent; Gruvbox selection faint; setup cursor blinks |

### Fixed after round 5 (bugs and regressions only, not re-scored)

- Diff `…` column: the patch viewport is sized to its content width and lines are cut once, before rendering
  (`TestDiffPatchHasNoEllipsisColumn`).
- Changing theme from the diff view recolours the patch (`TestThemeChangeRecoloursOpenDiff`).
- Pending delete: the undo hint shows in every view, the countdown shows where its row can't be seen, and
  actions on the row being deleted are refused (`TestActionsOnTheDeletingRowAreBlocked`).
- Adaptive output maps basic ANSI hues to roles (green → success, magenta/blue/cyan → info) so the accent stays
  Canopy's own; `exit N` after a crash is muted and shown once.
- `i` on a finished agent says "finished", not "agent exited"; the setup cursor is steady; empty diffs drop `+0 −0`.

## Council summary

| Round | Claude | Gemini | Key fixes in the build before it |
|---|---|---|---|
| 0 (baseline) | 5 | 4.5 | — |
| 1 | 7 | 7.5 | semantic themes (6, contrast-tested), single keymap, fuzzy palette, `?` guide, editor resolution + tmux modes + `o`, exact-size layout, toasts |
| 2 | 8 (clarity 8) | 8 (clarity 8) | Isac's declutter steer: no boxes, one-line rows, symbol status, 2–4 key footer, one-screen setup; theme background painted; `Subtle` off text; NO_COLOR bold keys |
| 3 | 8.5 (8.5) | 8.5 (8.5) | one signal per event (no `new` badge, toast only off-screen), quiet empty states, git plumbing hidden in diffs, guide fits 120×34, compound SGR handling, card key hints |
| 4 | 8.5 (9) | 8.5 (9) | shared baseline (no output title side by side), `▸` focus, muted hunks, short reasons, `G live`, full-width pickers, red `y` |
| 5 | 8.5 (9) | 8.5 (8.5) | delete countdown with ids and no mode reset, diff keys via the command table, neutral keycaps, Success off the accent, adaptive output by default, list overflow cue |

Final: both members at 8.5 overall after the 5-round cap; clarity 9 / 8.5.

## Remaining blockers (why it's 8.5, not 9)

- **Guide density** (both): about 30 key rows in two columns. Trimming means deciding which keys are documented
  only in the palette, which changes the "every key is in the guide" test; left for Isac to decide.
- **One label per action** (Claude): footer says `rerun`, palette "Run agent", guide `run`. Needs a short-label
  field on each key binding; small, but it touches every surface, so it's deferred to its own PR.
- **Gruvbox selection contrast** (Gemini): a lighter `SelBg` drops Gruvbox's red and aqua below 4.5:1 on the
  selected row, so the selection stays subtle there rather than failing the contrast test.
- Single-pane output can start on an orphaned continuation line; the new-worktree card is wider than its input.

## Deferred or declined ideas (logged, not built)

- **Animated transitions** (declined): Bubble Tea redraws whole frames; fades or slides would cost frames for
  little gain and fight `reduce_motion`. Motion is limited to the busy spinner.
- **Auto light/dark detection** (deferred): querying the terminal background (OSC 11) can stall inside tmux;
  painting the theme's background makes the mismatch moot.
- **teatest-based tests** (declined): it's a new dependency; golden files from `View()` cover the same ground.
- **Per-agent "last activity" timestamps, rename worktree, filter in the list** (deferred: new features, out of scope).
- **Diff view single-pane mode below 60 columns** (deferred).
- **Mouse in overlays** (deferred).

---

# Part 2 (CANOPY-4b): structure and UX

Isac's review of PR #45: it looks and feels better and the colours are mostly fixed, but structure and UX
didn't improve much. These rounds rethink the key parts with real variations and add a **structure/UX**
score next to overall and clarity.

## Round 6: variations, council picks, shipped design scored

Variations (real captures, 120×34, 7 worktrees, one part changed at a time): `docs/ux/captures/round-6/variants/`.

| Part | A (shipped) | B | C |
|---|---|---|---|
| Worktree list | flat, blank line between rows | grouped under "Needs you / Failed / Running / Idle / Finished" | compact rows, selected row expands with a meta line |
| Attention | ▲ in place, `w` | waiting rows pinned to the top | waiting rows show the question |
| Header | brand, counts on overflow | none | "▲ 2 need you  w" |
| Footer | 2–4 context keys + `? help` | plus a mode tag | primary key only |
| Output context | no title side by side | title strip (branch, state, base, agent) | — |
| Focus / split | list always focused, ~30/70 | ~24% list, `tab` focuses output | output focus collapses the list to a rail |
| Diff | separate full screen | inline in the output pane, list stays | unified full-screen stream |
| Create | centred two-step card | one-line footer prompt | auto-start the agent after create |
| Labels | ad-hoc footer words, verbose palette | terse one word (a) | explicit two words (b) |
| Guide | full | trimmed, palette for the rest | 10 essentials |
| Gruvbox selection | #32302f | bg1 #3c3836 | #45403d |

Scores for the shipped design: **Claude 8 · clarity 8.5 · structure/UX 7**, **Gemini 7 · clarity 8 · structure/UX 6**.

| Part | Claude | Gemini | Chosen | Why (tie-break: what removes more) |
|---|---|---|---|---|
| List | C compact (meta line trimmed) — grouped is clutter, groups make rows jump | B grouped — C's expanding row jitters | **compact flat rows, stable order, no second line** | both want density; Claude's "rows must not move" and Gemini's "no jitter" both rule out grouping and expansion |
| Attention | A — pinned is harmful (rows move under the cursor) | B via grouping | **A + header count** | stability wins; triage comes from the header and `w` |
| Header | C, terse "▲ 2  w" | C only when a waiting row is hidden | **"▲ 2  w" only when a waiting agent isn't visible** | one signal per event (round 3 rule) |
| Footer | A | A | **A** | agreed; B and C harmful |
| Output context | A, strip only in single pane | A | **A** (single pane keeps its title) | agreed |
| Focus / split | A modeless + narrower list | B toggle + narrower list | **modeless, ~25% list** | both want the narrower list; Claude: a focus mode the loop doesn't need |
| Diff | B inline | B inline | **B inline**, file list capped, `D` offered | agreed |
| Create | B + C | B + C, one step | **one-step footer prompt, auto-start** | agreed |
| Labels | a, "next waiting" | a, contextual ⏎ | **a, with ⏎ attach/run, aliases for search** | agreed |
| Guide | C fixed | B (C harmful) | **B trimmed, fixed** | B carries the fixes both asked for |
| Gruvbox | b | a | **#403a36 between them** (info #8ec5b0, error #ff8a75) | visible step, warmth kept, ≥ 4.5:1 |

Structural blockers both raised beyond the variants: **reply** should be the same inline footer prompt as
create (the card hides the question it answers); **delete** double-gates a reversible action (modal + undo),
so drop the modal and keep the 5 s undo; clean-up should be reachable from review (`D` in the diff).
Deferred: an initial task prompt on create, per-row change counts (needs a git call per worktree).

## Round 7 (round-6 winners built)

Captures: `docs/ux/captures/round-7/`.

| Member | Overall | Clarity | Structure/UX | Top blockers |
|---|---|---|---|---|
| Claude | 8 | 8.5 | 7.5 | `D` advertised in the diff but ignored; diff silently drops core-loop keys (`i`, `⏎`, `w`); ⏎/`r`/`a` teach two actions three ways and ⏎ attaches to dead panes; `w` shown where useless, hidden where useful; numbered permission menus need `i` + typing; delete kills a running agent without saying so; list truncates branches that fit; guide repeats its flow line and doesn't teach the new diff |
| Gemini | 8 | 8.5 | 8 | same `D` bug plus countdown/undo visibility in diff and scrolled lists; mouse hit-testing still assumes 2-line rows and is off in the diff; profile run commands use the wrong availability; empty diff offers `e`, header repeats the branch; guide promises keys the palette doesn't have; header badge in single-pane output and duplicated `w`; prompt copy "tab from main" reads backwards, label not truncated; branch truncation |

## Round 8 (round-7 blockers fixed; last round of part 2)

Captures: `docs/ux/captures/round-8/` (as reviewed) and `docs/ux/captures/final/` (after the fixes below).

| Member | Overall | Clarity | Structure/UX | Top blockers |
|---|---|---|---|---|
| Claude | 8.5 | 9 | 8 | `1–9` answers a question you can't see (narrow list, diff); clean-up is one delete at a time; the countdown cuts the name; header counts all waiting, not the hidden ones; `o` and `e` are two editor keys; "start the next task" stops at a blank agent; `main` leads with ⏎ run |
| Gemini | 8.5 | 8.5 | 8.5 | `esc` closes the diff instead of undoing a delete, unbound keys close the diff; narrow footer drops `tab output`; `1–9` skips the delete lock and gives no feedback; prompt input capped at 32 cells; countdown cuts the name; finished rows lead with ⏎ run |

### Fixed after round 8 (bugs and loop friction both named; not re-scored)

- In the diff, `u`/`esc` undo a pending delete first; keys with no meaning keep the diff open; `1–9` closes the
  diff to show the question instead of answering blind.
- `1–9` respects the pending-delete lock, confirms with "sent 2", and in a narrow list first switches to the
  output so the question is visible; the narrow footer leads with `tab output`.
- The header counts only waiting agents that are out of view (`▲ 1  w`).
- The list reserves room for the countdown, so a deleting row keeps its full name.
- Footer: finished rows lead with `d diff`, `main` leads with `n new`; no duplicated `u undo`.
- Found while capturing (neither member flagged it): since the list is sized to the longest branch, the output
  viewport kept its startup width and every output line ended in `…` (visible in round-8 captures). The panes
  are now resized whenever the list changes (`TestOutputFitsAfterTheListGrows`).

## Council summary, part 2

| Round | Claude (overall · clarity · structure) | Gemini (overall · clarity · structure) | What the round did |
|---|---|---|---|
| 6 | 8 · 8.5 · 7 | 7 · 8 · 6 | scored the shipped design; picked one variation per part |
| 7 | 8 · 8.5 · 7.5 | 8 · 8.5 · 8 | built the winners: compact stable list, diff in the output pane, footer prompts, one-step create + auto-start, delete without confirm, one label per action, trimmed guide, Gruvbox |
| 8 | 8.5 · 9 · 8 | 8.5 · 8.5 · 8.5 | `1–9` answers, `D` from review, ⏎ attach-or-run, mouse fixes, list sized to branches, guide teaches the diff |

9/10 overall wasn't reached within the 3-round cap. What still stands (deferred, each is a feature or a
behaviour decision for Isac rather than a fix):

- **A task with the new worktree** (both, rounds 6–8): `n feat/x` starts an agent with no instructions; typing the
  task in the same prompt and sending it as the first message would close the loop. Needs a decision on how to
  hand a prompt to different agents (CLI argument vs. keystrokes after start).
- **Batch clean-up** (Claude): a second `D` during a countdown is refused; committing the pending delete and
  starting the next would make clearing several finished worktrees faster, at the cost of a shorter undo.
- **One editor key** (Claude): `o` (worktree) and `e` (file at change) could merge into `o` in the diff.
- **Per-row change counts** (Gemini, round 6): `+N −M` on rows needs a git call per worktree.
- The placeholder agent's shell echo (`sh-3.2$ exec …`) shows in captures; Claude Code and Codex clear the
  screen, so real agents don't show it. Canopy could start the agent without a shell later.
