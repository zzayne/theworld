package render

import (
	"strings"
	"testing"

	"github.com/zzayne/theworld/internal/analyzer"
	"github.com/zzayne/theworld/internal/gitdiff"
	"github.com/zzayne/theworld/internal/sessions"
)

func TestSharedExportContainsOnlyAuthoredStoryAndStopPatches(t *testing.T) {
	checks := []sessions.Check{{Command: "PRIVATE-command", Status: "failed", Output: "PRIVATE-output"}}
	turns := []analyzer.TurnRef{{Prompt: "PRIVATE-prompt", Checks: checks}}
	commits := []gitdiff.Commit{{Hash: "aaaaaa1", Subject: "PRIVATE-commit"}, {Hash: "bbbbbb2"}}
	tickets := []analyzer.TicketInfo{{ID: "PRIVATE-ticket"}}
	selected := gitdiff.File{Path: "core.go", Added: 1, Diff: "@@ -1 +1 @@\n-old\n+selectedChange\n"}
	report := analyzer.Report{
		Snapshot: gitdiff.Snapshot{Root: "PRIVATE-repo", Range: "PRIVATE-range", Commits: commits,
			Files: []gitdiff.File{{Path: "core.go", Diff: "+PRIVATE-global"}, {Path: "PRIVATE-other.go"}}},
		Themes: []analyzer.ThemeDossier{
			{Key: "PRIVATE-key", Files: []string{"core.go"}, Commits: commits[:1],
				Requirement: analyzer.Requirement{Text: "PRIVATE-why", Provenance: "session"},
				Approach:    analyzer.Approach{Summary: "PRIVATE-idea", Provenance: "git"},
				Turns:       turns, RunLogs: checks, Tickets: tickets,
				SharedFiles: map[string]gitdiff.File{"core.go": selected}},
			{Key: "other", Files: []string{"core.go"}, Commits: commits[1:]},
		},
	}
	guide := &GuideInput{Title: "Public story", Themes: []GuideTheme{{
		Title: "Selected", Key: "PRIVATE-key", Turns: turns, Tickets: tickets, RunLogs: checks,
		Files:       []string{"core.go", "PRIVATE-other.go"},
		Reliability: &ReliabilityInfo{Summary: "Attempt recorded", Verified: []string{"PRIVATE-verified"}, Checks: checks, Caveats: []string{"Limited coverage"}},
		TourStops:   []analyzer.TourStop{{File: "core.go", ID: "fix", WhyLook: "PRIVATE-old", Summary: "Public stop"}},
		Decisions:   []Decision{{Choice: "Keep links", Reason: "Existing URLs", StopID: "fix"}},
		Examples:    []Example{{Input: "Forest", After: "Tree", StopID: "fix"}},
	}}}
	meta := Meta{Branch: "PRIVATE-branch"}
	full := BuildDocument(report, guide, meta)
	if full.Themes[0].WhySource != "session" || full.Themes[0].IdeaSource != "git" || len(full.Files) != 2 {
		t.Fatalf("full document lost evidence: %+v", full)
	}
	doc := BuildShared(report, guide, meta)
	if len(doc.Warnings) != 0 || !doc.Shared || len(doc.Files) != 0 || len(doc.Themes[0].Files) != 1 {
		t.Fatalf("wrong export scope: %+v", doc)
	}
	html, err := HTML(doc)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(html, "PRIVATE-") {
		t.Fatal("private data in the HTML source")
	}
	for _, value := range []string{"Public story", "Public stop", "selectedChange", "Attempt recorded", "1 failed", "1 次失败", "Limited coverage", "Keep links", "Forest"} {
		if !strings.Contains(html, value) {
			t.Errorf("lost %q", value)
		}
	}
	g := &guide.Themes[0]
	g.Key = ""
	if len(BuildShared(report, guide, meta).Warnings) == 0 {
		t.Fatal("ambiguous dossier accepted")
	}
	g.Commits = []string{"aaaaaa1", "bbbbbb2"}
	if len(BuildShared(report, guide, meta).Warnings) == 0 {
		t.Fatal("range-wide patch accepted for a shared path")
	}
}

func TestValidateStoryWithoutFlow(t *testing.T) {
	guide := &GuideInput{Themes: []GuideTheme{{
		Decisions: []Decision{{Choice: "A", Reason: "B", StopID: "wrong"}, {Reason: "no choice"}},
		Examples:  []Example{{Input: "X", After: "Y", StopID: "absent"}, {Input: "no output"}},
	}}}
	doc := BuildDocument(analyzer.Report{}, guide, Meta{})
	v := doc.Themes[0]
	if len(doc.Warnings) != 4 || len(v.Examples) != 1 || len(v.Decisions) != 1 || v.Examples[0].StopID != "" || v.Decisions[0].StopID != "" {
		t.Fatalf("%v %+v", doc.Warnings, v)
	}
	if guide.Themes[0].Examples[0].StopID != "absent" || guide.Themes[0].Decisions[0].StopID != "wrong" {
		t.Fatal("validation mutated the guide")
	}
}
