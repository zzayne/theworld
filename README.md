<div align="center">
  <img src="docs/assets/icon.svg" width="84" height="84" alt="The World" />
  <h1>The World</h1>
  <p><strong>Stop time on runaway AI coding diffs.<br/>Review by change theme, trace real agent context, run targeted verification, and inspect every risk.</strong></p>

  <p>
    <img src="https://img.shields.io/badge/version-v0.1.0-171715?style=flat-square" alt="v0.1.0" />
    <img src="https://img.shields.io/badge/Go-1.24%2B-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.24+" />
    <img src="https://img.shields.io/badge/dependencies-zero-15803D?style=flat-square" alt="Zero Go Dependencies" />
    <img src="https://img.shields.io/badge/license-MIT-52524E?style=flat-square" alt="MIT License" />
  </p>

  <p><strong>English</strong> &nbsp;·&nbsp; <a href="README.zh-CN.md">简体中文</a></p>
</div>

---

When AI coding agents change twenty files in a few minutes, raw file-by-file diffs bury what actually matters. **The World** freezes a Git snapshot into **change themes** (grouped by ticket/PR, scope, or module), recovers real context from your local **Codex / Claude Code / Antigravity** sessions, runs **targeted per-theme tests**, and gives you an editorial light-mode workbench plus a slide-over **Guided Code Tour**—all in a single zero-dependency Go binary.

<p align="center">
  <img src="docs/assets/workbench-en.png" alt="The World — Theme Dossier Workbench" width="100%" />
  <br/>
  <sub><strong>Editorial Theme Dossier Workbench</strong> — Fixed theme queue, requirement &amp; approach distillation, dual-engine local AI synthesis (Codex / Claude Code), and real per-theme test verification.</sub>
</p>

<p align="center">
  <img src="docs/assets/guided-tour-en.png" alt="The World — Guided Code Tour Drawer" width="100%" />
  <br/>
  <sub><strong>Guided Code Tour Drawer</strong> — Slide-over code walkthrough with architectural layer tags, changed symbols, and unified diff inspection without losing your dossier context.</sub>
</p>

---

## Why The World

- **Theme-First Editorial Dossier**: Groups commits by ticket/PR (`ENG-1042`, `#2048`), conventional scope, or module. Every theme surfaces four supervisor essentials: *Original Requirement*, *Change Approach*, *Verification Method & Result*, and *Key Code Walkthrough*.
- **Local Agent Session Recovery**: Automatically reads local read-only transcripts from **Codex** (`~/.codex/sessions`), **Claude Code** (`~/.claude/projects`), and **Antigravity** (`~/.gemini/antigravity/brain`)—including linked and archived Git worktrees—to recover why a change was made and which commands were already run.
- **Dual-Engine Local AI Synthesis**: Click **AI Distill** inside any theme to synthesize clean requirement/approach summaries and guided tour stops using your existing local **Codex** or **Claude Code** CLI login (or an optional OpenAI-compatible API). Never fabricates passing verification results.
- **Targeted Per-Theme Verification**: Automatically maps touched Go, Node, and Swift tests to the exact package and test functions (`go test -v ./pkg -run "^(TestA|TestB)$"`), runs them with one click, displays live pass/fail verdicts, and persists results under `.git/theworld/dossiers.json`.
- **Single Binary, Local-First, Zero Dependencies**: Pure Go standard library with embedded UI assets, strict CSP (`default-src 'self'`), zero external CDNs, and deterministic offline Git analysis by default.

---

## Install

### Zero-install via npx (Node 18+)

```sh
npx @zzayne/theworld ui --since today --open
npx @zzayne/theworld freeze --since today
```

The npm wrapper downloads the matching prebuilt binary from GitHub Releases, verifies its SHA-256 against `checksums.txt`, and caches it locally in `~/.cache/theworld`. Download notices go to `stderr` so `--format json` and `mcp` stdout remain clean.

### Go install (Go 1.24+)

```sh
go install github.com/zzayne/theworld/cmd/theworld@latest
theworld version
```

Or build locally from source:

```sh
git clone https://github.com/zzayne/theworld.git
cd theworld
make build
./bin/theworld version
```

---

## Quick Start

Run inside any Git repository you want to review:

```sh
# Open the local workbench for today's commits (default http://127.0.0.1:4173)
theworld ui --since today --open

# Review working tree changes (HEAD vs working tree, including untracked files)
theworld freeze

# Review commits in a rolling window or date range
theworld freeze --since yesterday
theworld freeze --since 7d --author me
theworld ui --since 2026-12-01 --until 2026-12-08

# CI / pre-commit risk gate on staged changes
theworld check --staged --fail-on high

# Inspect a specific commit, commit count, or revision range
theworld freeze --commit <hash>
theworld freeze --commits 5 --format json
theworld freeze --base main --head HEAD --format markdown

# Diagnose local agent session matching for the current repository
theworld sessions --format json
```

Dates use local time and include the entire end date. Supply a Git author pattern or use `me` for your configured Git email (falling back to your name). The workbench header lets you switch time windows, authors, or re-freeze in place.

### Risk Scoring & Exit Codes

The deterministic analyzer starts at **100** and deducts **35 / 18 / 8 / 2** points per `critical` / `high` / `medium` / `low` finding (floored at 0):

- Any `critical` finding or failed verification gate yields **`HOLD`** (failed gate caps score at 65).
- Other findings yield **`REVIEW_REQUIRED`**; zero findings yield **`CLEAR`**.
- Exit status: `0` clean, `1` execution error or failed gate, `2` finding reached `--fail-on` threshold.

