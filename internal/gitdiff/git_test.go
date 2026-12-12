package gitdiff

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRealSnapshots(t *testing.T) {
	dir := t.TempDir()
	run := func(a ...string) {
		t.Helper()
		c := exec.Command("git", a...)
		c.Dir = dir
		c.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_AUTHOR_NAME=Test", "GIT_COMMITTER_NAME=Test", "GIT_AUTHOR_EMAIL=t@example.org", "GIT_COMMITTER_EMAIL=t@example.org")
		if b, e := c.CombinedOutput(); e != nil {
			t.Fatalf("%s: %v", b, e)
		}
	}
	put := func(p, v string) {
		if e := os.WriteFile(filepath.Join(dir, p), []byte(v), 0600); e != nil {
			t.Fatal(e)
		}
	}
	get := func(o Options) Snapshot {
		s, e := Read(context.Background(), dir, o)
		if e != nil {
			t.Fatal(e)
		}
		return s
	}
	run("init", "-q")
	put("a.go", "package a\nfunc Work() int {\n return 1\n}\n")
	run("add", ".")
	if s := get(Options{}); len(s.Files) != 1 {
		t.Fatal(s)
	}
	if staged := get(Options{Staged: true}); staged.SnapshotID == "" || len(staged.Files) != 1 {
		t.Fatal("missing staged snapshot before the first commit")
	}
	run("commit", "-qm", "fixture")
	if snap := get(Options{Commits: 5}); len(snap.Commits) != 1 || len(snap.Files) != 1 {
		t.Fatal(snap)
	}
	put("a.go", "package a\nfunc Work() int {\n return 2\n}\n")
	run("add", ".")
	put("odd\tname", "line\n")
	prefix := "a\x00" + strings.Repeat("b", 8192)
	put("blob", prefix+"c")
	s := get(Options{})
	if len(s.Files) != 3 || !s.Files[1].Binary || s.Files[0].Symbols[0] != (Symbol{"Work", "modified"}) {
		t.Fatal(s)
	}
	if s.SnapshotID == "" || s.SnapshotID != get(Options{NoSessions: true}).SnapshotID {
		t.Fatal("session discovery changed the Git snapshot")
	}
	if plain := get(Options{SkipSnapshotID: true}); plain.SnapshotID != "" || len(plain.Files[1].binaryDigest) != 0 {
		t.Fatal("plain render hashed an untracked binary")
	}
	put("blob", prefix+"d")
	if s.SnapshotID == get(Options{}).SnapshotID {
		t.Fatal("missed a change beyond the untracked binary's prefix")
	}
	if selected := get(Options{File: "odd\tname"}); len(selected.Files) != 1 || selected.Files[0].Path != "odd\tname" {
		t.Fatal(selected.Files)
	}
	s = get(Options{Staged: true})
	if len(s.Files) != 1 || s.Files[0].Added != 1 || s.Files[0].Deleted != 1 {
		t.Fatal(s)
	}
	run("commit", "-qm", "second", "-m", "Requirement: Handle changes\n\nVerification: verified locally")
	span := get(Options{Commits: 2})
	if len(span.Commits) != 2 {
		t.Fatal(span.Commits)
	}
	for _, c := range span.Commits {
		snap := get(Options{Commit: c.Hash})
		short := strings.TrimPrefix(snap.Range, "commit ")
		if len(snap.Files) != 1 || snap.Files[0].Added < 0 || !strings.HasPrefix(c.Hash, short) || snap.Commits[0].Hash != c.Hash {
			t.Fatal(c, snap)
		}
	}
	run("checkout", "--detach", "-q")
	for _, o := range []Options{{Commit: "HEAD"}, {Base: "HEAD^", Head: "HEAD"}, {Commits: 1}} {
		s = get(o)
		if len(s.Commits) != 1 || s.Commits[0].Subject != "second" || s.Commits[0].Author != "Test" || len(s.Commits[0].Hash) < 40 || s.Commits[0].Date == "" || !strings.Contains(s.Commits[0].Body, "\n\nVerification:") || len(s.Commits[0].Files) != 1 || s.Commits[0].Files[0] != "a.go" {
			t.Fatal(s.Commits)
		}
		if len(s.Files) != 1 || s.Files[0].Status != "M" {
			t.Fatal(s)
		}
	}
	before := get(Options{}).SnapshotID
	for i := 0; i < 20; i++ {
		run("commit", "--allow-empty", "-qm", "follow-up")
	}
	if before == get(Options{}).SnapshotID {
		t.Fatal("working tree snapshot ignored a new HEAD with an identical tree")
	}
	if get(Options{Base: "HEAD^", Head: "HEAD"}).SnapshotID == get(Options{Base: "HEAD^^", Head: "HEAD^"}).SnapshotID {
		t.Fatal("distinct empty commit ranges produced the same snapshot")
	}
	if got := get(Options{Commits: 21}).Commits; len(got) != 21 || got[20].Subject != "second" {
		t.Fatal(got)
	}
	run("add", ".")
	run("commit", "-qm", "add other files")
	put("blob", prefix+"e")
	tracked := get(Options{}).SnapshotID
	put("blob", prefix+"f")
	if tracked == get(Options{}).SnapshotID {
		t.Fatal("missed a tracked binary change")
	}
	selected := get(Options{Commit: "HEAD", File: "odd\tname"})
	if len(selected.Commits[0].Files) != 2 || len(selected.Files) != 1 || selected.Files[0].Path != "odd\tname" {
		t.Fatalf("unexpected scope: %+v", selected)
	}
	if _, e := Read(context.Background(), dir, Options{Base: "--output=bad"}); e == nil {
		t.Fatal("accepted invalid ref")
	}
}
func TestSymbols(t *testing.T) {
	for _, line := range []string{"func (s Server) Serve()", "export const Serve =", "async def Serve():", "struct Serve {", "CREATE TABLE Serve (", "class Serve {"} {
		s := Symbols("@@ -0,0 +1 @@\n+" + line)
		if len(s) != 1 || s[0] != (Symbol{"Serve", "added"}) {
			t.Fatal(line, s)
		}
	}
}

