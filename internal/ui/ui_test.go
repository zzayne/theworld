package ui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zzayne/theworld/internal/analyzer"
	"github.com/zzayne/theworld/internal/dossier"
	"github.com/zzayne/theworld/internal/gitdiff"
	"github.com/zzayne/theworld/internal/sessions"
)

func TestWorkbench(t *testing.T) {
	host := "127.0.0.1:4173"
	dir := t.TempDir()
	if err := exec.Command("git", "init", "-q", dir).Run(); err != nil {
		t.Fatal(err)
	}
	h := Handler(analyzer.Analyze(gitdiff.Snapshot{Root: dir}), host)
	if err := os.WriteFile(filepath.Join(dir, "changed.sql"), []byte("DROP TABLE orders;"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		method, path, origin, action string
		code                         int
		body                         string
	}{{"GET", "/", "", "", 200, "变更主题"}, {"GET", "/api/report", "", "", 200, "CLEAR"}, {"GET", "/api/export.md", "", "", 200, "Acceptance"}, {"POST", "/api/run-gates", "https://elsewhere", "run", 403, ""}, {"POST", "/api/run-gates", "", "", 409, ""}, {"POST", "/api/run-gates", "", "run", 204, ""}, {"POST", "/api/refresh", "", "", 409, ""}, {"POST", "/api/refresh", "https://elsewhere", "refresh", 403, ""}, {"POST", "/api/refresh", "", "refresh", 200, ""}, {"GET", "/api/report", "", "", 200, "changed.sql"}, {"GET", "/api/export.md", "", "", 200, "DROP TABLE orders"}} {
		q := httptest.NewRequest(c.method, "http://"+host+c.path, nil)
		q.Header.Set("Origin", c.origin)
		q.Header.Set("X-Theworld-Action", c.action)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, q)
		if w.Code != c.code || !strings.Contains(w.Body.String(), c.body) {
			t.Fatal(c, w.Code, w.Body.String())
		}
	}
}

func TestRefreshScope(t *testing.T) {
	dir := t.TempDir()
	if err := exec.Command("git", "init", "-q", dir).Run(); err != nil {
		t.Fatal(err)
	}
	host := "localhost"
	h := Handler(analyzer.Analyze(gitdiff.Snapshot{Root: dir}), host)
	for _, tc := range []struct {
		body, scope string
		code        int
	}{
		{`{"since":"today"}`, "since today (0 commits)", 200}, {"", "since today (0 commits)", 200}, {`{"unknown":1}`, "since today (0 commits)", 400}, {"{}", "Working tree", 200},
	} {
		q := httptest.NewRequest("POST", "http://"+host+"/api/refresh", strings.NewReader(tc.body))
		q.Header.Set("X-Theworld-Action", "refresh")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, q)
		if w.Code != tc.code {
			t.Fatal(w.Code, w.Body.String())
		}
		w = httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "http://"+host+"/api/report", nil))
		if !strings.Contains(w.Body.String(), tc.scope) {
			t.Fatal(w.Body.String())
		}
	}
}

func TestHistoryAndCommitRefresh(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"-c", "user.name=Tester", "-c", "user.email=test@example.com", "commit", "--allow-empty", "-qm", "root"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if err := cmd.Run(); err != nil {
			t.Fatal(err)
		}
	}
	h := Handler(analyzer.Analyze(gitdiff.Snapshot{Root: dir}), "localhost")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "http://localhost/api/history", nil))
	var history gitdiff.RepoHistory
	if err := json.Unmarshal(w.Body.Bytes(), &history); err != nil || len(history.Commits) != 1 {
		t.Fatal(w.Body.String(), err)
	}
	hash := history.Commits[0].Hash
	q := httptest.NewRequest("POST", "http://localhost/api/refresh", strings.NewReader(`{"commit":"`+hash+`"}`))
	q.Header.Set("X-Theworld-Action", "refresh")
	for _, req := range []*http.Request{q, httptest.NewRequest("GET", "http://localhost/api/report", nil)} {
		w = httptest.NewRecorder()
		h.ServeHTTP(w, req)
		var got struct {
			Options gitdiff.Options
			Commits []gitdiff.Commit
			Range   string
		}
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || got.Options.Commit != hash || got.Range != "commit "+history.Commits[0].ShortHash || len(got.Commits) != 1 || got.Commits[0].Hash != hash {
			t.Fatal(w.Body.String(), err)
		}
	}
}

func TestEditDossier(t *testing.T) {
	dir := t.TempDir()
	if err := exec.Command("git", "init", "-q", dir).Run(); err != nil {
		t.Fatal(err)
	}
	h := Handler(analyzer.Analyze(gitdiff.Snapshot{Root: dir, Files: []gitdiff.File{{Path: "main.go"}}}), "localhost")
	for _, action := range []string{"", "save"} {
		req := httptest.NewRequest("POST", "http://localhost/api/dossiers", strings.NewReader(`{"theme":"Inline edit","files":["main.go"],"requirement":"Preserve supervisor notes"}`))
		req.Header.Set("X-Theworld-Action", action)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if action == "" && w.Code != 409 || action == "save" && w.Code != 200 {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "http://localhost/api/report", nil))
	var r analyzer.Report
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil || len(r.Themes) != 1 || r.Themes[0].Requirement.Source != "dossier" || r.Themes[0].Requirement.Text != "Preserve supervisor notes" || r.Themes[0].RecordedBy != "human" {
		t.Fatal(w.Body.String(), err)
	}
	// Verify decision, uncovered, approach_bullets, and tour_stops persist through POST /api/dossiers.
	req := httptest.NewRequest("POST", "http://localhost/api/dossiers", strings.NewReader(`{"theme":"Inline edit","files":["main.go"],"decision":"approved","uncovered":"E2E pending","approach_bullets":["Step A","Step B"],"tour_stops":[{"title":"Entry","file":"main.go","why_look":"Check init"}]}`))
	req.Header.Set("X-Theworld-Action", "save")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	r = analyzer.Report{}
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil || r.Themes[0].Decision != "approved" || r.Themes[0].Verification.Uncovered != "E2E pending" || len(r.Themes[0].TourStops) != 1 || r.Themes[0].TourStops[0].Title != "Entry" {
		t.Fatal(w.Body.String(), err)
	}
}

