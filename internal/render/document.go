// Package render turns a Git report and an optional agent guide into one offline HTML file.
package render

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/zzayne/theworld/internal/analyzer"
	"github.com/zzayne/theworld/internal/gitdiff"
	"github.com/zzayne/theworld/internal/sessions"
)

// GuideInput is the compact narrative an agent writes. It never carries source diffs.
type GuideInput struct {
	SnapshotID string       `json:"snapshot_id,omitempty"`
	Title      string       `json:"title,omitempty"`
	Summary    string       `json:"summary,omitempty"`
	Language   string       `json:"language,omitempty"` // "zh" | "en"
	Themes     []GuideTheme `json:"themes,omitempty"`
}

// FlowStep is one node in a before/after causal chain.
type FlowStep struct {
	Label  string `json:"label"`
	Detail string `json:"detail,omitempty"`
	Kind   string `json:"kind,omitempty"` // optional: "normal" | "issue" | "fix"
	StopID string `json:"stop_id,omitempty"`
}

// CausalFlow contrasts how the problem happened before vs how the change works after.
type CausalFlow struct {
	BeforeTitle string     `json:"before_title,omitempty"`
	Before      []FlowStep `json:"before,omitempty"`
	AfterTitle  string     `json:"after_title,omitempty"`
	After       []FlowStep `json:"after,omitempty"`
}

// Decision records a design constraint and its consequence in the author's words.
type Decision struct {
	Choice   string `json:"choice"`
	Reason   string `json:"reason"`
	Tradeoff string `json:"tradeoff,omitempty"`
	StopID   string `json:"stop_id,omitempty"`
}

// Example describes observable behavior. A link to a test is not a test result.
type Example struct {
	Input  string `json:"input"`
	Before string `json:"before,omitempty"`
	After  string `json:"after"`
	StopID string `json:"stop_id,omitempty"`
}

// ReliabilityInfo says whether the outputs hold, next to commands that were actually run.
type ReliabilityInfo struct {
	Summary  string           `json:"summary,omitempty"`  // one line on whether the output holds, and why
	Verified []string         `json:"verified,omitempty"` // what was actually run (tests, build, smoke)
	Caveats  []string         `json:"caveats,omitempty"`  // uncovered edges, assumptions, known limits
	Checks   []sessions.Check `json:"checks,omitempty"`   // command, pass or fail, duration, output excerpt
}

// GuideTheme is one change story. Files, commits and turns are optional hints.
type GuideTheme struct {
	Key             string                `json:"key,omitempty"`
	Title           string                `json:"title"`
	Why             string                `json:"why,omitempty"`
	Input           string                `json:"input,omitempty"`
	Requirement     string                `json:"requirement,omitempty"`
	Tickets         []analyzer.TicketInfo `json:"tickets,omitempty"`
	CoreIdea        string                `json:"core_idea,omitempty"`
	PlainIdea       string                `json:"plain_idea,omitempty"`
	CausalFlow      *CausalFlow           `json:"causal_flow,omitempty"`
	Decisions       []Decision            `json:"decisions,omitempty"`
	Examples        []Example             `json:"examples,omitempty"`
	Approach        string                `json:"approach,omitempty"`
	ApproachBullets []string              `json:"approach_bullets,omitempty"`
	TourStops       []analyzer.TourStop   `json:"tour_stops,omitempty"`
	Outputs         []string              `json:"outputs,omitempty"`
	Reliability     *ReliabilityInfo      `json:"reliability,omitempty"`
	Files           []string              `json:"files,omitempty"`
	Commits         []string              `json:"commits,omitempty"`
	Turns           []analyzer.TurnRef    `json:"turns,omitempty"`
	RunLogs         []sessions.Check      `json:"run_logs,omitempty"`
}

// Meta supplies repository facts that are not part of the guide narrative.
type Meta struct {
	Branch      string
	Language    string
	GeneratedAt time.Time
}

// SymbolView is a changed declaration shown beside a diff.
type SymbolView struct {
	Name   string `json:"name"`
	Change string `json:"change,omitempty"`
}

// FileView is a hydrated file, including the unified diff read from Git.
type FileView struct {
	Path    string             `json:"path"`
	Status  string             `json:"status,omitempty"`
	Layer   string             `json:"layer,omitempty"`
	Added   int                `json:"added"`
	Deleted int                `json:"deleted"`
	Diff    string             `json:"diff,omitempty"`
	Symbols []SymbolView       `json:"symbols,omitempty"`
	API     []analyzer.Surface `json:"api,omitempty"`
	Schema  []analyzer.Surface `json:"schema,omitempty"`
}

