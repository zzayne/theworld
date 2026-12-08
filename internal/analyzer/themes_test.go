package analyzer

import (
	"github.com/zzayne/theworld/internal/dossier"
	"github.com/zzayne/theworld/internal/gitdiff"
	"github.com/zzayne/theworld/internal/sessions"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestThemeEvidence(t *testing.T) {
	s := gitdiff.Snapshot{Commits: []gitdiff.Commit{
		{Hash: "m", Subject: "Merge pull request #2028 from team/preview", Parents: []string{"base", "a"}},
		{Hash: "a", Subject: "ENG-1042 Show preview", Body: "Motivation: Review thumbnails", Files: []string{"migrations/a.down.sql"}},
		{Hash: "b", Subject: "feat(icloud): load images", Files: []string{"a.go", "a_test.go"}},
		{Hash: "c", Subject: "fix(icloud): handle missing images", Files: []string{"b.go"}},
	}, Files: []gitdiff.File{{Path: "migrations/a.down.sql", Diff: "+DROP TABLE preview;"}, {Path: "a.go", Symbols: []gitdiff.Symbol{{Name: "Load"}}}, {Path: "b.go", Symbols: []gitdiff.Symbol{{Name: "Load"}}}, {Path: "a_test.go", Symbols: []gitdiff.Symbol{{Name: "TestLoad", Change: "modified"}}}}}
	r := Analyze(s)
	if len(r.Themes) != 2 {
		t.Fatal(r.Themes)
	}
	a, b := r.Themes[0], r.Themes[1]
	if a.Key != "ENG-1042" || len(a.Commits) != 2 || a.Requirement.Text != "Review thumbnails" || len(a.Findings) != 0 {
		t.Fatal(a)
	}
	if b.Key != "icloud" || len(b.Commits) != 2 || !slices.Equal(b.Layers[0].Symbols, []string{"Load"}) || !slices.Equal(b.Verification.TestsTouched, []string{"a_test.go", "TestLoad"}) || b.Verification.Status != "unverified" {
		t.Fatal(b)
	}
	if len(b.TourStops) < 2 || b.TourStops[0].File != "a.go" || b.TourStops[len(b.TourStops)-1].File != "a_test.go" {
		t.Fatalf("unexpected tour stops: %+v", b.TourStops)
	}
	if a.Title != "Show preview" {
		t.Fatalf("expected clean title without duplicate ticket prefix, got %q", a.Title)
	}
}

func TestSharedPathRisksAndSymbolCap(t *testing.T) {
	path := "migrations/schema.sql"
	one := gitdiff.File{Path: path, Diff: "+DROP TABLE retired;", Added: 1}
	two := gitdiff.File{Path: path, Diff: "+CREATE TABLE changes;", Added: 1}
	r := Analyze(gitdiff.Snapshot{Commits: []gitdiff.Commit{{Hash: "a", Subject: "feat(cleanup): retire table", Files: []string{path}}, {Hash: "b", Subject: "feat(audit): save changes", Files: []string{path}}}, Files: []gitdiff.File{{Path: path, Diff: one.Diff + "\n" + two.Diff, Added: 2}}, SharedChanges: map[string]map[string]gitdiff.File{"a": {path: one}, "b": {path: two}}})
	if len(r.Themes) != 2 || r.Themes[0].Added != 1 || len(r.Themes[0].Findings) != 1 || len(r.Themes[1].Findings) != 0 || len(r.Themes[1].SchemaChanges) != 1 {
		t.Fatal(r.Themes)
	}
	f := gitdiff.File{Path: "core.go"}
	for _, name := range strings.Fields("A B C D E F G H I J A") {
		f.Symbols = append(f.Symbols, gitdiff.Symbol{Name: name})
	}
	l := Analyze(gitdiff.Snapshot{Files: []gitdiff.File{f}}).Themes[0].Layers[0]
	if len(l.Symbols) != 8 || !slices.Equal(l.MoreSymbols, []string{"I", "J"}) {
		t.Fatal(l)
	}
}

func TestSessionEnrichmentAndDossierPrecedence(t *testing.T) {
	snap := gitdiff.Snapshot{
		Commits: []gitdiff.Commit{
			{Hash: "729d4769abcdef", Subject: "[ENG-1042] fix loop remove", Date: "2026-12-08T10:05:00Z", Files: []string{"edit.go"}},
			{Hash: "8b553046abcdef", Subject: "[ENG-1041] fill media url", Date: "2026-12-08T10:15:00Z", Files: []string{"media.go"}},
		},
		Files: []gitdiff.File{
			{Path: "edit.go", Added: 10},
			{Path: "media.go", Added: 8},
		},
		Dossiers: []dossier.Dossier{
			{Key: "ENG-1041", Theme: "Media URL fill", Requirement: "Human written requirement", RecordedBy: "human"},
		},
		Sessions: []sessions.Episode{
			{
				Agent:          "codex",
				SessionID:      "sess-1",
				EndedAt:        "2026-12-08T10:06:00Z",
				Prompt:         "Allow removing loop body nodes for ENG-1042",
				Summary:        "Extended remove_node to loop body containers.",
				SummaryBullets: []string{"Pruned dangling edges"},
				Files:          []string{"edit.go"},
				Commits:        []string{"729d4769"},
				Checks:         []sessions.Check{{Command: "go test ./...", Status: "passed", Output: "ok ./... 0.5s"}},
			},
			{
				Agent:     "claude",
				SessionID: "sess-2",
				EndedAt:   "2026-12-08T10:16:00Z",
				Prompt:    "Claude prompt should NOT overwrite human requirement",
				Summary:   "Hydrated URL and preview from asset store.",
				Files:     []string{"media.go"},
				Checks:    []sessions.Check{{Command: "go test ./mcp/...", Status: "passed"}},
			},
		},
	}
	r := Analyze(snap)
	if len(r.Themes) != 2 {
		t.Fatalf("expected 2 themes, got %d", len(r.Themes))
	}
	t1, t2 := r.Themes[0], r.Themes[1]
	if t1.Requirement.Source != "session:codex" || !strings.Contains(t1.Requirement.Text, "ENG-1042") {
		t.Fatalf("expected codex session requirement, got %+v", t1.Requirement)
	}
	if t1.Approach.Source != "session:codex" || t1.Verification.Status != "passed" || len(t1.Verification.SessionChecks) != 1 || len(t1.Sessions) != 1 {
		t.Fatalf("expected codex approach & checks, got %+v %+v %+v", t1.Approach, t1.Verification, t1.Sessions)
	}
	// Explicit human dossier requirement must win over session prompt, while session still fills missing approach & checks!
	if t2.Requirement.Source != "dossier" || t2.Requirement.Text != "Human written requirement" {
		t.Fatalf("human dossier must not be overwritten by session: %+v", t2.Requirement)
	}
	if t2.Approach.Source != "session:claude" || t2.Verification.Status != "passed" || len(t2.Verification.SessionChecks) != 1 {
		t.Fatalf("expected claude session to supplement missing approach & verification: %+v %+v", t2.Approach, t2.Verification)
	}
}

func TestWorkingTreeMatchesEditsFromSpecificTurns(t *testing.T) {
	now := time.Now().UTC()
	timestamp := func(offset time.Duration) string { return now.Add(offset).Format(time.RFC3339Nano) }
	snap := gitdiff.Snapshot{
		Files: []gitdiff.File{{Path: "parser.go", Added: 1}},
		Sessions: []sessions.Episode{
			{Agent: "codex", SessionID: "s", TurnID: "other", EndedAt: timestamp(0), Files: []string{"menu.go"},
				Checks: []sessions.Check{{Command: "npm test", Status: "failed"}}},
			{Agent: "codex", SessionID: "s", TurnID: "fix", EndedAt: timestamp(-time.Minute), Files: []string{"parser.go"},
				Prompt: "修复解析", Summary: "使用命令退出码", Checks: []sessions.Check{{Command: "go test", Status: "passed", Timestamp: timestamp(-time.Minute)}}},
			{Agent: "codex", SessionID: "s", TurnID: "repro", EndedAt: timestamp(-time.Hour), Files: []string{"parser.go"},
				Checks: []sessions.Check{{Command: "go test", Status: "failed", Timestamp: timestamp(-time.Hour)}}},
		},
	}
	theme := Analyze(snap).Themes[0]
	if len(theme.Sessions) != 2 || theme.Sessions[0].TurnID != "fix" || theme.Sessions[1].TurnID != "repro" ||
		theme.Requirement.Text != "修复解析" || theme.Approach.Summary != "使用命令退出码" || len(theme.Approach.Highlights) != 0 ||
		theme.Verification.Status != "passed" || len(theme.Verification.SessionChecks) != 1 {
		t.Fatalf("working tree: %+v", theme)
	}
}

func TestDerivedMethodAndTargets(t *testing.T) {
	files := []gitdiff.File{{Path: "internal/flow/a_test.go", Symbols: []gitdiff.Symbol{{Name: "TestZ"}, {Name: "TestOld", Change: "removed"}}}, {Path: "internal/flow/b_test.go", Symbols: []gitdiff.Symbol{{Name: "TestA"}}}, {Path: "ui/flow.test.mjs"}, {Path: "FlowTests.swift"}}
	for _, header := range []string{"Test plan:", "Testing:", "Verification:", "验收："} {
		theme := ThemeDossier{Commits: []gitdiff.Commit{{Body: "Retain collector ordering.\n\n- Track edges by insertion index.\n" + header + "\n- go test ./internal/flow\nCo-Authored-By: a\nSigned-off-by: b"}}, Verification: Verification{Status: "unverified"}}
		deriveEvidence(&theme, files)
		v := theme.Verification
		if theme.Approach.Summary != "Retain collector ordering." || !slices.Equal(theme.Approach.Highlights, []string{"Track edges by insertion index."}) || v.Method != "go test ./internal/flow" || v.Source != "commit" || v.Provenance != "git" || v.Status != "unverified" {
			t.Fatal(theme)
		}
		want := []string{`go test -v ./internal/flow -run "^(TestA|TestZ)$"`, "node --test ui/flow.test.mjs", "swift test"}
		if !slices.Equal(v.TestCommands, want) {
			t.Fatal(v.TestCommands)
		}
	}
}

func TestTargetLimits(t *testing.T) {
	files := []gitdiff.File{{Path: "a/b_test.go", Symbols: []gitdiff.Symbol{{Name: "Test" + strings.Repeat("X", 513)}}}, {Path: "b/whole_test.go"}, {Path: "c/whole_test.go"}, {Path: "d/whole_test.go"}, {Path: "e/whole_test.go"}, {Path: "deleted_test.go", Status: "D"}}
	theme := ThemeDossier{}
	deriveEvidence(&theme, files)
	if !slices.Equal(theme.Verification.TestCommands, []string{"go test ./a", "go test ./b", "go test ./c", "go test ./d"}) {
		t.Fatal(theme.Verification.TestCommands)
	}
}
