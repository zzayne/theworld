package integrate

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	skill "github.com/zzayne/theworld/skills/theworld"
)

func invoke(t *testing.T, args ...string) string {
	t.Helper()
	var b bytes.Buffer
	if err := Install(args, &b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestSkillDryRunAndGrok(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.Mkdir(filepath.Join(home, ".grok"), 0700); err != nil {
		t.Fatal(err)
	}
	preview := invoke(t, "--client", "grok", "--dry-run")
	if !strings.Contains(preview, "dry-run installed") {
		t.Fatal(preview)
	}
	entries, err := os.ReadDir(filepath.Join(home, ".grok"))
	if err != nil || len(entries) != 0 {
		t.Fatalf("dry run wrote %v: %v", entries, err)
	}
	installed := invoke(t, "--client", "all")
	if !strings.Contains(installed, "grok installed") || !strings.Contains(installed, "claude skipped") {
		t.Fatal(installed)
	}
	canonical := read(t, "../../skills/theworld/SKILL.md")
	embedded, err := skill.Read()
	got := read(t, filepath.Join(home, ".grok/skills/theworld/SKILL.md"))
	if err != nil || !bytes.Equal(canonical, embedded) || !bytes.Equal(canonical, got) {
		t.Fatal("skill mismatch", err)
	}
	if !strings.Contains(invoke(t, "--client", "grok"), "skipped (current)") {
		t.Fatal("repeated install")
	}
}

func TestUnknownClient(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if err := Install([]string{"--client", "mcp"}, ioDiscard()); err == nil {
		t.Fatal("accepted unknown client")
	}
}

func ioDiscard() *bytes.Buffer { return &bytes.Buffer{} }

func read(t *testing.T, p string) []byte {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