// CommitView is one Git commit linked to a theme.
type CommitView struct {
	Hash    string   `json:"hash"`
	Subject string   `json:"subject"`
	Author  string   `json:"author,omitempty"`
	Date    string   `json:"date,omitempty"`
	Files   []string `json:"files,omitempty"`
}

// ThemeView is one narrative section with diffs filled in from the snapshot.
type ThemeView struct {
	Key                  string                `json:"key,omitempty"`
	Title                string                `json:"title"`
	Why                  string                `json:"why,omitempty"`
	CoreIdea             string                `json:"core_idea,omitempty"`
	PlainIdea            string                `json:"plain_idea,omitempty"`
	CausalFlow           *CausalFlow           `json:"causal_flow,omitempty"`
	Decisions            []Decision            `json:"decisions,omitempty"`
	Examples             []Example             `json:"examples,omitempty"`
	WhySource            string                `json:"why_source,omitempty"`
	IdeaSource           string                `json:"idea_source,omitempty"`
	ApproachBullets      []string              `json:"approach_bullets,omitempty"`
	Tickets              []analyzer.TicketInfo `json:"tickets,omitempty"`
	TourStops            []analyzer.TourStop   `json:"tour_stops,omitempty"`
	Outputs              []string              `json:"outputs,omitempty"`
	OutputsZH            []string              `json:"outputs_zh,omitempty"` // Localized Git-derived text only.
	Reliability          ReliabilityInfo       `json:"reliability"`
	ReliabilitySummaryZH string                `json:"reliability_summary_zh,omitempty"`
	TestFiles            []string              `json:"test_files,omitempty"`
	Files                []FileView            `json:"files"`
	Commits              []CommitView          `json:"commits,omitempty"`
	Turns                []analyzer.TurnRef    `json:"turns,omitempty"`
	RunLogs              []sessions.Check      `json:"run_logs,omitempty"`
	APIChanges           []analyzer.Surface    `json:"api_changes,omitempty"`
	SchemaChanges        []analyzer.Surface    `json:"schema_changes,omitempty"`
	Added                int                   `json:"added"`
	Deleted              int                   `json:"deleted"`
}

// Document is the JSON payload embedded in the HTML page.
type Document struct {
	Shared      bool         `json:"shared,omitempty"`
	Title       string       `json:"title,omitempty"`
	Summary     string       `json:"summary,omitempty"`
	Language    string       `json:"language"`
	Repo        string       `json:"repo"`
	Branch      string       `json:"branch,omitempty"`
	Range       string       `json:"range,omitempty"`
	GeneratedAt string       `json:"generated_at"`
	Added       int          `json:"added"`
	Deleted     int          `json:"deleted"`
	Files       []FileView   `json:"files"`
	Themes      []ThemeView  `json:"themes"`
	Commits     []CommitView `json:"commits,omitempty"`
	Unassigned  []string     `json:"unassigned"`
	Warnings    []string     `json:"-"`
}

// BuildDocument hydrates guide narrative with real diffs. A nil guide renders the offline report.
func BuildDocument(report analyzer.Report, guide *GuideInput, meta Meta) Document {
	doc := Document{
		Language:    normalizeLang(meta.Language, guide),
		Repo:        repoName(report.Root),
		Branch:      meta.Branch,
		Range:       report.Range,
		GeneratedAt: generatedAt(meta.GeneratedAt),
		Added:       report.Added,
		Deleted:     report.Deleted,
		Files:       fileViews(report.Files),
		Commits:     commitViews(report.Commits),
		Themes:      []ThemeView{},
		Unassigned:  []string{},
	}
	if guide != nil {
		doc.Title = strings.TrimSpace(guide.Title)
		doc.Summary = strings.TrimSpace(guide.Summary)
	}
	net := map[string]gitdiff.File{}
	for _, f := range report.Files {
		net[f.Path] = f
	}
	if guide == nil || len(guide.Themes) == 0 {
		for i, theme := range report.Themes {
			doc.Themes = append(doc.Themes, buildTheme(GuideTheme{Key: theme.Key}, &report.Themes[i], report, net))
		}
	} else {
		for _, theme := range guide.Themes {
			matched, tied := matchTheme(theme, report.Themes)
			if tied {
				doc.Warnings = append(doc.Warnings, fmt.Sprintf("theme %q matches multiple themes, using the range diff. Specify key or commits to narrow it down", theme.Title))
			}
			doc.Warnings = append(doc.Warnings, validateReferences(theme, matched, report.Commits, net)...)
			view := buildTheme(theme, matched, report, net)
			doc.Warnings = append(doc.Warnings, validateStory(&view)...)
			doc.Themes = append(doc.Themes, view)
		}
	}
	used := map[string]bool{}
	for _, theme := range doc.Themes {
		for _, f := range theme.Files {
			if _, ok := net[f.Path]; ok {
				used[f.Path] = true
			}
		}
	}
	for _, f := range doc.Files {
		if !used[f.Path] {
			doc.Unassigned = append(doc.Unassigned, f.Path)
		}
	}
	return doc
}

