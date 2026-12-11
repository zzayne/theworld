// Package integrate installs the The World skill into local agent homes.
package integrate

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	skill "github.com/zzayne/theworld/skills/theworld"
)

type target struct{ name, path, detect string }

func targets() []target {
	return []target{
		{"claude", ".claude/skills/theworld/SKILL.md", ".claude/skills"},
		{"codex", ".codex/skills/theworld/SKILL.md", ".codex/skills"},
		{"cursor", ".cursor/skills/theworld/SKILL.md", ".cursor/skills"},
		{"antigravity", ".gemini/config/skills/theworld/SKILL.md", ".gemini/config/skills"},
		{"grok", ".grok/skills/theworld/SKILL.md", ".grok"},
		{"agents", ".agents/skills/theworld/SKILL.md", ".agents/skills"},
	}
}

// Install writes skills/theworld/SKILL.md into the selected agent skill directory.
func Install(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("skill install", flag.ContinueOnError)
	dry := fs.Bool("dry-run", false, "preview without writing")
	client := fs.String("client", "all", "claude, codex, cursor, antigravity, grok, agents, or all")
	if e := fs.Parse(args); e != nil {
		return e
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected install arguments")
	}
	home, e := os.UserHomeDir()
	if e != nil {
		return e
	}
	matched := false
	var failures []error
	for _, t := range targets() {
		if *client != "all" && t.name != *client {
			continue
		}
		matched = true
		if *client == "all" {
			s, e := os.Stat(filepath.Join(home, t.detect))
			if os.IsNotExist(e) || e == nil && !s.IsDir() {
				fmt.Fprintf(out, "%s skipped (undetected)\n", t.name)
				continue
			}
			if e != nil {
				failures = append(failures, e)
				continue
			}
		}
		path := filepath.Join(home, t.path)
		status, e := installSkill(path, *dry)
		if e != nil {
			failures = append(failures, fmt.Errorf("%s: %w", path, e))
			continue
		}
		if *dry {
			status = "dry-run " + status
		}
		fmt.Fprintf(out, "%s %s %s\n", t.name, status, path)
	}
	if !matched {
		return fmt.Errorf("unknown skill client %q", *client)
	}
	return errors.Join(failures...)
}

func installSkill(path string, dry bool) (string, error) {
	old, e := os.ReadFile(path)
	exists := e == nil
	if !exists && !os.IsNotExist(e) {
		return "", e
	}
	data, e := skill.Read()
	if e != nil {
		return "", e
	}
	if bytes.Equal(old, data) {
		return "skipped (current)", nil
	}
	status := "installed"
	if exists {
		status = "updated"
	}
	if dry {
		return status, nil
	}
	if exists {
		path, e = filepath.EvalSymlinks(path)
		if e != nil {
			return "", e
		}
	}
	dir := filepath.Dir(path)
	if e = os.MkdirAll(dir, 0700); e != nil {
		return "", e
	}
	f, e := os.CreateTemp(dir, ".theworld-*")
	if e != nil {
		return "", e
	}
	defer os.Remove(f.Name())
	if exists {
		var st os.FileInfo
		st, e = os.Stat(path)
		if e == nil {
			e = f.Chmod(st.Mode().Perm())
		}
	}
	if e == nil {
		_, e = f.Write(data)
	}
	ce := f.Close()
	if e != nil {
		return "", e
	}
	if ce != nil {
		return "", ce
	}
	return status, os.Rename(f.Name(), path)
}
