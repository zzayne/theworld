<div align="center">
  <img src="docs/assets/icon.svg" width="84" height="84" alt="" />
  <h1>The World</h1>
  <p><strong>ザ・ワールド！</strong> Stop time!</p>

[简体中文](README.zh-CN.md) · [Install](#install) · [Collect](#collect) · [Render](#render)

</div>

**The World** turns a Git change into a single offline HTML walkthrough. It helps teams pay down **cognitive debt** after an AI coding session. Anyone can see why the change was needed, follow the implementation, and check what was tested.

## Try a walkthrough

Run the built-in example from the source checkout with Go 1.24 or newer. Once [installed](#install), `theworld demo --open` works in any directory. The example is bundled with the CLI and reads no repository or local sessions. Omit `--open` to print the path to the offline HTML.

```sh
go run ./cmd/theworld demo --open
```

**Why did two cards show the same photo?** In the synthetic `card-gallery` demo, uploading an ocean photo also changed the preview on the Forest card. Follow the same request through the diagram, inspect the handler, then see why a missing card returns 404.

![The World walkthrough showing how the Forest card went from displaying the latest upload to fetching its own image by ID](docs/assets/workbench-en.png)

<details>
<summary><strong>Follow the fix in the Git diff</strong></summary>

Select **View code** under **Before** to find the removed `Latest()` call. Open the same stop under **After** to highlight the new `ByID(id)` lookup and 404 branch. **View test** jumps straight to the regression test.

![Diff drawer showing the card ID lookup and the new 404 response for an unknown ID](docs/assets/guided-tour-en.png)

</details>

<details>
<summary><strong>Check the test results and see what remains untested</strong></summary>

Compare the same inputs across both versions. Forest now redirects to its own image, Ocean stays unchanged, and an unknown ID returns 404. Select **View test** to inspect the assertions. Two cases failed before the fix and all three passed afterward. Loading the images in a browser remains untested.

![Outputs and reliability section listing the changed files, passing go test and go vet commands, and the limits of the HTTP tests](docs/assets/verification-en.png)

</details>

## How it works in 3 steps

1. [Install the CLI and skill](#install) for your coding agent.
2. After making a change, ask your agent **“Create a walkthrough of this change with theworld.”**
3. Open the HTML file locally. Before sending it to a teammate, [preview the selected changes](#share-a-walkthrough). A full walkthrough can include every changed file, session text and command output.

The **skill** helps your agent gather context from the session, tickets, and project docs and write a compact `guide.json`. The **CLI** uses only the Go standard library to collect Git and local session facts and render the walkthrough. It runs without a server, model, or ticket client of its own. Code review and approval stay with your team.

## From a design choice to a test

Use `decisions` to explain a constraint, the choice it led to, and its cost. Use `examples` to show what happens for a real input. Give each code stop a unique `id` within its theme. A `stop_id` lets readers jump from the explanation to the implementation or test. This is part of the [English demo guide](internal/demo/en.json).

```json
{
  "causal_flow": {
    "before": [{"label": "Fetch latest upload", "kind": "issue", "stop_id": "lookup"}],
    "after": [{"label": "Look up the card by ID", "kind": "fix", "stop_id": "lookup"}]
  },
  "decisions": [
    {"choice": "Return 404 for a missing card", "reason": "A fallback photo would make a broken link look valid.", "tradeoff": "Callers must handle a missing preview.", "stop_id": "lookup"}
  ],
  "examples": [
    {"input": "GET /previews/missing", "before": "302 → /images/ocean.webp", "after": "404, no redirect", "stop_id": "test"}
  ],
  "tour_stops": [
    {"id": "lookup", "title": "Find the card preview", "file": "api/preview.go", "symbol": "Preview"},
    {"id": "test", "title": "Check missing cards", "role": "test", "file": "api/preview_test.go", "symbol": "TestCardPreviews"}
  ]
}
```

The viewer uses `symbol` to locate the change, falling back to the file diff with a note if a match is ambiguous. Unknown or duplicate stop IDs and missing patches produce CLI warnings and leave the explanation readable. The diagram, decisions, examples and stop links are optional. A test link shows how a behavior is checked. Recorded results appear separately under **Verification**.

## Reading a walkthrough

- **Navigate.** Use the outline for one theme. For multiple themes, press `/` to search by theme, ticket, file, or symbol. The sidebar starts collapsed on narrow screens. Toggle it from the top left.
- **Inspect code.** Move between stops with the arrow keys or `[` and `]`. Click the page to the left of the drawer, press `Esc`, or select **Close** to return to your reading position. The full file index also includes unassigned changes.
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
- Without `--out` the CLI creates a unique, private HTML file in the system temporary directory and prints its absolute path.
- `--out <path>`: writes to the chosen file and prints its absolute path.
- `--out -`: writes HTML to stdout (cannot be combined with `--open`).
- `--open`: opens the generated file in the default browser.
- `--lang zh` / `--lang en`: overrides UI language (defaults to the guide's `language`, then English).

`--check` also points out where the guide leaves the original need, rationale, outcomes or verification unstated. These notes are advisory. Add only what you can support. Automatically filled explanations show whether they came from Git or a session.

With a `snapshot_id`, every render checks the snapshot before writing HTML. If it differs, confirm the scope flags, collect again, and review the guide against the new changes before updating the ID. A clean working tree stays empty. Without an ID or scope flags, a clean tree still falls back to `today` and then the last `20` commits. The CLI prints the chosen fallback range to stderr.

Tour stops show the theme diff, while the full file index shows the entire range. If several themes share a file, use `key` or `commits` in your guide to identify the theme. Ties fall back to the range diff. Normal rendering reports reference warnings on stderr.

Each check shows its source. Automatic collection counts only recognized standalone checks and labels missing outcomes as **Unknown**. Review session text, command output, and code before sharing the page.

## Share a walkthrough

Write a guide with a `snapshot_id` and list the files the reader needs in each theme's `tour_stops`. Preview the export, review the text and patches, then generate the file using the same scope.

```sh
theworld render --since today --in /tmp/guide.json --share --check
theworld render --since today --in /tmp/guide.json --share
```

The preview lists each selected file and marks untracked files. The export includes authored explanations, examples, verification summaries, caveats and **the entire patch for each selected file in the theme**. A symbol only controls highlighting. Check the surrounding lines and narrative for private data.

The export skips session discovery and omits raw commands and output, ticket records, commit history, branch and repository names, and the full file index. A theme's `files` list alone cannot add a patch. Any unresolved reference or ambiguous theme stops the export. Use `key` or `commits` to disambiguate a file shared by multiple themes.

## Development

```sh
node --check internal/render/assets/viewer.js
make check
(cd npm && npm test)
```

`make check` runs `go test -race -count=1 ./...`, `go vet ./...`, and `go build -trimpath -o bin/theworld ./cmd/theworld`.

[MIT license](LICENSE)
