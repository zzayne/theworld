// Package analyzer arranges repository changes into developer walkthroughs.
package analyzer

import (
	"fmt"
	"path"
	"sort"
	"strings"

	"github.com/zzayne/theworld/internal/gitdiff"
)

type Impact struct {
	Layer       string   `json:"layer"`
	Files       int      `json:"files"`
	Added       int      `json:"added"`
	Deleted     int      `json:"deleted"`
	Symbols     []string `json:"symbols,omitempty"`
	MoreSymbols []string `json:"more_symbols,omitempty"`
}
type Surface struct {
	File        string `json:"file"`
	Change      string `json:"change"`
	Declaration string `json:"declaration"`
}
type Report struct {
	Themes                    []ThemeDossier
	APIChanges, SchemaChanges []Surface
	gitdiff.Snapshot
	Added, Deleted int
	Matrix         []Impact
}

var layers = []string{"api-route", "db-migration", "backend-logic", "auth-security", "frontend-ui", "config-infra", "test", "docs", "other"}

func has(s string, ss ...string) bool {
	for _, x := range ss {
		if strings.Contains(s, x) {
			return true
		}
	}
	return false
}
func Layer(p string) string {
	p = "/" + strings.ToLower(p)
	switch {
	case has(p, "/tests/", "/test/", "/uitests/", "/__tests__/", "_test.", "/test_", ".test.", ".spec.", "tests.swift"):
		return "test"
	case has(p, "/docs/") || path.Ext(p) == ".md":
		return "docs"
	case has(p, "migration", ".sql"):
		return "db-migration"
	case has(p, "auth", "permission", "security", "/acl", "/rbac"):
		return "auth-security"
	case has(p, "/api/", "/routes/", "/handlers/", "routes.", "router."):
		return "api-route"
	case has(p, "docker", "/.github/", "/infra/", ".yaml", ".yml", ".toml", "package.json", "go.mod", ".tf", "config", "/.env"):
		return "config-infra"
	case has(p, "/frontend/", "/ui/assets/", "/components/", "/views/", ".tsx", ".jsx", ".vue", ".css", ".scss", ".html", ".svelte"):
		return "frontend-ui"
	case strings.Contains("|.go|.ts|.js|.py|.rs|.swift|.java|.rb|.mts|.mjs|.cjs|", "|"+path.Ext(p)+"|"):
		return "backend-logic"
	}
	return "other"
}

func Analyze(s gitdiff.Snapshot) Report {
	r := assess(s)
	r.Themes = buildThemes(r)
	return r
}
func assess(s gitdiff.Snapshot) Report {
	r := Report{Snapshot: s}
	r.Files = append([]gitdiff.File{}, s.Files...)
	rank := map[string]int{}
	for i, l := range layers {
		rank[l] = i
	}
	sort.Slice(r.Files, func(i, j int) bool {
		a, b := r.Files[i].Path, r.Files[j].Path
		if Layer(a) == Layer(b) {
			return a < b
		}
		return rank[Layer(a)] < rank[Layer(b)]
	})
	impacts := map[string]*Impact{}
	for i, f := range r.Files {
		p := f.Path
		l := Layer(p)
		r.Files[i].Layer = l
		v := impacts[l]
		if v == nil {
			v = &Impact{Layer: l}
			impacts[l] = v
		}
		v.Files++
		v.Added += f.Added
		v.Deleted += f.Deleted
		for _, s := range f.Symbols {
			v.Symbols = unique(v.Symbols, s.Name)
		}
		r.Added += f.Added
		r.Deleted += f.Deleted
		if l != "test" && l != "docs" {
			surfaces(&r, f)
		}
	}
	for _, layer := range layers {
		if v := impacts[layer]; v != nil {
			r.Matrix = append(r.Matrix, *v)
		}
	}
	return r
}

func changeLabel(change, name string) string {
	switch change {
	case "added":
		return "+ " + name
	case "removed":
		return "− " + name
	case "modified":
		return "~ " + name
	}
	return name
}

// SummarizeOutputs describes the selected Git files, including theme-specific
// versions of shared paths. Only observed declarations appear in the summary.
func SummarizeOutputs(files []gitdiff.File, api, schema []Surface, lang string) []string {
	if len(files) == 0 {
		return nil
	}
	count := fmt.Sprintf("%d files changed", len(files))
	symbolsLabel := "Changed symbols"
	if len(files) == 1 {
		count = "1 file changed"
	}
	if lang == "zh" {
		count = fmt.Sprintf("%d 个文件有改动", len(files))
		symbolsLabel = "变更符号"
	}
	out := []string{count}
	for _, group := range []struct {
		label string
		items []Surface
	}{{"API", api}, {"SQL", schema}} {
		var items []string
		for _, item := range group.items {
			items = unique(items, changeLabel(item.Change, item.Declaration))
			if len(items) == 3 {
				break
			}
		}
		if len(items) > 0 {
			out = append(out, group.label+" · "+strings.Join(items, ", "))
		}
	}
	var names []string
	for _, file := range files {
		for _, symbol := range file.Symbols {
			if symbol.Name != "" && (symbol.Change == "added" || symbol.Change == "modified") {
				names = unique(names, changeLabel(symbol.Change, symbol.Name))
				if len(names) == 4 {
					break
				}
			}
		}
		if len(names) == 4 {
			break
		}
	}
	if len(names) > 0 {
		out = append(out, symbolsLabel+" · "+strings.Join(names, ", "))
	}
	return out
}

