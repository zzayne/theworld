package analyzer

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/zzayne/theworld/internal/dossier"
	"github.com/zzayne/theworld/internal/extmcp"
	"github.com/zzayne/theworld/internal/gitdiff"
	"github.com/zzayne/theworld/internal/sessions"
	"github.com/zzayne/theworld/internal/tickets"
)

type Requirement struct{ Text, Source, Provenance string }
type Approach struct {
	Summary, Source, Provenance string
	Highlights                  []string
}
type TurnRef struct {
	Agent          string           `json:"agent"`
	SessionID      string           `json:"session_id"`
	TurnID         string           `json:"turn_id,omitempty"`
	Timestamp      string           `json:"timestamp,omitempty"`
	Branch         string           `json:"branch,omitempty"`
	Prompt         string           `json:"prompt,omitempty"`
	Summary        string           `json:"summary,omitempty"`
	SummaryBullets []string         `json:"summary_bullets,omitempty"`
	Files          []string         `json:"files,omitempty"`
	Commits        []string         `json:"commits,omitempty"`
	Checks         []sessions.Check `json:"checks,omitempty"`
}
type ThemeDossier struct {
	ID, Key, Title, RecordedBy, RecordKey string
	UpdatedAt                             string
	TicketIDs, Files                      []string
	Commits                               []gitdiff.Commit
	Added, Deleted                        int
	Layers                                []Impact
	APIChanges, SchemaChanges             []Surface
	Requirement                           Requirement
	Approach                              Approach

	// SharedFiles holds the theme-specific diff when several themes touch the same path.
	SharedFiles map[string]gitdiff.File `json:"shared_files,omitempty"`
	TourStops   []dossier.TourStop
	Turns       []TurnRef         `json:"turns,omitempty"`
	RunLogs     []sessions.Check  `json:"run_logs,omitempty"`
	Tickets     []tickets.Context `json:"tickets,omitempty"`
}

var ticket = regexp.MustCompile(`\b[A-Z]{2,10}-\d+\b`)
var pr = regexp.MustCompile(`#\d+\b`)
var scope = regexp.MustCompile(`(?m)^\w+\(([^()\n]+)\)!?:\s*`)
var motivation = regexp.MustCompile(`(?im)^(?:#{1,6}[ \t]+)?(?:original requirement|requirements?|motivation|why|原始需求|需求)(?:[ \t]*[:：][ \t]*|[ \t]*\n)([^\n]+)`)
var metadata = regexp.MustCompile(`(?i)^(?:[\w-]+-by:|co-authored-by:|test(?:ing| plan)?[: ]|verification[: ]|#{1,6}\s|[-*] \[|验收|修改思路)`)

func commitRequirement(c gitdiff.Commit) (string, int) {
	if m := motivation.FindStringSubmatch(c.Body); m != nil {
		return strings.TrimSpace(m[1]), 3
	}
	body := strings.TrimSpace(c.Body)
	if body != "" {
		paragraph, _, _ := strings.Cut(body, "\n\n")
		if !metadata.MatchString(paragraph) {
			return paragraph, 2
		}
	}
	subject := strings.TrimSpace(scope.ReplaceAllString(c.Subject, ""))
	if !strings.HasPrefix(subject, "Merge ") && (len(strings.Fields(subject)) >= 3 || len([]rune(subject)) >= 8 && len([]rune(subject)) < len(subject)) {
		return subject, 1
	}
	return "", 0
}

func unique(xs []string, s string) []string {
	if s != "" && !slices.Contains(xs, s) {
		return append(xs, s)
	}
	return xs
}
func module(p string) string {
	m, _, ok := strings.Cut(p, "/")
	if !ok {
		return "Repository root"
	}
	return m
}

func commitKey(c gitdiff.Commit) string {
	msg := c.Subject + "\n" + c.Body
	if k := ticket.FindString(msg); k != "" {
		return k
	}
	if k := pr.FindString(msg); k != "" {
		return k
	}
	if m := scope.FindStringSubmatch(msg); m != nil {
		return m[1]
	}
	counts := map[string]int{}
	best := "Repository root"
	for _, p := range c.Files {
		k := module(p)
		counts[k]++
		if counts[k] > counts[best] || counts[k] == counts[best] && k < best {
			best = k
		}
	}
	return best
}

