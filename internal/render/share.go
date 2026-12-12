package render

import (
	"fmt"
	"strings"

	"github.com/zzayne/theworld/internal/analyzer"
	"github.com/zzayne/theworld/internal/gitdiff"
)

// BuildShared constructs a separate export from explicitly authored fields and
// stop files. A full Document can contain range-wide patches, commits, tickets
// and session evidence even when the viewer has those sections collapsed.
func BuildShared(report analyzer.Report, guide *GuideInput, meta Meta) Document {
	doc := Document{
		Shared: true, Language: normalizeLang(meta.Language, guide), GeneratedAt: generatedAt(meta.GeneratedAt),
		Files: []FileView{}, Themes: []ThemeView{}, Unassigned: []string{},
	}
	if guide == nil || len(guide.Themes) == 0 {
		doc.Warnings = append(doc.Warnings, "--share requires a guide with explicit themes and tour_stops")
		return doc
	}
	doc.Title, doc.Summary = guide.Title, guide.Summary
	net := make(map[string]gitdiff.File, len(report.Files))
	for _, f := range report.Files {
		net[f.Path] = f
	}
	sharedPaths := map[string]bool{}
	for _, theme := range report.Themes {
		for path := range theme.SharedFiles {
			sharedPaths[path] = true
		}
	}
	for i, g := range guide.Themes {
		if len(g.TourStops) == 0 {
			doc.Warnings = append(doc.Warnings, fmt.Sprintf("theme %d requires explicit tour_stops for --share", i+1))
			continue
		}
		matched, tied := matchTheme(g, report.Themes)
		if tied {
			doc.Warnings = append(doc.Warnings, fmt.Sprintf("theme %q matches multiple themes. Specify key or commits before sharing", g.Title))
			continue
		}
		doc.Warnings = append(doc.Warnings, validateReferences(g, matched, report.Commits, net)...)
		selected := map[string]gitdiff.File{}
		stops := make([]analyzer.TourStop, 0, len(g.TourStops))
		for _, stop := range g.TourStops {
			if sharedPaths[stop.File] && (matched == nil || matched.SharedFiles[stop.File].Path == "") {
				doc.Warnings = append(doc.Warnings, fmt.Sprintf("theme %q cannot isolate the patch for %q. Select one theme with key or commits", g.Title, stop.File))
				continue
			}
			f, ok := lookup(matched, net, stop.File)
			if !ok {
				continue // validateReferences reported this file.
			}
			selected[f.Path] = f
			stops = append(stops, analyzer.TourStop{
				ID: stop.ID, Title: stop.Title, Role: stop.Role, File: stop.File,
				Symbol: stop.Symbol, Summary: stop.Description(),
			})
		}
		// Do not pass a matched dossier to buildTheme. It would fill missing
		// narrative from private prompts and attach history and raw checks.
		curated := GuideTheme{
			Title: g.Title, Why: firstText(g.Why, g.Input, g.Requirement),
			PlainIdea: g.PlainIdea, CoreIdea: firstText(g.CoreIdea, g.Approach),
			CausalFlow: g.CausalFlow, Decisions: g.Decisions, Examples: g.Examples,
			ApproachBullets: g.ApproachBullets, TourStops: stops, Outputs: g.Outputs,
		}
		if r := g.Reliability; r != nil {
			curated.Reliability = &ReliabilityInfo{Summary: r.Summary, Caveats: r.Caveats}
		}
		view := buildTheme(curated, nil, analyzer.Report{}, selected)
		if r := g.Reliability; r != nil && len(r.Checks) > 0 {
			// Keep failures and unknown results visible even when the author
			// supplied a summary. Never include commands or their output.
			en, zh := evidenceSummary(view.TestFiles, r.Checks)
			view.Reliability.Summary = strings.TrimSpace(r.Summary + "\n" + en)
			view.ReliabilitySummaryZH = strings.TrimSpace(r.Summary + "\n" + zh)
		}
		doc.Warnings = append(doc.Warnings, validateStory(&view)...)
		doc.Themes = append(doc.Themes, view)
	}
	return doc
}
