# The World

**The World** turns a Git change set into a single-file, fully offline HTML walkthrough designed to pay down AI-era **Cognitive Debt**.

It is not a code review tool, and it is not an approval gate. A teammate who was not in the session (or future you a week later) opens one file and immediately understands three things:

1. **Why this changed** — the real trigger, user pain point, ticket, or spec behind the work.
2. **The AI's core thinking** — a one-sentence intuition, how the problem happens and how the fix cuts it off, design trade-offs, and a code tour ordered along that idea.
3. **What was produced, and whether it is reliable** — concrete deliverables, real checks that actually ran, and honest caveats. Unrun checks never appear as passed.

**Skill + CLI architecture:**
- **Coding Agent + Skill**: Collects Git facts via the CLI, then actively gathers real context from **the current session, Ticket/Issue MCPs, Memory/Knowledge MCPs, and local docs** (never just paraphrasing raw diffs) to write a compact `guide.json`.
- **`theworld` CLI**: Pure Go standard library with zero third-party runtime dependencies. It does only two jobs: `collect` Git & local session facts, and `render` `guide.json` plus hydrated unified diffs into one self-contained HTML file. No built-in web server, model, or ticket client, and no dirty files left in your repo.

[简体中文](README.zh-CN.md)

## How it works in 3 steps

1. Install the `theworld` CLI and its agent skill (supports Claude Code, Codex, Cursor, Antigravity, Grok, and more).
2. After finishing a change in your repo, ask your coding agent: **"Create a walkthrough of this change with theworld."**
3. The agent runs `collect` → gathers session / ticket / memory context → writes `guide.json` → runs `render --open`, opening the offline HTML walkthrough in your browser.

## Narrative & Explanation Standard

The walkthrough is **Explanation** in Diátaxis (making *why* clear), not a Reference catalog of functions and branches. The built-in skill enforces a direct, restrained engineering writing standard:

- **Stay on the main question.** The top `summary` (1–2 sentences) directly answers the title or bug with root cause + fix—no commit hashes, test-fixture counts, or secondary side effects stealing the lead.
- **One-sentence intuition (`plain_idea`).** Explain root cause + fix in 10 seconds the way you would to a teammate: keep common engineering terms (`timeout`, `idempotency`, `cache`), drop internal symbol names, and **never** hide the real cause behind an empty fairy-tale analogy.
- **Tight natural causality (`core_idea`).** 1–2 short paragraphs (60–100 English words / 80–140 Chinese characters): first the concrete engineering trigger, then the fix as **insertion point + handling rule + scope covered**. No textbook theory lectures, no rhetorical Q&A intros, no Caveman telegraph fragments; black-box system limits go in a brief parenthetical.
- **Native Before → After causal flow (`causal_flow`).** For bugs, refactors, or non-obvious mechanisms, the page draws before/after causal chains using pure HTML and inline SVG arrows—zero CDN, stacking vertically on narrow screens.
- **Proof of work.** `reliability` records only commands that were actually run or captured in session logs. Secondary observations and caveats belong in **03 · Outputs & reliability**; missing evidence stays missing.

`plain_idea` and `causal_flow` are optional. Older `guide.json` files continue to render cleanly.

## Offline Viewer Highlights

- **Single file, zero external assets**: Narrative, hydrated unified diffs, CSS, and JS are embedded in one HTML file—no backend, no CDN, shareable offline.
- **Adaptive sidebar navigation**: Single-theme walkthroughs display an **On this page** outline (jumping straight to the three pillars, code tour stops, and bottom reference blocks); multi-theme walkthroughs display a searchable theme list.
- **Worktree-aware header**: Resolves the real repository name even inside a `git worktree`, deduplicates branch/range metadata, formats timestamps in local time, and offers one-click copy and `ZH` / `EN` UI switching.
- **Distraction-free hierarchy**: The three core sections stay front and center; session turns tuck into a collapsed block at the end of section 02, while Git commits and the full file index (including unassigned files) tuck into collapsed blocks at the bottom.
- **Slide-out Unified Diff drawer**: Click any code stop to inspect its diff and changed symbols; navigate stops with arrow keys or `[` / `]`, and close with `Esc`.

## Install

Build from source with Go 1.24 or newer:

```sh
make build
./bin/theworld version
```

Or install via Go / run directly with npm:

```sh
go install github.com/zzayne/theworld/cmd/theworld@latest
npx @zzayne/theworld version
```

The npm launcher (Node 18+) downloads the matching platform binary from GitHub Releases, verifies its SHA-256 checksum, and caches it locally.

Install the agent skill:

```sh
theworld skill install                  # auto-detect all installed clients
theworld skill install --client codex
theworld skill install --client grok
theworld skill print                    # print the embedded SKILL.md
```

`--client` accepts `claude`, `codex`, `cursor`, `antigravity`, `grok`, `agents`, or `all` (default). Pass `--dry-run` to preview destination paths without writing. `all` probes each client's config directory (for example, Grok is detected via `~/.grok` and installed to `~/.grok/skills/theworld/SKILL.md`).

## Collect

`collect` prints a compact JSON snapshot without raw patch text, keeping agent context lean.

```sh
theworld collect
theworld collect --staged
theworld collect --since today --author me
theworld collect --since 7d
theworld collect --since 2026-12-01 --until 2026-12-08
theworld collect --base main --head HEAD
theworld collect --commit HEAD
theworld collect --commits 5
theworld collect --file api/webhook.go
theworld collect --with-diff
theworld collect --format markdown
theworld sessions
```

The payload includes repository info, range, files (layer, symbols, line counts), commits, API and SQL changes, detected ticket IDs, matched local session turns (Codex, Claude Code, Antigravity), test files, recorded run logs, and an offline theme skeleton. `--file` returns a single file with its diff; `--no-sessions` skips local session discovery.

## Render

`render` reads the same Git range and writes one self-contained HTML file. Pass the agent's `guide.json` via `--in`; without `--in`, the page renders directly from the offline skeleton.

```sh
theworld render --since today --in /tmp/guide.json --open
theworld render --commits 5 --out tour.html
theworld render --since today --out -
```

- No `--out`: writes `theworld-<repo>-<timestamp>.html` in the system temp directory and prints its absolute path (never polluting your working tree).
- `--out <path>`: writes to the chosen file and prints its absolute path.
- `--out -`: writes HTML to stdout (cannot be combined with `--open`).
- `--open`: opens the generated file in the default browser.
- `--lang zh` / `--lang en`: overrides UI language (defaults to the guide's `language`, then English).

On a clean working tree with no scope flags, `render` falls back to `today` and then to the last `20` commits so it never opens an empty page. Changed files not claimed by any theme remain in the bottom file index. When `outputs` or `reliability` are omitted, the page fills them from observed files, test paths, and recorded commands, stating clearly when none exist.

## Development

```sh
node --check internal/render/assets/viewer.js
make check
(cd npm && npm test)
```

`make check` runs `go test -race -count=1 ./...`, `go vet ./...`, and `go build -trimpath -o bin/theworld ./cmd/theworld`.

[MIT license](LICENSE)
