# @zzayne/theworld

The npm launcher for **The World**, a local AI change walkthrough. Explore changes by theme, read the matched session turns and follow the recommended files into their unified diffs.

Requires Node 18+ and Git. Run inside the repository you want to explore.

```sh
npx @zzayne/theworld ui --open
npx @zzayne/theworld tour --since today
npx @zzayne/theworld tour --staged --format json
npx @zzayne/theworld sessions --format json
```

The launcher downloads the matching native binary from GitHub Releases, verifies its SHA-256 against `checksums.txt` and caches it under `~/.cache/theworld` by default. Download notices go to stderr. Use `THEWORLD_BIN` for an existing local binary or `THEWORLD_CACHE_DIR` to choose a cache root.

The offline walkthrough works with Git and local agent sessions. In the workbench, choose Codex, Claude Code or an OpenAI-compatible API to generate optional narration. `freeze` is an alias for `tour`.

[Full documentation](https://github.com/zzayne/theworld#readme) · [简体中文](https://github.com/zzayne/theworld/blob/main/README.zh-CN.md)
