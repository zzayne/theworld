package analyzer

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zzayne/theworld/internal/dossier"
	"github.com/zzayne/theworld/internal/extmcp"
	"github.com/zzayne/theworld/internal/gitdiff"
	"github.com/zzayne/theworld/internal/sessions"
	"github.com/zzayne/theworld/internal/tickets"
)

func TestSessionTicketsInThemeAndMarkdown(t *testing.T) {
	cached := tickets.Context{ID: "task/34", Title: "Preview controls", Status: "Open", Priority: "High", Summary: "Show playback controls on hover."}
	r := Analyze(gitdiff.Snapshot{
		Files:    []gitdiff.File{{Path: "preview.go"}},
		Commits:  []gitdiff.Commit{{Hash: "abc123456789", Subject: "feat(preview): add controls", Files: []string{"preview.go"}}},
		Dossiers: []dossier.Dossier{{Key: "preview", Theme: "Preview", Requirement: "Show controls"}},
		Sessions: []sessions.Episode{{Agent: "codex", TurnID: "turn-1", Commits: []string{"abc12345"},
			Prompt: "Implement ENG-12 (see ENG-12)", Branch: "feature/task/34", Summary: "Verified QA-56"}},
		Connectors: []extmcp.Connector{{Enabled: true, TicketPattern: `\btask/\d+\b`}},
		Tickets:    map[string]tickets.Context{"TASK/34": cached, "ENG-99": {ID: "ENG-99", Title: "Unrelated ticket"}},
	})
	if len(r.Themes) != 1 {
		t.Fatalf("themes: %+v", r.Themes)
	}
	theme := r.Themes[0]
	if theme.Requirement.Text != "Show controls" {
		t.Fatalf("expected the saved requirement, got %q", theme.Requirement.Text)
	}
	ids := slices.Clone(theme.TicketIDs)
	slices.Sort(ids)
	if !slices.Equal(ids, []string{"ENG-12", "QA-56", "task/34"}) || !slices.Equal(theme.Tickets, []tickets.Context{cached}) {
		t.Fatalf("ticket IDs %v, contexts %+v", ids, theme.Tickets)
	}
	md := r.Markdown()
	for _, want := range []string{"### Ticket context", "**task/34** · Preview controls (Open · High)", cached.Summary} {
		if !strings.Contains(md, want) {
			t.Errorf("Markdown missing %q", want)
		}
	}
	if strings.Contains(md, "Unrelated ticket") {
		t.Error("Markdown includes an unrelated cache entry")
	}
}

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
	if a.Key != "ENG-1042" || len(a.Commits) != 2 || a.Requirement.Text != "Review thumbnails" || len(a.SchemaChanges) != 1 {
		t.Fatal(a)
	}
	if b.Key != "icloud" || len(b.Commits) != 2 || !slices.Equal(b.Layers[0].Symbols, []string{"Load"}) {
		t.Fatal(b)
	}
	if len(b.TourStops) < 2 || b.TourStops[0].File != "a.go" || b.TourStops[len(b.TourStops)-1].File != "a_test.go" {
		t.Fatalf("unexpected tour stops: %+v", b.TourStops)
	}
	if a.Title != "Show preview" {
		t.Fatalf("expected clean title without duplicate ticket prefix, got %q", a.Title)
	}
}

func TestSharedPathSurfacesAndSymbolCap(t *testing.T) {
	path := "migrations/schema.sql"
	one := gitdiff.File{Path: path, Diff: "+DROP TABLE retired;", Added: 1}
	two := gitdiff.File{Path: path, Diff: "+CREATE TABLE changes;", Added: 1}
	r := Analyze(gitdiff.Snapshot{Commits: []gitdiff.Commit{{Hash: "a", Subject: "feat(cleanup): retire table", Files: []string{path}}, {Hash: "b", Subject: "feat(audit): save changes", Files: []string{path}}}, Files: []gitdiff.File{{Path: path, Diff: one.Diff + "\n" + two.Diff, Added: 2}}, SharedChanges: map[string]map[string]gitdiff.File{"a": {path: one}, "b": {path: two}}})
	if len(r.Themes) != 2 || r.Themes[0].Added != 1 || len(r.Themes[0].SchemaChanges) != 1 || r.Themes[0].SchemaChanges[0].Declaration != "DROP TABLE retired" || len(r.Themes[1].SchemaChanges) != 1 {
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
	if t1.Approach.Source != "session:codex" || len(t1.RunLogs) != 1 || len(t1.Turns) != 1 {
		t.Fatalf("expected codex approach & checks, got %+v %+v %+v", t1.Approach, t1.RunLogs, t1.Turns)
	}
	// Explicit human dossier requirement must win over session prompt, while session still fills missing approach & checks!
	if t2.Requirement.Source != "dossier" || t2.Requirement.Text != "Human written requirement" {
		t.Fatalf("human dossier must not be overwritten by session: %+v", t2.Requirement)
	}
	if t2.Approach.Source != "session:claude" || len(t2.RunLogs) != 1 {
		t.Fatalf("expected claude session to supplement missing approach & verification: %+v %+v", t2.Approach, t2.RunLogs)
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
	if len(theme.Turns) != 2 || theme.Turns[0].TurnID != "repro" || theme.Turns[1].TurnID != "fix" ||
		theme.Requirement.Text != "修复解析" || theme.Approach.Summary != "使用命令退出码" || len(theme.Approach.Highlights) != 0 ||
		len(theme.RunLogs) != 2 || theme.RunLogs[0].Status != "failed" {
		t.Fatalf("working tree: %+v", theme)
	}
}

func TestBestSixTurnsInTimeOrder(t *testing.T) {
	var eps []sessions.Episode
	for i, id := range strings.Fields("a b c d e f g h") {
		eps = append(eps, sessions.Episode{Agent: "claude", SessionID: "s", TurnID: id, Branch: "feature", StartedAt: time.Date(2026, 1, 1, i, 0, 0, 0, time.UTC).Format(time.RFC3339), EndedAt: time.Date(2026, 1, 1, i, 1, 0, 0, time.UTC).Format(time.RFC3339), Files: []string{"sample.go"}, SummaryBullets: []string{id}})
	}
	eps[0].Files = append(eps[0].Files, "second.go")
	theme := Analyze(gitdiff.Snapshot{Files: []gitdiff.File{{Path: "sample.go"}, {Path: "second.go"}}, Sessions: eps}).Themes[0]
	var ids []string
	for _, turn := range theme.Turns {
		ids = append(ids, turn.TurnID)
		if turn.Branch != "feature" || turn.SummaryBullets[0] != turn.TurnID {
			t.Fatal(turn)
		}
	}
	if !slices.Equal(ids, strings.Fields("a d e f g h")) {
		t.Fatal(ids)
	}
}
