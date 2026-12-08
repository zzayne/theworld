// Package analyzer builds a deterministic review from a frozen diff.
package analyzer

import (
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"

	"github.com/zzayne/theworld/internal/gates"
	"github.com/zzayne/theworld/internal/gitdiff"
)

type Finding struct{ Severity, File, Evidence, Question string }
type Impact struct {
	Layer                 string
	Files, Added, Deleted int
	Symbols               []string
	MoreSymbols           []string `json:",omitempty"`
}
type Surface struct{ File, Change, Declaration string }
type Report struct {
	Themes                    []ThemeDossier
	APIChanges, SchemaChanges []Surface
	gitdiff.Snapshot
	Verdict, Rationale, Brief string
	Score, Added, Deleted     int
	Matrix                    []Impact
	Findings                  []Finding
	Checklist                 []string
	Gates                     []gates.Result
}

var layers = []string{"db-migration", "auth-security", "api-route", "config-infra", "backend-logic", "frontend-ui", "test", "docs", "other"}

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
		return layers[0]
	case has(p, "auth", "permission", "security", "/acl", "/rbac"):
		return layers[1]
	case has(p, "/api/", "/routes/", "/handlers/", "routes.", "router."):
		return layers[2]
	case has(p, "docker", "/.github/", "/infra/", ".yaml", ".yml", ".toml", "package.json", "go.mod", ".tf", "config", "/.env"):
		return layers[3]
	case has(p, "/frontend/", "/components/", "/views/", ".tsx", ".jsx", ".vue", ".css", ".scss", ".html", ".svelte"):
		return layers[5]
	case strings.Contains("|.go|.ts|.js|.py|.rs|.swift|.java|.rb|.mts|.mjs|.cjs|", "|"+path.Ext(p)+"|"):
		return layers[4]
	}
	return "other"
}

var boundary = regexp.MustCompile(`(?i)\b(?:requireAuth|isAuthorized|checkPermission|authorize|requireRole|verifyToken|AllowAnonymous|PreAuthorize)\b`)
var envSecret = regexp.MustCompile(`(?i)^\s*(?:export\s+)?[A-Z0-9_]*(?:API_KEY|SECRET|PASSWORD|ACCESS_TOKEN)\s*=\s*[A-Za-z0-9/+_.-]{8,}\s*$`)
var removedTest = regexp.MustCompile(`^\s*(?:func Test|(?:async )?def test_|(?:it|test|describe)\s*\()`)
var secret = regexp.MustCompile(`(?i)(-----BEGIN (?:[A-Z ]+ )?PRIVATE KEY-----|AKIA[A-Z0-9]{16}|(?:ghp_|sk-)[a-zA-Z0-9_-]{16,}|(?:password|secret|api[_-]?key|access[_-]?token)["']?\s*[:=]\s*["'][^"'\s]{6,}["'])`)
var destructive = regexp.MustCompile(`(?i)\b(drop\s+(?:table|column)|truncate(?:\s+table)?)\b`)
var deletion = regexp.MustCompile(`(?is)\bdelete\s+from\b[^;]*`)
var where = regexp.MustCompile(`(?i)\bwhere\b`)

