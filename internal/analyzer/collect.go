package analyzer

import (
	"fmt"
	"path/filepath"

	"github.com/zzayne/theworld/internal/gitdiff"
	"github.com/zzayne/theworld/internal/sessions"
)

// CollectOptions controls how much evidence collect emits.
type CollectOptions struct {
	WithDiff bool
	File     string
}

// CollectScope is the Git selection that produced a payload.
type CollectScope struct {
	Since   string `json:"since,omitempty"`
	Until   string `json:"until,omitempty"`
	Author  string `json:"author,omitempty"`
	Base    string `json:"base,omitempty"`
	Head    string `json:"head,omitempty"`
	Commit  string `json:"commit,omitempty"`
	Staged  bool   `json:"staged,omitempty"`
	Commits int    `json:"commits,omitempty"`
}

// CollectFile is one changed path without requiring the agent to read a full patch.
type CollectFile struct {
	Path          string           `json:"path"`
	Status        string           `json:"status,omitempty"`
	Layer         string           `json:"layer,omitempty"`
	Added         int              `json:"added"`
	Deleted       int              `json:"deleted"`
	Symbols       []gitdiff.Symbol `json:"symbols,omitempty"`
	Diff          string           `json:"diff,omitempty"`
	APIChanges    []Surface        `json:"api_changes,omitempty"`
	SchemaChanges []Surface        `json:"schema_changes,omitempty"`
}

// CollectCommit is a compact commit row.
type CollectCommit struct {
	Hash    string   `json:"hash"`
	Subject string   `json:"subject"`
	Author  string   `json:"author,omitempty"`
	Date    string   `json:"date,omitempty"`
	Body    string   `json:"body,omitempty"`
	Files   []string `json:"files,omitempty"`
}

// CollectTheme is the offline theme skeleton an agent narrates from.
type CollectTheme struct {
	Key             string           `json:"key"`
	Title           string           `json:"title"`
	TicketIDs       []string         `json:"ticket_ids"`
	Why             string           `json:"why,omitempty"`
	WhySource       string           `json:"why_source,omitempty"`
	CoreIdea        string           `json:"core_idea,omitempty"`
	IdeaSource      string           `json:"idea_source,omitempty"`
	Outputs         []string         `json:"outputs,omitempty"`
	TestFiles       []string         `json:"test_files,omitempty"`
	Files           []string         `json:"files"`
	Added           int              `json:"added"`
	Deleted         int              `json:"deleted"`
	Layers          []Impact         `json:"layers,omitempty"`
	APIChanges      []Surface        `json:"api_changes,omitempty"`
	SchemaChanges   []Surface        `json:"schema_changes,omitempty"`
	TourStops       []TourStop       `json:"tour_stops,omitempty"`
	Turns           []TurnRef        `json:"turns,omitempty"`
	RunLogs         []sessions.Check `json:"run_logs,omitempty"`
	Input           string           `json:"input,omitempty"`
	Approach        string           `json:"approach,omitempty"`
	ApproachBullets []string         `json:"approach_bullets,omitempty"`
}

// CollectPayload is the default JSON document for `theworld collect`.
type CollectPayload struct {
	Repo          string          `json:"repo"`
	Root          string          `json:"root"`
	Range         string          `json:"range"`
	Scope         CollectScope    `json:"scope"`
	SnapshotID    string          `json:"snapshot_id,omitempty"`
	Added         int             `json:"added"`
	Deleted       int             `json:"deleted"`
	Files         []CollectFile   `json:"files"`
	Commits       []CollectCommit `json:"commits"`
	TicketIDs     []string        `json:"ticket_ids"`
	APIChanges    []Surface       `json:"api_changes,omitempty"`
	SchemaChanges []Surface       `json:"schema_changes,omitempty"`
	Themes        []CollectTheme  `json:"themes"`
}

// FileSurfaces extracts API and SQL declarations from one unified diff.
func FileSurfaces(f gitdiff.File) (api, schema []Surface) {
	return surfacesOf(f)
}

func surfacesOf(f gitdiff.File) (api, schema []Surface) {
	if f.Layer == "test" || f.Layer == "docs" {
		return nil, nil
	}
	var r Report
	surfaces(&r, f)
	return r.APIChanges, r.SchemaChanges
}

