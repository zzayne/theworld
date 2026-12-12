---
name: theworld
description: Turn a Git change set into an offline HTML walkthrough. Collect the diff with the theworld CLI, actively gather real context from your session, ticket MCPs, and memory/knowledge MCPs (never just paraphrase code diffs), write a compact guide.json, then render it.
---

Use this skill before handing off a multi-file change, or when the user asks to explain a change set as a walkthrough. The goal is to lower **cognitive debt** — not to run a code review or an approval gate. You write the narrative. The `theworld` CLI only collects Git facts and renders HTML. Do not paste unified diffs into the guide.

**Do not just narrate the Git diff.** A diff only shows *which lines moved*; a useful walkthrough reconstructs the real story behind the code so the reader immediately understands three things:

1. **Why this changed** — the real input, trigger, user pain point, or ticket/spec background.
2. **The AI's core thinking** — the core design idea, why this approach was chosen over alternatives, and a short code tour that follows that idea.
3. **What was produced, and whether it is reliable** — concrete deliverables, plus real verification evidence and honest caveats. Never claim a check passed unless you actually ran it or saw it in recorded runs.

## 1. Collect the change

Run `theworld collect` in the repository, with the scope the user asked for:

```sh
theworld collect --staged
theworld collect --since today
theworld collect --since 7d --author me
theworld collect --base main --head HEAD
theworld collect --commit <sha>
theworld collect --commits 20
```

The JSON lists files, symbols, line counts, layers, commits, contract changes, detected `ticket_ids`, matched local session `turns`, `test_files`, `run_logs`, and an offline theme skeleton (`why`, `core_idea`, `outputs`). It omits patch text. To inspect one file, run `theworld collect --file <path>` or read the file / `git diff` yourself. Add `--with-diff` only when you truly need every patch in the payload.

Keep the original scope when adding `--file`, for example `theworld collect --commits 5 --file README.md`. To skip local session discovery, pass `--no-sessions` to both `collect` and `render`. Check that the matched session really describes the task before quoting its prompt or results.

Save the top-level `snapshot_id` from the full JSON collection. Copy it verbatim into the top level of your guide. A `--file` lookup is only for inspection and has no snapshot ID. Write the collection, guide, and HTML outside the working tree so they cannot change the snapshot. If the working tree is empty and you meant to explain recent commits, collect again with an explicit range.

For an introduction without touching a repository, run `theworld demo` or `theworld demo --lang zh`. The card gallery and its checks are bundled examples. Never attribute their results to the user's change.

## 2. Gather real context beyond the diff

Before drafting `guide.json`, actively pull context from every source available in your environment instead of guessing from code lines alone:

1. **Your own session & prior turns**
   - Extract the user's actual request, constraints, trade-offs discussed, rejected approaches, and real commands/results from the current conversation.
   - If the change comes from earlier commits or another session, inspect `turns` and `run_logs` from `theworld collect` and use any session-history / transcript recall tool you have to recover the original prompt and reasoning.
2. **Ticket / Issue MCPs**
   - Whenever `ticket_ids`, branch names, commit subjects, or the conversation mention a ticket or issue URL (such as `ENG-1042`, `PROJ-218`, or `#2048`), and this session has a tracker MCP or tool (Linear, Jira, GitHub Issues, etc.), call it to pull the original problem description, background, status, priority, assignee, and link.
3. **Memory / Knowledge MCPs & local docs**
   - Whenever the change relates to an architectural decision, recurring bug, product spec, or domain rule, query any connected memory or knowledge MCP (such as Memory MCP, Notion, Confluence) or nearby design docs to recover prior context and constraints that explain *why* the solution looks the way it does.

If a tool is unavailable or finds nothing, move on honestly — never invent ticket fields, past decisions, or test results, and distinguish recovered context from diff-based inference.

Look at `why_source` and `idea_source` on each collected theme. A Git subject may describe the change without stating the original request. A session summary may only report that a command ran. Trace a real input through the changed code to its observable result before drafting the explanation. State the design constraint and its consequence in your own words. Never invent deliberations or imply that the model considered an alternative without evidence.

## 3. Writing style: direct human explanation, stay on the main question

Write like a senior engineer explaining the change to a teammate at their desk — direct, concise, and immediately clear on the first read. Diátaxis calls this **Explanation**, not a Reference: the page exists to make someone understand *why*, not to list functions, branches, or files.

### 1. Stay on the main question (no side-effect trivia in the lead)

- **Answer the title directly.** If `title` names a bug or poses a question, the first sentence of `summary` must directly answer it with **root cause + fix**.
- **Keep `summary` tight (1–2 sentences) and on-topic.** Never drag commit hashes already shown in metadata, test-fixture counts ("tested on 5 sample orders"), or secondary side effects ("P99 latency also dropped 42%") into `summary`. Secondary gains and verification numbers belong in **03 · Outputs & reliability**, not the hero lead.

