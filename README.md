# The World

[简体中文](README.zh-CN.md) · [Install](#install) · [Collect](#collect) · [Render](#render)

**The World** turns a Git change into a single offline HTML walkthrough. It helps teams pay down **cognitive debt** after an AI coding session. Anyone can see why the change was needed, follow the implementation, and check what was tested.

## A walkthrough in three screenshots

**Why did two cards show the same photo?** In the `card-gallery` demo, uploading an ocean photo also changed the preview on the Forest card. The diagram follows the same request before and after the fix.

![The World walkthrough showing how the Forest card went from displaying the latest upload to fetching its own image by ID](docs/assets/workbench-en.png)

<details>
<summary><strong>Follow the fix in the Git diff</strong></summary>

Select **View code** under **Before** to find the removed `Latest()` call. Open the same stop under **After** to highlight the new `ByID(id)` lookup and 404 branch. **View test** jumps straight to the regression test.

![Diff drawer showing the card ID lookup and the new 404 response for an unknown ID](docs/assets/guided-tour-en.png)

</details>

<details>
<summary><strong>Check the test results and see what remains untested</strong></summary>

Two cases failed before the fix. All three passed afterward. The tests checked HTTP redirects and the 404 response. Loading the actual images in a browser remains untested.

![Outputs and reliability section listing the changed files, passing go test and go vet commands, and the limits of the HTTP tests](docs/assets/verification-en.png)

</details>

## How it works in 3 steps

1. [Install the CLI and skill](#install) for your coding agent.
2. After making a change, ask your agent **“Create a walkthrough of this change with theworld.”**
3. Open the resulting HTML file in your browser or send it to a teammate. The file includes the explanation, diffs, and recorded checks.

The **skill** helps your agent gather context from the session, tickets, and project docs and write a compact `guide.json`. The **CLI** uses only the Go standard library to collect Git and local session facts and render the walkthrough. It runs without a server, model, or ticket client of its own. Code review and approval stay with your team.

## Link a diagram to the code

Give a tour stop a unique `id` within its theme. Set a diagram step's `stop_id` to that ID. This excerpt from a `guide.json` theme links both sides of the fix to the same function.

```json
{
  "causal_flow": {
    "before": [{"label": "Fetch latest upload", "kind": "issue", "stop_id": "lookup"}],
    "after": [{"label": "Look up the card by ID", "kind": "fix", "stop_id": "lookup"}]
  },
  "tour_stops": [
    {"id": "lookup", "title": "Find the card preview", "file": "api/preview.go", "symbol": "Preview"}
  ]
}
```

You can reorder stops without breaking links. The viewer uses `symbol` to locate the change. If it finds no unique match, it shows the full diff with a note. Missing or duplicate references and files without a readable patch produce a CLI warning and leave the step as plain text. Both fields are optional. Older guides still work.

## Reading a walkthrough

- **Navigate.** Use the outline for one theme. For multiple themes, press `/` to search by theme, ticket, file, or symbol. The sidebar starts collapsed on narrow screens. Toggle it from the top left.
- **Inspect code.** Move between stops with the arrow keys or `[` and `]`. Press `Esc` to close the diff. The full file index also includes unassigned changes.
- **Check the evidence.** Outputs & reliability lists changed files, recorded checks, and gaps in coverage. Expand session history or Git commits when you need more context.

When writing a guide, use `summary` for the cause and fix, `plain_idea` for a one-sentence explanation, and `core_idea` for the mechanism and its scope. Reserve `reliability` for actual checks and known limitations. See the [theworld skill](skills/theworld/SKILL.md) for a complete `guide.json` example.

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

The payload includes the range, files, symbols, line counts, commits, API and SQL changes, ticket IDs, test files, and a draft for each theme.

- Keep the same range when inspecting one file, for example `theworld collect --commits 5 --file README.md`. The patch and layer counts cover only that file.
- `--author me` matches the exact email in your Git config, falling back to your name. If a single endpoint diff cannot represent the selected commits, the range says `per-commit changes` and line counts accumulate across commits.
- The CLI looks for local Codex, Claude Code, and Antigravity sessions. A file match alone requires a session within 24 hours of a commit, or within 24 hours of the current time for working tree changes. Add `--no-sessions` to both `collect` and `render` to skip local discovery.

## Render

`render` reads the same Git range and writes one self-contained HTML file. Pass the agent's `guide.json` via `--in`. Without `--in`, the CLI builds the page from the offline analysis.

To keep a guide tied to the change you inspected, copy the top-level `snapshot_id` from the full `collect` JSON into the top level of `guide.json`. Keep both files outside the working tree. A single-file lookup (`--file`) omits the ID. The ID covers the Git selection and patches, including untracked files in working tree mode. Local sessions and `--with-diff` do not affect it.

```sh
theworld collect --since today > /tmp/changes.json
# Write /tmp/guide.json using the collected facts and snapshot_id.
theworld render --since today --in /tmp/guide.json --check
theworld render --since today --in /tmp/guide.json --open
theworld render --commits 5 --out tour.html
theworld render --since today --out -
```

- `--check` requires a guide with a `snapshot_id`. It checks the snapshot, file and commit references, theme matches, and diagram links. Warnings cause a nonzero exit. It writes no HTML and cannot be combined with `--out` or `--open`.
- No `--out`: writes `theworld-<repo>-<timestamp>.html` in the system temp directory and prints its absolute path (never polluting your working tree).
- `--out <path>`: writes to the chosen file and prints its absolute path.
- `--out -`: writes HTML to stdout (cannot be combined with `--open`).
- `--open`: opens the generated file in the default browser.
- `--lang zh` / `--lang en`: overrides UI language (defaults to the guide's `language`, then English).

With a `snapshot_id`, every render checks the snapshot before writing HTML. If it differs, confirm the scope flags, collect again, and review the guide against the new changes before updating the ID. A clean working tree stays empty. Without an ID or scope flags, a clean tree still falls back to `today` and then the last `20` commits. The CLI prints the chosen fallback range to stderr.

Tour stops show the theme diff, while the full file index shows the entire range. If several themes share a file, use `key` or `commits` in your guide to identify the theme. Ties fall back to the range diff. Normal rendering reports reference warnings on stderr.

Each check shows its source. Automatic collection counts only recognized standalone checks and labels missing outcomes as **Unknown**. Review session text, command output, and code before sharing the page.

## Development

```sh
node --check internal/render/assets/viewer.js
make check
(cd npm && npm test)
```

`make check` runs `go test -race -count=1 ./...`, `go vet ./...`, and `go build -trimpath -o bin/theworld ./cmd/theworld`.

[MIT license](LICENSE)