func Analyze(s gitdiff.Snapshot) Report {
	r := assess(s)
	r.Themes = buildThemes(r)
	return r
}
func assess(s gitdiff.Snapshot) Report {
	r := Report{Snapshot: s, Score: 100, Verdict: "CLEAR", Rationale: "No configured risk signals fired.", Checklist: []string{"Confirm the observed changes match the intended scope."}}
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
	seen := map[string]bool{}
	add := func(sev, p, e, q string) {
		k := p + "\x00" + e
		if seen[k] {
			return
		}
		seen[k] = true
		r.Findings = append(r.Findings, Finding{sev, p, e, q})
		if !seen[q] {
			r.Checklist = append(r.Checklist, q)
			seen[q] = true
		}
		r.Score -= map[string]int{"critical": 35, "high": 18, "medium": 8, "low": 2}[sev]
		if sev == "critical" {
			r.Verdict = "HOLD"
		} else if r.Verdict == "CLEAR" {
			r.Verdict = "REVIEW_REQUIRED"
		}
	}
	tests, source := 0, 0
	riskFiles, riskLines := 0, 0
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
		if ignored(p, s.Policy.IgnorePaths) {
			continue
		}
		riskFiles++
		riskLines += f.Added + f.Deleted
		for _, dep := range dependencies(f) {
			add("medium", p, "Dependency added: "+dep, "Verify newly added dependencies are necessary, maintained, and license-compatible.")
		}
		if l == "auth-security" {
			add("high", p, "Security boundary file changed", "Which principals gain or lose access?")
		}
		if l == "test" {
			tests++
			if f.Status == "D" {
				add("high", p, "Test file removed", "Where is the removed behavior covered?")
			}
		}
		if l == "backend-logic" || l == "api-route" || l == "frontend-ui" || l == "auth-security" {
			source += f.Added + f.Deleted
		}
		if f.Added+f.Deleted > 300 {
			add("medium", p, "Over 300 changed lines in one file", "Can this file be reviewed in smaller units?")
		}
		var sql strings.Builder
		for _, line := range strings.Split(f.Diff, "\n") {
			if l != "test" && l != "docs" && l != "auth-security" && len(line) > 1 && (line[0] == '+' || line[0] == '-') && boundary.MatchString(line[1:]) {
				add("high", p, "Authorization check changed", "Which principals gain or lose access?")
			}
			if l == "test" && strings.HasPrefix(line, "-") && !strings.Contains(f.Diff, "+"+line[1:]+"\n") && removedTest.MatchString(line[1:]) {
				add("high", p, "Test declaration removed", "Where is the removed behavior covered?")
			}
			if !strings.HasPrefix(line, "+") || strings.HasPrefix(line, "+++ ") {
				continue
			}
			line = line[1:]
			sql.WriteString(line + "\n")
			if secret.MatchString(line) || envSecret.MatchString(line) {
				add("critical", p, "Credential-shaped value added (redacted)", "Has the credential been removed and rotated?")
			}
			if has(line, ".skip(", "t.Skip(", "t.Skipf(", "@pytest.mark.skip") {
				add("high", p, "Test skip added", "When will the skipped assertion run?")
			}
			if l != "test" && l != "docs" && has(line, "TODO", "FIXME", "console.log(", "fmt.Println(") {
				add("low", p, "Debug output or unfinished marker added", "Should this marker or output ship?")
			}
		}
		if l == "db-migration" {
			if !strings.HasSuffix(strings.ToLower(p), ".down.sql") && destructive.MatchString(sql.String()) {
				add("critical", p, "Destructive schema operation", "How will affected data be restored?")
			}
			for _, stmt := range deletion.FindAllString(sql.String(), -1) {
				if !where.MatchString(stmt) {
					add("high", p, "DELETE without a visible WHERE clause", "Which rows should be deleted?")
				}
			}
		}
	}
	if tests == 0 && source > 150 {
		add("medium", "", "Over 150 source lines changed without test changes", "Which existing tests exercise the changed paths?")
	}
	mf, ml := s.Policy.MaxFiles, s.Policy.MaxLines
	if mf <= 0 {
		mf = 15
	}
	if ml <= 0 {
		ml = 600
	}
	if riskFiles > mf || riskLines > ml {
		add("medium", "", "Large change set", "Can independent changes be reviewed separately?")
	}
	for _, l := range layers {
		if v := impacts[l]; v != nil {
			r.Matrix = append(r.Matrix, *v)
		}
	}
	if r.Score < 0 {
		r.Score = 0
	}
	if len(r.Findings) > 0 {
		r.Rationale = fmt.Sprintf("%d risk signals require supervisor review.", len(r.Findings))
	}
	return r
}