### 2. Clear division of labor across fields (do not repeat or invert)

- **`plain_idea` (1 sentence, 10-second intuition):** State the core cause + fix the way you would say it to a teammate at their desk. Keep universal engineering terms everyone knows (e.g. `timeout`, `idempotency`, `cache`, `16-bit PNG`), and drop internal code symbols (`handleCallbackV2`, `NRGBA`). **Never** turn it into an empty fairy-tale analogy that hides the real cause.
- **`core_idea` (1–2 short paragraphs separated by `\n\n`; strict budget: 80–140 Chinese characters or 60–100 English words):** Because `plain_idea` already gave the one-sentence conclusion, do **not** repeat it verbatim and do **not** invert the order (do not open with "The fix lives in X" before explaining why). Follow natural causal order:
  - **Paragraph 1 — How the problem happens (engineering mechanism, not a textbook lecture):** Stop at the concrete engineering trigger ("upstream retries after 3s; our handler sent email synchronously and lacked deduplication"). Never lecture on underlying CS, protocol, or color-space theory. **Never** open with rhetorical blog-style Q&A (`"Wait, why did X happen?"` / `"明明只付了一次，怎么会入账两笔？"`). If part of the bug lives in a black-box external system, tuck the visibility limit into a **half-sentence parenthetical** on the causal clause instead of writing a separate disclaimer paragraph.
  - **Paragraph 2 — Why this fix and why here:** Follow one crisp sentence pattern: **insertion point + branching/handling rule + scope covered** (what stays untouched, what is handled, and which flows are fixed together).
- **`causal_flow` (Before → After diagram, optional):** For bugs, refactors, or non-obvious mechanisms, put the step-by-step chain in `causal_flow.before` (how it breaks) and `causal_flow.after` (how the change cuts off the cause) so `core_idea` stays short and breathable. Each step has a short `label`, optional `detail`, and optional `kind` (`normal` | `issue` | `fix`). Omit `causal_flow` when the change is already straightforward.
- **Link the diagram to code.** Give a relevant `tour_stops[]` entry a short, stable `id` unique within its theme. Set the step's `stop_id` to that exact ID. Link the cause and the fix to the same stop when they share a diff. For a verification step, reference the test stop with `role: "test"`. Leave steps without a concrete patch unlinked. Use a precise, case-sensitive `symbol` visible in the patch. Check it with `collect --file` in the original range.
- **`tour_stops[].summary`:** State what that stop achieves in the story and how it carries the core idea, pointing at a real changed symbol or declaration — never dry code labels ("Checks guard and branch").

### 3. Connect a decision to observable behavior

- When a choice matters, write a short `decisions[]` entry with `choice` and `reason`. Include `tradeoff` for a real cost or boundary. Link `stop_id` to the implementation that enforces this choice. Avoid repeating the summary.
- Use `examples[]` when you can name an actual `input` and the observable result `after`. Add `before` only if known. Include a boundary case or an unchanged case where it explains the scope. For a refactor, show which behavior is preserved. A link to a test via `stop_id` helps the reader inspect the assertion. It does not prove the test ran.
- Use source-backed, non-sensitive examples. Label an expected result as expected when you inferred it from the code. Omit these optional sections when you lack evidence. Keep actual runs in `reliability`.

### 4. Idiomatic prose — no Caveman telegraphing, no translationese

- **Refuse telegraph fragments.** Never write `"A didn't work. Key is B. C triggers D. Fixed in E."`
- **Write natively in the target `language`.** When `language` is `"zh"`, use crisp, conversational engineering Chinese — short sentences, natural conjunctions, plain verbs. Avoid stiff English-to-Chinese translationese (such as `"没有为该事件选择幂等返回分支"` or `"验证了超时与重复入账之间的关系"`), avoid dumping internal struct names unless needed, and never leak test-fixture sample counts into mechanism explanations.

Example contrast (Chinese):