func TestSynthesizeTheme(t *testing.T) {
	dir := t.TempDir()
	if err := exec.Command("git", "init", "-q", dir).Run(); err != nil {
		t.Fatal(err)
	}
	aiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"requirement\":\"补齐循环体删除\",\"approach\":\"递归查找循环子节点并清理悬空边\",\"approach_bullets\":[\"放开子节点校验\",\"重排边索引\"]}"}}]}`))
	}))
	defer aiSrv.Close()
	t.Setenv("THEWORLD_AI_URL", aiSrv.URL)
	t.Setenv("THEWORLD_AI_KEY", "test-key")

	h := Handler(analyzer.Analyze(gitdiff.Snapshot{Root: dir, Files: []gitdiff.File{{Path: "workflow.go", Added: 12}}}), "localhost")
	req := httptest.NewRequest("POST", "http://localhost/api/themes/synthesize", strings.NewReader(`{"key":"Working tree","engine":"api"}`))
	req.Header.Set("X-Theworld-Action", "synthesize")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var got struct {
		analyzer.Report
		AIConfigured bool
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || !got.AIConfigured || len(got.Themes) != 1 || got.Themes[0].Requirement.Provenance != "ai-draft" || got.Themes[0].Requirement.Text != "补齐循环体删除" || len(got.Themes[0].Approach.Highlights) != 2 {
		t.Fatal(w.Body.String(), err)
	}
}

func TestVerifyTheme(t *testing.T) {
	dir := t.TempDir()
	if err := exec.Command("git", "init", "-q", dir).Run(); err != nil {
		t.Fatal(err)
	}
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module fixture\ngo 1.24\n")
	snapshot := gitdiff.Snapshot{Root: dir, Files: []gitdiff.File{{Path: "logic_test.go", Symbols: []gitdiff.Symbol{{Name: "TestTarget", Change: "modified"}}}}}
	r := analyzer.Analyze(snapshot)
	host := "localhost"
	h := Handler(r, host)
	for _, status := range []string{"passed", "failed"} {
		body := ""
		if status == "failed" {
			body = `t.Fatal("target failure")`
		}
		write("logic_test.go", "package fixture\nimport \"testing\"\nfunc TestTarget(t *testing.T){"+body+"}\nfunc TestUnrelated(t *testing.T){t.Fatal()}\n")
		q := httptest.NewRequest("POST", "http://"+host+"/api/themes/verify", strings.NewReader(`{"id":"`+r.Themes[0].ID+`"}`))
		q.Header.Set("X-Theworld-Action", "verify")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, q)
		if w.Code != 200 {
			t.Fatal(w.Code, w.Body.String())
		}
		var report analyzer.Report
		if err := json.Unmarshal(w.Body.Bytes(), &report); err != nil {
			t.Fatal(err)
		}
		v := report.Themes[0].Verification
		if v.Status != status || len(v.SessionChecks) != 1 || v.SessionChecks[0].Status != status || !strings.Contains(v.SessionChecks[0].Output, "RUN   TestTarget") || v.SessionChecks[0].DurationMS <= 0 {
			t.Fatalf("%+v", v)
		}
		rows, err := dossier.Load(q.Context(), dir)
		if err != nil || len(rows) != 1 || rows[0].VerificationStatus != status || len(rows[0].ExecutedChecks) != 1 {
			t.Fatal(rows, err)
		}
	}
}

func TestSynthesizeWithCLI(t *testing.T) {
	dir := t.TempDir()
	if err := exec.Command("git", "init", "-q", dir).Run(); err != nil {
		t.Fatal(err)
	}
	initial, err := dossier.Save(t.Context(), dir, dossier.Dossier{Theme: "Working tree", Key: "Working tree", Decision: "approved", VerificationStatus: "passed", VerificationResult: "local success", ExecutedChecks: []sessions.Check{{Command: "go test", Status: "passed"}}}, "human")
	if err != nil {
		t.Fatal(err)
	}
	h := Handler(analyzer.Analyze(gitdiff.Snapshot{Root: dir, Dossiers: []dossier.Dossier{initial}, Files: []gitdiff.File{{Path: "main.go", Added: 1}}}), "localhost")
	for _, engine := range []string{"claude", "codex"} {
		bin := filepath.Join(dir, engine)
		if err := os.WriteFile(bin, []byte("#!/bin/sh\ncat >/dev/null\necho '{\"requirement\":\"ok\",\"verification_result\":\"generated\"}'"), 0700); err != nil {
			t.Fatal(err)
		}
		t.Setenv("THEWORLD_"+strings.ToUpper(engine)+"_BIN", bin)
		req := httptest.NewRequest("POST", "http://localhost/api/themes/synthesize", strings.NewReader(`{"key":"Working tree","engine":"`+engine+`"}`))
		req.Header.Set("X-Theworld-Action", "synthesize")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != 200 {
			t.Fatal(w.Code, w.Body.String())
		}
		rows, err := dossier.Load(t.Context(), dir)
		if err != nil || len(rows) != 1 || rows[0].RecordedBy != "ai-"+engine || rows[0].Decision != "approved" || rows[0].VerificationResult != "local success" || len(rows[0].ExecutedChecks) != 1 {
			t.Fatal(rows, err)
		}
	}
}
