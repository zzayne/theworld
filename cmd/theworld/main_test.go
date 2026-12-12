package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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
	if !strings.Contains(string(mustRun(t, "version")), "theworld 0.2.4") {
		t.Fatal("version")
	}
	code, _, err := runOutput(t, "tour")
	if code == 0 || err == nil {
		t.Fatal("old command still accepted")
	}
}

func TestGuideSnapshot(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	git(t, dir, "init", "-q")
	write := func(path, content string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	collectID := func(flags ...string) string {
		t.Helper()
		var payload analyzer.CollectPayload
		if err := json.Unmarshal(mustRun(t, append([]string{"collect", "--no-sessions"}, flags...)...), &payload); err != nil {
			t.Fatal(err)
		}
		return payload.SnapshotID
	}
	guide := filepath.Join(t.TempDir(), "guide.json")
	render := []string{"render", "--no-sessions", "--in", guide}
	reject := func(want string, flags ...string) {
		t.Helper()
		code, stdout, err := runOutput(t, append(render, flags...)...)
		if code == 0 || err == nil || !strings.Contains(err.Error(), want) || len(stdout) != 0 {
			t.Fatalf("%v: expected %q, got %d, %v, %d bytes", flags, want, code, err, len(stdout))
		}
	}

	write("sample", "original\n")
	git(t, dir, "add", "sample")
	git(t, dir, "commit", "-qm", "original")
	write(guide, `{"title":"Legacy"}`)
	reject("snapshot_id", "--check")
	if page := mustRun(t, append(render, "--out", "-")...); !strings.Contains(string(page), `"path":"sample"`) {
		t.Fatal("legacy render lost clean-tree fallback")
	}
	clean := collectID()
	if clean == "" {
		t.Fatal("missing clean tree snapshot")
	}
	write(guide, `{"snapshot_id":"`+clean+`"}`)
	if page := mustRun(t, append(render, "--out", "-")...); strings.Contains(string(page), `"path":"sample"`) {
		t.Fatal("pinned clean tree unexpectedly included a commit")
	}

	write("sample", "changed1\n")
	git(t, dir, "add", "sample")
	id := collectID()
	if id == clean || id != collectID("--with-diff") || collectID("--file", "sample") != "" {
		t.Fatal("only the full change set should identify a guide, regardless of patch visibility")
	}
	write(guide, `{"snapshot_id":"`+id+`","themes":[{"title":"Example","tour_stops":[{"file":"sample"}]}]}`)
	result := mustRun(t, append(render, "--check")...)
	if !strings.Contains(string(result), "Working tree") || strings.Contains(string(result), "<!DOCTYPE") {
		t.Fatalf("unexpected --check output: %.100s", result)
	}
	reject("snapshot_id", "--staged", "--check")
	reject("--out", "--check", "--out", "-")
	reject("--open", "--check", "--open")

	out := filepath.Join(t.TempDir(), "keep.html")
	write(out, "previous")
	staged := collectID("--staged")
	write("sample", "changed2\n") // Same path, status, size and line counts.
	reject("theworld collect", "--out", out)
	reject("snapshot_id", "--out", "-")
	if b, err := os.ReadFile(out); err != nil || string(b) != "previous" {
		t.Fatal("stale guide overwrote existing HTML")
	}
	write(guide, `{"snapshot_id":"`+staged+`"}`)
	mustRun(t, append(render, "--staged", "--check")...)
	write(guide, `{"snapshot_id":"`+staged+`","themes":[{"title":"Stale","tour_stops":[{"file":"gone"}],"causal_flow":{"after":[{"label":"Step","stop_id":"unknown"}]}}]}`)
	reject("2 warning", "--staged", "--check")
	mustRun(t, append(render, "--staged", "--out", "-")...)
}

func TestSharePreviewAndExport(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	git(t, dir, "init", "-q")
	write := func(path, data string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("chosen.go", "package sample\nfunc Public() {}\n")
	write("private-file", "omitted-content\n")
	var snapshot analyzer.CollectPayload
	if err := json.Unmarshal(mustRun(t, "collect", "--no-sessions"), &snapshot); err != nil {
		t.Fatal(err)
	}
	guide := filepath.Join(t.TempDir(), "guide.json")
	args := []string{"render", "--share", "--in", guide}
	prefix := `{"snapshot_id":"` + snapshot.SnapshotID + `","themes":[{`
	valid := prefix + `"title":"Show","tour_stops":[{"id":"one","file":"chosen.go"}],"files":["private-file","chosen.go"]}]}`
	write(guide, valid)
	preview := string(mustRun(t, append(args, "--check")...))
	if !strings.Contains(preview, "original need, design rationale, observable outcomes, verification results") {
		t.Fatalf("missing author guidance: %s", preview)
	}
	if !strings.Contains(preview, "chosen.go") || !strings.Contains(preview, "(untracked)") || !strings.Contains(preview, "1 of 2") || strings.Contains(preview, "<!DOCTYPE") {
		t.Fatalf("unexpected preview: %s", preview)
	}
	page := string(mustRun(t, append(args, "--out", "-")...))
	if !strings.HasPrefix(page, "<!DOCTYPE html>") || !strings.Contains(page, "func Public") || strings.Contains(page, "private-file") || strings.Contains(page, "omitted-content") {
		t.Fatal("wrong shared file set")
	}
	for _, bad := range []string{
		`{}`, prefix + `"files":["private-file"]}]}`,
		strings.ReplaceAll(valid, "chosen.go", "absent.go"),
		prefix + `"tour_stops":[{"file":"chosen.go"}],"examples":[{"input":"A","after":"B","stop_id":"wrong"}]}]}`,
	} {
		write(guide, bad)
		if code, b, err := runOutput(t, append(args, "--out", "-")...); code == 0 || err == nil || len(b) != 0 {
			t.Fatalf("invalid share accepted: %s", bad)
		}
	}
	write(guide, valid)
	write("private-file", "different content\n")
	if code, b, err := runOutput(t, append(args, "--out", "-")...); code == 0 || len(b) != 0 || err == nil || !strings.Contains(err.Error(), "snapshot_id") {
		t.Fatal("share bypassed the full snapshot check")
	}
}

func TestDemoWithoutGit(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("PATH", dir)
	for _, lang := range []string{"en", "zh"} {
		page := string(mustRun(t, "demo", "--lang", lang, "--out", "-"))
		for _, s := range []string{"<!DOCTYPE html>", `"language":"` + lang + `"`, "GET /previews/forest", "TestCardPreviews", "previews.ByID(id)"} {
			if !strings.Contains(page, s) {
				t.Errorf("demo missing %s", s)
			}
		}
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
		t.Fatal("demo wrote files in the current directory", files, err)
	}
	for _, args := range [][]string{{"demo", "--out", "-", "--open"}, {"demo", "--lang", "unknown"}} {
		if code, b, err := runOutput(t, args...); code == 0 || len(b) != 0 || err == nil {
			t.Fatal(args)
		}
	}
}

func TestDefaultPagesArePrivateAndUnique(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(name, dir)
	}
	first, err := writePage("first", "", "sample")
	if err != nil {
		t.Fatal(err)
	}
	second, err := writePage("second", "", "sample")
	if err != nil || first == second || filepath.Dir(first) != dir || !strings.HasSuffix(first, ".html") {
		t.Fatal(first, second, err)
	}
	if b, err := os.ReadFile(first); err != nil || string(b) != "first" {
		t.Fatal("first page overwritten", err)
	}
	if st, err := os.Stat(first); err != nil || runtime.GOOS != "windows" && st.Mode().Perm()&0077 != 0 {
		t.Fatal("temporary page permissions", st, err)
	}
}
