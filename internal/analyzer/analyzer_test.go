package analyzer

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zzayne/theworld/internal/gitdiff"
	"github.com/zzayne/theworld/internal/sessions"
)

func TestReadingOrder(t *testing.T) {
	var s gitdiff.Snapshot
	for _, name := range []string{"notes.md", "auth/users.go", "api/users.go", "db/tables.sql", "model.go", "frontend/app.tsx", "config.toml", "model_test.go", "unknown"} {
		s.Files = append(s.Files, gitdiff.File{Path: name, Added: 1, Deleted: 2})
	}
	r := Analyze(s)
	if !reflect.DeepEqual(r, Analyze(s)) || r.Added != 9 || r.Deleted != 18 {
		t.Fatal(r)
	}
	for i, f := range r.Files {
		if f.Layer != layers[i] {
			t.Fatal(r.Files)
		}
	}
	stops := r.Themes[0].TourStops
	if len(stops) != 6 || stops[0].Role != "contract" || stops[1].Role != "schema" || stops[5].Role != "test" {
		t.Fatal(stops)
	}
}
func TestLayers(t *testing.T) {
	for p, w := range map[string]string{"a.tsx": "frontend-ui", "docs/a": "docs", "go.mod": "config-infra", "a.go": "backend-logic", "misc": "other", "a.test.ts": "test"} {
		if l := Layer(p); l != w {
			t.Errorf("%s got %s", p, l)
		}
	}
}
func TestCollectHidesDiffUntilAsked(t *testing.T) {
	r := Analyze(gitdiff.Snapshot{
		Root:  "/tmp/demo",
		Range: "working",
		Files: []gitdiff.File{{Path: "a.go", Diff: "+func A() {}\n", Added: 1, Symbols: []gitdiff.Symbol{{Name: "A", Change: "added"}}}},
	})
	p, err := Collect(r, CollectOptions{})
	if err != nil || len(p.Files) != 1 || p.Files[0].Diff != "" || p.Files[0].Symbols[0].Name != "A" || p.Repo != "demo" {
		t.Fatal(p, err)
	}
	full, err := Collect(r, CollectOptions{WithDiff: true})
	if err != nil || !strings.Contains(full.Files[0].Diff, "func A") {
		t.Fatal(full, err)
	}
	one, err := Collect(r, CollectOptions{File: "a.go"})
	if err != nil || !strings.Contains(one.Files[0].Diff, "func A") || len(one.Files) != 1 {
		t.Fatal(one, err)
	}
	if _, err := Collect(r, CollectOptions{File: "missing.go"}); err == nil {
		t.Fatal("expected missing file")
	}
	if len(p.Themes) != 1 || len(p.Themes[0].Outputs) == 0 || p.Themes[0].Why != "" || len(p.Themes[0].TestFiles) != 0 {
		t.Fatalf("collect theme: %+v", p.Themes)
	}
}

func TestCollectPillarsCarryTestFilesAndRunLogs(t *testing.T) {
	r := Analyze(gitdiff.Snapshot{
		Root: "/tmp/demo",
		Files: []gitdiff.File{
			{Path: "a.go", Added: 1, Symbols: []gitdiff.Symbol{{Name: "A", Change: "added"}}, Diff: "+func A() {}\n"},
			{Path: "a_test.go", Added: 1, Diff: "+func TestA(t *testing.T) {}\n"},
		},
		Sessions: []sessions.Episode{{
			Agent: "codex", SessionID: "s", TurnID: "1", EndedAt: time.Now().UTC().Format(time.RFC3339),
			Files: []string{"a.go"}, Prompt: "Add A", Summary: "A is the entry point",
			Checks: []sessions.Check{{Command: "go test", Status: "passed", DurationMS: 20, Output: "ok"}},
		}},
	})
	p, err := Collect(r, CollectOptions{})
	if err != nil || len(p.Themes) != 1 {
		t.Fatal(err, p.Themes)
	}
	theme := p.Themes[0]
	if theme.WhySource != "session" || theme.IdeaSource != "session" {
		t.Fatalf("missing narrative sources: %+v", theme)
	}
	if theme.Why != "Add A" || theme.CoreIdea != "A is the entry point" || theme.Input != theme.Why || theme.Approach != theme.CoreIdea {
		t.Fatalf("narrative: %+v", theme)
	}
	if !slices.Contains(theme.TestFiles, "a_test.go") || len(theme.RunLogs) != 1 || theme.RunLogs[0].Command != "go test" || len(theme.Outputs) == 0 {
		t.Fatalf("evidence: %+v", theme)
	}
	one, err := Collect(r, CollectOptions{File: "a.go"})
	if err != nil || len(one.Themes) != 1 || len(one.Themes[0].Layers) != 1 || one.Themes[0].Layers[0].Files != 1 || len(one.Themes[0].TestFiles) != 0 {
		t.Fatalf("unrelated files in single-file output: %+v, %v", one, err)
	}
}

func TestSurfaces(t *testing.T) {
	f := gitdiff.File{Path: "routes", Diff: "-GET /old\n+http.HandleFunc(\"POST /new\", save)\n+app.patch('/item', update)\n+@router.delete('/items/{id}')\n+PUT /item\n-CREATE TABLE old (\n+ALTER TABLE users ADD age int\n+DROP TABLE old\n+CREATE INDEX idx ON users(age)"}
	r := Analyze(gitdiff.Snapshot{Files: []gitdiff.File{f}})
	for _, tc := range []struct {
		got  []Surface
		want []string
	}{{r.APIChanges, []string{"GET /old", "POST /new", "PATCH /item", "DELETE /items/{id}", "PUT /item"}}, {r.SchemaChanges, []string{"CREATE TABLE old", "ALTER TABLE users", "DROP TABLE old", "CREATE INDEX idx"}}} {
		if len(tc.got) != len(tc.want) {
			t.Fatal(tc.got)
		}
		for i, s := range tc.got {
			if s.File != "routes" || s.Declaration != tc.want[i] || (s.Change == "removed") != (i == 0) || !strings.Contains(r.Markdown(), s.Declaration) {
				t.Fatal(s)
			}
		}
	}
}
