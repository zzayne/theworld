package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zzayne/theworld/internal/analyzer"
)

func runOutput(t *testing.T, args ...string) (int, []byte, error) {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "stdout")
	if err != nil {
		t.Fatal(err)
	}
	orig := os.Stdout
	os.Stdout = f
	code, runErr := run(args)
	os.Stdout = orig
	f.Close()
	b, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	return code, b, runErr
}

func mustRun(t *testing.T, args ...string) []byte {
	t.Helper()
	code, b, err := runOutput(t, args...)
	if err != nil || code != 0 {
		t.Fatalf("%v: exit %d, %v\n%s", args, code, err, b)
	}
	return b
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_AUTHOR_NAME=Test", "GIT_COMMITTER_NAME=Test", "GIT_AUTHOR_EMAIL=t@example.org", "GIT_COMMITTER_EMAIL=t@example.org")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s %v", args, out, err)
	}
}

func TestCollectAndRender(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	git(t, dir, "init", "-q")
	if err := os.WriteFile("preview.go", []byte("package preview\nfunc Show() {}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", "preview.go")
	git(t, dir, "commit", "-qm", "ENG-42 add preview")
	var payload analyzer.CollectPayload
	if err := json.Unmarshal(mustRun(t, "collect", "--no-sessions", "--commits", "1"), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Files) != 1 || payload.Files[0].Diff != "" || payload.Files[0].Path != "preview.go" {
		t.Fatalf("light collect: %+v", payload.Files)
	}
	if len(payload.TicketIDs) != 1 || payload.TicketIDs[0] != "ENG-42" {
		t.Fatalf("tickets: %+v", payload.TicketIDs)
	}
	full := mustRun(t, "collect", "--no-sessions", "--commits", "1", "--file", "preview.go")
	if err := json.Unmarshal(full, &payload); err != nil || !strings.Contains(payload.Files[0].Diff, "func Show") {
		t.Fatalf("file collect: %s %v", full, err)
	}
	out := filepath.Join(t.TempDir(), "tour.html")
	guide := filepath.Join(t.TempDir(), "guide.json")
	if err := os.WriteFile(guide, []byte(`{"title":"Preview","language":"zh","themes":[{"title":"Preview card","key":"ENG-42","input":"Show a preview","tickets":[{"id":"ENG-42","title":"Preview ticket","status":"Open"}],"tour_stops":[{"title":"Show","role":"core","file":"preview.go","why_look":"Entry point"}]}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	path := strings.TrimSpace(string(mustRun(t, "render", "--no-sessions", "--commits", "1", "--in", guide, "--out", out)))
	if path != out {
		t.Fatalf("path %q", path)
	}
	html, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	page := string(html)
	for _, want := range []string{"<!DOCTYPE html>", "func Show", "Preview ticket", "Entry point", "Show a preview", "theworld-data", "为什么变更", "Why this changed"} {
		if !strings.Contains(page, want) {
			t.Fatalf("html missing %q", want)
		}
	}
	next := filepath.Join(t.TempDir(), "tour-new.html")
	nextGuide := filepath.Join(t.TempDir(), "guide-new.json")
	if err := os.WriteFile(nextGuide, []byte(`{"title":"Preview","language":"zh","themes":[{"title":"Preview card","key":"ENG-42","why":"Callers need a preview","core_idea":"One function owns the preview","outputs":["Show renders the preview"],"reliability":{"summary":"No test run recorded","verified":["Function is committed"],"caveats":["No browser check"]},"tour_stops":[{"title":"Show","role":"core","file":"preview.go","summary":"This is the preview entry"}]}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	mustRun(t, "render", "--no-sessions", "--commits", "1", "--in", nextGuide, "--out", next)
	nextPage, err := os.ReadFile(next)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Callers need a preview", "One function owns the preview", "Show renders the preview", "No test run recorded", "This is the preview entry", "输出与可靠性"} {
		if !strings.Contains(string(nextPage), want) {
			t.Fatalf("new guide html missing %q", want)
		}
	}
	if strings.Contains(page, `src="http`) || strings.Contains(page, "googleapis") {
		t.Fatal("external reference")
	}
	stdout := string(mustRun(t, "render", "--no-sessions", "--commits", "1", "--out", "-"))
	if !strings.HasPrefix(stdout, "<!DOCTYPE html>") {
		t.Fatal(stdout[:min(80, len(stdout))])
	}
	code, _, err := runOutput(t, "render", "--out", "-", "--open")
	if code == 0 || err == nil || !strings.Contains(err.Error(), "--open") {
		t.Fatalf("expected --open conflict, code %d err %v", code, err)
	}
}

func TestCommitFlagAndVersion(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	git(t, dir, "init", "-q")
	git(t, dir, "commit", "--allow-empty", "-qm", "root")
	hash, err := exec.Command("git", "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	mustRun(t, "collect", "--no-sessions", "--commit", strings.TrimSpace(string(hash)))
	if !strings.Contains(string(mustRun(t, "version")), "theworld 0.2.0") {
		t.Fatal("version")
	}
	code, _, err := runOutput(t, "tour")
	if code == 0 || err == nil {
		t.Fatal("old command still accepted")
	}
}