func TestTimeWindows(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if b, e := cmd.CombinedOutput(); e != nil {
			t.Fatalf("%v: %s %v", args, b, e)
		}
	}
	run("init", "-q")
	run("config", "user.email", "a@example.org")
	run("config", "user.name", "A")
	now := time.Now()
	yesterday := now.AddDate(0, 0, -1)
	for i, c := range []struct {
		date         time.Time
		path, author string
	}{
		{now.AddDate(0, 0, -9), "root", "A"}, {yesterday, "foreign", "B"}, {now, "mine", "A"},
	} {
		stamp := c.date.Format(time.RFC3339)
		t.Setenv("GIT_AUTHOR_DATE", stamp)
		t.Setenv("GIT_COMMITTER_DATE", stamp)
		if e := os.WriteFile(filepath.Join(dir, c.path), []byte("test\n"), 0600); e != nil {
			t.Fatal(e)
		}
		run("add", ".")
		email := "a@example.org"
		if i == 1 {
			email = "b@example.org"
		}
		run("commit", "-qm", c.path, "--author", c.author+" <"+email+">")
	}
	for _, tc := range []struct {
		o     Options
		paths string
		n     int
	}{
		{Options{Since: "today"}, "mine", 1}, {Options{Since: "yesterday"}, "foreign", 1}, {Options{Since: "7d"}, "foreign mine", 2},
		{Options{Since: yesterday.Format(time.DateOnly), Until: yesterday.Format(time.DateOnly)}, "foreign", 1},
		{Options{Since: "2w"}, "foreign mine root", 3}, {Options{Until: "2000-01-01"}, "", 0}, {Options{Author: "me"}, "mine root", 2},
	} {
		s, e := Read(context.Background(), dir, tc.o)
		if e != nil {
			t.Fatal(e)
		}
		var paths []string
		for _, f := range s.Files {
			paths = append(paths, f.Path)
			if f.Added != 1 {
				t.Fatal(f)
			}
		}
		if got := strings.Join(paths, " "); got != tc.paths || len(s.Commits) != tc.n || s.Files == nil || s.Commits == nil {
			t.Fatalf("%+v: %+v", tc.o, s)
		}
	}
	for _, o := range []Options{{Since: "today", Staged: true}, {Until: "now", Commits: 1}, {Author: "A", Base: "HEAD"}, {Since: "7d", Head: "HEAD"}, {Since: "--all"}, {Until: "-1"}} {
		if _, err := Read(context.Background(), dir, o); err == nil {
			t.Fatal("accepted", o)
		}
	}
}