// Assign merge-side ancestors before building groups so log order cannot
// split a branch when the merge message is its only ticket reference.
func themeKeys(commits []gitdiff.Commit) map[string]string {
	keys := map[string]string{}
	graph := map[string]gitdiff.Commit{}
	aliases := map[string]string{}
	for _, c := range commits {
		k := commitKey(c)
		keys[c.Hash] = k
		graph[c.Hash] = c
		if ticket.MatchString(k) {
			for _, n := range pr.FindAllString(c.Subject+"\n"+c.Body, -1) {
				aliases[n] = k
			}
		}
	}
	for hash, k := range keys {
		if a := aliases[k]; a != "" {
			keys[hash] = a
		}
	}
	walk := func(start string, seen map[string]bool) []string {
		var result []string
		stack := []string{start}
		for len(stack) > 0 {
			i := len(stack) - 1
			h := stack[i]
			stack = stack[:i]
			c, ok := graph[h]
			if seen[h] || !ok {
				continue
			}
			seen[h] = true
			result = append(result, h)
			stack = append(stack, c.Parents...)
		}
		return result
	}
	for _, c := range commits {
		if len(c.Parents) < 2 {
			continue
		}
		seen := map[string]bool{}
		walk(c.Parents[0], seen)
		side := walk(c.Parents[1], seen)
		if len(side) == 0 {
			continue
		}
		k := keys[c.Hash]
		if !ticket.MatchString(k) {
			for _, h := range side {
				if candidate := keys[h]; ticket.MatchString(candidate) {
					k = candidate
					break
				}
			}
		}
		keys[c.Hash] = k
		for _, h := range side {
			if !ticket.MatchString(keys[h]) {
				keys[h] = k
			}
		}
	}
	return keys
}
func buildThemes(r Report) []ThemeDossier {
	groups := map[string]*ThemeDossier{}
	order := []string{}
	group := func(k string) *ThemeDossier {
		if groups[k] == nil {
			groups[k] = &ThemeDossier{
				Key:   k,
				ID:    k,
				Title: k,

				Requirement: Requirement{Source: "missing", Provenance: "missing"},
			}
			order = append(order, k)
		}
		return groups[k]
	}
	keys := themeKeys(r.Commits)
	weights := map[string]int{}
	paths := map[string][]string{}
	for _, c := range r.Commits {
		k := keys[c.Hash]
		t := group(k)
		t.Commits = append(t.Commits, c)
		for _, id := range ticket.FindAllString(c.Subject+"\n"+c.Body, -1) {
			t.TicketIDs = unique(t.TicketIDs, id)
		}
		for _, p := range c.Files {
			paths[p] = unique(paths[p], k)
		}
		if !strings.HasPrefix(c.Subject, "Merge ") {
			if t.Title == k {
				t.Title = cleanThemeTitle(c.Subject, k)
			}
		}
		if c.Date > t.UpdatedAt {
			t.UpdatedAt = c.Date
		}
		if text, weight := commitRequirement(c); weight > weights[k] {
			weights[k] = weight
			t.Requirement = Requirement{text, "commit", "git"}
		}

	}
	files := map[string][]gitdiff.File{}
	for _, f := range r.Files {
		ks := paths[f.Path]
		if len(ks) == 0 {
			k := module(f.Path)
			if len(r.Commits) == 0 {
				k = "Working tree"
				var latest string
				for _, d := range r.Dossiers {
					if slices.Contains(d.Files, f.Path) && len(d.Commits) == 0 && d.UpdatedAt > latest {
						latest = d.UpdatedAt
						k = d.Key
						if k == "" {
							k = d.Theme
						}
					}
				}
			}
			ks = []string{k}
		}
		for _, k := range ks {
			group(k)
			evidence := f
			if len(ks) > 1 && r.SharedChanges != nil {
				evidence = gitdiff.File{Path: f.Path, Status: f.Status}
				for _, c := range groups[k].Commits {
					delta, ok := r.SharedChanges[c.Hash][f.Path]
					if !ok {
						continue
					}
					// A merge carries its branch diff again relative to its first parent.
					if len(c.Parents) > 1 && slices.ContainsFunc(groups[k].Commits, func(other gitdiff.Commit) bool { return other.Hash == c.Parents[1] }) {
						continue
					}
					evidence.Added += delta.Added
					evidence.Deleted += delta.Deleted
					evidence.Diff += delta.Diff
				}
				evidence.Symbols = gitdiff.Symbols(evidence.Diff)
				evidence.Layer, evidence.Binary = f.Layer, f.Binary
				t := groups[k]
				if t.SharedFiles == nil {
					t.SharedFiles = make(map[string]gitdiff.File)
				}
				t.SharedFiles[f.Path] = evidence
			}
			files[k] = append(files[k], evidence)
		}
	}
	out := []ThemeDossier{}
	for _, k := range order {
		t := groups[k]
		sub := r.Snapshot
		sub.Files = files[k]
		part := assess(sub)
		t.Added, t.Deleted, t.Layers, t.APIChanges, t.SchemaChanges = part.Added, part.Deleted, part.Matrix, part.APIChanges, part.SchemaChanges
		t.Approach = Approach{Source: "derived", Provenance: "inferred", Summary: fmt.Sprintf("%d files changed across %d layers.", len(part.Files), len(part.Matrix))}
		for _, f := range part.Files {
			t.Files = append(t.Files, f.Path)
		}
		for _, g := range []struct {
			label string
			items []Surface
		}{{"API", part.APIChanges}, {"Schema", part.SchemaChanges}} {
			for _, x := range g.items[:min(4, len(g.items))] {
				t.Approach.Highlights = unique(t.Approach.Highlights, g.label+": "+x.Change+" "+x.Declaration)
			}
		}
		seenSymbols := map[string]bool{}
		for i := range t.Layers {
			l := &t.Layers[i]
			names := slices.DeleteFunc(l.Symbols, func(s string) bool { seen := seenSymbols[s]; seenSymbols[s] = true; return seen })
			end := min(8, len(names))
			l.Symbols, l.MoreSymbols = names[:end], names[end:]
		}
		deriveEvidence(t, part.Files)
		t.TourStops = buildTourStops(part)
		out = append(out, *t)
	}
	out = applyRecords(out, r.Dossiers)
	applySessions(out, r.Sessions)
	enrichTickets(out, r.Connectors, r.Tickets)
	return out
}

