package gates

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDetectRun(t *testing.T) {
	d := t.TempDir()
	put := func(p, s string) {
		if e := os.WriteFile(filepath.Join(d, p), []byte(s), 0600); e != nil {
			t.Fatal(e)
		}
	}
	for _, p := range []string{"go.mod", "package.json", "pyproject.toml", "Cargo.toml"} {
		put(p, "")
	}
	gs, e := Detect(d)
	if len(gs) != 4 || e != nil {
		t.Fatal(gs, e)
	}
	put(".theworld.json", `{"gates":[{"name":"toolchain","command":["go","version"]},{"name":"missing","command":["theworld-nonexistent"]}]}`)
	r, e := Run(context.Background(), d)
	if e != nil || r[0].Status != "passed" || r[1].Status != "failed" {
		t.Fatal(r, e)
	}
	put(".theworld.json", "{")
	if _, e = Detect(d); e == nil {
		t.Fatal("accepted broken config")
	}
}
func TestTail(t *testing.T) {
	var b tail
	b.Write([]byte(strings.Repeat("x", 9000)))
	b.Write([]byte("end"))
	if len(b) != 8192 || !strings.HasSuffix(string(b), "end") {
		t.Fatal(len(b))
	}
}

func TestCancelledGate(t *testing.T) {
	d := t.TempDir()
	if e := os.WriteFile(filepath.Join(d, ".theworld.json"), []byte(`{"gates":[{"name":"version","command":["go","version"]}]}`), 0600); e != nil {
		t.Fatal(e)
	}
	c, cancel := context.WithCancel(context.Background())
	cancel()
	r, e := Run(c, d)
	if e != nil || len(r) != 1 || r[0].Status != "context canceled" {
		t.Fatal(r, e)
	}
}

func TestTargetValidation(t *testing.T) {
	dir := t.TempDir()
	if err := os.Symlink(t.TempDir(), filepath.Join(dir, "external")); err != nil {
		t.Fatal(err)
	}
	for _, target := range []Target{{Tool: "go", Path: "../escape"}, {Tool: "go", Path: "/tmp"}, {Tool: "go", Path: "-flag"}, {Tool: "node", Path: "--inspect.test.js"}, {Tool: "go", Path: "external"}, {Tool: "go", Path: ".", Tests: []string{"TestA|.*"}}, {Tool: "sh", Path: "."}} {
		if _, err := RunTargets(context.Background(), dir, []Target{target}); err == nil {
			t.Fatal(target)
		}
	}
}
