package analyzer

import (
	"fmt"
	"github.com/zzayne/theworld/internal/gates"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/zzayne/theworld/internal/dossier"
	"github.com/zzayne/theworld/internal/gitdiff"
	"github.com/zzayne/theworld/internal/sessions"
)

type Requirement struct{ Text, Source, Provenance string }
type Approach struct {
	Summary, Source, Provenance string
	Highlights                  []string
}
type Verification struct {
	Targets                                               []gates.Target `json:"-"`
	TestCommands                                          []string       `json:"test_commands,omitempty"`
	Method, Result, Status, Source, Provenance, Uncovered string
	TestsTouched                                          []string
	SessionChecks                                         []sessions.Check `json:"session_checks,omitempty"`
}
type SessionRef struct {
	Agent     string `json:"agent"`
	SessionID string `json:"session_id"`
	TurnID    string `json:"turn_id,omitempty"`
	Timestamp string `json:"timestamp,omitempty"`
	Prompt    string `json:"prompt,omitempty"`
}
type ThemeDossier struct {
	ID, Key, Title, RecordedBy, RecordKey string
	Decision, UpdatedAt                   string
	TicketIDs, Files                      []string
	Commits                               []gitdiff.Commit
	Added, Deleted                        int
	Layers                                []Impact
	APIChanges, SchemaChanges             []Surface
	Findings                              []Finding
	Requirement                           Requirement
	Approach                              Approach
	Verification                          Verification
	TourStops                             []dossier.TourStop
	Sessions                              []SessionRef `json:"sessions,omitempty"`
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
				Key:          k,
				ID:           k,
				Title:        k,
				Decision:     "pending",
				Requirement:  Requirement{Source: "missing", Provenance: "missing"},
				Verification: Verification{Source: "missing", Provenance: "missing", Status: "unverified"},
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
					evidence.ManifestDiff += delta.ManifestDiff
				}
				evidence.Symbols = gitdiff.Symbols(evidence.Diff)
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
		t.Added, t.Deleted, t.Layers, t.APIChanges, t.SchemaChanges, t.Findings = part.Added, part.Deleted, part.Matrix, part.APIChanges, part.SchemaChanges, part.Findings
		t.Approach = Approach{Source: "derived", Provenance: "inferred", Summary: fmt.Sprintf("%d files changed across %d layers.", len(part.Files), len(part.Matrix))}
		for _, f := range part.Files {
			t.Files = append(t.Files, f.Path)
			if f.Layer == "test" {
				t.Verification.TestsTouched = unique(t.Verification.TestsTouched, f.Path)
				for _, sym := range f.Symbols {
					if strings.HasPrefix(sym.Name, "Test") && sym.Change != "removed" {
						t.Verification.TestsTouched = unique(t.Verification.TestsTouched, sym.Name)
					}
				}
			}
		}
		if len(t.Verification.TestsTouched) > 0 {
			t.Verification.Source = "tests"
			t.Verification.Provenance = "git"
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

func buildTourStops(part Report) []dossier.TourStop {
	type candidate struct {
		priority int
		churn    int
		stop     dossier.TourStop
	}
	byFile := map[string]gitdiff.File{}
	for _, f := range part.Files {
		byFile[f.Path] = f
	}
	findingByFile := map[string]Finding{}
	sevRank := map[string]int{"critical": 4, "high": 3, "medium": 2, "low": 1}
	for _, fd := range part.Findings {
		if fd.File == "" {
			continue
		}
		if prev, ok := findingByFile[fd.File]; !ok || sevRank[fd.Severity] > sevRank[prev.Severity] {
			findingByFile[fd.File] = fd
		}
	}
	surfaceByFile := map[string]string{}
	for _, s := range part.SchemaChanges {
		if surfaceByFile[s.File] == "" {
			surfaceByFile[s.File] = "Schema " + s.Change + " · " + s.Declaration
		}
	}
	for _, s := range part.APIChanges {
		if surfaceByFile[s.File] == "" {
			surfaceByFile[s.File] = "API " + s.Change + " · " + s.Declaration
		}
	}

	cands := make([]candidate, 0, len(part.Files))
	var testCand *candidate
	for _, f := range part.Files {
		sym := ""
		if len(f.Symbols) > 0 {
			sym = f.Symbols[0].Name
		}
		base := path.Base(f.Path)
		churn := f.Added + f.Deleted
		if f.Layer == "test" {
			why := fmt.Sprintf("检查测试覆盖与核心断言（+%d / -%d）。", f.Added, f.Deleted)
			if sym != "" {
				why = fmt.Sprintf("检查 %s 等测试断言是否覆盖关键边界（+%d / -%d）。", sym, f.Added, f.Deleted)
			}
			c := candidate{
				priority: 10,
				churn:    churn,
				stop: dossier.TourStop{
					Title:   "测试验证：" + base,
					File:    f.Path,
					Symbol:  sym,
					WhyLook: why,
				},
			}
			if testCand == nil || c.churn > testCand.churn {
				cp := c
				testCand = &cp
			}
			continue
		}
		if f.Layer == "docs" {
			continue
		}
		prio := 30
		title := "核心逻辑：" + base
		why := fmt.Sprintf("抽查该文件的核心修改（+%d / -%d）。", f.Added, f.Deleted)
		if sym != "" {
			why = fmt.Sprintf("重点查看 %s 的逻辑变更与边界处理（+%d / -%d）。", sym, f.Added, f.Deleted)
		}
		if fd, ok := findingByFile[f.Path]; ok && sevRank[fd.Severity] >= 3 {
			prio = 100 + sevRank[fd.Severity]
			title = "风险边界：" + base
			why = fd.Evidence
			if fd.Question != "" {
				why = fd.Evidence + " — " + fd.Question
			}
		} else if f.Layer == "db-migration" {
			prio = 90
			title = "数据结构迁移：" + base
			if surf := surfaceByFile[f.Path]; surf != "" {
				why = surf
			} else {
				why = "确认表结构变更可安全执行并兼顾已有数据。"
			}
		} else if f.Layer == "auth-security" {
			prio = 85
			title = "权限与安全边界：" + base
			why = "确认鉴权条件、访问主体与隔离边界没有放宽。"
		} else if f.Layer == "api-route" {
			prio = 75
			title = "接口契约：" + base
			if surf := surfaceByFile[f.Path]; surf != "" {
				why = surf
			} else {
				why = "确认对外路由、入参校验与返回结构保持兼容。"
			}
		} else if f.Layer == "config-infra" {
			prio = 50
			title = "配置与基础设施：" + base
			why = "确认环境配置、依赖或部署参数改动符合预期。"
		} else if f.Layer == "frontend-ui" {
			prio = 40
			title = "交互与视图：" + base
		}
		cands = append(cands, candidate{
			priority: prio,
			churn:    churn,
			stop: dossier.TourStop{
				Title:   title,
				File:    f.Path,
				Symbol:  sym,
				WhyLook: why,
			},
		})
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].priority != cands[j].priority {
			return cands[i].priority > cands[j].priority
		}
		if cands[i].churn != cands[j].churn {
			return cands[i].churn > cands[j].churn
		}
		return cands[i].stop.File < cands[j].stop.File
	})

	maxNonTest := 4
	if testCand != nil {
		maxNonTest = 3
	}
	stops := make([]dossier.TourStop, 0, 4)
	for i := 0; i < len(cands) && len(stops) < maxNonTest; i++ {
		stops = append(stops, cands[i].stop)
	}
	if testCand != nil {
		stops = append(stops, testCand.stop)
	}
	if len(stops) == 0 && len(part.Files) > 0 {
		f := part.Files[0]
		sym := ""
		if len(f.Symbols) > 0 {
			sym = f.Symbols[0].Name
		}
		stops = append(stops, dossier.TourStop{
			Title:   path.Base(f.Path),
			File:    f.Path,
			Symbol:  sym,
			WhyLook: fmt.Sprintf("查看本次改动内容（+%d / -%d）。", f.Added, f.Deleted),
		})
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
		if d.Decision != "" {
			t.Decision = d.Decision
		}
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
		if prov == "ai-draft" || d.VerificationMethod != "" || d.VerificationResult != "" || d.Uncovered != "" || (d.VerificationStatus != "" && d.VerificationStatus != "unverified") {
			t.Verification.Provenance = prov
			t.Verification.Method = d.VerificationMethod
			t.Verification.Result = d.VerificationResult
			t.Verification.Uncovered = d.Uncovered
			if d.VerificationStatus != "" {
				t.Verification.Status = d.VerificationStatus
			}
			t.Verification.Source = src
			if d.VerificationRecorded {
				t.Verification.Source = "dossier"
				t.Verification.Provenance = "recorded"
			}
			if len(d.ExecutedChecks) > 0 {
				t.Verification.Source = "verify"
				t.Verification.Provenance = "recorded"
			}
			t.Verification.SessionChecks = d.ExecutedChecks
		}
		if len(d.TourStops) > 0 {
			t.TourStops = append([]dossier.TourStop(nil), d.TourStops...)
		}
	}
	// Surface standalone manual supervisor themes that have no git commits/files yet.
	for rIdx, d := range rows {
		if used[rIdx] || len(d.Files) > 0 || len(d.Commits) > 0 {
			continue
		}
		key := d.Key
		if key == "" {
			key = d.Theme
		}
		decision := d.Decision
		if decision == "" {
			decision = "pending"
		}
		req := Requirement{Source: "missing", Provenance: "missing"}
		if d.Requirement != "" {
			req = Requirement{Text: d.Requirement, Source: "dossier", Provenance: "recorded"}
		}
		app := Approach{Source: "dossier", Provenance: "recorded", Summary: d.Approach, Highlights: append([]string(nil), d.ApproachBullets...)}
		ver := Verification{
			Method:     d.VerificationMethod,
			Result:     d.VerificationResult,
			Uncovered:  d.Uncovered,
			Status:     d.VerificationStatus,
			Source:     "dossier",
			Provenance: "recorded",
		}
		if strings.HasPrefix(d.RecordedBy, "ai-") {
			req.Source, req.Provenance = d.RecordedBy, "ai-draft"
			app.Source, app.Provenance = d.RecordedBy, "ai-draft"
			if !d.VerificationRecorded {
				ver.Source, ver.Provenance = d.RecordedBy, "ai-draft"
			}
		}
		ver.SessionChecks = d.ExecutedChecks
		if ver.Status == "" {
			ver.Status = "unverified"
		}
		if ver.Method == "" && ver.Result == "" && ver.Status == "unverified" {
			ver.Source = "missing"
			ver.Provenance = "missing"
		}
		themes = append([]ThemeDossier{{
			ID:           d.ID,
			Key:          key,
			RecordKey:    d.Key,
			Title:        d.Theme,
			RecordedBy:   d.RecordedBy,
			Decision:     decision,
			UpdatedAt:    d.UpdatedAt,
			Requirement:  req,
			Approach:     app,
			Verification: ver,
			TourStops:    append([]dossier.TourStop(nil), d.TourStops...),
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
			return hits[a].ep.EndedAt > hits[b].ep.EndedAt
		})
		if len(hits) > 3 {
			hits = hits[:3]
		}

		// Record session provenance links (deduplicated).
		seenRef := map[string]bool{}
		for _, h := range hits {
			key := h.ep.Agent + ":" + h.ep.SessionID + ":" + h.ep.TurnID
			if seenRef[key] {
				continue
			}
			seenRef[key] = true
			ts := h.ep.EndedAt
			if ts == "" {
				ts = h.ep.StartedAt
			}
			t.Sessions = append(t.Sessions, SessionRef{
				Agent:     h.ep.Agent,
				SessionID: h.ep.SessionID,
				TurnID:    h.ep.TurnID,
				Timestamp: ts,
				Prompt:    h.ep.Prompt,
			})
		}

		best := hits[0].ep
		src := "session:" + best.Agent

		// 1. Supplement Original Requirement if not explicitly recorded in a dossier.
		if t.Requirement.Provenance != "ai-draft" && t.Requirement.Provenance != "recorded" && best.Prompt != "" {
			t.Requirement = Requirement{
				Text:       best.Prompt,
				Source:     src,
				Provenance: "session",
			}
		}

		// 2. Supplement Modification Approach if not explicitly recorded in a dossier.
		if t.Approach.Provenance != "ai-draft" && t.Approach.Provenance != "recorded" && best.Summary != "" {
			t.Approach.Summary = best.Summary
			t.Approach.Source = src
			t.Approach.Provenance = "session"
			t.Approach.Highlights = slices.Clone(best.SummaryBullets)
		}

		// 3. Collect actual executed verification checks across matched episodes.
		seenCmd := map[string]int{}
		var checks []sessions.Check
		for _, h := range hits {
			for _, ck := range h.ep.Checks {
				if idx, ok := seenCmd[ck.Command]; ok {
					if current, ok := parseTimeFlex(checks[idx].Timestamp); ok {
						if next, ok := parseTimeFlex(ck.Timestamp); ok && next.After(current) {
							checks[idx] = ck
						}
					}
					continue
				}
				seenCmd[ck.Command] = len(checks)
				checks = append(checks, ck)
			}
		}
		if len(checks) > 0 {
			if len(t.Verification.SessionChecks) == 0 {
				t.Verification.SessionChecks = checks[:min(6, len(checks))]
			}
			if t.Verification.Provenance != "ai-draft" && t.Verification.Provenance != "recorded" {
				passed, failed := 0, 0
				for _, ck := range checks {
					if ck.Status == "passed" {
						passed++
					} else {
						failed++
					}
				}
				status := "passed"
				if failed > 0 {
					status = "failed"
				}
				t.Verification.Source = src
				t.Verification.Provenance = "session"
				t.Verification.Status = status
				t.Verification.Method = fmt.Sprintf("会话中自动执行了 %d 项验证命令（详见下方验证记录）。", len(checks))
				if failed == 0 {
					t.Verification.Result = fmt.Sprintf("全部 %d 项验证命令执行通过。", passed)
				} else {
					t.Verification.Result = fmt.Sprintf("%d 项通过，%d 项失败。", passed, failed)
				}
			}
		}
	}
}