func TestBound(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 15, 33, 0, time.FixedZone("local", 8*3600))
	for _, tc := range []struct {
		v    string
		end  bool
		want string
	}{
		{"today", false, "2026-12-08 00:00:00"}, {"yesterday", false, "2026-12-07 00:00:00"}, {"24h", false, "2026-12-07T12:15:33+08:00"}, {"2w", false, "2026-11-24T12:15:33+08:00"}, {"2026-12-01", true, "2026-12-01 23:59:59"}, {"last monday", false, "last monday"},
	} {
		got, e := bound(tc.v, tc.end, now)
		if e != nil || got != tc.want {
			t.Fatal(tc, got, e)
		}
	}
}

func TestTimeWindowWithMergedBranch(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %v %s", args, err, b)
		}
	}
	date := func(day string) {
		for _, key := range []string{"GIT_AUTHOR_DATE", "GIT_COMMITTER_DATE"} {
			t.Setenv(key, "2026-11-"+day+"T12:00:00Z")
		}
	}
	commit := func(day, path string) {
		t.Helper()
		date(day)
		if err := os.WriteFile(filepath.Join(dir, path), []byte(path+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
		git("add", path)
		git("commit", "-qm", path)
	}
	git("init", "-q", "-b", "main")
	git("config", "user.email", "alex+dev@example.org")
	git("config", "user.name", "Alex")
	commit("01", "base")
	git("branch", "feature")
	t.Setenv("GIT_AUTHOR_EMAIL", "other-alex+dev@example.org")
	commit("02", "old-main")
	git("checkout", "-q", "feature")
	t.Setenv("GIT_AUTHOR_EMAIL", "alex+dev@example.org")
	commit("10", "new-side")
	git("checkout", "-q", "main")
	date("11")
	git("merge", "--no-ff", "--no-commit", "-q", "feature")
	commit("11", "merge-only")

	for _, tc := range []struct {
		o     Options
		want  string
		count int
	}{
		{Options{Since: "2026-11-09"}, "merge-only new-side", 2},
		{Options{Since: "2026-11-09", Author: "me"}, "merge-only new-side", 2},
		{Options{Since: "2026-11-11T00:00:00Z"}, "merge-only", 1},
		{Options{Author: "me"}, "base merge-only new-side", 3},
		{Options{Author: "other-alex"}, "old-main", 1},
		{Options{Until: "2026-11-10T23:59:59Z"}, "base new-side old-main", 3},
		{Options{Commits: 4, File: "new-side"}, "new-side", 4},
		{Options{Commit: "HEAD", File: "new-side"}, "new-side", 1},
	} {
		got, err := Read(t.Context(), dir, tc.o)
		if err != nil {
			t.Fatal(err)
		}
		var paths []string
		for _, f := range got.Files {
			paths = append(paths, f.Path)
			if f.Added != 1 || !strings.Contains(f.Diff, "+"+f.Path) {
				t.Fatalf("%+v: %+v", tc.o, f)
			}
		}
		if strings.Join(paths, " ") != tc.want || len(got.Commits) != tc.count {
			t.Errorf("%+v: files %v, %d commits", tc.o, paths, len(got.Commits))
		}
	}
}

func TestSelectedFileLimitsPatchReads(t *testing.T) {
	var patches int
	run := func(args ...string) (string, error) {
		if strings.Join(args[len(args)-2:], " ") != "-- only.go" {
			t.Fatalf("unscoped git read: %v", args)
		}
		switch args[1] {
		case "--name-status":
			return "M\x00only.go\x00", nil
		case "--numstat":
			return "1\t1\tonly.go\x00", nil
		case "--unified=3":
			patches++
			return "@@ -1 +1 @@\n-old\n+new\n", nil
		default:
			t.Fatalf("unexpected git command: %v", args)
			return "", nil
		}
	}
	files, err := readFiles(run, []string{"diff"}, "only.go")
	if err != nil || patches != 1 || len(files) != 1 || files[0].Deleted != 1 {
		t.Fatalf("%+v %v", files, err)
	}
}
