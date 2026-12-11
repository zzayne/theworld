# @zzayne/theworld

The npm launcher for **The World**, a Skill + CLI that turns a Git change into a single-file, offline HTML walkthrough to pay down **Cognitive Debt**.

The page answers three questions without acting as a code-review gate: why the change was made, what the AI's core idea and causal reasoning were, and what was produced along with real verification evidence. Your coding agent gathers context (from your session, ticket MCPs, and memory/knowledge MCPs) and writes the narrative; this package simply runs the native `theworld` binary to `collect` Git facts and `render` the offline HTML.

Requires Node 18+ and Git. Run inside the repository you want to explain.

```sh
npx @zzayne/theworld skill install
npx @zzayne/theworld collect --since today
npx @zzayne/theworld render --since today --in guide.json --open
npx @zzayne/theworld sessions
```

The launcher downloads the matching native binary from GitHub Releases, verifies its SHA-256 against `checksums.txt`, and caches it under `~/.cache/theworld` by default. Download notices go to stderr. Use `THEWORLD_BIN` for an existing local binary or `THEWORLD_CACHE_DIR` to choose a cache root.

`collect` prints a compact JSON change snapshot. `render` writes one self-contained, zero-CDN HTML file and prints its path. With no `--in` guide, the page uses the offline analysis. With no `--out`, the file is written to the system temp directory so your repo stays clean.

[Full documentation](https://github.com/zzayne/theworld#readme) · [简体中文](https://github.com/zzayne/theworld/blob/main/README.zh-CN.md)