func (r Report) Markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# AI Change Walkthrough\n\n%s · %d commits · %d files (+%d / -%d)\n", r.Range, len(r.Commits), len(r.Files), r.Added, r.Deleted)
	for _, t := range r.Themes {
		fmt.Fprintf(&b, "\n## %s\n\n%s · %d files (+%d / -%d)\n", t.Title, t.Key, len(t.Files), t.Added, t.Deleted)
		b.WriteString("\n### 01 · Why this changed\n\n")
		if t.Requirement.Text != "" {
			fmt.Fprintf(&b, "%s (%s)\n", t.Requirement.Text, t.Requirement.Source)
		} else {
			b.WriteString("Original input unavailable.\n")
		}
		if len(t.Tickets) > 0 || len(t.TicketIDs) > 0 {
			b.WriteString("\n#### Ticket context\n")
		}
		if len(t.Tickets) > 0 {
			for _, tk := range t.Tickets {
				fmt.Fprintf(&b, "\n- **%s**", tk.ID)
				if tk.Title != "" {
					fmt.Fprintf(&b, " · %s", tk.Title)
				}
				var meta []string
				if tk.Status != "" {
					meta = append(meta, tk.Status)
				}
				if tk.Priority != "" {
					meta = append(meta, tk.Priority)
				}
				if tk.Assignee != "" {
					meta = append(meta, tk.Assignee)
				}
				if len(meta) > 0 {
					fmt.Fprintf(&b, " (%s)", strings.Join(meta, " · "))
				}
				if tk.URL != "" {
					fmt.Fprintf(&b, " — %s", tk.URL)
				}
				b.WriteByte('\n')
				if tk.Summary != "" {
					fmt.Fprintf(&b, "  %s\n", tk.Summary)
				}
			}
		} else {
			for _, id := range t.TicketIDs {
				fmt.Fprintf(&b, "\n- **%s**\n", id)
			}
		}
		b.WriteString("\n### 02 · AI's core thinking\n\n")
		if t.Approach.Summary == "" {
			b.WriteString("No design rationale was recorded for this range.\n")
		} else {
			fmt.Fprintf(&b, "%s (%s)\n", t.Approach.Summary, t.Approach.Source)
		}
		for _, point := range t.Approach.Highlights {
			fmt.Fprintf(&b, "- %s\n", point)
		}
		b.WriteString("\n#### Guided code tour\n\n")
		for i, stop := range t.TourStops {
			fmt.Fprintf(&b, "%d. **%s** · %s · `%s`", i+1, stop.Title, stop.Role, stop.File)
			if stop.Symbol != "" {
				fmt.Fprintf(&b, " · `%s`", stop.Symbol)
			}
			fmt.Fprintf(&b, "\n   %s\n", stop.Description())
		}
		for _, group := range []struct {
			label   string
			changes []Surface
		}{{"API", t.APIChanges}, {"SQL", t.SchemaChanges}} {
			for _, change := range group.changes {
				fmt.Fprintf(&b, "\n- %s · %s · `%s` · %s\n", group.label, change.Change, change.Declaration, change.File)
			}
		}
		if len(t.Turns) > 0 {
			b.WriteString("\n#### AI turn timeline\n")
		}
		for _, turn := range t.Turns {
			fmt.Fprintf(&b, "\n##### %s · %s · %s\n\n%s\n\n%s\n", turn.Agent, turn.TurnID, turn.Timestamp, turn.Prompt, turn.Summary)
			for _, point := range turn.SummaryBullets {
				fmt.Fprintf(&b, "- %s\n", point)
			}
			if len(turn.Files) > 0 {
				fmt.Fprintf(&b, "\nFiles · %s\n", strings.Join(turn.Files, ", "))
			}
		}
		b.WriteString("\n### 03 · Outputs & reliability\n\n")
		for _, output := range t.Outputs {
			fmt.Fprintf(&b, "- %s\n", output)
		}
		if len(t.TestFiles) > 0 {
			b.WriteString("\n#### Changed test files\n\n")
			for _, file := range t.TestFiles {
				fmt.Fprintf(&b, "- `%s`\n", file)
			}
		}
		if len(t.RunLogs) > 0 {
			b.WriteString("\n#### Recorded commands\n\n")
		} else if len(t.TestFiles) > 0 {
			b.WriteString("\nNo command result was recorded.\n")
		} else {
			b.WriteString("\nNo test changes or command results were recorded for this range.\n")
		}
		for _, run := range t.RunLogs {
			fmt.Fprintf(&b, "- `%s` · %s", run.Command, run.Status)
			if run.DurationMS > 0 {
				fmt.Fprintf(&b, " · %d ms", run.DurationMS)
			}
			if run.Timestamp != "" {
				fmt.Fprintf(&b, " · %s", run.Timestamp)
			}
			if run.Output != "" {
				fmt.Fprintf(&b, " — %s", run.Output)
			}
			b.WriteByte('\n')
		}
		if len(t.Commits) > 0 {
			b.WriteString("\n#### Git commits\n\n")
		}
		for _, c := range t.Commits {
			fmt.Fprintf(&b, "- %.12s · %s · %s\n", c.Hash, c.Subject, c.Author)
		}
	}
	b.WriteString("\n## Full file index\n\n")
	for i, f := range r.Files {
		fmt.Fprintf(&b, "%d. `%s` · %s", i+1, f.Path, f.Layer)
		for _, sym := range f.Symbols[:min(8, len(f.Symbols))] {
			fmt.Fprintf(&b, " · %s %s", sym.Change, sym.Name)
		}
		b.WriteByte('\n')
	}
	return b.String()
}
