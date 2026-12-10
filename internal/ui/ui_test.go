package ui

import (
	"bytes"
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
	"github.com/zzayne/theworld/internal/extmcp"
	"github.com/zzayne/theworld/internal/gitdiff"
	"github.com/zzayne/theworld/internal/sessions"
	"github.com/zzayne/theworld/internal/testutil"
	"github.com/zzayne/theworld/internal/tickets"
)

func TestTicketConnectorWorkflow(t *testing.T) {
	const secret = "ticket-test-credential"
	const id = "ENG-42"
	config := filepath.Join(t.TempDir(), "connectors.json")
	t.Setenv("THEWORLD_CONNECTORS_FILE", config)
	dir := t.TempDir()
	if err := exec.Command("git", "init", "-q", dir).Run(); err != nil {
		t.Fatal(err)
	}
	h := Handler(analyzer.Analyze(gitdiff.Snapshot{
		Root: dir, Commits: []gitdiff.Commit{{Hash: "abc123", Subject: id + " Preview controls", Files: []string{"preview.go"}}},
		Files: []gitdiff.File{{Path: "preview.go"}},
	}), "localhost")
	api := func(method, path, action string, body, out any) {
		t.Helper()
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(method, "http://localhost"+path, bytes.NewReader(data))
		req.Header.Set("X-Theworld-Action", action)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if strings.Contains(w.Body.String(), secret) {
			t.Fatalf("%s exposed the connector credential", path)
		}
		if w.Code != 200 {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
		}
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
	}
	var list struct {
		ConfigPath string `json:"config_path"`
		Connectors []extmcp.Connector
	}
	api("GET", "/api/connectors", "", nil, &list)
	if list.ConfigPath != config || len(list.Connectors) != 0 {
		t.Fatalf("initial config: %+v", list)
	}
	conn := extmcp.Connector{ID: "tracker", Name: "Tracker", Enabled: true, URL: testutil.TicketMCP(t, "Bearer "+secret), TicketPattern: `(?i)\beng-\d+\b`,
		Tool: "lookup", Headers: map[string]string{"Authorization": "Bearer " + secret}, Arguments: map[string]any{"issue_key": "{{ticket}}"}}
	type report struct {
		Themes           []analyzer.ThemeDossier
		Connectors       []extmcp.Connector
		FetchableTickets map[string]bool
	}
	var saved report
	api("POST", "/api/connectors", "save-connector", conn, &saved)
	assertMasked := func(cs []extmcp.Connector) {
		t.Helper()
		if len(cs) != 1 || cs[0].ID != conn.ID || cs[0].Headers["Authorization"] != "Bearer "+extmcp.SecretMask {
			t.Fatal("expected saved connector with masked Authorization")
		}
	}
	assertMasked(saved.Connectors)
	if !saved.FetchableTickets[id] {
		t.Fatal("custom Go regex should enable lookup in the workbench")
	}
	api("GET", "/api/connectors", "", nil, &list)
	assertMasked(list.Connectors)
	draft := list.Connectors[0]
	draft.Name = "Edited tracker"
	draft.Headers = map[string]string{"authorization": draft.Headers["Authorization"]}
	api("POST", "/api/connectors", "save-connector", draft, &saved)
	var found struct{ Tools []extmcp.ToolInfo }
	api("POST", "/api/connectors/discover", "discover-connector", draft, &found)
	if len(found.Tools) != 1 || found.Tools[0].Name != conn.Tool {
		t.Fatalf("discovered tools: %+v", found.Tools)
	}
	var trial struct{ Ticket tickets.Context }
	api("POST", "/api/connectors/test", "test-connector", map[string]any{"connector": draft, "ticket_id": "ENG-99"}, &trial)
	if trial.Ticket.ID != "ENG-99" || trial.Ticket.Title != "Details for ENG-99" {
		t.Fatalf("trial lookup: %+v", trial)
	}
	var fetch struct {
		Fetched []tickets.Context
		Report  report
	}
	api("POST", "/api/tickets/fetch", "fetch-tickets", map[string]any{"ids": []string{id}}, &fetch)
	if len(fetch.Report.Connectors) != 1 || fetch.Report.Connectors[0].Headers["authorization"] != "Bearer "+extmcp.SecretMask {
		t.Fatal("fetch report missing masked header after edit")
	}
	if len(fetch.Fetched) != 1 || len(fetch.Report.Themes) != 1 || len(fetch.Report.Themes[0].Tickets) != 1 {
		t.Fatalf("fetch response: %+v", fetch)
	}
	got := fetch.Fetched[0]
	if got.ID != id || got.Title != "Details for "+id || got.Status != "Open" || got.ConnectorName != draft.Name || fetch.Report.Themes[0].Tickets[0] != got {
		t.Fatalf("fetched and attached contexts: %+v, %+v", got, fetch.Report.Themes[0].Tickets)
	}
	cache, err := tickets.LoadCache(t.Context(), dir)
	if err != nil || len(cache) != 1 || cache[id] != got {
		t.Fatalf("cache: %+v, %v", cache, err)
	}
	var deleted report
	api("POST", "/api/connectors/delete", "delete-connector", map[string]string{"id": conn.ID}, &deleted)
	api("GET", "/api/connectors", "", nil, &list)
	if len(deleted.Connectors) != 0 || len(list.Connectors) != 0 || deleted.FetchableTickets[id] {
		t.Fatal("deleted connector still listed")
	}
}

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
	}{{"GET", "/", "", "", 200, "变更主题"}, {"GET", "/api/report", "", "", 200, "Themes"}, {"GET", "/api/export.md", "", "", 200, "AI Change Walkthrough"}, {"POST", "/api/refresh", "", "", 409, ""}, {"POST", "/api/refresh", "https://elsewhere", "refresh", 403, ""}, {"POST", "/api/refresh", "", "refresh", 200, ""}, {"GET", "/api/report", "", "", 200, "changed.sql"}, {"GET", "/api/export.md", "", "", 200, "DROP TABLE orders"}} {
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

func TestTurnFileFromRecordedCommit(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v", out, err)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q")
	if err := os.WriteFile(filepath.Join(dir, "earlier.go"), []byte("package example\n"), 0600); err != nil {
		t.Fatal(err)
	}
	git("add", "earlier.go")
	git("-c", "commit.gpgsign=false", "-c", "user.name=Test", "-c", "user.email=a@example.org", "commit", "-qm", "Earlier change")
	hash := git("rev-parse", "--short", "HEAD")
	r := analyzer.Analyze(gitdiff.Snapshot{Root: dir, Files: []gitdiff.File{{Path: "current.go"}},
		Sessions: []sessions.Episode{{Agent: "claude", SessionID: "s", TurnID: "turn-1", Commits: []string{hash}, Files: []string{"earlier.go", "current.go"}}}})
	h := Handler(r, "localhost")
	for _, tc := range []struct {
		file   string
		status int
	}{{"earlier.go", 200}, {"current.go", 204}, {"unknown.go", 404}} {
		url := "http://localhost/api/commit-file?theme=Working%20tree&commit=" + hash + "&file=" + tc.file
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", url, nil))
		if w.Code != tc.status || tc.status == 200 && !strings.Contains(w.Body.String(), "+package example") {
			t.Fatal(tc, w.Code, w.Body.String())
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
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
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
		req := httptest.NewRequest("POST", "http://localhost/api/dossiers", strings.NewReader(`{"theme":"Inline edit","files":["main.go"],"requirement":"Explain the input"}`))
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
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil || len(r.Themes) != 1 || r.Themes[0].Requirement.Source != "dossier" || r.Themes[0].Requirement.Text != "Explain the input" || r.Themes[0].RecordedBy != "human" {
		t.Fatal(w.Body.String(), err)
	}
	// Additional guide notes merge into the existing record.
	req := httptest.NewRequest("POST", "http://localhost/api/dossiers", strings.NewReader(`{"theme":"Inline edit","files":["main.go"],"approach_bullets":["Step A","Step B"],"tour_stops":[{"title":"Entry","file":"main.go","role":"core","why_look":"Trace startup"}]}`))
	req.Header.Set("X-Theworld-Action", "save")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	r = analyzer.Report{}
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil || len(r.Themes[0].TourStops) != 1 || r.Themes[0].TourStops[0].Title != "Entry" || r.Themes[0].TourStops[0].Role != "core" {
		t.Fatal(w.Body.String(), err)
	}
}

func TestSynthesizeTheme(t *testing.T) {
	dir := t.TempDir()
	if err := exec.Command("git", "init", "-q", dir).Run(); err != nil {
		t.Fatal(err)
	}
	aiSrv := testutil.HTTP(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"requirement\":\"补齐循环体删除\",\"approach\":\"递归查找循环子节点并清理悬空边\",\"approach_bullets\":[\"放开子节点校验\",\"重排边索引\"]}"}}]}`))
	})
	t.Setenv("THEWORLD_AI_URL", aiSrv)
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

func TestSynthesizeWithCLI(t *testing.T) {
	dir := t.TempDir()
	if err := exec.Command("git", "init", "-q", dir).Run(); err != nil {
		t.Fatal(err)
	}
	initial, err := dossier.Save(t.Context(), dir, dossier.Dossier{Theme: "Working tree", Key: "Working tree", Approach: "Explain startup"}, "human")
	if err != nil {
		t.Fatal(err)
	}
	h := Handler(analyzer.Analyze(gitdiff.Snapshot{Root: dir, Sessions: []sessions.Episode{{Agent: "claude", SessionID: "matched", TurnID: "one", Files: []string{"main.go"}, Prompt: "Trace application startup"}}, Dossiers: []dossier.Dossier{initial}, Files: []gitdiff.File{{Path: "main.go", Added: 1}}}), "localhost")
	for _, engine := range []string{"claude", "codex"} {
		bin := filepath.Join(dir, engine)
		if err := os.WriteFile(bin, []byte("#!/bin/sh\ngrep -q 'Trace application startup' || exit 1\necho '{\"requirement\":\"ok\",\"title\":\"Startup tour\"}'"), 0700); err != nil {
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
		if err != nil || len(rows) != 1 || rows[0].RecordedBy != "ai-"+engine || rows[0].Theme != "Startup tour" || rows[0].Approach != "Explain startup" {
			t.Fatal(rows, err)
		}
	}
}
