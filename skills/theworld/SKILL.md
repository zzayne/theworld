---
name: theworld
description: Build a developer walkthrough of AI-generated changes from Git diffs, local session turns and recorded context.
---

Use the repository's absolute path as `dir` on each MCP call.

1. Call `theworld_tour` with the intended scope. Use `staged` for the index, `commit` for a single revision, or `base` and `head` for a comparison. For time windows use `since` (such as `today` or `7d`), optional `until`, and `author: "me"` if requested. Use `format: "json"` for structured data. The CLI equivalent is `theworld tour --format json` with the same scope.
2. Follow each theme's linked turns in chronological order. Capture the original request and relevant background. Attribute design choices to recorded explanations. Label interpretations of the diff as inferences and leave missing context explicit.
3. Call `theworld_file_diff` with the same scope and repository-relative path for the reading stops. Start with the interface and data model, then follow the implementation through the UI, configuration, tests and documentation as applicable. Tie each stop to an actual changed symbol or declaration. Use the recorded command and its observed output when describing a session run.
4. When recording a guide, call `theworld_record_guide` with `theme`, stable `key`, `files` or `commits`, `requirement`, `approach`, `approach_bullets`, and ordered `tour_stops`. Give each stop a `title`, `role` (contract, schema, core, ui, config, test or docs), `file`, an optional `symbol`, and a concrete `why_look`. Reuse the key to refine the same guide.
5. Read the walkthrough again in the same scope. In the handoff, connect the user's input to the approach and point the reader to the first file to open.