- **Bad `summary` (hash + fixture count + off-topic side effect):** `"a1b2c3d 修复了支付回调偶发重复入账的问题。用 5 笔压测订单复测后均未重复，顺带回调接口 P99 延迟降低了 42%。"` *(读者疑惑：这是重复入账 Bug，为什么总览在聊 5 笔压测和 42% 延迟？)*
- **Good `summary` (directly answers root cause + fix):** `"支付回调里同步发邮件拖慢了响应，超过 3 秒触发上游网关重试，而入口缺少幂等校验导致同一笔订单重复入账；这次改动在回调入口按支付单号去重，并把通知改为异步。"`
- **Bad `plain_idea` (empty fairy-tale analogy):** `"收银台给每张小票盖个章，这样同一张小票递两次也不会多记账。"` *(把「网关超时重试 + 缺去重」的真实原因藏没了。)*
- **Good `plain_idea` (10-second engineer speech):** `"上游网关超过 3 秒没收到回复就会重发回调，原来接口同步发邮件容易超时又没去重，所以我们在回调入口先按支付单号判重，再把发邮件拆成异步。"`
- **Bad `core_idea` (rhetorical Q&A intro + textbook lecture + translationese + bloated disclaimer):** `"明明只支付了一次，怎么会入账两笔？HTTP 回调在分布式系统里遵循至少一次投递语义……我们的处理函数没有为重复的外部事件 ID 选择幂等返回分支，因此每次重传都会再次触发账户余额累加。开发时用 5 笔模拟订单做了对照验证，至于上游网关的精确退避策略，从外部实验还无法判断。"`
- **Good `core_idea` (natural 2 short paragraphs, ~125 Chinese chars):**
  `"回调里同步发邮件一旦超过 3 秒，上游网关就会自动重试（网关内部退避策略不可见，但日志确认超时必重发）；而原来入口没做去重，重发一次就会多记一笔账。\n\n我们把防护统一收口在回调入口：已处理过的支付单号直接返回成功，新单先落库再异步发通知，充值和订阅两条链路一次修完。"`

### Proof of work

`reliability` records only commands you actually ran or saw in recorded `run_logs`. A green sentence you did not run is a false tour. Put verification details and secondary observations (such as latency drops, file-size savings, or sample counts) in **03 · Outputs & reliability**, not in the top `summary`. Leave `outputs` and `reliability` empty when you do not know them.

## 4. Write guide.json and render

Synthesize the gathered context and Git facts into a compact `guide.json`. Include the collected `snapshot_id`, the three-part narrative and `tour_stops`. The CLI hydrates every unified diff from Git.

```sh
theworld render --since today --in /tmp/guide.json --check
theworld render --since today --in /tmp/guide.json --open
```

Reuse the same scope flags you passed to `collect`. Run `--check` first to verify the snapshot and catch reference warnings without writing HTML. If the ID differs, confirm the scope flags, collect again and review the changed evidence, narrative, checks and links before updating the ID. Never drop or replace the ID just to pass validation. A matching ID covers Git changes only. Verify session evidence separately.

`--check` also reports gaps in the authored need, rationale, outcomes or verification. Treat them as prompts to inspect the evidence. Leave unknowns open. Passing the check confirms the snapshot and links, without certifying the narrative or test results.

`--in -` reads the guide from stdin. Normal rendering prints the HTML path. Give the user that path and a one-sentence summary of the tour.

With no `--out`, the file is created in the system temp directory. `--out <path>` writes there. `--out -` writes HTML to stdout and cannot be combined with `--open`.

For a file intended for teammates, prefer `--share`. Preview with `theworld render --since today --in /tmp/guide.json --share --check` using the original scope, then run it without `--check`. Each theme needs explicit tour stops. Review every listed file, especially untracked files. Share mode includes the entire selected file patch within the theme, even if a stop highlights just one symbol. It includes guide text and verification summaries but skips sessions, ticket records, commits, raw commands and output. Review sensitive text and patch context manually. A failed share check must not fall back to a full export.

## guide.json

Make sure `"language"` matches the language you write the guide text in (`"zh"` or `"en"`). Replace the `snapshot_id` placeholder with the actual value from `collect`.

