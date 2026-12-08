---
name: theworld
description: Review a Git change set before finishing multi-file edits, committing, merging, or opening a PR, or when asked to review, audit, or understand a large diff.
---

Call The World MCP tools directly and pass the target repository's absolute path as `dir` on every call.

1. Call `theworld_freeze` for the intended scope. Use `staged` for the index or `base` and `head` for a PR comparison. Request `format: "json"` for structured evidence.
   For “review my commits today”, pass `since: "today"` and `author: "me"`. For “review last 7 days”, pass `since: "7d"`. For “review Dec 1 to Dec 8” in 2026, pass `since: "2026-12-01", until: "2026-12-08"`. “Only my commits” adds `author: "me"`. Reuse these options on file inspection.
2. Follow the report's reading order. Call `theworld_file_diff` with each risky repository-relative path and the same range options. Inspect its unified diff, changed symbols, layer and findings.
3. Review the checkout's gate commands before calling `theworld_run_gates`. Gates execute current checkout code. If MCP is unavailable, run `theworld freeze --format json` in the target repo with the same range flags. Add `--run-gates` to execute approved verification commands.
4. Treat HOLD, critical and high findings as blocking. Fix and freeze again, or explicitly escalate the finding and its evidence to the human supervisor.

Finish with a concise **Supervisor Acceptance Summary** giving the verdict and score, API/schema deltas, risky files in reading order, and each verification gate's status. Mark unexecuted gates as unrun and identify any decision requiring human approval.

When completing a feature or fix, call `theworld_record_dossier` with the repository directory, theme, ticket or scope key, affected paths or commit hashes, the user's exact requirement, modification approach (and `approach_bullets`), verification commands and observed results (`uncovered` for untested boundaries), and 2–4 guided code `tour_stops` (`title`, `file`, `symbol`, `why_look`). Record unexecuted verification as `unverified`. Freeze the same scope and check the dossier before handing it to the supervisor.