func validateReferences(g GuideTheme, matched *analyzer.ThemeDossier, commits []gitdiff.Commit, net map[string]gitdiff.File) []string {
	var warnings []string
	for _, path := range g.Files {
		if _, ok := lookup(matched, net, path); !ok {
			warnings = append(warnings, fmt.Sprintf("theme %q references a file outside this range: %q", g.Title, path))
		}
	}
	for i, stop := range g.TourStops {
		if _, ok := lookup(matched, net, stop.File); !ok {
			warnings = append(warnings, fmt.Sprintf("theme %q stop %d (%q) references a file outside this range: %q", g.Title, i+1, stop.Title, stop.File))
		}
	}
	for _, ref := range g.Commits {
		switch len(filterCommits(commits, []string{ref})) {
		case 0:
			warnings = append(warnings, fmt.Sprintf("theme %q references a commit outside this range: %q", g.Title, ref))
		case 1:
			// An exact hash or unique prefix selects one commit.
		default:
			warnings = append(warnings, fmt.Sprintf("theme %q has an ambiguous commit prefix %q. Use a longer hash", g.Title, ref))
		}
	}
	return warnings
}

func buildTheme(g GuideTheme, matched *analyzer.ThemeDossier, report analyzer.Report, net map[string]gitdiff.File) ThemeView {
	view := ThemeView{
		Key: g.Key, Title: strings.TrimSpace(g.Title), Why: firstText(g.Why, g.Input, g.Requirement),
		CoreIdea: firstText(g.CoreIdea, g.Approach), PlainIdea: strings.TrimSpace(g.PlainIdea),
		CausalFlow: cleanCausalFlow(g.CausalFlow), ApproachBullets: g.ApproachBullets,
		Decisions: slices.Clone(g.Decisions), Examples: slices.Clone(g.Examples),
		Tickets: g.Tickets, Turns: g.Turns, Outputs: g.Outputs, TourStops: slices.Clone(g.TourStops),
	}
	paths := slices.Clone(g.Files)
	if len(paths) == 0 {
		for _, stop := range g.TourStops {
			paths = appendUnique(paths, stop.File)
		}
	}
	var matchedLogs []sessions.Check
	if matched != nil {
		view.Title = firstText(view.Title, matched.Title)
		if view.Why == "" && matched.Requirement.Text != "" {
			view.Why, view.WhySource = matched.Requirement.Text, matched.Requirement.Provenance
		}
		if view.CoreIdea == "" && matched.Approach.Summary != "" {
			view.CoreIdea, view.IdeaSource = matched.Approach.Summary, matched.Approach.Provenance
			if len(view.ApproachBullets) == 0 {
				view.ApproachBullets = matched.Approach.Highlights
			}
			if view.CoreIdea == view.Why {
				view.CoreIdea, view.IdeaSource = "", ""
			}
		}
		if g.Tickets == nil {
			view.Tickets = matched.Tickets
			for _, id := range matched.TicketIDs {
				if !slices.ContainsFunc(view.Tickets, func(t analyzer.TicketInfo) bool { return t.ID == id }) {
					view.Tickets = append(slices.Clip(view.Tickets), analyzer.TicketInfo{ID: id})
				}
			}
		}
		if g.Turns == nil {
			view.Turns = matched.Turns
		}
		matchedLogs = matched.RunLogs
		if len(paths) == 0 {
			paths = matched.Files
		}
	}
	view.Title = firstText(view.Title, view.Key, "Change")
	view.Files = hydrate(paths, matched, net)
	view.APIChanges, view.SchemaChanges = surfacesFrom(view.Files)
	gitFiles := asGitFiles(view.Files)
	if len(view.TourStops) == 0 {
		if matched != nil && len(matched.TourStops) > 0 && sameSet(paths, matched.Files) {
			view.TourStops = slices.Clone(matched.TourStops)
		} else {
			view.TourStops = analyzer.DefaultTourStops(gitFiles, view.APIChanges, view.SchemaChanges)
		}
	}
	for i := range view.TourStops {
		stop := &view.TourStops[i]
		stop.ID = strings.TrimSpace(stop.ID)
		stop.Summary = stop.Description()
	}
	if len(view.Outputs) == 0 {
		view.Outputs = analyzer.SummarizeOutputs(gitFiles, view.APIChanges, view.SchemaChanges, "en")
		view.OutputsZH = analyzer.SummarizeOutputs(gitFiles, view.APIChanges, view.SchemaChanges, "zh")
	}
	for _, file := range view.Files {
		view.Added += file.Added
		view.Deleted += file.Deleted
		if file.Layer == "test" || (matched != nil && slices.Contains(matched.TestFiles, file.Path)) {
			view.TestFiles = append(view.TestFiles, file.Path)
		}
	}
	switch {
	case g.Commits != nil:
		view.Commits = commitViews(filterCommits(report.Commits, g.Commits))
	case matched != nil:
		view.Commits = commitViews(matched.Commits)
	default:
		view.Commits = commitViews(commitsTouching(report.Commits, paths))
	}
	var turnLogs []sessions.Check
	for _, turn := range view.Turns {
		turnLogs = append(turnLogs, turn.Checks...)
	}
	view.RunLogs = mergeChecks(g.RunLogs, matchedLogs, turnLogs)
	if g.Reliability != nil {
		view.Reliability = *g.Reliability
	}
	checks := view.Reliability.Checks
	fromLogs := len(checks) == 0
	if fromLogs {
		checks = view.RunLogs
	}
	view.Reliability.Checks = slices.Clone(checks)
	for i, check := range checks {
		source := "guide"
		if fromLogs && slices.Contains(matchedLogs, check) {
			source = "session"
		}
		view.Reliability.Checks[i].Source = source
	}
	if strings.TrimSpace(view.Reliability.Summary) == "" {
		view.Reliability.Summary, view.ReliabilitySummaryZH = evidenceSummary(view.TestFiles, view.Reliability.Checks)
	}
	return view
}