// Collect builds a compact snapshot. Diff text is included only with WithDiff or File.
func Collect(r Report, o CollectOptions) (CollectPayload, error) {
	p := CollectPayload{
		Repo:    filepath.Base(r.Root),
		Root:    r.Root,
		Range:   r.Range,
		Scope:   scopeOf(r.Options),
		Added:   r.Added,
		Deleted: r.Deleted,
		Files:   []CollectFile{},
		Commits: []CollectCommit{},
		Themes:  []CollectTheme{},
	}
	if o.File == "" {
		p.SnapshotID = r.SnapshotID
	}
	if p.Repo == "." || p.Repo == "" || p.Repo == string(filepath.Separator) {
		p.Repo = "repo"
	}
	includeDiff := o.WithDiff || o.File != ""
	for _, f := range r.Files {
		if o.File != "" && f.Path != o.File {
			continue
		}
		api, schema := surfacesOf(f)
		item := CollectFile{
			Path: f.Path, Status: f.Status, Layer: f.Layer,
			Added: f.Added, Deleted: f.Deleted, Symbols: f.Symbols,
			APIChanges: api, SchemaChanges: schema,
		}
		if includeDiff {
			item.Diff = f.Diff
		}
		p.Files = append(p.Files, item)
		p.APIChanges = append(p.APIChanges, api...)
		p.SchemaChanges = append(p.SchemaChanges, schema...)
	}
	if o.File != "" && len(p.Files) == 0 {
		return CollectPayload{}, fmt.Errorf("file %q is not in this change set", o.File)
	}
	seenTickets := map[string]bool{}
	for _, t := range r.Themes {
		if o.File != "" && !contains(t.Files, o.File) {
			continue
		}
		files := append([]string(nil), t.Files...)
		if o.File != "" {
			files = []string{o.File}
		}
		theme := CollectTheme{
			Key: t.Key, Title: t.Title, TicketIDs: nonNil(t.TicketIDs), Files: nonNil(files),
			Added: t.Added, Deleted: t.Deleted, Layers: t.Layers,
			APIChanges: t.APIChanges, SchemaChanges: t.SchemaChanges,
			TourStops: t.TourStops, Turns: t.Turns, RunLogs: t.RunLogs,
			Why: t.Requirement.Text, CoreIdea: t.Approach.Summary, Outputs: t.Outputs, TestFiles: t.TestFiles,
			Input: t.Requirement.Text, Approach: t.Approach.Summary, ApproachBullets: t.Approach.Highlights,
		}
		if theme.Why != "" {
			theme.WhySource = t.Requirement.Provenance
		}
		if theme.CoreIdea != "" {
			theme.IdeaSource = t.Approach.Provenance
		}
		if o.File != "" {
			theme.TourStops = filterStops(theme.TourStops, o.File)
			f := p.Files[0]
			file := gitdiff.File{Path: f.Path, Layer: f.Layer, Added: f.Added, Deleted: f.Deleted, Symbols: f.Symbols, Diff: f.Diff}
			if shared, ok := t.SharedFiles[o.File]; ok {
				file = shared
			}
			theme.APIChanges, theme.SchemaChanges = FileSurfaces(file)
			if len(t.Files) > 1 {
				theme.Layers = assess(gitdiff.Snapshot{Files: []gitdiff.File{file}}).Matrix
				splitLayerSymbols(theme.Layers)
			}
			theme.Added, theme.Deleted = file.Added, file.Deleted
			theme.Outputs = SummarizeOutputs([]gitdiff.File{file}, theme.APIChanges, theme.SchemaChanges, "en")
			theme.TestFiles = nil
			if file.Layer == "test" {
				theme.TestFiles = []string{file.Path}
			}
		}
		p.Themes = append(p.Themes, theme)
		for _, id := range theme.TicketIDs {
			if !seenTickets[id] {
				seenTickets[id] = true
				p.TicketIDs = append(p.TicketIDs, id)
			}
		}
	}
	for _, c := range r.Commits {
		if o.File != "" && !contains(c.Files, o.File) {
			continue
		}
		files := c.Files
		if o.File != "" {
			files = []string{o.File}
		}
		p.Commits = append(p.Commits, CollectCommit{
			Hash: c.Hash, Subject: c.Subject, Author: c.Author, Date: c.Date, Body: c.Body, Files: files,
		})
	}
	if p.TicketIDs == nil {
		p.TicketIDs = []string{}
	}
	if o.File != "" {
		p.Added, p.Deleted = 0, 0
		for _, f := range p.Files {
			p.Added += f.Added
			p.Deleted += f.Deleted
		}
	}
	return p, nil
}

func scopeOf(o gitdiff.Options) CollectScope {
	return CollectScope{
		Since: o.Since, Until: o.Until, Author: o.Author,
		Base: o.Base, Head: o.Head, Commit: o.Commit,
		Staged: o.Staged, Commits: o.Commits,
	}
}

func nonNil(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

func filterStops(stops []TourStop, file string) []TourStop {
	var out []TourStop
	for _, s := range stops {
		if s.File == file {
			out = append(out, s)
		}
	}
	return out
}