---

## Local Agent Sessions & Privacy

By default, The World performs read-only matching against local agent transcripts on your machine to enrich each theme with its original prompt, edit summary, and executed test commands:

| Agent | Default Local Path |
| --- | --- |
| **Codex** | `$CODEX_HOME/sessions` when configured, otherwise `~/.codex/sessions` |
| **Claude Code** | `~/.claude/projects` |
| **Antigravity** | `~/.gemini/antigravity/brain/*/.system_generated/logs/transcript.jsonl` |

- Supports linked and archived Git worktrees via `git worktree list` and normalized `origin` remote URL matching.
- Strips system XML tags (`<system-reminder>`, etc.), redacts common API tokens/secrets, and avoids polluting summaries with trivial acknowledgments.
- Opt out anytime via `--no-sessions` or `THEWORLD_NO_SESSIONS=1`.
- Run `theworld sessions --format json` to inspect matches. Codex records with turn boundaries include a `turn_id` alongside the session ID. Each turn carries its own request, public assistant summary, changed files and checks. For Desktop command events, checks use the process exit code and working directory.

---

## Dual-Engine AI Synthesis

All deterministic analysis runs completely offline. When you want a clean executive distillation of a complex multi-commit theme:

1. **In the Workbench**: Pick **Codex** or **Claude Code** (auto-detected from your local CLI login) next to **AI Distill** and click to synthesize the selected theme's commits, top diff hunks, and matched local session evidence.
   - Override CLI paths via `THEWORLD_CODEX_BIN` or `THEWORLD_CLAUDE_BIN`.
   - Your engine choice is remembered in `localStorage`.
   - Synthesis results are cached locally, preserve your manual supervisor decisions, and never forge a `"passed"` verification verdict without real checks.
2. **Optional API Narrative (`theworld freeze --ai`)**: Posts metadata-only layer totals and finding summaries (no paths, diffs, or logs) to an OpenAI-compatible endpoint configured with `THEWORLD_AI_URL`, `THEWORLD_AI_MODEL`, and `THEWORLD_AI_KEY` (falls back to `OPENAI_API_KEY`).

---

## Verification & Project Policy

- **Targeted Per-Theme Verification**: Inside any theme dossier, click **Run Theme Tests** (`POST /api/themes/verify`) to execute only the tests touched by that theme (Go, Node, Swift) and persist the output in `.git/theworld/dossiers.json`.
- **Repository-Wide Gates**: Run `theworld freeze --run-gates` or configure `.theworld.json` via `theworld init`:

```json
{
  "gates": [
    { "name": "Go vet", "command": ["go", "vet", "./..."] },
    { "name": "Go test", "command": ["go", "test", "-race", "./..."] }
  ],
  "ignore_paths": ["vendor/", "dist/"],
  "max_files": 15,
  "max_lines": 600
}
```

Commands execute directly without a shell, enforce a 2-minute timeout per gate, and retain the last 8 KiB of combined output.

---

## Agent Integration (MCP + Skill)

Install the MCP server and review skill for Claude Code, Codex, Cursor, or Antigravity in two commands:

```sh
theworld mcp install
theworld skill install
```

Use `--dry-run` to preview changes, `--client claude|codex|cursor|antigravity` to target a specific client, or `theworld skill print` to inspect the embedded skill instructions.

The stdio server entrypoint is `theworld mcp` (alias `theworld mcp serve`), exposing five tools:

| Tool | Purpose |
| --- | --- |
| `theworld_freeze` | Freeze working tree, staged changes, commit window (`since`/`until`/`author`), or revision range (`base`/`head`/`commit`/`commits`) as Markdown or JSON. |
| `theworld_record_dossier` | Record a theme's requirement, approach, verification method, actual result, and status into `.git/theworld/dossiers.json`. |
| `theworld_file_diff` | Inspect a single file's unified diff, architectural layer, symbol deltas, and supervisor questions. |
| `theworld_run_gates` | Run repository verification gates on the target checkout and return structured JSON results. |
| `theworld_init` | Generate a starter `.theworld.json` policy with auto-detected verification gates. |

---

## Architecture & Development

| Package | Responsibility |
| --- | --- |
| `cmd/theworld` | CLI entrypoint, flags, report formatters, and exit codes |
| `internal/gitdiff` | Git snapshots, NUL-delimited file stats, unified hunks, symbol & route/schema deltas |
| `internal/analyzer` | Architectural layer matrix, reading order, theme grouping, risk rules, and scoring |
| `internal/sessions` | Read-only local transcript collectors for Codex, Claude Code, and Antigravity |
| `internal/dossier` | Persistent per-theme dossiers stored under Git common dir (`theworld/dossiers.json`) |
| `internal/gates` | Per-theme test target discovery, repo gate detection, and bounded execution |
| `internal/ai` | Local CLI (`codex` / `claude`) theme synthesis and optional metadata-only API brief |
| `internal/ui` | Embedded editorial workbench assets and loopback HTTP API |
| `internal/mcp` | Stdio MCP server and tool handlers |
| `internal/integrate` | Multi-client MCP & Skill installers |
| `internal/policy` | `.theworld.json` loading, ignore patterns, and thresholds |

Run the full validation suite:

```sh
make check
(cd npm && npm test)
```

---

<p align="center">
  <a href="LICENSE">MIT License</a> &nbsp;·&nbsp; Built by <a href="https://github.com/zzayne">Zayne Zhang</a>
</p>
