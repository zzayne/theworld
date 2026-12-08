package sessions

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCollectCodexClaudeAntigravityAndRedact(t *testing.T) {
	tmp := t.TempDir()
	repo := filepath.Join(tmp, "repo-a")
	otherRepo := filepath.Join(tmp, "repo-b")
	for _, d := range []string{repo, otherRepo} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}

	// 1. Codex: one matching session + one unrelated repo session
	codexDir := filepath.Join(tmp, "codex", "2026", "12", "08")
	if err := os.MkdirAll(codexDir, 0755); err != nil {
		t.Fatal(err)
	}
	codexMatch := strings.Join([]string{
		`{"type":"session_meta","timestamp":"2026-12-08T10:00:00Z","payload":{"id":"codex-1","cwd":"` + repo + `","timestamp":"2026-12-08T10:00:00Z"}}`,
		`{"type":"response_item","timestamp":"2026-12-08T10:00:01Z","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"<environment_context><cwd>` + repo + `</cwd></environment_context>"}]}}`,
		`{"type":"response_item","timestamp":"2026-12-08T10:00:02Z","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"Fix ENG-1042 loop body node deletion and verify with go test (ignore token sk-secret1234567890abcdef)"}]}}`,
		`{"type":"response_item","timestamp":"2026-12-08T10:01:00Z","payload":{"type":"custom_tool_call","name":"apply_patch","call_id":"c1","input":"*** Begin Patch\n*** Update File: internal/workflow/edit.go\n@@\n*** End Patch"}}`,
		`{"type":"response_item","timestamp":"2026-12-08T10:02:00Z","payload":{"type":"custom_tool_call","name":"exec","call_id":"c2","input":"text((await tools.exec_command({cmd:` + "`go test -race ./internal/workflow/...`" + `})).output)"}}`,
		`{"type":"response_item","timestamp":"2026-12-08T10:02:05Z","payload":{"type":"custom_tool_call_output","call_id":"c2","output":[{"type":"input_text","text":"Script completed\nCommand exited with code 0\nok\tgithub.com/example/internal/workflow\t0.4s\n[main 729d4769] fix loop body delete"}]}}`,
		`{"type":"response_item","timestamp":"2026-12-08T10:03:00Z","payload":{"type":"message","role":"assistant","phase":"final_answer","content":[{"type":"output_text","text":"Allowed remove_node inside loop body containers.\n- Pruned dangling edges\n- Reindexed collector ports"}]}}`,
	}, "\n")
	if err := os.WriteFile(filepath.Join(codexDir, "rollout-1.jsonl"), []byte(codexMatch), 0600); err != nil {
		t.Fatal(err)
	}
	codexOther := `{"type":"session_meta","timestamp":"2026-12-08T10:00:00Z","payload":{"id":"codex-other","cwd":"` + otherRepo + `"}}` + "\n"
	if err := os.WriteFile(filepath.Join(codexDir, "rollout-other.jsonl"), []byte(codexOther), 0600); err != nil {
		t.Fatal(err)
	}

	// 2. Claude Code session
	encoded := strings.NewReplacer("/", "-", "_", "-", " ", "-").Replace(cleanPath(repo))
	claudeProj := filepath.Join(tmp, "claude", encoded)
	if err := os.MkdirAll(claudeProj, 0755); err != nil {
		t.Fatal(err)
	}
	claudeLog := strings.Join([]string{
		`{"type":"user","cwd":"` + repo + `","sessionId":"claude-1","timestamp":"2026-12-08T11:00:00Z","message":{"role":"user","content":"Add HealthKit incremental sync with Bearer eyJhbGciOiJIUzI1NiJ912345"}}`,
		`{"type":"assistant","cwd":"` + repo + `","sessionId":"claude-1","timestamp":"2026-12-08T11:01:00Z","message":{"role":"assistant","content":[{"type":"tool_use","id":"tu1","name":"Edit","input":{"file_path":"` + filepath.Join(repo, "health/sync.go") + `"}},{"type":"tool_use","id":"tu2","name":"Bash","input":{"command":"swift test --package-path Packages/BubblesCore"}}]}}`,
		`{"type":"user","cwd":"` + repo + `","sessionId":"claude-1","timestamp":"2026-12-08T11:01:05Z","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"tu2","is_error":false,"content":"Executed 22 tests, with 0 failures"}]}}`,
		`{"type":"assistant","cwd":"` + repo + `","sessionId":"claude-1","timestamp":"2026-12-08T11:02:00Z","message":{"role":"assistant","content":[{"type":"text","text":"Added read-only HealthKit sync engine with 500-key cursor.\n- Idempotent hk: client_id"}]}}`,
	}, "\n")
	if err := os.WriteFile(filepath.Join(claudeProj, "session.jsonl"), []byte(claudeLog), 0600); err != nil {
		t.Fatal(err)
	}

	// 3. Antigravity transcript
	agLogs := filepath.Join(tmp, "ag", "conv-abc", ".system_generated", "logs")
	if err := os.MkdirAll(agLogs, 0755); err != nil {
		t.Fatal(err)
	}
	agLog := strings.Join([]string{
		`{"type":"USER_INPUT","created_at":"2026-12-08T12:00:00Z","content":"<USER_REQUEST>\nFix HEIC thumbnail decoding\n</USER_REQUEST>"}`,
		`{"type":"PLANNER_RESPONSE","created_at":"2026-12-08T12:01:00Z","content":"","tool_calls":[{"name":"edit_file","args":{"Path":"\"` + filepath.Join(repo, "internal/server/icloud.go") + `\""}},{"name":"run_command","args":{"CommandLine":"\"cd ` + repo + ` && go test ./internal/server/...\""}}]}`,
		`{"type":"GENERIC","created_at":"2026-12-08T12:01:10Z","content":"Command exited with code 0\nCommand output:\nok  internal/server 1.2s"}`,
		`{"type":"PLANNER_RESPONSE","created_at":"2026-12-08T12:02:00Z","content":"Removed conflicting -vf scale flag from FFmpeg HEIC decode and added pure Go thumbnail resize."}`,
	}, "\n")
	if err := os.WriteFile(filepath.Join(agLogs, "transcript.jsonl"), []byte(agLog), 0600); err != nil {
		t.Fatal(err)
	}

	eps, err := Collect(context.Background(), repo, Options{
		CodexDir:       filepath.Join(tmp, "codex"),
		ClaudeDir:      filepath.Join(tmp, "claude"),
		AntigravityDir: filepath.Join(tmp, "ag"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(eps) != 3 {
		t.Fatalf("expected 3 episodes (1 per agent, excluding otherRepo), got %d: %+v", len(eps), eps)
	}

	byAgent := map[string]Episode{}
	for _, ep := range eps {
		byAgent[ep.Agent] = ep
	}

	cx := byAgent["codex"]
	if !strings.Contains(cx.Prompt, "ENG-1042") || strings.Contains(cx.Prompt, "sk-secret") || !strings.Contains(cx.Prompt, "[REDACTED]") {
		t.Fatalf("unexpected codex prompt: %q", cx.Prompt)
	}
	if !slices.Contains(cx.Files, "internal/workflow/edit.go") || !slices.Contains(cx.Commits, "729d4769") {
		t.Fatalf("unexpected codex files/commits: %+v %+v", cx.Files, cx.Commits)
	}
	if len(cx.Checks) != 1 || cx.Checks[0].Status != "passed" || !strings.Contains(cx.Checks[0].Command, "go test") {
		t.Fatalf("unexpected codex checks: %+v", cx.Checks)
	}
	if len(cx.SummaryBullets) != 2 {
		t.Fatalf("unexpected codex summary bullets: %+v", cx.SummaryBullets)
	}

	cl := byAgent["claude"]
	if strings.Contains(cl.Prompt, "eyJhbGci") || !strings.Contains(cl.Prompt, "Bearer [REDACTED]") {
		t.Fatalf("expected bearer token redacted in claude prompt: %q", cl.Prompt)
	}
	if !slices.Contains(cl.Files, "health/sync.go") || len(cl.Checks) != 1 || cl.Checks[0].Status != "passed" {
		t.Fatalf("unexpected claude episode: %+v", cl)
	}

	ag := byAgent["antigravity"]
	if ag.Prompt != "Fix HEIC thumbnail decoding" || !slices.Contains(ag.Files, "internal/server/icloud.go") || len(ag.Checks) != 1 || ag.Checks[0].Status != "passed" {
		t.Fatalf("unexpected antigravity episode: %+v", ag)
	}

	// Disabled opt-out
	t.Setenv("THEWORLD_NO_SESSIONS", "1")
	none, err := Collect(context.Background(), repo, Options{CodexDir: filepath.Join(tmp, "codex")})
	if err != nil || len(none) != 0 {
		t.Fatalf("expected opt-out to return empty, got %+v %v", none, err)
	}
}

func TestDotRepoNameAndWorktreeMatching(t *testing.T) {
	tmp := t.TempDir()
	// Mirror a repo with a dot in its name like app.demo-workflow
	repo := filepath.Join(tmp, "app.demo-workflow")
	if err := os.MkdirAll(repo, 0755); err != nil {
		t.Fatal(err)
	}
	// Simulated archived Codex worktree path (does not need to exist on disk!)
	archivedWT := filepath.Join(tmp, ".codex", "worktrees", "ab12cd", "app.demo-workflow")

	// 1. Codex session that ran inside the archived worktree on a ticket branch
	codexDir := filepath.Join(tmp, "codex", "2026", "12", "08")
	if err := os.MkdirAll(codexDir, 0755); err != nil {
		t.Fatal(err)
	}
	codexWT := strings.Join([]string{
		`{"type":"session_meta","timestamp":"2026-12-08T10:00:00Z","payload":{"id":"wt-1","cwd":"` + archivedWT + `","timestamp":"2026-12-08T10:00:00Z","git":{"branch":"fix/ENG-1043-pkg","repository_url":"git@github.com:org/app.demo-workflow.git"}}}`,
		`{"type":"response_item","timestamp":"2026-12-08T10:00:02Z","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"Reject invalid entrance animations in package export"}]}}`,
		`{"type":"response_item","timestamp":"2026-12-08T10:01:00Z","payload":{"type":"custom_tool_call","name":"apply_patch","call_id":"c1","input":"*** Begin Patch\n*** Update File: internal/pkg/validate.go\n@@\n*** End Patch"}}`,
		`{"type":"response_item","timestamp":"2026-12-08T10:02:00Z","payload":{"type":"message","role":"assistant","phase":"final_answer","content":[{"type":"output_text","text":"Rejected invalid entrance animations during package validation."}]}}`,
	}, "\n")
	if err := os.WriteFile(filepath.Join(codexDir, "rollout-wt.jsonl"), []byte(codexWT), 0600); err != nil {
		t.Fatal(err)
	}

	// 2. Claude Code session in a dot-encoded project directory (-...-app-demo-workflow)
	claudeProj := filepath.Join(tmp, "claude", claudeEncodePath(cleanPath(repo)))
	if err := os.MkdirAll(claudeProj, 0755); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(filepath.Base(claudeProj), ".") {
		t.Fatalf("expected claudeEncodePath to replace dots with dashes, got %q", filepath.Base(claudeProj))
	}
	claudeDot := strings.Join([]string{
		`{"type":"user","cwd":"` + repo + `","gitBranch":"fix/ENG-1043-pkg","sessionId":"cl-wt","timestamp":"2026-12-08T11:00:00Z","message":{"role":"user","content":"Make package_create internal-only"}}`,
		`{"type":"assistant","cwd":"` + repo + `","gitBranch":"fix/ENG-1043-pkg","sessionId":"cl-wt","timestamp":"2026-12-08T11:01:00Z","message":{"role":"assistant","content":[{"type":"tool_use","id":"t1","name":"Edit","input":{"file_path":"` + filepath.Join(repo, "internal/pkg/handler.go") + `"}},{"type":"text","text":"Restricted package_create to internal callers."}]}}`,
	}, "\n")
	if err := os.WriteFile(filepath.Join(claudeProj, "s.jsonl"), []byte(claudeDot), 0600); err != nil {
		t.Fatal(err)
	}

	diag, err := Inspect(context.Background(), repo, Options{
		CodexDir:       filepath.Join(tmp, "codex"),
		ClaudeDir:      filepath.Join(tmp, "claude"),
		AntigravityDir: filepath.Join(tmp, "nonexistent-ag"),
		RemoteURL:      "https://github.com/org/app.demo-workflow.git",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(diag.Episodes) != 2 {
		t.Fatalf("expected both worktree Codex and dot-path Claude episodes, got %d: %+v", len(diag.Episodes), diag.Episodes)
	}
	for _, ep := range diag.Episodes {
		if ep.Branch != "fix/ENG-1043-pkg" {
			t.Fatalf("expected ticket branch preserved on %s: %+v", ep.Agent, ep)
		}
		if len(ep.Files) != 1 {
			t.Fatalf("expected 1 repo-relative file on %s: %+v", ep.Agent, ep.Files)
		}
	}
}

func TestStripSystemReminderAndPickEditTurnSummary(t *testing.T) {
	tmp := t.TempDir()
	repo := filepath.Join(tmp, "app.demo-workflow")
	if err := os.MkdirAll(repo, 0755); err != nil {
		t.Fatal(err)
	}
	claudeProj := filepath.Join(tmp, "claude", claudeEncodePath(cleanPath(repo)))
	if err := os.MkdirAll(claudeProj, 0755); err != nil {
		t.Fatal(err)
	}
	log := strings.Join([]string{
		`{"type":"user","cwd":"` + repo + `","gitBranch":"fix/ENG-1043","sessionId":"s-clean","timestamp":"2026-12-08T10:00:00Z","message":{"role":"user","content":"<system-reminder>\nLinked sessions now: top = local_123\n</system-reminder>\n按推荐开工"}}`,
		`{"type":"user","cwd":"` + repo + `","gitBranch":"fix/ENG-1043","sessionId":"s-clean","timestamp":"2026-12-08T10:00:05Z","message":{"role":"user","content":"Reject invalid entrance animations in demo packages and add validation tests"}}`,
		`{"type":"assistant","cwd":"` + repo + `","gitBranch":"fix/ENG-1043","sessionId":"s-clean","timestamp":"2026-12-08T10:01:00Z","message":{"role":"assistant","content":[{"type":"tool_use","id":"e1","name":"Edit","input":{"file_path":"` + filepath.Join(repo, "internal/pkg/validate.go") + `"}},{"type":"tool_use","id":"b1","name":"Bash","input":{"command":"cd ` + repo + ` && go test ./internal/pkg/... 2>&1|tail -5"}},{"type":"tool_use","id":"b2","name":"Bash","input":{"command":"swiftc -O cr.swift -o cr"}}]}}`,
		`{"type":"user","cwd":"` + repo + `","gitBranch":"fix/ENG-1043","sessionId":"s-clean","timestamp":"2026-12-08T10:01:10Z","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"b1","is_error":false,"content":"ok  internal/pkg 0.4s"},{"type":"tool_result","tool_use_id":"b2","is_error":true,"content":"error: scratch file"}]}}`,
		`{"type":"assistant","cwd":"` + repo + `","gitBranch":"fix/ENG-1043","sessionId":"s-clean","timestamp":"2026-12-08T10:02:00Z","message":{"role":"assistant","content":[{"type":"text","text":"Added validator in [validate.go:42](internal/pkg/validate.go:42) to reject entrance animations.\n- Rejects entrance animation keys in package JSON"}]}}`,
		// Later Q&A turn with zero edits must NOT overwrite the edit turn summary!
		`{"type":"user","cwd":"` + repo + `","gitBranch":"fix/ENG-1043","sessionId":"s-clean","timestamp":"2026-12-08T10:05:00Z","message":{"role":"user","content":"Is package_create internal-only right now?"}}`,
		`{"type":"assistant","cwd":"` + repo + `","gitBranch":"fix/ENG-1043","sessionId":"s-clean","timestamp":"2026-12-08T10:05:10Z","message":{"role":"assistant","content":[{"type":"text","text":"不是内部功能，现在对所有 MCP 用户开放。"}]}}`,
	}, "\n")
	if err := os.WriteFile(filepath.Join(claudeProj, "s.jsonl"), []byte(log), 0600); err != nil {
		t.Fatal(err)
	}
	eps, err := Collect(context.Background(), repo, Options{
		CodexDir:       filepath.Join(tmp, "none"),
		ClaudeDir:      filepath.Join(tmp, "claude"),
		AntigravityDir: filepath.Join(tmp, "none"),
	})
	if err != nil || len(eps) != 1 {
		t.Fatalf("expected 1 episode, got %d (%v)", len(eps), err)
	}
	ep := eps[0]
	if strings.Contains(ep.Prompt, "system-reminder") || strings.Contains(ep.Prompt, "按推荐开工") || !strings.Contains(ep.Prompt, "Reject invalid entrance animations") {
		t.Fatalf("expected cleaned substantive prompt, got %q", ep.Prompt)
	}
	if strings.Contains(ep.Summary, "不是内部功能") || strings.Contains(ep.Summary, "](internal/") || !strings.Contains(ep.Summary, "validate.go:42") {
		t.Fatalf("expected edit-turn summary with cleaned markdown link, got %q", ep.Summary)
	}
	if len(ep.Checks) != 1 || ep.Checks[0].Command != "go test ./internal/pkg/..." || ep.Checks[0].Status != "passed" {
		t.Fatalf("expected only compact go test check (ignoring ad-hoc swiftc), got %+v", ep.Checks)
	}
}
