package sessions

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCodexDesktopTurnsAndExecutedChecks(t *testing.T) {
	repo := t.TempDir()
	profile := t.TempDir()
	t.Setenv("CODEX_HOME", profile)
	dir := filepath.Join(profile, "sessions")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	log, err := os.Create(filepath.Join(dir, "desktop.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	type obj = map[string]any
	logRow := func(kind, ts string, payload obj) {
		t.Helper()
		if err := json.NewEncoder(log).Encode(obj{"type": kind, "timestamp": ts, "payload": payload}); err != nil {
			t.Fatal(err)
		}
	}
	item := func(details obj) {
		logRow("event_msg", "2026-12-08T10:02:00Z", obj{"type": "item_completed", "item": details})
	}
	run := func(cmd, cwd, status string, exit any) {
		item(obj{"type": "CommandExecution", "command": []string{"/bin/zsh", "-lc", cmd}, "cwd": cwd,
			"status": status, "exit_code": exit, "aggregated_output": "SECRET=example",
			"duration": obj{"secs": 1, "nanos": 8000000}})
	}
	logRow("session_meta", "", obj{"id": "desktop", "cwd": repo})
	logRow("event_msg", "2026-12-08T10:00:00Z", obj{"type": "task_started", "turn_id": "first"})
	logRow("event_msg", "", obj{"type": "user_message", "message": "修复导入"})
	item(obj{"type": "FileChange", "status": "completed", "changes": obj{
		filepath.Join(repo, "a.go"): obj{"type": "update", "move_path": filepath.Join(repo, "b.go")}}})
	run("go test ./a", repo, "failed", 1)
	run("go test ./b -run '^(TestOne|TestTwo)$'", repo, "completed", 0)
	run("go vet ./...", repo, "inProgress", nil)
	run("go build ./...", filepath.Dir(repo), "completed", 0)
	run("rg 'go test' README.md", repo, "completed", 0)
	run("go test ./broken | tail -1", repo, "completed", 0)
	logRow("response_item", "", obj{"type": "custom_tool_call_output", "call_id": "read",
		"output": "test fixture: [main 729d4769] synthetic commit"})
	// A media event above the line limit must not hide the final reply or later turns.
	logRow("response_item", "", obj{"type": "image", "data": strings.Repeat("a", 8<<20)})
	logRow("event_msg", "2026-12-08T10:03:00Z", obj{"type": "task_complete", "last_agent_message": "按文件类型选择导入器。\n- 保留旧格式"})
	logRow("event_msg", "2026-12-08T11:00:00Z", obj{"type": "task_started", "turn_id": "second"})
	logRow("event_msg", "", obj{"type": "user_message", "message": "更新菜单"})
	run("npm test", filepath.Join(repo, "web"), "failed", 1)
	run("npm test", filepath.Join(repo, "web"), "completed", 0)
	logRow("event_msg", "2026-12-08T11:02:00Z", obj{"type": "task_complete", "last_agent_message": "菜单改用系统快捷键。"})
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}
	opts := Options{ClaudeDir: t.TempDir(), AntigravityDir: t.TempDir()}
	d, err := Inspect(context.Background(), repo, opts)
	if err != nil || len(d.Episodes) != 2 || d.Sources[0].Dir != dir {
		t.Fatalf("profile discovery: %+v, %v", d, err)
	}
	second, first := d.Episodes[0], d.Episodes[1]
	if first.SessionID != second.SessionID || first.TurnID != "first" || first.Prompt != "修复导入" || first.Summary != "按文件类型选择导入器。" ||
		!slices.Equal(first.Files, []string{"a.go", "b.go"}) || len(first.Commits) != 0 || first.EndedAt != "2026-12-08T10:03:00Z" {
		t.Fatalf("first turn: %+v", first)
	}
	if len(first.Checks) != 2 || first.Checks[0].Command != "go test ./a" || first.Checks[0].Status != "failed" ||
		first.Checks[1].Status != "passed" || first.Checks[1].DurationMS != 1008 || strings.Contains(first.Checks[1].Output, "example") {
		t.Fatalf("first checks: %+v", first.Checks)
	}
	if second.TurnID != "second" || second.Prompt != "更新菜单" || second.Summary != "菜单改用系统快捷键。" || len(second.Files) != 0 ||
		len(second.Checks) != 1 || second.Checks[0].Command != `cd "web" && npm test` || second.Checks[0].Status != "passed" {
		t.Fatalf("second turn: %+v", second)
	}
	opts.CodexDir = t.TempDir()
	d, err = Inspect(context.Background(), repo, opts)
	if err != nil || len(d.Episodes) != 0 || d.Sources[0].Dir != opts.CodexDir {
		t.Fatalf("explicit store: %+v, %v", d, err)
	}
}

func TestAntigravityBackgroundCommandStaysWithItsTurn(t *testing.T) {
	root := t.TempDir()
	raw := strings.Join([]string{
		`{"type":"USER_INPUT","content":"Read the module list"}`,
		`{"type":"PLANNER_RESPONSE","tool_calls":[{"name":"run_command","args":{"CommandLine":"ls ` + root + `"}}]}`,
		`{"type":"GENERIC","content":"task id: bg1"}`,
		`{"type":"USER_INPUT","content":"Document the selected module"}`,
		`{"type":"PLANNER_RESPONSE","tool_calls":[{"name":"edit_file","args":{"Path":"` + filepath.Join(root, "module.md") + `"}}]}`,
		`{"type":"SYSTEM_MESSAGE","content":"Task id \"bg1\" finished with result: modules"}`,
	}, "\n")
	turns := parseAntigravityTranscript("id/.system_generated/logs/transcript.jsonl", []byte(raw), newRepoMatcher(t.Context(), root, Options{}))
	if len(turns) != 2 || turns[0].TurnID != "turn-1" || turns[1].TurnID != "turn-2" || len(turns[0].Checks) != 1 ||
		turns[0].Checks[0].Output != "modules" || len(turns[1].Checks) != 0 {
		t.Fatal(turns)
	}
}

func TestClaudeCommandFollowedByTextBlock(t *testing.T) {
	root := t.TempDir()
	log := filepath.Join(root, "session.jsonl")
	input := strings.Join([]string{
		`{"type":"user","cwd":"` + root + `","sessionId":"s","gitBranch":"first","message":{"content":"List available modules"}}`,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Bash","id":"cmd","input":{"command":"ls modules"}}]}}`,
		`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"cmd","content":"billing"}]}}`,
		`{"type":"user","message":{"content":"ok"}}`,
		`{"type":"user","gitBranch":"second","message":{"content":[{"type":"text","text":"Document billing"}]}}`,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Write","input":{"file_path":"` + filepath.Join(root, "billing.md") + `"}}]}}`,
	}, "\n")
	if err := os.WriteFile(log, []byte(input), 0600); err != nil {
		t.Fatal(err)
	}
	turns := parseClaudeSession(t.Context(), log, newRepoMatcher(t.Context(), root, Options{}))
	if len(turns) != 2 || turns[0].Branch != "first" || turns[0].Checks[0].Command != "ls modules" || len(turns[0].Files) != 0 ||
		turns[1].TurnID != "turn-2" || turns[1].Prompt != "Document billing" || turns[1].Branch != "second" || !slices.Equal(turns[1].Files, []string{"billing.md"}) {
		t.Fatal(turns)
	}
}

func TestCodexLegacyExitEvidence(t *testing.T) {
	for _, tc := range []struct{ output, want string }{
		{`{"output":"failed","metadata":{"exit_code":1}}`, "failed"},
		{"Process exited with code 0\nOutput:\nok", "passed"},
		{"Process running with session ID 42\nOutput:\nProcess exited with code 0", ""},
		{"Script completed\nOutput:\nall good", ""},
	} {
		ck, ok := legacyCodexCheck("go test ./...", tc.output, "")
		if ck.Status != tc.want || ok != (tc.want != "") {
			t.Errorf("output %q: %+v, %t", tc.output, ck, ok)
		}
	}
	prompt := cleanPrompt(`<send_user_message_question_reply>[{"questionItemId":"call_42","question":"更新哪一端？","answer":"移动端"}]</send_user_message_question_reply>`, 320)
	if prompt != "更新哪一端？ 移动端" {
		t.Fatalf("question reply: %q", prompt)
	}
}

func TestMatchNestedWorktree(t *testing.T) {
	root := t.TempDir()
	wt := filepath.Join(root, ".claude", "worktrees", "topic")
	m := newRepoMatcher(t.Context(), root, Options{Worktrees: []string{wt}})
	if got, ok := m.matchCwd(filepath.Join(wt, "api"), ""); !ok || got != cleanPath(wt) {
		t.Fatalf("matched %q, want worktree %q", got, wt)
	}
}

func TestCheckRequiresOutcome(t *testing.T) {
	yes, no := true, false
	for _, tc := range []struct {
		out     string
		isError *bool
		want    string
	}{
		{"", nil, "unknown"},
		{"ok", nil, "unknown"},
		{"Command running in background with ID: abc", &no, "running"},
		{"Process running with session ID 42\nOutput:\nFAIL", nil, "running"},
		{"Output:\nProcess exited with code 0", nil, "unknown"},
		{"FAIL\nexit status 1", nil, "failed"},
		{"exit status 2", nil, "failed"},
		{"--- FAIL: TestExample", &no, "failed"},
		{"Exit code: 1", &no, "failed"},
		{"Process exited with code 0", &yes, "failed"},
		{"Command exited with code 0\nCommand output:\nok", nil, "passed"},
		{"Executed 2 tests, with 0 failures", &no, "passed"},
	} {
		if got := inferCheckStatus(tc.out, tc.isError); got != tc.want {
			t.Errorf("%q got %s, want %s", tc.out, got, tc.want)
		}
	}
}

func TestVerificationChecks(t *testing.T) {
	got := VerificationChecks([]Check{
		{Command: "ls", Status: "passed"},
		{Command: "rg 'go test' README.md", Status: "passed"},
		{Command: "go test ./... | tail -5", Status: "passed"},
		{Command: "cd api && go test ./...", Status: "unknown"},
		{Command: `cd "web app" && npm test`, Status: "failed"},
		{Command: "make check", Status: "passed"},
	})
	if len(got) != 3 || got[0].Status != "unknown" || got[1].Status != "failed" || got[2].Command != "make check" {
		t.Fatal(got)
	}
}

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
		`{"type":"response_item","timestamp":"2026-12-08T10:02:05Z","payload":{"type":"custom_tool_call_output","call_id":"c2","output":[{"type":"input_text","text":"Script completed\nCommand exited with code 0\nok\tgithub.com/example/internal/workflow\t0.4s"}]}}`,
		`{"type":"response_item","payload":{"type":"function_call","name":"exec_command","call_id":"commit","arguments":"{\"cmd\":\"git commit -m fix\"}"}}`,
		`{"type":"response_item","payload":{"type":"function_call_output","call_id":"commit","output":"Process exited with code 0\n[main 729d4769] fix loop body delete"}}`,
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
	if ag.TurnID != "turn-1" || ag.Prompt != "Fix HEIC thumbnail decoding" || !slices.Contains(ag.Files, "internal/server/icloud.go") || len(ag.Checks) != 1 || ag.Checks[0].Status != "passed" {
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

func TestClaudeSplitsEditAndFollowupTurns(t *testing.T) {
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
	if err != nil || len(eps) != 2 {
		t.Fatalf("expected 2 episodes, got %d (%v)", len(eps), err)
	}
	followup, ep := eps[0], eps[1]
	if ep.TurnID != "turn-1" || followup.TurnID != "turn-2" || !strings.Contains(followup.Prompt, "internal-only") ||
		len(followup.Files) != 0 || len(followup.Checks) != 0 || ep.SessionID != followup.SessionID || ep.Branch != followup.Branch ||
		ep.EndedAt >= followup.StartedAt {
		t.Fatal(eps)
	}
	if strings.Contains(ep.Prompt, "system-reminder") || strings.Contains(ep.Prompt, "按推荐开工") || !strings.Contains(ep.Prompt, "Reject invalid entrance animations") {
		t.Fatalf("expected cleaned substantive prompt, got %q", ep.Prompt)
	}
	if strings.Contains(ep.Summary, "不是内部功能") || strings.Contains(ep.Summary, "](internal/") || !strings.Contains(ep.Summary, "validate.go:42") {
		t.Fatalf("expected edit-turn summary with cleaned markdown link, got %q", ep.Summary)
	}
	if len(ep.Checks) != 2 || !strings.Contains(ep.Checks[0].Command, "go test ./internal/pkg/...") || ep.Checks[1].Command != "swiftc -O cr.swift -o cr" {
		t.Fatalf("expected both observed Bash commands, got %+v", ep.Checks)
	}
}