func evidenceSummary(testFiles []string, checks []sessions.Check) (string, string) {
	if len(checks) == 0 {
		if len(testFiles) == 0 {
			return "", ""
		}
		return "Test files changed. No command result was recorded.", "有测试文件改动，当前范围未记录命令运行结果。"
	}
	passed, failed := 0, 0
	for _, check := range checks {
		switch check.Status {
		case "passed":
			passed++
		case "failed":
			failed++
		}
	}
	other := len(checks) - passed - failed
	en := fmt.Sprintf("Recorded command results · %d passed, %d failed", passed, failed)
	zh := fmt.Sprintf("已记录的命令中，%d 次通过，%d 次失败", passed, failed)
	if other > 0 {
		en += fmt.Sprintf(", %d without a final result", other)
		zh += fmt.Sprintf("，%d 次没有最终结果", other)
	}
	return en + ".", zh + "。"
}

func firstText(values ...string) string {
	for _, value := range values {
		if s := strings.TrimSpace(value); s != "" {
			return s
		}
	}
	return ""
}

// cleanCausalFlow copies a before/after chain and drops a shell with no steps.
// Missing or blank chains stay nil so older guides render without an empty block.
func cleanCausalFlow(flow *CausalFlow) *CausalFlow {
	if flow == nil {
		return nil
	}
	cleaned := &CausalFlow{
		BeforeTitle: strings.TrimSpace(flow.BeforeTitle),
		Before:      cleanFlowSteps(flow.Before),
		AfterTitle:  strings.TrimSpace(flow.AfterTitle),
		After:       cleanFlowSteps(flow.After),
	}
	if len(cleaned.Before) == 0 {
		cleaned.BeforeTitle = ""
		cleaned.Before = nil
	}
	if len(cleaned.After) == 0 {
		cleaned.AfterTitle = ""
		cleaned.After = nil
	}
	if len(cleaned.Before) == 0 && len(cleaned.After) == 0 {
		return nil
	}
	return cleaned
}

