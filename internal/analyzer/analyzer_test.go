package analyzer

import (
	"reflect"
	"strings"
	"testing"

	"github.com/zzayne/theworld/internal/gitdiff"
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
