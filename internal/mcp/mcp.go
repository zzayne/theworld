// Package mcp serves newline-delimited MCP messages on standard streams.
package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"github.com/zzayne/theworld/internal/dossier"
	"io"
	"os"
	"path/filepath"
	"slices"

	"github.com/zzayne/theworld/internal/analyzer"
	"github.com/zzayne/theworld/internal/gates"
	"github.com/zzayne/theworld/internal/gitdiff"
	"github.com/zzayne/theworld/internal/policy"
)

type request struct {
	JSONRPC, Method string
	ID              json.RawMessage
	Params          struct {
		Name, ProtocolVersion string
		Arguments             json.RawMessage
	}
}

func Serve(ctx context.Context, dir string, in io.Reader, out io.Writer) error {
	s := bufio.NewScanner(in)
	s.Buffer(make([]byte, 4096), 1<<20)
	enc := json.NewEncoder(out)
	for s.Scan() {
		var q request
		err := json.Unmarshal(s.Bytes(), &q)
		res := map[string]any{"jsonrpc": "2.0", "id": q.ID}
		fail := func(code int, msg string) { res["error"] = map[string]any{"code": code, "message": msg} }
		switch {
		case err != nil:
			fail(-32700, "Parse error")
		case q.JSONRPC != "2.0" || q.Method == "":
			fail(-32600, "Invalid request")
		case q.ID == nil:
			continue
		case q.Method == "initialize":
			v := q.Params.ProtocolVersion
			switch v {
			case "2024-11-05", "2025-03-26", "2025-06-18":
			default:
				v = "2025-06-18"
			}
			res["result"] = map[string]any{"protocolVersion": v, "serverInfo": map[string]string{"name": "theworld", "version": "0.1.0"}, "capabilities": map[string]any{"tools": map[string]any{}}}
		case q.Method == "ping":
			res["result"] = struct{}{}
		case q.Method == "tools/list":
			var ts []any
			for _, t := range catalog {
				ts = append(ts, map[string]any{"name": t.name, "description": t.description, "inputSchema": t.schema()})
			}
			res["result"] = map[string]any{"tools": ts}
		case q.Method == "tools/call":
			t, args, err := parse(q.Params.Name, q.Params.Arguments)
			if err != nil {
				fail(-32602, err.Error())
				break
			}
			value, e := call(ctx, dir, t, args)
			if e != nil {
				value = e.Error()
			}
			res["result"] = map[string]any{"isError": e != nil, "content": []any{map[string]string{"type": "text", "text": value}}}
		default:
			fail(-32601, "Method not found")
		}
		if e := enc.Encode(res); e != nil {
			return e
		}
	}
	return s.Err()
}

type tool struct {
	name, description string
	fields            []string
}

var catalog = []tool{
	{"theworld_record_dossier", "Record or refine a change theme, requirement, approach, verification evidence, and guided code tour stops.", []string{"theme", "key", "requirement", "approach", "approach_bullets", "verification_method", "verification_result", "verification_status", "uncovered", "tour_stops", "files", "commits"}},
	{"theworld_freeze", "Analyze changes using repository policy. Return a Markdown acceptance report or the full JSON report.", []string{"base", "head", "staged", "commit", "commits", "since", "until", "author", "format"}},
	{"theworld_file_diff", "Inspect one changed repository-relative path, including unified diff, symbols, layer and file-specific findings.", []string{"base", "head", "staged", "commit", "commits", "since", "until", "author", "path"}},
	{"theworld_run_gates", "Execute configured or detected verification commands in the checkout and return JSON results.", nil},
	{"theworld_init", "Write starter .theworld.json at the repository root. Set force to replace an existing policy.", []string{"force"}},
}
var properties = map[string]map[string]any{
	"dir":     {"type": "string", "description": "Target repository directory. Defaults to the server working directory."},
	"base":    {"type": "string", "description": "Base Git revision."},
	"head":    {"type": "string", "description": "Head Git revision."},
	"staged":  {"type": "boolean", "description": "Review index changes only."},
	"since":   {"type": "string", "description": "Start of window, e.g. today, yesterday, 7d or YYYY-MM-DD."},
	"until":   {"type": "string", "description": "Inclusive end of commit window."},
	"author":  {"type": "string", "description": "Git author pattern or me."},
	"commit":  {"type": "string", "description": "Inspect one exact commit."},
	"commits": {"type": "integer", "description": "Number of commits back from HEAD."},
	"format":  {"type": "string", "enum": []string{"markdown", "json"}, "default": "markdown"},
	"path":    {"type": "string", "description": "Exact path from the freeze report."},
	"force":   {"type": "boolean", "default": false},
}