func enrichTickets(themes []ThemeDossier, connectors []extmcp.Connector, cache map[string]tickets.Context) {
	patterns := []*regexp.Regexp{ticket}
	seenPat := map[string]bool{extmcp.DefaultTicketPattern: true}
	for _, c := range connectors {
		if !c.Enabled {
			continue
		}
		p := c.EffectivePattern()
		if seenPat[p] {
			continue
		}
		if re, err := regexp.Compile(p); err == nil {
			patterns = append(patterns, re)
			seenPat[p] = true
		}
	}
	for i := range themes {
		t := &themes[i]
		seenID := map[string]bool{}
		for _, id := range t.TicketIDs {
			seenID[strings.ToUpper(strings.TrimSpace(id))] = true
		}
		scan := func(text string) {
			if strings.TrimSpace(text) == "" {
				return
			}
			for _, re := range patterns {
				for _, m := range re.FindAllString(text, -1) {
					m = strings.TrimSpace(m)
					key := strings.ToUpper(m)
					if key == "" || seenID[key] {
						continue
					}
					seenID[key] = true
					t.TicketIDs = append(t.TicketIDs, m)
				}
			}
		}
		scan(t.Key)
		scan(t.Title)
		scan(t.Requirement.Text)
		for _, c := range t.Commits {
			scan(c.Subject)
			scan(c.Body)
		}
		for _, turn := range t.Turns {
			scan(turn.Branch)
			scan(turn.Prompt)
			scan(turn.Summary)
		}
		if len(cache) == 0 || len(t.TicketIDs) == 0 {
			continue
		}
		for _, id := range t.TicketIDs {
			if ctx, ok := cache[strings.ToUpper(strings.TrimSpace(id))]; ok {
				t.Tickets = append(t.Tickets, ctx)
			}
		}
	}
}

