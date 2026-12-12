package analyzer

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zzayne/theworld/internal/gitdiff"
	"github.com/zzayne/theworld/internal/sessions"
)

func TestSessionTicketsInThemeAndMarkdown(t *testing.T) {
	r := Analyze(gitdiff.Snapshot{
		Files:   []gitdiff.File{{Path: "preview.go"}},
		Commits: []gitdiff.Commit{{Hash: "abc123456789", Subject: "feat(preview): add controls", Files: []string{"preview.go"}}},
		Sessions: []sessions.Episode{{Agent: "codex", TurnID: "turn-1", Commits: []string{"abc12345"},
			Prompt: "Implement ENG-12 (see ENG-12)", Branch: "feature/ENG-34", Summary: "Verified QA-56"}},
	})
	if len(r.Themes) != 1 {
		t.Fatalf("themes: %+v", r.Themes)
	}
	theme := r.Themes[0]
	if theme.Requirement.Text != "Implement ENG-12 (see ENG-12)" {
		t.Fatalf("expected the session prompt, got %q", theme.Requirement.Text)
	}
	ids := slices.Clone(theme.TicketIDs)
	slices.Sort(ids)
	if !slices.Equal(ids, []string{"ENG-12", "ENG-34", "QA-56"}) || len(theme.Tickets) != 0 {
		t.Fatalf("ticket IDs %v, contexts %+v", ids, theme.Tickets)
	}
	md := r.Markdown()
	for _, want := range []string{"### 01 · Why this changed", "### 02 · AI's core thinking", "### 03 · Outputs & reliability", "#### Ticket context", "**ENG-12**", "**ENG-34**", "**QA-56**"} {
		if !strings.Contains(md, want) {
			t.Errorf("Markdown missing %q", want)
		}
	}
}

func TestThemeEvidence(t *testing.T) {
	s := gitdiff.Snapshot{Commits: []gitdiff.Commit{
		{Hash: "m", Subject: "Merge pull request #2028 from team/preview", Parents: []string{"base", "a"}},
		{Hash: "a", Subject: "ENG-1042 Show preview", Body: "Motivation: Show larger thumbnails", Files: []string{"migrations/a.down.sql"}},
		{Hash: "b", Subject: "feat(icloud): load images", Files: []string{"a.go", "a_test.go"}},
		{Hash: "c", Subject: "fix(icloud): handle missing images", Files: []string{"b.go"}},
	}, Files: []gitdiff.File{{Path: "migrations/a.down.sql", Diff: "+DROP TABLE preview;"}, {Path: "a.go", Symbols: []gitdiff.Symbol{{Name: "Load"}}}, {Path: "b.go", Symbols: []gitdiff.Symbol{{Name: "Load"}}}, {Path: "a_test.go", Symbols: []gitdiff.Symbol{{Name: "TestLoad", Change: "modified"}}}}}
	r := Analyze(s)
	if len(r.Themes) != 2 {
		t.Fatal(r.Themes)
	}
	a, b := r.Themes[0], r.Themes[1]
	if a.Key != "ENG-1042" || len(a.Commits) != 2 || a.Requirement.Text != "Show larger thumbnails" || len(a.SchemaChanges) != 1 {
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
	if !slices.Contains(b.TestFiles, "a_test.go") {
		t.Fatalf("test files: %+v", b.TestFiles)
	}
	md := r.Markdown()
	if !strings.Contains(md, "`a_test.go`") || !strings.Contains(md, "### 03 · Outputs & reliability") {
		t.Fatalf("markdown missing test file evidence:\n%s", md)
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

func TestSessionEnrichment(t *testing.T) {
	snap := gitdiff.Snapshot{
		Commits: []gitdiff.Commit{
			{Hash: "729d4769abcdef", Subject: "[ENG-1042] fix loop remove", Date: "2026-12-08T10:05:00Z", Files: []string{"edit.go"}},
			{Hash: "8b553046abcdef", Subject: "[ENG-1041] fill media url", Date: "2026-12-08T10:15:00Z", Files: []string{"media.go"}},
		},
		Files: []gitdiff.File{
			{Path: "edit.go", Added: 10},
			{Path: "media.go", Added: 8},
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
				Prompt:    "Fill the media URL for ENG-1041",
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
	if t2.Requirement.Source != "session:claude" || !strings.Contains(t2.Requirement.Text, "ENG-1041") {
		t.Fatalf("expected claude session requirement, got %+v", t2.Requirement)
	}
	if t2.Approach.Source != "session:claude" || len(t2.RunLogs) != 1 {
		t.Fatalf("expected claude session approach and run log: %+v %+v", t2.Approach, t2.RunLogs)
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
	start := time.Now().UTC().Add(-8 * time.Hour)
	for i, id := range strings.Fields("a b c d e f g h") {
		when := start.Add(time.Duration(i) * time.Hour)
		eps = append(eps, sessions.Episode{Agent: "claude", SessionID: "s", TurnID: id, Branch: "feature", StartedAt: when.Format(time.RFC3339), EndedAt: when.Add(time.Minute).Format(time.RFC3339), Files: []string{"sample.go"}, SummaryBullets: []string{id}})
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

func TestWorkingTreeRejectsUnrelatedSessions(t *testing.T) {
	now := time.Now().UTC()
	episode := func(prompt, branch, root string, age time.Duration) sessions.Episode {
		return sessions.Episode{
			Agent: "claude", SessionID: prompt, Prompt: prompt, Branch: branch, RepoRoot: root,
			EndedAt: now.Add(-age).Format(time.RFC3339), Files: []string{"main.go"},
			Checks: []sessions.Check{{Command: "ls", Status: "passed"}, {Command: "go test", Status: "unknown"}},
		}
	}
	r := Analyze(gitdiff.Snapshot{
		Root: "/project", Branch: "main", Files: []gitdiff.File{{Path: "main.go"}},
		Sessions: []sessions.Episode{
			episode("old", "main", "/project", 30*24*time.Hour),
			episode("earlier task", "main", "/project", 2*time.Hour),
			episode("other branch", "topic", "/project", time.Minute),
			episode("other worktree", "", "/other", time.Minute),
			episode("current", "main", "/project", time.Hour),
			{SessionID: "undated", Files: []string{"main.go"}, Prompt: "undated"},
		},
	})
	theme := r.Themes[0]
	if theme.Requirement.Text != "current" || len(theme.Turns) != 1 || len(theme.RunLogs) != 1 || theme.RunLogs[0].Status != "unknown" {
		t.Fatalf("unexpected evidence: %+v", theme)
	}
}

func TestHistoricalSessionNeedsExactLink(t *testing.T) {
	theme := ThemeDossier{Key: "ENG-12", TicketIDs: []string{"ENG-12"}, Files: []string{"main.go"},
		Commits: []gitdiff.Commit{{Hash: "112233445566", Date: "2026-12-01T00:00:00Z"}}}
	ep := sessions.Episode{Branch: "feature/ENG-123", EndedAt: "2026-10-12T00:00:00Z", Files: []string{"main.go"}}
	if scoreEpisode(theme, ep) > 0 {
		t.Fatal("partial ticket matched")
	}
	ep.Branch = "feature/eng-12-issue"
	if scoreEpisode(theme, ep) == 0 {
		t.Fatal("exact ticket was lost")
	}
	ep.Branch = ""
	ep.Commits = []string{"1122334"}
	if scoreEpisode(theme, ep) == 0 {
		t.Fatal("explicit commit was lost")
	}
}
