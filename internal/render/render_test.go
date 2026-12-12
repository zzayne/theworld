package render

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/zzayne/theworld/internal/analyzer"
	"github.com/zzayne/theworld/internal/gitdiff"
	"github.com/zzayne/theworld/internal/sessions"
)

func extract(t *testing.T, html string) Document {
	t.Helper()
	const start = `<script id="theworld-data" type="application/json">`
	i := strings.Index(html, start)
	if i < 0 {
		t.Fatal("missing data script")
	}
	rest := html[i+len(start):]
	j := strings.Index(rest, "</script>")
	if j < 0 {
		t.Fatal("unclosed data script")
	}
	var doc Document
	if err := json.Unmarshal([]byte(rest[:j]), &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

func TestOfflineAndGuideHydration(t *testing.T) {
	report := analyzer.Analyze(gitdiff.Snapshot{
		Root:  "/work/demo",
		Range: "HEAD~1..HEAD",
		Files: []gitdiff.File{
			{Path: "api.go", Layer: "api-route", Added: 2, Diff: "+GET /widgets\n+func Serve() {}\n"},
			{Path: "extra.go", Added: 1, Diff: "+func Extra() {}\n"},
		},
		Commits: []gitdiff.Commit{{Hash: "abc123456789", Subject: "ENG-9 add widgets", Files: []string{"api.go"}}},
	})
	html, err := Render(report, nil, Meta{Branch: "main", Language: "en", GeneratedAt: time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(html, "<!DOCTYPE html>") || !strings.Contains(html, "GET /widgets") || !strings.Contains(html, "func Extra") {
		t.Fatal("offline page missing diffs")
	}
	for _, forbidden := range []string{`src="http`, `href="http`, "googleapis", "cdnjs", "unpkg", "jsdelivr"} {
		if strings.Contains(html, forbidden) {
			t.Fatalf("external reference %q", forbidden)
		}
	}
	guide := &GuideInput{
		Title: "Widgets", Summary: "Ship the widget route", Language: "zh",
		Themes: []GuideTheme{{
			Title: "Widget route", Key: "ENG-9", Input: "Add widgets", Approach: "Expose GET /widgets",
			Tickets:   []analyzer.TicketInfo{{ID: "ENG-9", Title: "Widget API", Status: "Open", URL: "https://example.com/ENG-9", Summary: "Need a list endpoint"}},
			TourStops: []analyzer.TourStop{{Title: "Route", Role: "contract", File: "api.go", Symbol: "Serve", WhyLook: "Callers start here"}},
		}},
	}
	page, err := Render(report, guide, Meta{})
	if err != nil {
		t.Fatal(err)
	}
	doc := extract(t, page)
	if doc.Language != "zh" || doc.Title != "Widgets" || len(doc.Themes) != 1 {
		t.Fatalf("document: %+v", doc)
	}
	theme := doc.Themes[0]
	if theme.Why != "Add widgets" || theme.CoreIdea != "Expose GET /widgets" || len(theme.Tickets) != 1 || theme.Tickets[0].Title != "Widget API" {
		t.Fatalf("theme narrative: %+v", theme)
	}
	if len(theme.TourStops) != 1 || theme.TourStops[0].Summary != "Callers start here" {
		t.Fatalf("stop: %+v", theme.TourStops)
	}
	if len(theme.Outputs) == 0 || len(theme.OutputsZH) == 0 || theme.Reliability.Summary != "" || len(theme.TestFiles) != 0 {
		t.Fatalf("offline fill: outputs=%v zh=%v reliability=%+v tests=%v", theme.Outputs, theme.OutputsZH, theme.Reliability, theme.TestFiles)
	}
	if len(theme.Files) != 1 || !strings.Contains(theme.Files[0].Diff, "GET /widgets") || theme.Files[0].Path != "api.go" {
		t.Fatalf("diff was not hydrated: %+v", theme.Files)
	}
	if len(doc.Unassigned) != 1 || doc.Unassigned[0] != "extra.go" {
		t.Fatalf("unassigned: %+v", doc.Unassigned)
	}
	if !strings.Contains(page, "Widget API") || !strings.Contains(page, "Callers start here") {
		t.Fatal("guide text missing from page")
	}
	for _, phrase := range []string{"Why this changed", "为什么变更", "How it works", "实现思路", "Outputs & reliability", "输出与可靠性"} {
		if !strings.Contains(page, phrase) {
			t.Fatalf("page missing bilingual heading %q", phrase)
		}
	}
}

func TestGuidePillarsAndLegacyAliases(t *testing.T) {
	report := analyzer.Analyze(gitdiff.Snapshot{
		Root:    "/work/demo",
		Range:   "HEAD~1..HEAD",
		Files:   []gitdiff.File{{Path: "api.go", Layer: "api-route", Added: 2, Diff: "+GET /widgets\n+func Serve() {}\n"}},
		Commits: []gitdiff.Commit{{Hash: "abc123456789", Subject: "ENG-9 add widgets", Date: "2026-12-11T00:00:00Z", Files: []string{"api.go"}}},
		Sessions: []sessions.Episode{{
			Agent: "codex", SessionID: "s", TurnID: "1", EndedAt: "2026-12-11T00:00:00Z",
			Files: []string{"api.go"}, Prompt: "session prompt", Summary: "session idea",
			Checks: []sessions.Check{{Command: "go test ./api", Status: "failed", DurationMS: 10, Output: "fail"}},
		}},
	})
	guide := &GuideInput{Language: "zh", Themes: []GuideTheme{{
		Title: "Widget route", Key: "ENG-9",
		Why: "Users asked for a list", Input: "older input",
		CoreIdea: "One handler", Approach: "older approach",
		ApproachBullets: []string{"Leave SQL alone"},
		Outputs:         []string{"GET /widgets is live"},
		Reliability: &ReliabilityInfo{
			Summary:  "Handler test passed locally",
			Verified: []string{"go test ./api"},
			Caveats:  []string{"No load test"},
			Checks:   []sessions.Check{{Command: "go test ./api", Status: "passed", DurationMS: 40, Output: "ok"}},
		},
		TourStops: []analyzer.TourStop{{Title: "Route", Role: "contract", File: "api.go", Symbol: "Serve", Summary: "The list starts here", WhyLook: "legacy look"}},
		RunLogs:   []sessions.Check{{Command: "ignored when checks exist", Status: "failed"}},
	}}}
	doc := BuildDocument(report, guide, Meta{Language: "zh"})
	theme := doc.Themes[0]
	if theme.Why != "Users asked for a list" || theme.CoreIdea != "One handler" || theme.TourStops[0].Summary != "The list starts here" {
		t.Fatalf("new fields lost: %+v", theme)
	}
	if len(theme.Outputs) != 1 || theme.Outputs[0] != "GET /widgets is live" || len(theme.OutputsZH) != 0 {
		t.Fatalf("outputs: %v %v", theme.Outputs, theme.OutputsZH)
	}
	if theme.Reliability.Summary != "Handler test passed locally" || len(theme.Reliability.Checks) != 1 || theme.Reliability.Checks[0].Status != "passed" || theme.Reliability.Checks[0].Source != "guide" {
		t.Fatalf("reliability: %+v", theme.Reliability)
	}

	legacy := BuildDocument(report, &GuideInput{Themes: []GuideTheme{{
		Title: "Widget route", Key: "ENG-9",
		Input: "Add widgets", Approach: "Expose GET /widgets",
		TourStops: []analyzer.TourStop{{Title: "Route", File: "api.go", WhyLook: "Callers start here"}},
	}}}, Meta{})
	old := legacy.Themes[0]
	if old.Why != "Add widgets" || old.CoreIdea != "Expose GET /widgets" || old.TourStops[0].Summary != "Callers start here" {
		t.Fatalf("legacy aliases: %+v stop=%+v", old, old.TourStops)
	}
	if len(old.Reliability.Checks) != 1 || old.Reliability.Checks[0].Command != "go test ./api" || old.Reliability.Checks[0].Source != "session" || old.Reliability.Summary == "" {
		t.Fatalf("run logs should fill empty reliability: %+v", old.Reliability)
	}
}

func TestOfflineEvidenceFallback(t *testing.T) {
	report := analyzer.Analyze(gitdiff.Snapshot{
		Root: "/work/demo",
		Files: []gitdiff.File{
			{Path: "widget.go", Added: 3, Symbols: []gitdiff.Symbol{{Name: "Serve", Change: "added"}}, Diff: "+func Serve() {}\n"},
			{Path: "widget_test.go", Added: 2, Diff: "+func TestServe(t *testing.T) {}\n"},
		},
		Sessions: []sessions.Episode{{
			Agent: "codex", SessionID: "s", TurnID: "1", EndedAt: time.Now().UTC().Format(time.RFC3339),
			Files: []string{"widget.go", "widget_test.go"}, Prompt: "Add widgets", Summary: "Serve the list",
			Checks: []sessions.Check{{Command: "go test ./...", Status: "passed", DurationMS: 120, Output: "ok"}},
		}},
	})
	doc := BuildDocument(report, nil, Meta{Language: "en"})
	if len(doc.Themes) != 1 {
		t.Fatal(doc.Themes)
	}
	theme := doc.Themes[0]
	if len(theme.TestFiles) != 1 || theme.TestFiles[0] != "widget_test.go" {
		t.Fatalf("test files: %+v", theme.TestFiles)
	}
	if len(theme.Outputs) == 0 || len(theme.Reliability.Checks) != 1 || theme.Reliability.Checks[0].Command != "go test ./..." || theme.Reliability.Summary == "" {
		t.Fatalf("fallback: outputs=%v reliability=%+v", theme.Outputs, theme.Reliability)
	}
	if theme.ReliabilitySummaryZH == "" {
		t.Fatal("expected a Chinese evidence line")
	}
	page, err := Render(report, nil, Meta{Language: "zh"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"widget_test.go", "go test ./...", "passed", theme.ReliabilitySummaryZH} {
		if !strings.Contains(page, want) {
			t.Fatalf("page missing %q", want)
		}
	}

	empty := BuildDocument(analyzer.Analyze(gitdiff.Snapshot{
		Root:  "/work/demo",
		Files: []gitdiff.File{{Path: "only.go", Added: 1, Diff: "+x\n"}},
	}), nil, Meta{})
	if empty.Themes[0].Reliability.Summary != "" || len(empty.Themes[0].TestFiles) != 0 || len(empty.Themes[0].Reliability.Checks) != 0 {
		t.Fatalf("invented evidence: %+v", empty.Themes[0].Reliability)
	}
	bare, err := Render(analyzer.Analyze(gitdiff.Snapshot{
		Root:  "/work/demo",
		Files: []gitdiff.File{{Path: "only.go", Added: 1, Diff: "+x\n"}},
	}), nil, Meta{Language: "zh"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(bare, "当前导览未附带测试或命令运行记录") {
		t.Fatal("missing honest empty reliability note")
	}
}

func TestScriptEscape(t *testing.T) {
	report := analyzer.Report{Snapshot: gitdiff.Snapshot{
		Root:  "/tmp/repo",
		Files: []gitdiff.File{{Path: "a.go", Diff: "line\n+</script><img src=x>\n"}},
	}}
	html, err := Render(report, &GuideInput{Themes: []GuideTheme{{
		Title:     "Breakout </script>",
		TourStops: []analyzer.TourStop{{File: "a.go", Title: "A"}},
	}}}, Meta{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(html, "</script>") != 2 {
		t.Fatalf("script closers = %d", strings.Count(html, "</script>"))
	}
	if strings.Contains(html, "</script><img") || strings.Contains(html, "Breakout </script>") {
		t.Fatal("raw markup escaped poorly")
	}
	if !strings.Contains(html, `\u003c/script\u003e`) {
		t.Fatal("expected unicode escape")
	}
	doc := extract(t, html)
	if doc.Themes[0].Title != "Breakout </script>" || !strings.Contains(doc.Themes[0].Files[0].Diff, "</script>") {
		t.Fatalf("round trip lost the payload: %+v", doc.Themes)
	}
}

func TestSharedPathGuide(t *testing.T) {
	a := gitdiff.Commit{Hash: "aaaaaaa1", Files: []string{"core.go"}}
	b := gitdiff.Commit{Hash: "bbbbbbb2", Files: []string{"core.go"}}
	theme := func(key string, commit gitdiff.Commit) analyzer.ThemeDossier {
		return analyzer.ThemeDossier{
			Key: key, Files: commit.Files, Commits: []gitdiff.Commit{commit},
			SharedFiles: map[string]gitdiff.File{"core.go": {Path: "core.go", Diff: "+" + key}},
			RunLogs:     []sessions.Check{{Command: "go test " + key, Status: "passed"}},
		}
	}
	report := analyzer.Report{
		Snapshot: gitdiff.Snapshot{Commits: []gitdiff.Commit{a, b}, Files: []gitdiff.File{{Path: "core.go", Diff: "+both"}}},
		Themes:   []analyzer.ThemeDossier{theme("alpha", a), theme("beta", b)},
	}
	for _, tt := range []struct {
		key     string
		commits []string
		diff    string
	}{
		{"", nil, "+both"},
		{"beta", nil, "+beta"},
		{"", []string{"bbbbbbb"}, "+beta"},
		{"alpha", []string{a.Hash, b.Hash}, "+both"},
	} {
		guide := &GuideInput{Themes: []GuideTheme{{
			Title: "Methods", Key: tt.key, Commits: tt.commits,
			TourStops: []analyzer.TourStop{{File: "core.go"}, {File: "core.go"}},
		}}}
		doc := BuildDocument(report, guide, Meta{})
		if (len(doc.Warnings) > 0) != (tt.key == "" && tt.commits == nil) {
			t.Fatalf("guide %+v warnings %v", tt, doc.Warnings)
		}
		view := doc.Themes[0]
		if len(view.Files) != 1 || view.Files[0].Diff != tt.diff {
			t.Fatalf("guide %+v got files %+v", tt, view.Files)
		}
		if tt.diff == "+both" && (len(view.Commits) != 2 || len(view.RunLogs) != 0) {
			t.Fatalf("ambiguous guide borrowed a single theme's evidence: %+v", view)
		}
	}
}

func TestMissingTourFileWarning(t *testing.T) {
	guide := &GuideInput{Themes: []GuideTheme{{
		Title: "Example", TourStops: []analyzer.TourStop{{Title: "Old", File: "gone.go"}},
	}}}
	doc := BuildDocument(analyzer.Report{}, guide, Meta{})
	if len(doc.Warnings) != 1 || !strings.Contains(doc.Warnings[0], "gone.go") || !strings.Contains(doc.Warnings[0], "stop 1") {
		t.Fatal(doc.Warnings)
	}
	if len(doc.Themes[0].TourStops) != 1 || len(doc.Themes[0].Files) != 0 {
		t.Fatal(doc.Themes)
	}
}

func TestGuideFileAndCommitWarnings(t *testing.T) {
	report := analyzer.Report{Snapshot: gitdiff.Snapshot{
		Files:   []gitdiff.File{{Path: "current.go"}},
		Commits: []gitdiff.Commit{{Hash: "abcd1234"}, {Hash: "abcd5678"}},
	}}
	guide := &GuideInput{Themes: []GuideTheme{{
		Title: "Example", Files: []string{"current.go", "removed.go"},
		Commits: []string{"abcd1", "abcd5678", "abcd", "abcd1234dead", "missing"},
	}}}
	doc := BuildDocument(report, guide, Meta{})
	if len(doc.Warnings) != 4 {
		t.Fatal(doc.Warnings)
	}
	for i, want := range []string{"removed.go", "ambiguous commit", "abcd1234dead", "missing"} {
		if !strings.Contains(doc.Warnings[i], want) {
			t.Fatalf("missing %q in %v", want, doc.Warnings)
		}
	}
}

func TestFlowLinksStayWithinTheme(t *testing.T) {
	report := analyzer.Analyze(gitdiff.Snapshot{Files: []gitdiff.File{
		{Path: "a.go", Diff: "@@ -1 +1 @@\n-old\n+new\n"},
		{Path: "image.png", Binary: true, Diff: "Binary files differ\n"},
	}})
	guide := &GuideInput{Themes: []GuideTheme{
		{
			Title: "One",
			TourStops: []analyzer.TourStop{
				{ID: "x", File: "a.go"}, {ID: " x ", File: "a.go"},
				{ID: " binary ", File: "image.png"}, {ID: " valid ", File: "a.go"},
			},
			CausalFlow: &CausalFlow{
				Before: []FlowStep{{Label: "Duplicate", StopID: "x"}, {Label: "Not local", StopID: "other"}},
				After:  []FlowStep{{Label: "No patch", StopID: "binary"}, {Label: "Code", StopID: " valid "}},
			},
		},
		{
			Title: "Two", TourStops: []analyzer.TourStop{{ID: "x", File: "a.go"}, {ID: "other", File: "a.go"}},
			CausalFlow: &CausalFlow{After: []FlowStep{{Label: "Local", StopID: "x"}}},
		},
	}}
	doc := BuildDocument(report, guide, Meta{})
	flow := doc.Themes[0].CausalFlow
	if len(doc.Warnings) != 3 || flow.Before[0].StopID != "" || flow.Before[1].StopID != "" ||
		flow.After[0].StopID != "" || flow.After[1].StopID != "valid" || doc.Themes[1].CausalFlow.After[0].StopID != "x" {
		t.Fatalf("links: %+v, warnings: %v", flow, doc.Warnings)
	}
	if guide.Themes[0].CausalFlow.Before[0].StopID != "x" || guide.Themes[0].TourStops[1].ID != " x " {
		t.Fatal("mutated input guide")
	}
	page, err := HTML(doc)
	if err != nil {
		t.Fatal(err)
	}
	round := extract(t, page).Themes[0]
	if round.TourStops[3].ID != "valid" || round.CausalFlow.After[1].StopID != "valid" || round.CausalFlow.Before[0].Label != "Duplicate" {
		t.Fatalf("lost link or fallback text: %+v", round)
	}
}

func TestViewerNavigation(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not installed")
	}
	page, err := HTML(Document{
		Language: "en", Unassigned: []string{"other.go"},
		Files: []FileView{{Path: "core.go", Added: 2, Diff: "+global"}, {Path: "other.go", Diff: "+other"}},
		Themes: []ThemeView{{
			Title: "Example", Files: []FileView{{Path: "core.go", Added: 3,
				Symbols: []SymbolView{{Name: "A"}, {Name: "B"}, {Name: "C"}, {Name: "D"}, {Name: "E"}, {Name: "F"}},
				Diff:    "@@ -1 +1 @@ func A()\n-old\n+local\n@@ -8,2 +8,2 @@\n func B() {\n-wrong\n+fixed\n@@ -15 +15,4 @@\n-old\n+Better()\n+B()\n+func (a Alpha) Other() {}\n+func (b Beta) Other() {}\n"}},
			TourStops: []analyzer.TourStop{
				{ID: "first", Title: "First", File: "core.go", Symbol: "A"},
				{ID: "second", Title: "Second", File: "core.go", Symbol: "B", Role: "test", Summary: "Inspect B"},
				{Title: "Old", File: "gone.go"},
				{Title: "Ambiguous", File: "core.go", Symbol: "Other"},
				{Title: "Literal", File: "core.go", Symbol: "Better()"},
			},
			Decisions: []Decision{{Choice: "Keep URLs", Reason: "Links <exist>", Tradeoff: "One lookup", StopID: "first"}},
			Examples:  []Example{{Input: "Forest", Before: "Ocean", After: "Forest", StopID: "second"}},
			CausalFlow: &CausalFlow{
				Before: []FlowStep{{Label: "Plain"}, {Label: "Broken", Kind: "issue", StopID: "second"}},
				After:  []FlowStep{{Label: "Fix", Kind: "fix", StopID: "first"}, {Label: "Test", StopID: "second"}},
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("node", "testdata/navigation.cjs")
	cmd.Stdin = strings.NewReader(page)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s\n%v", out, err)
	}
}

func TestViewerSyntax(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not installed")
	}
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	cmd := exec.Command("node", "--check", filepath.Join(filepath.Dir(file), "assets", "viewer.js"))
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s\n%v", out, err)
	}
}

func TestPageChrome(t *testing.T) {
	page, err := Render(analyzer.Analyze(gitdiff.Snapshot{
		Root:  "/work/demo",
		Range: "HEAD~1..HEAD",
		Files: []gitdiff.File{{Path: "api.go", Added: 1, Diff: "diff --git a/api.go b/api.go\nindex 111..222\n--- a/api.go\n+++ b/api.go\n@@ -1 +1 @@\n-old\n+new\n"}},
	}), &GuideInput{Title: "Widgets", Summary: "One story", Language: "zh", Themes: []GuideTheme{{
		Title: "Widget route", TourStops: []analyzer.TourStop{{Title: "Route", Role: "contract", File: "api.go"}},
	}}}, Meta{Branch: "main"})
	if err != nil {
		t.Fatal(err)
	}
	barStart := strings.Index(page, `class="drawer-bar"`)
	bodyStart := strings.Index(page, `class="drawer-body"`)
	if barStart < 0 || bodyStart < barStart {
		t.Fatal("drawer structure missing")
	}
	bar := page[barStart:bodyStart]
	if !strings.Contains(bar, `class="drawer-actions"`) || !strings.Contains(bar, `id="prev"`) || !strings.Contains(bar, `id="next"`) || !strings.Contains(bar, `id="close"`) {
		t.Fatalf("drawer bar: %s", bar)
	}
	if strings.Contains(bar, "Unified Diff") || strings.Contains(bar, "autofocus") || strings.Contains(page, "autofocus") {
		t.Fatal("drawer still uses the old heading or autofocus")
	}
	for _, want := range []string{
		`class="search"`,
		`id="q"`,
		`class="diff-head"`,
		`id="sec-why"`,
		`id="sec-idea"`,
		`id="sec-outputs"`,
		`id="sec-refs"`,
		`themes().length <= 1`,
		`class="theme-btn`,
		"导览目录",
		"On this page",
		"变更主题",
		"参考索引",
		"接口契约",
		"API contract",
		"数据结构",
		"Data shape",
		"核心逻辑",
		"Core logic",
		"视图交互",
		"配置工程",
		"测试代码",
		"新增",
		"修改",
		"移除",
		"Intl.DateTimeFormat",
		"function compactBranch",
		"diff --git ",
		"justify-content: space-between",
		".search input",
	} {
		if !strings.Contains(page, want) {
			t.Fatalf("page missing %q", want)
		}
	}
	for _, forbidden := range []string{`src="http`, `href="http`, "googleapis", "cdnjs", "unpkg", "jsdelivr"} {
		if strings.Contains(page, forbidden) {
			t.Fatalf("external reference %q", forbidden)
		}
	}
}

func TestPlainIdeaAndCausalFlow(t *testing.T) {
	report := analyzer.Analyze(gitdiff.Snapshot{
		Root:  "/work/demo",
		Files: []gitdiff.File{{Path: "api.go", Added: 1, Diff: "+func Serve() {}\n"}},
	})
	guide := &GuideInput{Language: "zh", Themes: []GuideTheme{{
		Title:     "Widget route",
		Why:       "Readers could not tell cards apart.",
		PlainIdea: "Each card carries its own tiny picture.",
		CoreIdea:  "Read the preview URL the store already has.",
		CausalFlow: &CausalFlow{
			BeforeTitle: "改动前 · 自定义",
			Before: []FlowStep{
				{Label: "List loads", Detail: "No picture on the card."},
				{Label: "Mix-up </script> & <img>", Kind: "issue", Detail: "A & B"},
			},
			AfterTitle: "改动后 · 自定义",
			After: []FlowStep{
				{Label: "URL rides along", Kind: "fix", Detail: "One field, same query."},
				{Label: "  ", Kind: "nope"},
			},
		},
	}}}
	doc := BuildDocument(report, guide, Meta{Language: "zh"})
	theme := doc.Themes[0]
	if theme.PlainIdea != "Each card carries its own tiny picture." {
		t.Fatalf("plain idea: %q", theme.PlainIdea)
	}
	if theme.CausalFlow == nil || theme.CausalFlow.BeforeTitle != "改动前 · 自定义" || theme.CausalFlow.AfterTitle != "改动后 · 自定义" {
		t.Fatalf("flow titles: %+v", theme.CausalFlow)
	}
	if len(theme.CausalFlow.Before) != 2 || theme.CausalFlow.Before[1].Kind != "issue" || theme.CausalFlow.Before[1].Detail != "A & B" {
		t.Fatalf("before: %+v", theme.CausalFlow.Before)
	}
	if len(theme.CausalFlow.After) != 1 || theme.CausalFlow.After[0].Kind != "fix" || theme.CausalFlow.After[0].Label != "URL rides along" {
		t.Fatalf("after: %+v", theme.CausalFlow.After)
	}
	page, err := Render(report, guide, Meta{Language: "zh"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"Each card carries its own tiny picture.",
		"改动前 · 自定义",
		"改动后 · 自定义",
		"URL rides along",
		"一句话讲懂",
		"In plain terms",
		`class="plain-idea"`,
		`class="causal-flow"`,
		".flow-step.issue",
		".flow-step.fix",
	} {
		if !strings.Contains(page, want) {
			t.Fatalf("page missing %q", want)
		}
	}
	if strings.Contains(page, "Mix-up </script>") || strings.Contains(page, "</script><img") || strings.Contains(page, "A & B") {
		t.Fatal("plain idea or causal flow leaked raw markup")
	}
	if !strings.Contains(page, `\u003c/script\u003e`) || !strings.Contains(page, `\u0026`) || !strings.Contains(page, `\u003cimg\u003e`) {
		t.Fatal("expected HTML escapes in the embedded JSON")
	}
	round := extract(t, page)
	if round.Themes[0].PlainIdea != theme.PlainIdea || round.Themes[0].CausalFlow.Before[1].Label != "Mix-up </script> & <img>" {
		t.Fatalf("round trip: %+v", round.Themes[0].CausalFlow)
	}

	bareGuide := &GuideInput{Themes: []GuideTheme{{Title: "Widget route", Why: "x", CoreIdea: "y"}}}
	bare := BuildDocument(report, bareGuide, Meta{})
	raw, err := json.Marshal(bare.Themes[0])
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "plain_idea") || strings.Contains(string(raw), "causal_flow") {
		t.Fatalf("empty narrative fields leaked: %s", raw)
	}
	barePage, err := Render(report, bareGuide, Meta{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(barePage, "<!DOCTYPE html>") {
		t.Fatal("offline page did not render")
	}
	bareDoc := extract(t, barePage)
	if bareDoc.Themes[0].PlainIdea != "" || bareDoc.Themes[0].CausalFlow != nil {
		t.Fatalf("empty structures: %+v", bareDoc.Themes[0])
	}

	blank := BuildDocument(report, &GuideInput{Themes: []GuideTheme{{
		Title:      "Widget route",
		PlainIdea:  "   ",
		CausalFlow: &CausalFlow{BeforeTitle: "unused", Before: []FlowStep{{Label: "  ", Detail: " "}}, After: []FlowStep{{Label: ""}}},
	}}}, Meta{})
	if blank.Themes[0].PlainIdea != "" || blank.Themes[0].CausalFlow != nil {
		t.Fatalf("blank flow should drop: idea=%q flow=%+v", blank.Themes[0].PlainIdea, blank.Themes[0].CausalFlow)
	}
}

func TestLinkedWorktreeRepoName(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	tmp := t.TempDir()
	mainRepo := filepath.Join(tmp, "cawcut")
	if err := os.MkdirAll(mainRepo, 0o700); err != nil {
		t.Fatal(err)
	}
	gitCmd := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_AUTHOR_NAME=Test", "GIT_COMMITTER_NAME=Test", "GIT_AUTHOR_EMAIL=t@example.org", "GIT_COMMITTER_EMAIL=t@example.org")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %s: %s %v", args, out, err)
		}
	}
	gitCmd(mainRepo, "init", "-q")
	if err := os.WriteFile(filepath.Join(mainRepo, "a.go"), []byte("package a\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	gitCmd(mainRepo, "add", "a.go")
	gitCmd(mainRepo, "commit", "-qm", "init")
	plain := BuildDocument(analyzer.Report{Snapshot: gitdiff.Snapshot{Root: mainRepo}}, nil, Meta{})
	if plain.Repo != "cawcut" {
		t.Fatalf("main checkout repo = %q", plain.Repo)
	}
	wt := filepath.Join(tmp, "cawp-29890-canva-elements-b941b6")
	gitCmd(mainRepo, "worktree", "add", "-q", wt, "-b", "claude/cawp-29890-canva-elements-b941b6")
	linked := BuildDocument(analyzer.Report{Snapshot: gitdiff.Snapshot{Root: wt}}, nil, Meta{Branch: "claude/cawp-29890-canva-elements-b941b6"})
	if linked.Repo != "cawcut" {
		t.Fatalf("linked worktree repo = %q, want cawcut", linked.Repo)
	}
	missing := BuildDocument(analyzer.Report{Snapshot: gitdiff.Snapshot{Root: filepath.Join(tmp, "missing", "demo")}}, nil, Meta{})
	if missing.Repo != "demo" {
		t.Fatalf("fallback repo = %q", missing.Repo)
	}
}