// AllTicketIDs returns unique ticket IDs discovered across all themes in the report.
func AllTicketIDs(r Report) []string {
	var out []string
	seen := map[string]bool{}
	for _, t := range r.Themes {
		for _, id := range t.TicketIDs {
			k := strings.ToUpper(strings.TrimSpace(id))
			if k != "" && !seen[k] {
				seen[k] = true
				out = append(out, id)
			}
		}
	}
	return out
}

func cleanThemeTitle(subject, key string) string {
	s := strings.TrimSpace(subject)
	for _, prefix := range []string{"[" + key + "]", key + ":", key + " -", key + " "} {
		if len(s) > len(prefix) && strings.EqualFold(s[:len(prefix)], prefix) {
			s = strings.TrimSpace(s[len(prefix):])
		}
	}
	s = strings.TrimSpace(scope.ReplaceAllString(s, ""))
	if s == "" {
		return strings.TrimSpace(subject)
	}
	return s
}

// A changed contract can live in an ordinary implementation file.
func buildTourStops(part Report) []dossier.TourStop {
	roles := []string{"contract", "schema", "core", "ui", "config", "test", "docs"}
	byRole := make(map[string][]dossier.TourStop)
	rolesByLayer := map[string]string{"api-route": "contract", "db-migration": "schema", "frontend-ui": "ui", "config-infra": "config", "test": "test", "docs": "docs"}
	descriptions := map[string]string{
		"contract": "Follow the interface used by callers.",
		"schema":   "Read the changes to the stored data model.",
		"core":     "Follow the implementation that carries out the requested behavior.",
		"ui":       "See how the change reaches the user interface.",
		"config":   "See how the project configures or builds this behavior.",
		"test":     "Read the cases that describe the expected behavior.",
		"docs":     "Read the updated guidance for using the change.",
	}
	surfaces := map[string]Surface{}
	surfaceRoles := map[string]string{}
	for _, g := range []struct {
		role  string
		items []Surface
	}{{"contract", part.APIChanges}, {"schema", part.SchemaChanges}} {
		for _, item := range g.items {
			if _, exists := surfaces[item.File]; !exists {
				surfaces[item.File], surfaceRoles[item.File] = item, g.role
			}
		}
	}
	for _, f := range part.Files {
		role := rolesByLayer[f.Layer]
		if role == "" {
			role = "core"
		}
		detail := fmt.Sprintf("+%d / -%d", f.Added, f.Deleted)
		stop := dossier.TourStop{File: f.Path, Title: path.Base(f.Path)}
		if len(f.Symbols) > 0 {
			sym := f.Symbols[0]
			stop.Symbol = sym.Name
			detail = strings.TrimSpace(sym.Change+" "+sym.Name) + " · " + detail
		}
		if surf, ok := surfaces[f.Path]; ok {
			role = surfaceRoles[f.Path]
			detail = surf.Change + " " + surf.Declaration + " · " + detail
		}
		stop.Role, stop.WhyLook = role, descriptions[role]+" "+detail
		byRole[role] = append(byRole[role], stop)
	}
	// Represent different parts of the change before adding a second file of the same role.
	selected := map[string]int{}
	count := 0
	for depth := 0; count < min(6, len(part.Files)); depth++ {
		for _, role := range roles {
			if depth < len(byRole[role]) && count < 6 {
				selected[role]++
				count++
			}
		}
	}
	var stops []dossier.TourStop
	for _, role := range roles {
		stops = append(stops, byRole[role][:selected[role]]...)
	}
	return stops
}

