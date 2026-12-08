<div align="center">
  <img src="https://raw.githubusercontent.com/zzayne/theworld/main/docs/assets/icon.svg" width="84" height="84" alt="The World" />
  <h1>The World</h1>
  <p><strong>Stop time on runaway AI coding diffs.<br/>Review by change theme, trace real agent context, run targeted verification, and inspect every risk.</strong></p>

  <p>
    <img src="https://img.shields.io/badge/version-v0.1.0-171715?style=flat-square" alt="v0.1.0" />
    <img src="https://img.shields.io/badge/Go-1.24%2B-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.24+" />
    <img src="https://img.shields.io/badge/dependencies-zero-15803D?style=flat-square" alt="Zero Go Dependencies" />
    <img src="https://img.shields.io/badge/license-MIT-52524E?style=flat-square" alt="MIT License" />
  </p>

  <p><strong>English</strong> &nbsp;·&nbsp; <a href="https://github.com/zzayne/theworld/blob/main/README.zh-CN.md">简体中文</a></p>
</div>

---

When AI coding agents change twenty files in a few minutes, raw file-by-file diffs bury what actually matters. **The World** freezes a Git snapshot into **change themes** (grouped by ticket/PR, scope, or module), recovers real context from your local **Codex / Claude Code / Antigravity** sessions, runs **targeted per-theme tests**, and gives you an editorial light-mode workbench plus a slide-over **Guided Code Tour**—all in a single zero-dependency Go binary.

<p align="center">
  <img src="https://raw.githubusercontent.com/zzayne/theworld/main/docs/assets/workbench-en.png" alt="The World — Theme Dossier Workbench" width="100%" />
  <br/>
  <sub><strong>Editorial Theme Dossier Workbench</strong> — Fixed theme queue, requirement &amp; approach distillation, dual-engine local AI synthesis (Codex / Claude Code), and real per-theme test verification.</sub>
</p>

<p align="center">
  <img src="https://raw.githubusercontent.com/zzayne/theworld/main/docs/assets/guided-tour-en.png" alt="The World — Guided Code Tour Drawer" width="100%" />
  <br/>
  <sub><strong>Guided Code Tour Drawer</strong> — Slide-over code walkthrough with architectural layer tags, changed symbols, and unified diff inspection without losing your dossier context.</sub>
</p>

---

## Install & Run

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

---

## Quick Start

```sh
theworld ui --since today --open                # Local workbench (http://127.0.0.1:4173)
theworld freeze --since 7d --author me          # Rolling window report
theworld check --staged --fail-on high          # CI / pre-commit risk gate
theworld sessions --since today                 # Diagnose matched local agent sessions
theworld mcp install && theworld skill install  # Register MCP server & review skill
```

For full documentation, architecture, and Simplified Chinese docs, visit [github.com/zzayne/theworld](https://github.com/zzayne/theworld).

---

<p align="center">
  <a href="https://github.com/zzayne/theworld/blob/main/LICENSE">MIT License</a> &nbsp;·&nbsp; Built by <a href="https://github.com/zzayne">Zayne Zhang</a>
</p>