```json
{
  "snapshot_id": "<copy from the full collect JSON>",
  "title": "Prevent duplicate charges on payment webhook retries",
  "summary": "Synchronous receipt emails pushed payment webhooks past the gateway's 3-second timeout and triggered retries that billed users twice; we added payment-ID deduplication at the webhook entry point and moved emails to a background queue.",
  "language": "en",
  "themes": [
    {
      "key": "ENG-1042",
      "title": "Deduplicate payment webhooks and send receipts asynchronously",
      "why": "Support escalated duplicate charges during checkout spikes. Logs showed the payment gateway retried callbacks whenever our handler took over 3 seconds.",
      "tickets": [
        {
          "id": "ENG-1042",
          "title": "Users charged twice on slow payment callbacks",
          "status": "In Progress",
          "priority": "High",
          "assignee": "Ada",
          "url": "https://tracker.example/ENG-1042",
          "summary": "Prevent duplicate ledger entries when the gateway retries timed-out webhooks.",
          "source": "linear"
        }
      ],
      "plain_idea": "The payment gateway retries webhooks that take over 3 seconds, and synchronous emails pushed us past that limit without deduplication, so we now deduplicate by payment ID at the entry point and send emails asynchronously.",
      "core_idea": "The webhook handler used to send receipt emails synchronously before replying. Whenever mail delivery stalled past 3 seconds, the payment gateway retried (its exact backoff schedule is opaque, but logs confirm retries after 3s), and without deduplication each retry booked another charge.\n\nWe moved the guard to the shared webhook entry point: already-processed payment IDs return 200 immediately, while new ones write the ledger first and enqueue the email asynchronously—covering both one-time checkout and subscription renewals in one place.",
      "causal_flow": {
        "before": [
          {"label": "Webhook writes ledger & sends email", "detail": "Mail delivery blocks the HTTP response.", "stop_id": "entry"},
          {"label": "Response exceeds 3s timeout", "kind": "issue", "detail": "Gateway treats the callback as failed and retries."},
          {"label": "Retry books a second charge", "kind": "issue", "detail": "No payment-ID guard exists at the entry point."}
        ],
        "after": [
          {"label": "Check payment ID at entry", "kind": "fix", "detail": "Duplicates return 200 immediately without touching the ledger.", "stop_id": "claim"},
          {"label": "Commit ledger & enqueue email", "kind": "fix", "detail": "Webhook responds well under 3s across checkout and renewal flows.", "stop_id": "entry"}
        ]
      },
      "decisions": [
        {
          "choice": "Claim the payment ID at the shared entry point",
          "reason": "Both checkout and subscription callbacks reach this handler. A single atomic claim also covers concurrent deliveries.",
          "tradeoff": "The claim must be coordinated with the ledger write so a failed write can be retried.",
          "stop_id": "claim"
        }
      ],
      "examples": [
        {"input": "Two deliveries of the same payment ID", "before": "Two ledger entries", "after": "One entry and a successful acknowledgment for the duplicate", "stop_id": "entry"}
      ],
      "tour_stops": [
        {
          "id": "entry",
          "title": "Webhook entry point",
          "role": "contract",
          "file": "api/webhook.go",
          "symbol": "HandlePaymentCallback",
          "summary": "Short-circuits already-processed payment IDs with 200 and hands new payments off to async email delivery after recording the charge."
        },
        {
          "id": "claim",
          "title": "Idempotency store",
          "role": "core",
          "file": "internal/billing/idempotency.go",
          "symbol": "ClaimPaymentID",
          "summary": "Atomically claims a payment ID before ledger insertion so concurrent retries cannot race past the check."
        }
      ],
      "outputs": [
        "Shared payment-ID deduplication across checkout and subscription webhooks",
        "Asynchronous receipt email dispatch after ledger commit"
      ],
      "reliability": {
        "summary": "Webhook and idempotency unit tests passed, including a simulated retry race; live gateway sandbox replay was not run.",
        "verified": ["go test -race ./api ./internal/billing"],
        "caveats": ["No live payment-gateway sandbox replay yet"],
        "checks": [
          {"command": "go test -race ./api ./internal/billing", "status": "passed", "duration_ms": 840, "output": "ok"}
        ]
      }
    }
  ]
}
```

Older guides still load. `input` and `requirement` fill `why` when `why` is empty. `approach` fills `core_idea` when `core_idea` is empty. `tour_stops[].why_look` fills `summary` when `summary` is empty. `plain_idea` and `causal_flow` are optional; a guide that omits them renders the three sections without an empty card or an empty diagram. `causal_flow.before_title` and `causal_flow.after_title` replace the default Before / After headings. `causal_flow` steps use `label`, optional `detail`, and optional `kind` (`normal`, `issue`, or `fix`). A chain whose `before` and `after` are both empty is dropped. `files`, `commits`, `turns`, and `run_logs` are optional; omitted files are taken from `tour_stops` and then from the matching theme. If `reliability.checks` is empty, recorded `run_logs` are shown there. Files that belong to the diff but to no theme stay in the page index.

If themes share a path, use the collected `key` or the relevant `commits` to select a specific theme. Review warnings on stderr about ambiguous matches, missing files, invalid `stop_id` links, and the chosen range. Check each referenced path against the current collection before sharing. The viewer prioritizes deletions for Before and additions for After. If the symbol cannot be located uniquely, the full diff stays available.

Leave `outputs` and `reliability` empty when you do not know them. The page then lists observed files, test paths, and recorded commands, and it says so when none of those exist. Keep `unknown` and `running` checks separate from confirmed results. Do not invent a passing result.

`role` is one of:

| role | use for |
| --- | --- |
| `contract` | APIs, handlers, and caller-facing interfaces |
| `schema` | tables, migrations, and stored shapes |
| `core` | the implementation that performs the behavior |
| `ui` | interface the user sees |
| `config` | build, deploy, and configuration |
| `test` | cases that describe the expected behavior |
| `docs` | guidance for using the change |

Order stops from contract and schema through core, ui, config, test, and docs. Point each `summary` at a real changed symbol or declaration, and say how that stop carries the core idea.
