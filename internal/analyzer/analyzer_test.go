package analyzer

import (
	"reflect"
	"strings"
	"testing"

	"github.com/zzayne/theworld/internal/gates"
	"github.com/zzayne/theworld/internal/gitdiff"
)

func TestReview(t *testing.T) {
	s := gitdiff.Snapshot{Files: []gitdiff.File{{Path: "api/a.go", Added: 601, Diff: "+fmt.Println(1)"}, {Path: "migrations/a.sql", Diff: "+DROP TABLE accounts;\n+delete from events;"}, {Path: "auth/a.go", Diff: "+password = \"sensitive-value\""}, {Path: "unit_test.go", Status: "D", Diff: "+t.Skip()"}}}
	r := Analyze(s)
	if !reflect.DeepEqual(r, Analyze(s)) || r.Files[0].Path != "migrations/a.sql" || r.Score != 0 || r.Verdict != "HOLD" || len(r.Findings) != 9 {
		t.Fatal(r)
	}
}
func TestLayers(t *testing.T) {
	for p, w := range map[string]string{"a.tsx": "frontend-ui", "docs/a": "docs", "go.mod": "config-infra", "a.go": "backend-logic", "misc": "other", "a.test.ts": "test"} {
		if l := Layer(p); l != w {
			t.Errorf("%s got %s", p, l)
		}
	}
}
func TestCoverage(t *testing.T) {
	r := Analyze(gitdiff.Snapshot{Files: []gitdiff.File{{Path: "a.py", Added: 151}}})
	if len(r.Findings) != 1 || r.Verdict != "REVIEW_REQUIRED" {
		t.Fatal(r)
	}
	if Analyze(gitdiff.Snapshot{}).Verdict != "CLEAR" {
		t.Fatal("empty snapshot")
	}
}
func TestFailedGateHoldsAcceptance(t *testing.T) {
	r := Analyze(gitdiff.Snapshot{})
	if r.WithGates([]gates.Result{{Status: "failed"}}).Verdict != "HOLD" || r.WithGates([]gates.Result{{Status: "passed"}}).Verdict != "CLEAR" {
		t.Fatal(r)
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
func TestDependencyRisk(t *testing.T) {
	for name, diff := range map[string]string{
		"go.mod":           " require (\n- old v1.0.0\n+ old v1.1.0\n+ new v1.0.0\n )",
		"Cargo.toml":       " [dependencies]\n-old = '1'\n+old = '2'\n+new = '1'",
		"requirements.txt": "-old==1\n+old==2\n+new>=1",
		"package.json":     "-{\"dependencies\":{\"old\":\"1\"}}\n+{\"scripts\":{\"test\":\"node\"},\"dependencies\":{\"old\":\"2\",\"new\":\"1\"}}",
		"pyproject.toml":   " [project]\n dependencies = [\n-  'old==1',\n+  'old==2',\n+  'new>=1',\n ]",
	} {
		t.Run(name, func(t *testing.T) {
			r := Analyze(gitdiff.Snapshot{Files: []gitdiff.File{{Path: name, Diff: diff}}})
			if len(r.Findings) != 1 || r.Findings[0] != (Finding{"medium", name, "Dependency added: new", "Verify newly added dependencies are necessary, maintained, and license-compatible."}) {
				t.Fatal(r.Findings)
			}
		})
	}
}
func TestPolicyScope(t *testing.T) {
	s := gitdiff.Snapshot{Policy: gitdiff.Policy{IgnorePaths: []string{"vendor/", "gen/*.go"}, MaxFiles: 1, MaxLines: 3}, Files: []gitdiff.File{{Path: "vendor/auth/a", Added: 800}, {Path: "gen/auth.go", Added: 800}, {Path: "README.md", Added: 3}}}
	if r := Analyze(s); len(r.Findings) != 0 || r.Added != 1603 {
		t.Fatal(r)
	}
	s.Files[2].Added++
	if r := Analyze(s); len(r.Findings) != 1 {
		t.Fatal(r.Findings)
	}
	s.Files[2].Added = 0
	s.Files = append(s.Files, gitdiff.File{Path: "LICENSE"})
	if r := Analyze(s); len(r.Findings) != 1 {
		t.Fatal(r.Findings)
	}
}