var trailer = regexp.MustCompile(`(?i)^[\w-]+-by:\s*`)
var planHeader = regexp.MustCompile(`(?i)^(?:#{1,6}\s*)?(?:test plan|testing|verification|验收)\s*[:：]\s*(.*)$`)

func deriveEvidence(t *ThemeDossier, files []gitdiff.File) {
	var reasoning, plan []string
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
				line = m[1]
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
				plan = unique(plan, line)
			} else if bullet {
				flush()
				reasoning = unique(reasoning, line)
			} else {
				paragraph = append(paragraph, line)
			}
		}
		flush()
	}
	if len(plan) > 0 {
		t.Verification.Method = strings.Join(plan, "\n")
		t.Verification.Source = "commit"
		t.Verification.Provenance = "git"
	}
	targets := map[string]gates.Target{}
	details := append([]string(nil), t.Approach.Highlights...)
	for _, f := range files {
		if path.IsAbs(f.Path) || path.Clean(f.Path) != f.Path || strings.Contains(f.Path, "..") || strings.HasPrefix(f.Path, "-") {
			continue
		}
		var target gates.Target
		switch {
		case strings.HasSuffix(f.Path, "_test.go"):
			target = gates.Target{Tool: "go", Path: path.Dir(f.Path)}
			key := "go:" + target.Path
			target.Tests = targets[key].Tests
			for _, s := range f.Symbols {
				if strings.HasPrefix(s.Name, "Test") && s.Change != "removed" {
					target.Tests = unique(target.Tests, s.Name)
				}
			}
			sort.Strings(target.Tests)
		case strings.HasSuffix(f.Path, ".test.js"), strings.HasSuffix(f.Path, ".test.mjs"):
			target = gates.Target{Tool: "node", Path: f.Path}
		case strings.HasSuffix(f.Path, "Tests.swift"):
			target = gates.Target{Tool: "swift", Path: "."}
		default:
			if f.Layer != "test" {
				var names []string
				for _, s := range f.Symbols {
					if s.Change != "removed" && len(names) < 3 {
						names = unique(names, s.Name)
					}
				}
				label := f.Path
				if len(names) > 0 {
					label += " · " + strings.Join(names, ", ")
				}
				details = append(details, fmt.Sprintf("%s (+%d/-%d)", label, f.Added, f.Deleted))
			}
		}
		if target.Tool != "" && f.Status != "D" {
			targets[target.Tool+":"+target.Path] = target
		}
	}
	var keys []string
	for k := range targets {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		target := targets[k]
		if cmd := target.Command(); cmd != "" {
			t.Verification.Targets = append(t.Verification.Targets, target)
			t.Verification.TestCommands = append(t.Verification.TestCommands, cmd)
			if len(t.Verification.Targets) == 4 {
				break
			}
		}
	}
	if len(reasoning) == 0 && len(details) > 0 {
		t.Approach.Summary = "本次修改集中在 " + strings.Split(details[0], " (+")[0] + "。"
		t.Approach.Highlights = details[1:min(len(details), 6)]
		return
	}
	points := append(reasoning, details...)
	if len(points) > 0 {
		t.Approach.Summary = points[0]
		t.Approach.Highlights = points[1:min(len(points), 6)]
	} else if len(t.Files) > 0 {
		t.Approach.Summary = "变更涉及 " + strings.Join(t.Files[:min(3, len(t.Files))], "、")
	}
}
