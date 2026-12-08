package integrate

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	skill "github.com/zzayne/theworld/skills/theworld"
)

func invoke(t *testing.T, kind string, args ...string) string {
	t.Helper()
	var b bytes.Buffer
	if err := Install(kind, args, &b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}
func read(t *testing.T, p string) []byte {
	t.Helper()
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func TestSkillAndDryRun(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	for _, kind := range []string{"skill", "mcp"} {
		invoke(t, kind, "--client", "codex", "--dry-run")
	}
	entries, e := os.ReadDir(home)
	if e != nil || len(entries) != 0 {
		t.Fatalf("dry run wrote %v: %v", entries, e)
	}
	invoke(t, "skill", "--client", "codex")
	canonical := read(t, "../../skills/theworld/SKILL.md")
	embedded, e := skill.Read()
	if e != nil || !bytes.Equal(canonical, embedded) || !bytes.Equal(canonical, read(t, filepath.Join(home, ".codex/skills/theworld/SKILL.md"))) {
		t.Fatal("skill mismatch", e)
	}
}
func TestJSONDiscovery(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".cursor")
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	p := filepath.Join(dir, "mcp.json")
	orig := `{"large":12345678901234567890,"mcpServers":{"other":{"command":"keep"}}}`
	if e := os.WriteFile(p, []byte(orig), 0600); e != nil {
		t.Fatal(e)
	}
	invoke(t, "mcp", "--binary", "/tmp/world", "--dry-run")
	if string(read(t, p)) != orig {
		t.Fatal("dry run edited config")
	}
	invoke(t, "mcp", "--binary", "/tmp/world")
	b := string(read(t, p))
	for _, v := range []string{"12345678901234567890", "keep", "other", "/tmp/world", "theworld"} {
		if !strings.Contains(b, v) {
			t.Fatal(b)
		}
	}
	if !strings.Contains(invoke(t, "mcp", "--binary", "/tmp/world"), "cursor skipped (current)") {
		t.Fatal("repeated install")
	}
}
func TestCodexInstall(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	p := filepath.Join(home, ".codex/config.toml")
	invoke(t, "mcp", "--client", "codex", "--binary", "/first")
	original := string(read(t, p))
	prefix := "model = \"existing\"\nnotes = '''\n[mcp_servers.theworld]\n'''\n"
	suffix := "env = {KEEP = '1'}\n[another]\ncommand = 'keep'\n"
	if err := os.WriteFile(p, []byte(prefix+original+suffix), 0600); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		invoke(t, "mcp", "--client", "codex", "--binary", "/new")
		if got := string(read(t, p)); got != prefix+strings.Replace(original, "/first", "/new", 1)+suffix {
			t.Fatal(got)
		}
	}
}

func TestConflictingInlineTablePreserved(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.toml")
	original := "mcp_servers = { other = { command = 'keep' } }\n"
	if err := os.WriteFile(p, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := installOne(p, "mcp", "codex", "/bin/theworld", false); err == nil || string(read(t, p)) != original {
		t.Fatal("expected conflict with original file preserved", err)
	}
}
