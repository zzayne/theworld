package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestFreezeExitPolicy(t *testing.T) {
	d := t.TempDir()
	if b, e := exec.Command("git", "init", "-q", d).CombinedOutput(); e != nil {
		t.Fatalf("%s: %v", b, e)
	}
	t.Chdir(d)
	if e := os.WriteFile(filepath.Join(d, "migration.sql"), []byte("DROP TABLE old;\n"), 0600); e != nil {
		t.Fatal(e)
	}
	for _, v := range []struct {
		args []string
		code int
	}{{[]string{"check", "--format", "json", "--fail-on", "high"}, 2}, {[]string{"freeze", "--fail-on", "critical"}, 2}, {[]string{"freeze", "--format", "markdown"}, 0}, {[]string{"freeze", "--staged", "--fail-on", "critical"}, 0}} {
		n, e := run(v.args)
		if e != nil || n != v.code {
			t.Fatal(v, n, e)
		}
	}
}

func TestInitAndPlainOutput(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if err := exec.Command("git", "init", "-q").Run(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("go.mod", []byte("module demo\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := run([]string{"init"}); err != nil {
		t.Fatal(err)
	}
	cfg, err := os.ReadFile(".theworld.json")
	if err != nil || !json.Valid(cfg) || !strings.Contains(string(cfg), "\"go\"") {
		t.Fatal(string(cfg), err)
	}
	if err = os.WriteFile(".theworld.json", []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = run([]string{"init"}); err == nil {
		t.Fatal("overwrote existing config")
	}
	cfg, _ = os.ReadFile(".theworld.json")
	if string(cfg) != "original" {
		t.Fatal(string(cfg))
	}
	if _, err = run([]string{"init", "--force"}); err != nil {
		t.Fatal(err)
	}
	for _, format := range []string{"text", "markdown", "json"} {
		f, err := os.CreateTemp(t.TempDir(), "stdout")
		if err != nil {
			t.Fatal(err)
		}
		orig := os.Stdout
		os.Stdout = f
		_, err = run([]string{"freeze", "--format", format})
		os.Stdout = orig
		f.Close()
		b, readErr := os.ReadFile(f.Name())
		if err != nil || readErr != nil || len(b) == 0 || strings.Contains(string(b), "\033") || format == "json" && !json.Valid(b) {
			t.Fatal(format, err, readErr, string(b))
		}
	}
}

func TestCommitFlag(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, args := range [][]string{{"init", "-q"}, {"-c", "user.name=Test", "-c", "user.email=t@example.org", "commit", "--allow-empty", "-qm", "root"}} {
		if err := exec.Command("git", args...).Run(); err != nil {
			t.Fatal(err)
		}
	}
	hash, err := exec.Command("git", "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	if code, err := run([]string{"freeze", "--commit", strings.TrimSpace(string(hash))}); err != nil || code != 0 {
		t.Fatal(code, err)
	}
}