// WithGates overlays verification outcomes on a static assessment.
func (r Report) WithGates(results []gates.Result) Report {
	r.Gates = results
	r.Themes = append([]ThemeDossier(nil), r.Themes...)
	for i := range r.Themes {
		v := &r.Themes[i].Verification
		if len(results) == 0 || len(v.TestCommands) > 0 {
			continue
		}
		messages := []string{}
		status := "passed"
		for _, g := range results {
			messages = append(messages, g.Name+" "+g.Status)
			if g.Status != "passed" {
				status = "failed"
			}
		}
		if v.Provenance != "recorded" && v.Provenance != "ai-draft" && v.Source != "dossier" {
			v.Source = "gates"
			v.Provenance = "inferred"
			v.Method = "Current checkout verification gates"
			v.Result = strings.Join(messages, ", ")
			v.Status = status
		} else if status == "failed" {
			v.Status = "failed"
			v.Result = strings.TrimSpace(v.Result + "\nCurrent checkout gates: " + strings.Join(messages, ", "))
		}
	}
	for _, g := range results {
		if g.Status != "passed" {
			r.Verdict = "HOLD"
			r.Score = min(r.Score, 65)
			r.Rationale = "Verification failed. Inspect the gate output before acceptance."
			break
		}
	}
	return r
}
func (r Report) Markdown() string {
	var b strings.Builder
	b.WriteString("# Change Themes · 变更主题\n\n")
	for _, t := range r.Themes {
		fmt.Fprintf(&b, "## 1. 主题 · %s\n\n2. 原始需求 (%s) · %s\n\n3. 修改思路 (%s) · %s\n", t.Title, t.Requirement.Source, t.Requirement.Text, t.Approach.Source, t.Approach.Summary)
		for _, h := range t.Approach.Highlights {
			fmt.Fprintf(&b, "- %s\n", h)
		}
		fmt.Fprintf(&b, "\n4. 验收方式与结果 (%s) · %s · %s %s\n%s\n", t.Verification.Source, t.Verification.Status, t.Verification.Method, t.Verification.Result, strings.Join(t.Verification.TestsTouched, ", "))
		for _, ck := range t.Verification.SessionChecks {
			fmt.Fprintf(&b, "- [%s] `%s`\n", ck.Status, ck.Command)
		}
		b.WriteByte('\n')
	}
	fmt.Fprintf(&b, "# The World — %s\n\n%s · Score %d/100 · %s\n\n%d files (+%d / -%d)\n\n## Reading order\n", r.Verdict, r.Range, r.Score, r.Rationale, len(r.Files), r.Added, r.Deleted)
	for i, f := range r.Files {
		fmt.Fprintf(&b, "%d. %s (%s)", i+1, f.Path, Layer(f.Path))
		for _, s := range f.Symbols[:min(8, len(f.Symbols))] {
			fmt.Fprintf(&b, " · %s %s", s.Change, s.Name)
		}
		b.WriteByte('\n')
	}
	if len(r.Commits) > 0 {
		b.WriteString("\n## Commits\n")
		for _, c := range r.Commits {
			fmt.Fprintf(&b, "- %.12s · %s · %s · %s\n", c.Hash, c.Subject, c.Author, c.Date)
		}
	}
	for _, group := range []struct {
		name  string
		items []Surface
	}{{"API changes", r.APIChanges}, {"Schema changes", r.SchemaChanges}} {
		if len(group.items) > 0 {
			fmt.Fprintf(&b, "\n## %s\n", group.name)
			for _, v := range group.items {
				fmt.Fprintf(&b, "- %s · %s · %s\n", v.Change, v.File, v.Declaration)
			}
		}
	}
	b.WriteString("\n## Impact matrix\n")
	for _, m := range r.Matrix {
		fmt.Fprintf(&b, "- %s · %d files · +%d/-%d\n", m.Layer, m.Files, m.Added, m.Deleted)
	}
	b.WriteString("\n## Findings\n")
	for _, f := range r.Findings {
		fmt.Fprintf(&b, "- %s · %s · %s\n", f.Severity, f.File, f.Evidence)
	}
	b.WriteString("\n## Acceptance\n")
	for _, q := range r.Checklist {
		fmt.Fprintf(&b, "- [ ] %s\n", q)
	}
	for _, g := range r.Gates {
		fmt.Fprintf(&b, "- Gate %s · %s\n", g.Name, g.Status)
	}
	if r.Brief != "" {
		b.WriteString("\n" + r.Brief + "\n")
	}
	return b.String()
}
