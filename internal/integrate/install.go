// Package integrate installs user-local agent integrations.
package integrate

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"

	skill "github.com/zzayne/theworld/skills/theworld"
)

type target struct{ name, path, detect string }

func targets(kind string) []target {
	desktop := ".config/Claude"
	if runtime.GOOS == "darwin" {
		desktop = "Library/Application Support/Claude"
	}
	if kind == "mcp" {
		return []target{{"claude", ".claude/.mcp.json", ".claude"}, {"codex", ".codex/config.toml", ".codex"}, {"cursor", ".cursor/mcp.json", ".cursor"}, {"antigravity", ".gemini/antigravity/mcp_config.json", ".gemini/antigravity"}, {"claude-desktop", desktop + "/claude_desktop_config.json", desktop}}
	}
	var ts []target
	for _, p := range []target{{"claude", "", ".claude/skills"}, {"codex", "", ".codex/skills"}, {"cursor", "", ".cursor/skills"}, {"agents", "", ".agents/skills"}, {"antigravity", "", ".gemini/config/skills"}} {
		p.path = p.detect + "/theworld/SKILL.md"
		ts = append(ts, p)
	}
	return ts
}
func Install(kind string, args []string, out io.Writer) error {
	fs := flag.NewFlagSet(kind+" install", flag.ContinueOnError)
	dry := fs.Bool("dry-run", false, "preview without writing")
	client := fs.String("client", "all", "agent client or all detected clients")
	var binary string
	if kind == "mcp" {
		fs.StringVar(&binary, "binary", "", "server executable path")
	}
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
	if kind == "mcp" {
		if binary == "" {
			binary, e = os.Executable()
			if e == nil {
				binary, e = filepath.EvalSymlinks(binary)
			}
		}
		if e != nil {
			return e
		}
		binary, e = filepath.Abs(binary)
		if e != nil {
			return e
		}
	}
	matched := false
	var failures []error
	for _, t := range targets(kind) {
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
		status, e := installOne(path, kind, t.name, binary, *dry)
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
		return fmt.Errorf("unknown %s client %q", kind, *client)
	}
	return errors.Join(failures...)
}
func installOne(path, kind, client, binary string, dry bool) (string, error) {
	old, e := os.ReadFile(path)
	exists := e == nil
	if !exists && !os.IsNotExist(e) {
		return "", e
	}
	var data []byte
	switch {
	case kind == "skill":
		data, e = skill.Read()
	case client == "codex":
		data, e = mergeTOML(old, binary)
	default:
		data, e = mergeJSON(old, binary, exists)
	}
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
func mergeJSON(old []byte, binary string, exists bool) ([]byte, error) {
	root := map[string]json.RawMessage{}
	servers := map[string]json.RawMessage{}
	if exists {
		if e := json.Unmarshal(old, &root); e != nil || root == nil {
			return nil, fmt.Errorf("expected JSON object")
		}
	}
	if raw, ok := root["mcpServers"]; ok {
		if e := json.Unmarshal(raw, &servers); e != nil || servers == nil {
			return nil, fmt.Errorf("expected mcpServers object")
		}
	}
	entry := struct {
		Command string   `json:"command"`
		Args    []string `json:"args"`
	}{binary, []string{"mcp"}}
	servers["theworld"], _ = json.Marshal(entry)
	root["mcpServers"], _ = json.Marshal(servers)
	b, e := json.MarshalIndent(root, "", "  ")
	return append(b, '\n'), e
}