func cleanFlowSteps(steps []FlowStep) []FlowStep {
	var out []FlowStep
	for _, step := range steps {
		step.Label = strings.TrimSpace(step.Label)
		step.Detail = strings.TrimSpace(step.Detail)
		step.StopID = strings.TrimSpace(step.StopID)
		switch strings.ToLower(strings.TrimSpace(step.Kind)) {
		case "normal", "issue", "fix":
			step.Kind = strings.ToLower(strings.TrimSpace(step.Kind))
		default:
			step.Kind = ""
		}
		if step.Label == "" && step.Detail == "" {
			continue
		}
		out = append(out, step)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// Invalid references keep their explanation but cannot open a misleading diff.
func validateStory(theme *ThemeView) []string {
	var warnings []string
	withPatch := map[string]bool{}
	for _, f := range theme.Files {
		withPatch[f.Path] = strings.HasPrefix(f.Diff, "@@ ") || strings.Contains(f.Diff, "\n@@ ")
	}
	stops := map[string]string{}
	for _, stop := range theme.TourStops {
		if stop.ID == "" {
			continue
		}
		if _, exists := stops[stop.ID]; exists {
			stops[stop.ID] = ""
			warnings = append(warnings, fmt.Sprintf("theme %q has duplicate tour stop id %q", theme.Title, stop.ID))
			continue
		}
		stops[stop.ID] = stop.File
	}
	resolve := func(id, kind, label string) string {
		id = strings.TrimSpace(id)
		if id == "" {
			return ""
		}
		path, ok := stops[id]
		switch {
		case !ok:
			warnings = append(warnings, fmt.Sprintf("theme %q %s %q references unknown stop_id %q", theme.Title, kind, label, id))
		case path == "":
			// Duplicate ID already reported above.
		case !withPatch[path]:
			warnings = append(warnings, fmt.Sprintf("theme %q %s %q has no theme diff for %q", theme.Title, kind, label, path))
		default:
			return id
		}
		return ""
	}
	if flow := theme.CausalFlow; flow != nil {
		for _, steps := range [][]FlowStep{flow.Before, flow.After} {
			for i, step := range steps {
				steps[i].StopID = resolve(step.StopID, "step", step.Label)
			}
		}
	}
	decisions := theme.Decisions[:0]
	for i, d := range theme.Decisions {
		d.Choice, d.Reason, d.Tradeoff = strings.TrimSpace(d.Choice), strings.TrimSpace(d.Reason), strings.TrimSpace(d.Tradeoff)
		if d.Choice == "" || d.Reason == "" {
			warnings = append(warnings, fmt.Sprintf("theme %q decision %d requires choice and reason", theme.Title, i+1))
			continue
		}
		d.StopID = resolve(d.StopID, "decision", d.Choice)
		decisions = append(decisions, d)
	}
	theme.Decisions = decisions
	examples := theme.Examples[:0]
	for i, e := range theme.Examples {
		e.Input, e.Before, e.After = strings.TrimSpace(e.Input), strings.TrimSpace(e.Before), strings.TrimSpace(e.After)
		if e.Input == "" || e.After == "" {
			warnings = append(warnings, fmt.Sprintf("theme %q example %d requires input and after", theme.Title, i+1))
			continue
		}
		e.StopID = resolve(e.StopID, "example", e.Input)
		examples = append(examples, e)
	}
	theme.Examples = examples
	return warnings
}

// A command can appear in a guide, a turn and its flattened session log.
// Keep repeated executions within each source while merging overlapping copies.
func mergeChecks(groups ...[]sessions.Check) []sessions.Check {
	var out []sessions.Check
	seen := map[sessions.Check]int{}
	for _, group := range groups {
		counts := map[sessions.Check]int{}
		for _, check := range group {
			counts[check]++
			if counts[check] > seen[check] {
				out = append(out, check)
				seen[check] = counts[check]
			}
		}
	}
	return out
}

func hydrate(paths []string, matched *analyzer.ThemeDossier, net map[string]gitdiff.File) []FileView {
	var out []FileView
	seen := map[string]bool{}
	for _, p := range paths {
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		f, ok := lookup(matched, net, p)
		if !ok {
			continue
		}
		out = append(out, toView(f))
	}
	if out == nil {
		out = []FileView{}
	}
	return out
}

func lookup(matched *analyzer.ThemeDossier, net map[string]gitdiff.File, path string) (gitdiff.File, bool) {
	if matched != nil {
		if f, ok := matched.SharedFiles[path]; ok {
			if base, exists := net[path]; exists {
				if f.Layer == "" {
					f.Layer = base.Layer
				}
				if f.Status == "" {
					f.Status = base.Status
				}
				f.Binary = f.Binary || base.Binary
			}
			return f, true
		}
	}
	f, ok := net[path]
	return f, ok
}

func fileViews(files []gitdiff.File) []FileView {
	out := make([]FileView, 0, len(files))
	for _, f := range files {
		out = append(out, toView(f))
	}
	return out
}

func toView(f gitdiff.File) FileView {
	if f.Layer == "" {
		f.Layer = analyzer.Layer(f.Path)
	}
	api, schema := analyzer.FileSurfaces(f)
	view := FileView{
		Path: f.Path, Status: f.Status, Layer: f.Layer,
		Added: f.Added, Deleted: f.Deleted, Diff: f.Diff,
		API: api, Schema: schema,
	}
	for _, s := range f.Symbols {
		view.Symbols = append(view.Symbols, SymbolView{Name: s.Name, Change: s.Change})
	}
	return view
}

func surfacesFrom(files []FileView) (api, schema []analyzer.Surface) {
	for _, f := range files {
		api = append(api, f.API...)
		schema = append(schema, f.Schema...)
	}
	return api, schema
}

func asGitFiles(files []FileView) []gitdiff.File {
	out := make([]gitdiff.File, 0, len(files))
	for _, f := range files {
		g := gitdiff.File{Path: f.Path, Status: f.Status, Layer: f.Layer, Added: f.Added, Deleted: f.Deleted, Diff: f.Diff}
		for _, s := range f.Symbols {
			g.Symbols = append(g.Symbols, gitdiff.Symbol{Name: s.Name, Change: s.Change})
		}
		out = append(out, g)
	}
	return out
}

func commitViews(commits []gitdiff.Commit) []CommitView {
	out := make([]CommitView, 0, len(commits))
	for _, c := range commits {
		out = append(out, CommitView{Hash: c.Hash, Subject: c.Subject, Author: c.Author, Date: c.Date, Files: c.Files})
	}
	return out
}

func filterCommits(commits []gitdiff.Commit, wants []string) []gitdiff.Commit {
	var out []gitdiff.Commit
	for _, c := range commits {
		for _, want := range wants {
			if commitMatch(c.Hash, want) {
				out = append(out, c)
				break
			}
		}
	}
	return out
}

func commitsTouching(commits []gitdiff.Commit, paths []string) []gitdiff.Commit {
	if len(paths) == 0 {
		return nil
	}
	var out []gitdiff.Commit
	for _, c := range commits {
		for _, p := range paths {
			if contains(c.Files, p) {
				out = append(out, c)
				break
			}
		}
	}
	return out
}

func commitMatch(hash, want string) bool {
	want = strings.TrimSpace(want)
	if want == "" {
		return false
	}
	return strings.HasPrefix(hash, want)
}

func matchTheme(g GuideTheme, themes []analyzer.ThemeDossier) (matched *analyzer.ThemeDossier, tied bool) {
	bestI, best, bestOverlap := -1, 0, 0
	paths := append([]string{}, g.Files...)
	if len(paths) == 0 {
		for _, stop := range g.TourStops {
			paths = appendUnique(paths, stop.File)
		}
	}
	for i, t := range themes {
		score := 0
		if len(g.Commits) > 0 {
			// A guide spanning multiple dossiers must use the range diff.
			if !containsCommits(t.Commits, g.Commits) {
				continue
			}
			score++
		}
		if g.Key != "" && (strings.EqualFold(g.Key, t.Key) || strings.EqualFold(g.Key, t.Title) || strings.EqualFold(g.Key, t.ID)) {
			score += 6
		}
		if g.Title != "" && (strings.EqualFold(g.Title, t.Title) || strings.EqualFold(g.Title, t.Key)) {
			score += 4
		}
		for _, id := range t.TicketIDs {
			if strings.EqualFold(id, g.Key) || strings.EqualFold(id, g.Title) {
				score += 6
			}
		}
		overlap := 0
		for _, p := range paths {
			if contains(t.Files, p) {
				overlap++
			}
		}
		// Prefer an explicit identity to any number of overlapping files.
		if score > best || score == best && overlap > bestOverlap {
			best, bestOverlap, bestI = score, overlap, i
		} else if score == best && overlap == bestOverlap {
			// Never borrow a tied dossier's partial diff, turns or checks.
			bestI = -1
		}
	}
	if bestI < 0 {
		return nil, best > 0 || bestOverlap > 0
	}
	return &themes[bestI], false
}

func containsCommits(commits []gitdiff.Commit, wants []string) bool {
	for _, want := range wants {
		if !slices.ContainsFunc(commits, func(c gitdiff.Commit) bool { return commitMatch(c.Hash, want) }) {
			return false
		}
	}
	return true
}

func sameSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	seen := map[string]int{}
	for _, x := range a {
		seen[x]++
	}
	for _, x := range b {
		seen[x]--
		if seen[x] < 0 {
			return false
		}
	}
	return true
}

func appendUnique(xs []string, s string) []string {
	if s == "" || contains(xs, s) {
		return xs
	}
	return append(xs, s)
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

// repoName is the checkout name a reader would recognize.
// A linked worktree folder often repeats the branch plus a random suffix, so
// use the main worktree directory (parent of --git-common-dir) instead.
// A normal checkout, a missing path, or a failed git lookup keeps the
// directory base name, which is the historical behavior.
func repoName(root string) string {
	fallback := directoryBase(root)
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return fallback
	}
	top, gitDir, common, ok := gitCheckoutPaths(root)
	if !ok || !samePath(top, root) || samePath(gitDir, common) {
		return fallback
	}
	if name := linkedRepoName(common); name != "" {
		return name
	}
	return fallback
}

func directoryBase(root string) string {
	name := filepath.Base(root)
	if name == "." || name == "" || name == string(filepath.Separator) {
		return "repository"
	}
	return name
}

func linkedRepoName(common string) string {
	common = filepath.Clean(common)
	var name string
	if filepath.Base(common) == ".git" {
		name = filepath.Base(filepath.Dir(common))
	} else {
		name = strings.TrimSuffix(filepath.Base(common), ".git")
	}
	if name == "." || name == "" || name == string(filepath.Separator) || name == ".git" {
		return ""
	}
	return name
}

func gitCheckoutPaths(root string) (top, gitDir, common string, ok bool) {
	lines, err := gitRevParse(root, "--path-format=absolute", "--show-toplevel", "--git-dir", "--git-common-dir")
	if err != nil {
		lines, err = gitRevParse(root, "--show-toplevel", "--git-dir", "--git-common-dir")
		if err != nil || len(lines) < 3 {
			return "", "", "", false
		}
		for i := 1; i < 3; i++ {
			if !filepath.IsAbs(lines[i]) {
				lines[i] = filepath.Join(root, lines[i])
			}
		}
	}
	if len(lines) < 3 || lines[0] == "" || lines[1] == "" || lines[2] == "" {
		return "", "", "", false
	}
	return filepath.Clean(lines[0]), filepath.Clean(lines[1]), filepath.Clean(lines[2]), true
}

func gitRevParse(root string, args ...string) ([]string, error) {
	cmd := exec.Command("git", append([]string{"-C", root, "rev-parse"}, args...)...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	text := strings.TrimSpace(string(out))
	if text == "" {
		return nil, fmt.Errorf("git rev-parse returned no path")
	}
	return strings.Split(text, "\n"), nil
}

func samePath(a, b string) bool {
	return canonPath(a) == canonPath(b)
}

func canonPath(p string) string {
	p = filepath.Clean(p)
	if resolved, err := filepath.EvalSymlinks(p); err == nil {
		return filepath.Clean(resolved)
	}
	return p
}

func normalizeLang(lang string, guide *GuideInput) string {
	if lang == "" && guide != nil {
		lang = guide.Language
	}
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "zh", "zh-cn", "cn":
		return "zh"
	default:
		return "en"
	}
}

func generatedAt(t time.Time) string {
	if t.IsZero() {
		t = time.Now().UTC()
	}
	return t.UTC().Format(time.RFC3339)
}
