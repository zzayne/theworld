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
	run("commit", "-qm", "fixture")
	if snap := get(Options{Commits: 5}); len(snap.Commits) != 1 || len(snap.Files) != 1 {
		t.Fatal(snap)
	}
	put("a.go", "package a\nfunc Work() int {\n return 2\n}\n")
	run("add", ".")
	put("odd\tname", "line\n")
	put("blob", "a\x00b")
	s := get(Options{})
	if len(s.Files) != 3 || !s.Files[1].Binary || s.Files[0].Symbols[0] != (Symbol{"Work", "modified"}) {
		t.Fatal(s)
	}
	s = get(Options{Staged: true})
	if len(s.Files) != 1 || s.Files[0].Added != 1 || s.Files[0].Deleted != 1 {
		t.Fatal(s)
	}
	run("commit", "-qm", "second", "-m", "Requirement: Handle changes\n\nVerification: verified locally")
	h, err := History(context.Background(), dir, 0)
	if err != nil || h.RepoName != filepath.Base(dir) || h.Branch == "" || len(h.Commits) != 2 || len(h.Authors) != 1 || h.Authors[0] != "Test" {
		t.Fatal(h, err)
	}
	for _, c := range h.Commits {
		snap := get(Options{Commit: c.Hash})
		if c.FilesChanged != 1 || c.Added != snap.Files[0].Added || c.Deleted != snap.Files[0].Deleted || snap.Commits[0].Hash != c.Hash || snap.Range != "commit "+c.ShortHash {
			t.Fatal(c, snap)
		}
	}
	run("checkout", "--detach", "-q")
	limited, err := History(context.Background(), dir, 1)
	if err != nil || len(limited.Commits) != 1 || limited.Branch != limited.Commits[0].ShortHash {
		t.Fatal(limited, err)
	}
	for _, o := range []Options{{Commit: "HEAD"}, {Base: "HEAD^", Head: "HEAD"}, {Commits: 1}} {
		s = get(o)
		if len(s.Commits) != 1 || s.Commits[0].Subject != "second" || s.Commits[0].Author != "Test" || len(s.Commits[0].Hash) < 40 || s.Commits[0].Date == "" || !strings.Contains(s.Commits[0].Body, "\n\nVerification:") || len(s.Commits[0].Files) != 1 || s.Commits[0].Files[0] != "a.go" {
			t.Fatal(s.Commits)
		}
		if len(s.Files) != 1 || s.Files[0].Status != "M" {
			t.Fatal(s)
		}
	}
	for i := 0; i < 20; i++ {
		run("commit", "--allow-empty", "-qm", "follow-up")
	}
	if got := get(Options{Commits: 21}).Commits; len(got) != 21 || got[20].Subject != "second" {
		t.Fatal(got)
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