func (t tool) schema() map[string]any {
	p := map[string]any{"dir": properties["dir"]}
	for _, k := range t.fields {
		p[k] = properties[k]
	}
	if t.name == "theworld_record_dossier" {
		for _, k := range t.fields {
			p[k] = map[string]any{"type": "string"}
		}
		p["verification_status"] = map[string]any{"type": "string", "enum": []string{"passed", "partial", "failed", "unverified"}}
		for _, k := range []string{"files", "commits", "approach_bullets"} {
			p[k] = map[string]any{"type": "array", "items": map[string]string{"type": "string"}}
		}
		p["tour_stops"] = map[string]any{
			"type": "array",
			"items": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"title":    map[string]string{"type": "string"},
					"file":     map[string]string{"type": "string"},
					"symbol":   map[string]string{"type": "string"},
					"why_look": map[string]string{"type": "string"},
				},
				"required": []string{"title", "file"},
			},
		}
		return map[string]any{"type": "object", "properties": p, "required": []string{"theme"}, "additionalProperties": false}
	}
	s := map[string]any{"type": "object", "properties": p, "additionalProperties": false}
	if t.name == "theworld_file_diff" {
		s["required"] = []string{"path"}
	}
	return s
}

type arguments struct {
	gitdiff.Options
	Record            dossier.Dossier `json:"-"`
	Dir, Path, Format string
	Force             bool
}

func parse(name string, raw json.RawMessage) (tool, arguments, error) {
	var a arguments
	for _, t := range catalog {
		if t.name != name {
			continue
		}
		if len(raw) == 0 {
			raw = json.RawMessage("{}")
		}
		var fields map[string]json.RawMessage
		if json.Unmarshal(raw, &fields) != nil || fields == nil {
			return t, a, fmt.Errorf("expected arguments object")
		}
		for k, v := range fields {
			if (k != "dir" && !slices.Contains(t.fields, k)) || string(v) == "null" {
				return t, a, fmt.Errorf("invalid argument %q", k)
			}
		}
		if name == "theworld_record_dossier" {
			var loc struct{ Dir string }
			if err := json.Unmarshal(raw, &loc); err != nil {
				return t, a, err
			}
			a.Dir = loc.Dir
			err := json.Unmarshal(raw, &a.Record)
			return t, a, err
		}
		a.Format = "markdown"
		if err := json.Unmarshal(raw, &a); err != nil {
			return t, a, err
		}
		if a.Format != "markdown" && a.Format != "json" || name == "theworld_file_diff" && a.Path == "" {
			return t, a, fmt.Errorf("invalid format or missing path")
		}
		if _, ok := fields["dir"]; ok && a.Dir == "" {
			return t, a, fmt.Errorf("empty dir")
		}
		return t, a, nil
	}
	return tool{}, a, fmt.Errorf("unknown tool %q", name)
}
func jsonText(v any) (string, error) { b, e := json.Marshal(v); return string(b), e }
func call(ctx context.Context, dir string, t tool, a arguments) (string, error) {
	if a.Dir != "" {
		if filepath.IsAbs(a.Dir) {
			dir = a.Dir
		} else {
			dir = filepath.Join(dir, a.Dir)
		}
	}
	dir = filepath.Clean(dir)
	st, e := os.Stat(dir)
	if e != nil {
		return "", e
	}
	if !st.IsDir() {
		return "", fmt.Errorf("%s is not a directory", dir)
	}
	switch t.name {
	case "theworld_record_dossier":
		if len(a.Record.Files) == 0 && len(a.Record.Commits) == 0 {
			snap, err := gitdiff.Read(ctx, dir, gitdiff.Options{})
			if err != nil {
				return "", err
			}
			for _, f := range snap.Files {
				a.Record.Files = append(a.Record.Files, f.Path)
			}
		}
		d, e := dossier.Save(ctx, dir, a.Record, "agent")
		if e != nil {
			return "", e
		}
		return jsonText(d)
	case "theworld_init":
		return policy.Init(ctx, dir, a.Force)
	case "theworld_run_gates":
		root, e := gitdiff.Root(ctx, dir)
		if e != nil {
			return "", e
		}
		gs, e := gates.Run(ctx, root)
		if e != nil {
			return "", e
		}
		return jsonText(gs)
	}
	snap, e := gitdiff.Read(ctx, dir, a.Options)
	if e != nil {
		return "", e
	}
	r := analyzer.Analyze(snap)
	if t.name == "theworld_freeze" {
		if a.Format == "json" {
			return jsonText(r)
		}
		return r.Markdown(), nil
	}
	for _, f := range r.Files {
		if f.Path == a.Path {
			findings := []analyzer.Finding{}
			for _, v := range r.Findings {
				if v.File == a.Path {
					findings = append(findings, v)
				}
			}
			return jsonText(struct {
				gitdiff.File
				Findings []analyzer.Finding
			}{f, findings})
		}
	}
	return "", fmt.Errorf("404: path %q not found in this change set", a.Path)
}
