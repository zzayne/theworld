package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestProtocol(t *testing.T) {
	in := strings.Join([]string{`{"jsonrpc":"2.0","id":1,"method":"initialize"}`, `{"jsonrpc":"2.0","method":"notifications/initialized"}`, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"theworld_tour","arguments":{"bad":1}}}`, "invalid"}, "\n")
	var b bytes.Buffer
	if e := Serve(context.Background(), t.TempDir(), strings.NewReader(in), &b); e != nil {
		t.Fatal(e)
	}
	lines := strings.Split(strings.TrimSpace(b.String()), "\n")
	if len(lines) != 4 || len(catalog) != 3 {
		t.Fatal(b.String())
	}
	for i, s := range []string{"protocolVersion", "theworld_record_guide", "-32602", "-32700"} {
		if !json.Valid([]byte(lines[i])) || !strings.Contains(lines[i], s) {
			t.Fatal(lines[i])
		}
	}
}

func TestMultiRepoTools(t *testing.T) {
	repo := t.TempDir()
	if out, e := exec.Command("git", "init", "-q", repo).CombinedOutput(); e != nil {
		t.Fatal(string(out), e)
	}
	if e := os.WriteFile(filepath.Join(repo, "migration.sql"), []byte("DROP TABLE example;\n"), 0600); e != nil {
		t.Fatal(e)
	}
	server := t.TempDir()
	call := func(name string, args map[string]any, wantErr bool) string {
		t.Helper()
		if _, ok := args["dir"]; !ok {
			args["dir"] = repo
		}
		req, e := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": "theworld_" + name, "arguments": args}})
		if e != nil {
			t.Fatal(e)
		}
		var out bytes.Buffer
		if e = Serve(context.Background(), server, bytes.NewReader(req), &out); e != nil {
			t.Fatal(e)
		}
		var r struct {
			Result struct {
				IsError bool
				Content []struct{ Text string }
			}
		}
		if e = json.Unmarshal(out.Bytes(), &r); e != nil || len(r.Result.Content) != 1 || r.Result.IsError != wantErr {
			t.Fatal(out.String(), e)
		}
		return r.Result.Content[0].Text
	}
	call("record_guide", map[string]any{"theme": "Retire demo table", "requirement": "Remove demo data", "approach": "Apply forward migration", "approach_bullets": []string{"Drop demo table"}, "tour_stops": []map[string]any{{"title": "Drop table migration", "file": "migration.sql", "role": "schema", "why_look": "Removes the retired table"}}, "files": []string{"migration.sql"}}, false)
	md := call("tour", map[string]any{}, false)
	for _, want := range []string{"Retire demo table", "Remove demo data", "Apply forward migration", "schema", "Removes the retired table"} {
		if !strings.Contains(md, want) {
			t.Fatal(md)
		}
	}
	report := call("tour", map[string]any{"format": "json"}, false)
	if !json.Valid([]byte(report)) || !strings.Contains(report, "SchemaChanges") || !strings.Contains(report, "TourStops") {
		t.Fatal(report)
	}
	file := call("file_diff", map[string]any{"path": "migration.sql"}, false)
	for _, s := range []string{"DROP TABLE", "Symbols", "Layer", "SchemaChanges"} {
		if !strings.Contains(file, s) {
			t.Fatal(file)
		}
	}
	if s := call("file_diff", map[string]any{"path": "absent"}, true); !strings.Contains(s, "404") {
		t.Fatal(s)
	}
	call("tour", map[string]any{"dir": filepath.Join(repo, "absent")}, true)
}

func TestTimeScopeArguments(t *testing.T) {
	for _, name := range []string{"theworld_tour", "theworld_file_diff"} {
		raw := map[string]string{"since": "today", "until": "now", "author": "me"}
		if name == "theworld_file_diff" {
			raw["path"] = "file"
		}
		b, _ := json.Marshal(raw)
		tool, args, e := parse(name, b)
		if e != nil || args.Since != "today" || args.Until != "now" || args.Author != "me" {
			t.Fatal(args, e)
		}
		props := tool.schema()["properties"].(map[string]any)
		for _, k := range []string{"since", "until", "author"} {
			if props[k] == nil {
				t.Fatal(name, k)
			}
		}
	}
}
