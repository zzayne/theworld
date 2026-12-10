# The World

**AI Change Walkthrough** helps you read a set of AI-generated changes in the order that explains them. Pick a ticket, pull request, module or working-tree theme. Read what the user asked for, how the agent approached it, then follow the changed interfaces, symbols and files into the source diff.

[简体中文](README.zh-CN.md)

## Start a walkthrough

From this checkout, build with Go 1.24 or newer and open the embedded local workbench.

```sh
make build
./bin/theworld ui --open
```

For a released version, use `go install github.com/zzayne/theworld/cmd/theworld@latest` or run `npx @zzayne/theworld ui --open` with Node 18+. The npm launcher downloads the platform binary, checks its SHA-256 and caches it locally.

Run the CLI inside the repository you want to explore.

```sh
theworld tour                                   # Working tree, including untracked files
theworld tour --staged --format markdown         # Index
theworld ui --since today --open                 # Today's themes
theworld tour --since 7d --author me              # Your commits over the last week
theworld tour --since 2026-12-01 --until 2026-12-08
theworld tour --commit HEAD --format json
theworld tour --commits 5
theworld tour --base main --head HEAD
theworld sessions --format json
```

`freeze` is an alias for `tour`. The default workbench address is `http://127.0.0.1:4173`. Use `--port` to change it. On a clean checkout, opening the UI without a scope shows recent commits.

## Read a theme

![Example walkthrough for a change to preview cards](docs/assets/workbench-en.png)

- **Context & input** shows the original request when available. The source label identifies a session, commit, saved note or inference.
- **Reasoning & approach** collects the agent's recorded explanation and key points. API and SQL declarations link to the files that changed them. You can edit the input and approach inline.
- **Outputs & guided tour** gives up to six reading stops in the offline guide. Start with the interface or data model, continue into implementation and UI, then explore configuration, tests and documentation. Open any stop to see its role, changed symbols and unified diff. Use the arrow keys or `[` and `]` to move between stops and Escape to close.
- **AI turn timeline** presents up to six relevant turns in chronological order. Each turn has its own input, summary, files and available command output. File chips open the recorded commit diff when Git has it, with the selected scope as a fallback. The Git index and command history are expandable at the end.

![Source diff for the first preview-card reading stop](docs/assets/guided-tour-en.png)

## Local context and optional narration

Git analysis and transcript matching work offline. The collectors read Codex sessions under `$CODEX_HOME/sessions` (default `~/.codex/sessions`), Claude Code under `~/.claude/projects`, and Antigravity under `~/.gemini/antigravity/brain`. Matching uses repository and worktree identity, commit hashes, ticket references, file overlap and timestamps. Use `--no-sessions` for a Git-only walkthrough or set `THEWORLD_NO_SESSIONS=1`.

Select **Codex**, **Claude Code** or **API** under **AI narration** and choose **Generate guide**. The selected engine receives the theme, matched turns and excerpts from up to six changed files. It writes an editable title, input, approach and reading stops. Notes are cached in the Git common directory at `theworld/dossiers.json` (normally `.git/theworld/dossiers.json`) and shared across linked worktrees.

The local CLI engines use your existing login. Set `THEWORLD_CODEX_BIN` or `THEWORLD_CLAUDE_BIN` for a custom executable. For an OpenAI-compatible endpoint, configure `THEWORLD_AI_URL`, `THEWORLD_AI_MODEL` and, if required, `THEWORLD_AI_KEY` or `OPENAI_API_KEY`. The separate `theworld tour --ai` option requests a short architectural brief using aggregate layer and change counts.

## External ticket context via MCP

Open **External MCP** in the workbench to add a connector. Choose **Discover tools**, select your tracker's lookup tool, then use **Test lookup** with a known ticket ID before saving. The workbench fetches missing tickets in the background when you open a matching theme. The Markdown export and AI narration use the attached context.

You can also edit `~/.config/theworld/connectors.json` directly. Replace the endpoint and tool name with those of your MCP server, and set `TRACKER_TOKEN` in the environment that launches The World.

```json
{
  "connectors": [{
    "id": "tracker",
    "name": "Issue tracker",
    "enabled": true,
    "transport": "http",
    "url": "https://tracker.example.com/mcp",
    "headers": { "Authorization": "Bearer ${TRACKER_TOKEN}" },
    "tool": "get_issue",
    "arguments": { "key": "{{ticket}}" }
  }]
}
```

`{{ticket}}` expands to the detected ID, such as `ENG-42`. Set `ticket_pattern` to match another ID format. A connector in `<git-common-dir>/theworld/connectors.json` overrides the global connector with the same ID.

```sh
theworld connectors list
theworld connectors discover tracker
theworld connectors test tracker ENG-42
theworld tour --fetch-tickets --format json
```

`tour`, `freeze` and `ui` accept `--fetch-tickets` to fetch uncached tickets for the selected scope. Subsequent walkthroughs reuse `<git-common-dir>/theworld/tickets.json`. Choose **Refresh tickets** on a theme to update its cached context.

## Agent integration

```sh
theworld mcp install --client codex
theworld skill install --client codex
theworld skill print
```

Use `--dry-run` to preview installation. Omit `--client` to install for detected clients. Start the stdio server with `theworld mcp`.

| MCP tool | Result |
| --- | --- |
| `theworld_tour` | Walkthrough in Markdown or JSON for a working tree, index, commit or range |
| `theworld_record_guide` | Saved theme notes with requirement, approach, bullets, reading stops, files and commits |
| `theworld_file_diff` | One file's unified diff, layer, changed symbols and API/SQL declarations |

Pass the repository path as `dir` and reuse the tour scope when requesting a file. The bundled skill describes how to connect each stop to the prompt and recorded approach.

## Development

```sh
make check
(cd npm && npm test)
```

[MIT license](LICENSE)