func matchRecord(t ThemeDossier, d dossier.Dossier) int {
	key := strings.EqualFold(d.Key, t.Key) || d.Theme == t.Title
	for _, c := range t.Commits {
		for _, hash := range d.Commits {
			if len(hash) >= 7 && strings.HasPrefix(c.Hash, hash) {
				if key {
					return 5
				}
				return 4
			}
		}
	}
	if len(d.Commits) > 0 {
		return 0
	}
	for _, p := range d.Files {
		if slices.Contains(t.Files, p) {
			if key {
				return 3
			}
			return 1
		}
	}
	if key && (len(d.Files) == 0 || len(t.Commits) > 0) {
		return 2
	}
	return 0
}
func applyRecords(themes []ThemeDossier, rows []dossier.Dossier) []ThemeDossier {
	type match struct {
		weight int
		record dossier.Dossier
	}
	matches := make([]match, len(themes))
	used := make([]bool, len(rows))
	for rIdx, d := range rows {
		index, score := -1, 0
		for i, t := range themes {
			if n := matchRecord(t, d); n > score {
				index, score = i, n
			} else if n > 0 && n == score {
				index = -1
			}
		}
		if index >= 0 && (score > matches[index].weight || score == matches[index].weight && d.UpdatedAt > matches[index].record.UpdatedAt) {
			matches[index] = match{score, d}
			used[rIdx] = true
		}
	}
	for i, m := range matches {
		if m.weight == 0 {
			continue
		}
		t := &themes[i]
		d := m.record
		t.Title = d.Theme
		t.RecordKey = d.Key
		t.RecordedBy = d.RecordedBy
		if d.UpdatedAt != "" {
			t.UpdatedAt = d.UpdatedAt
		}
		src, prov := "dossier", "recorded"
		if strings.HasPrefix(d.RecordedBy, "ai-") {
			src, prov = d.RecordedBy, "ai-draft"
		}
		if d.Requirement != "" {
			t.Requirement = Requirement{d.Requirement, src, prov}
		}
		if d.Approach != "" {
			t.Approach.Summary = d.Approach
			t.Approach.Source = src
			t.Approach.Provenance = prov
		}
		if len(d.ApproachBullets) > 0 {
			t.Approach.Highlights = append([]string(nil), d.ApproachBullets...)
		}
		if len(d.TourStops) > 0 {
			t.TourStops = append([]dossier.TourStop(nil), d.TourStops...)
		}
	}
	// Surface standalone guide notes that have no git commits/files yet.
	for rIdx, d := range rows {
		if used[rIdx] || len(d.Files) > 0 || len(d.Commits) > 0 {
			continue
		}
		key := d.Key
		if key == "" {
			key = d.Theme
		}
		req := Requirement{Source: "missing", Provenance: "missing"}
		if d.Requirement != "" {
			req = Requirement{Text: d.Requirement, Source: "dossier", Provenance: "recorded"}
		}
		app := Approach{Source: "dossier", Provenance: "recorded", Summary: d.Approach, Highlights: append([]string(nil), d.ApproachBullets...)}

		if strings.HasPrefix(d.RecordedBy, "ai-") {
			req.Source, req.Provenance = d.RecordedBy, "ai-draft"
			app.Source, app.Provenance = d.RecordedBy, "ai-draft"
		}
		themes = append([]ThemeDossier{{
			ID:         d.ID,
			Key:        key,
			RecordKey:  d.Key,
			Title:      d.Theme,
			RecordedBy: d.RecordedBy,

			UpdatedAt:   d.UpdatedAt,
			Requirement: req,
			Approach:    app,

			TourStops: append([]dossier.TourStop(nil), d.TourStops...),
		}}, themes...)
	}
	return themes
}

func parseTimeFlex(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func minTimeGap(ep sessions.Episode, commits []gitdiff.Commit) (time.Duration, bool) {
	epTime, ok := parseTimeFlex(ep.EndedAt)
	if !ok {
		epTime, ok = parseTimeFlex(ep.StartedAt)
	}
	if !ok {
		return 0, false
	}
	if len(commits) == 0 {
		gap := time.Since(epTime)
		if gap < 0 {
			gap = -gap
		}
		return gap, true
	}
	var best time.Duration
	found := false
	for _, c := range commits {
		ct, ok := parseTimeFlex(c.Date)
		if !ok {
			continue
		}
		gap := epTime.Sub(ct)
		if gap < 0 {
			gap = -gap
		}
		if !found || gap < best {
			best = gap
			found = true
		}
	}
	return best, found
}

func latestCommitTime(commits []gitdiff.Commit) (time.Time, bool) {
	var best time.Time
	found := false
	for _, c := range commits {
		if ct, ok := parseTimeFlex(c.Date); ok && (!found || ct.After(best)) {
			best = ct
			found = true
		}
	}
	return best, found
}

func scoreEpisode(t ThemeDossier, ep sessions.Episode) int {
	commitMatch := 0
	for _, c := range t.Commits {
		for _, h := range ep.Commits {
			if len(h) >= 7 && (strings.HasPrefix(c.Hash, h) || strings.HasPrefix(h, c.Hash)) {
				commitMatch += 10
			}
		}
	}
	hay := strings.ToLower(ep.Prompt + "\n" + ep.Summary + "\n" + ep.Branch)
	branchLow := strings.ToLower(ep.Branch)
	ticketMatch := 0
	for _, id := range t.TicketIDs {
		if len(id) >= 4 {
			lowID := strings.ToLower(id)
			if branchLow != "" && strings.Contains(branchLow, lowID) {
				ticketMatch += 10
			} else if strings.Contains(hay, lowID) {
				ticketMatch += 8
			}
		}
	}
	if ticketMatch == 0 && len(t.Key) >= 4 && t.Key != "Working tree" && t.Key != "Repository root" {
		lowKey := strings.ToLower(t.Key)
		if branchLow != "" && strings.Contains(branchLow, lowKey) {
			ticketMatch += 10
		}
	}
	// Causal guard: an episode that started after a theme's newest commit
	// cannot be the authoring session of that commit unless it explicitly cites
	// the commit hash or ran on the exact ticket branch.
	if commitMatch == 0 && ticketMatch < 10 && len(t.Commits) > 0 {
		if newest, ok := latestCommitTime(t.Commits); ok {
			if epStart, ok2 := parseTimeFlex(ep.StartedAt); ok2 && epStart.After(newest.Add(2*time.Minute)) {
				return 0
			}
		}
	}
	score := commitMatch + ticketMatch
	fileScore := 0
	for _, f := range ep.Files {
		if slices.Contains(t.Files, f) {
			fileScore += 3
			if fileScore >= 15 {
				break
			}
		}
	}
	score += fileScore

	gap, hasGap := minTimeGap(ep, t.Commits)
	if score == 0 && len(t.Key) >= 4 && t.Key != "Working tree" && t.Key != "Repository root" {
		if strings.Contains(hay, strings.ToLower(t.Key)) && hasGap && gap <= 24*time.Hour {
			score += 3
		}
	}
	if score > 0 && hasGap {
		if gap <= 3*time.Hour {
			score += 2
		} else if gap <= 24*time.Hour {
			score += 1
		}
	}
	return score
}

func applySessions(themes []ThemeDossier, episodes []sessions.Episode) {
	if len(episodes) == 0 {
		return
	}
	type scored struct {
		score int
		ep    sessions.Episode
	}
	for i := range themes {
		t := &themes[i]
		var hits []scored
		for _, ep := range episodes {
			if sc := scoreEpisode(*t, ep); sc >= 3 {
				hits = append(hits, scored{score: sc, ep: ep})
			}
		}
		if len(hits) == 0 {
			continue
		}
		sort.SliceStable(hits, func(a, b int) bool {
			if hits[a].score != hits[b].score {
				return hits[a].score > hits[b].score
			}
			first, _ := parseTimeFlex(hits[a].ep.EndedAt)
			second, _ := parseTimeFlex(hits[b].ep.EndedAt)
			return first.After(second)
		})
		seen := map[[3]string]bool{}
		for _, h := range hits {
			ep := h.ep
			key := [3]string{ep.Agent, ep.SessionID, ep.TurnID}
			if seen[key] {
				continue
			}
			seen[key] = true
			ts := ep.StartedAt
			if ts == "" {
				ts = ep.EndedAt
			}
			t.Turns = append(t.Turns, TurnRef{
				Agent: ep.Agent, SessionID: ep.SessionID, TurnID: ep.TurnID, Timestamp: ts,
				Branch: ep.Branch, Prompt: ep.Prompt, Summary: ep.Summary, SummaryBullets: ep.SummaryBullets,
				Files: ep.Files, Commits: ep.Commits, Checks: ep.Checks,
			})
			if len(t.Turns) == 6 {
				break
			}
		}
		sort.SliceStable(t.Turns, func(a, b int) bool {
			first, _ := parseTimeFlex(t.Turns[a].Timestamp)
			second, _ := parseTimeFlex(t.Turns[b].Timestamp)
			return first.Before(second)
		})
		for _, turn := range t.Turns {
			t.RunLogs = append(t.RunLogs, turn.Checks...)
		}
		if t.UpdatedAt == "" {
			t.UpdatedAt = t.Turns[len(t.Turns)-1].Timestamp
		}
		// Input and approach can come from different turns when a transcript
		// contains a request in one turn and a recorded explanation in another.
		for _, turn := range t.Turns {
			if turn.Prompt != "" && t.Requirement.Provenance != "recorded" && t.Requirement.Provenance != "ai-draft" {
				t.Requirement = Requirement{turn.Prompt, "session:" + turn.Agent, "session"}
				if t.Key == "Working tree" && t.Title == t.Key && t.RecordedBy == "" {
					line, _, _ := strings.Cut(turn.Prompt, "\n")
					title := []rune(line)
					if len(title) > 80 {
						line = string(title[:80]) + "…"
					}
					t.Title = line
				}
				break
			}
		}
		if t.Approach.Provenance != "recorded" && t.Approach.Provenance != "ai-draft" {
			for _, turn := range slices.Backward(t.Turns) {
				if turn.Summary != "" {
					t.Approach = Approach{Summary: turn.Summary, Source: "session:" + turn.Agent, Provenance: "session", Highlights: slices.Clone(turn.SummaryBullets)}
					break
				}
			}
		}
	}
}

var trailer = regexp.MustCompile(`(?i)^[\w-]+-by:\s*`)
var planHeader = regexp.MustCompile(`(?i)^(?:#{1,6}\s*)?(?:test plan|testing|verification|验收)\s*[:：]\s*(.*)$`)

func deriveEvidence(t *ThemeDossier, files []gitdiff.File) {
	var reasoning []string
	for _, c := range t.Commits {
		inPlan := false
		var paragraph []string
		flush := func() {
			if len(paragraph) > 0 {
				reasoning = unique(reasoning, strings.Join(paragraph, " "))
				paragraph = nil
			}
		}
		for _, raw := range strings.Split(c.Body, "\n") {
			line := strings.TrimSpace(raw)
			if m := planHeader.FindStringSubmatch(line); m != nil {
				flush()
				inPlan = true
				continue
			}
			if line == "" {
				flush()
				continue
			}
			if strings.HasPrefix(line, "#") || strings.HasSuffix(line, ":") {
				flush()
				inPlan = false
				continue
			}
			if trailer.MatchString(line) || strings.HasPrefix(line, "Merge pull request") || line == c.Subject || motivation.MatchString(line) {
				flush()
				continue
			}
			bullet := strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* ")
			if bullet {
				line = strings.TrimSpace(line[2:])
			}
			if inPlan {
				continue
			}
			if bullet {
				flush()
				reasoning = unique(reasoning, line)
			} else {
				paragraph = append(paragraph, line)
			}
		}
		flush()
	}
	details := slices.Clone(t.Approach.Highlights)
	for _, f := range files {
		label := f.Path
		if len(f.Symbols) > 0 {
			label += " · " + f.Symbols[0].Name
		}
		details = append(details, fmt.Sprintf("%s (+%d/-%d)", label, f.Added, f.Deleted))
	}
	if len(reasoning) > 0 {
		t.Approach.Source, t.Approach.Provenance = "commit", "git"
		t.Approach.Summary = reasoning[0]
		t.Approach.Highlights = reasoning[1:min(7, len(reasoning))]
	} else {
		t.Approach.Highlights = details[:min(6, len(details))]
	}
}
