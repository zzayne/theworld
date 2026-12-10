package analyzer

import (
	"regexp"
	"strings"

	"github.com/zzayne/theworld/internal/gitdiff"
)

var method = regexp.MustCompile("(?i)^(GET|POST|PUT|PATCH|DELETE)\\s+(/[^\\s`'\";]*)")
var handler = regexp.MustCompile(`(?i)\b(HandleFunc|get|post|put|patch|delete)\s*\(\s*["']([^"']+)["']`)
var ddl = regexp.MustCompile("(?i)\\b(?:CREATE\\s+(?:UNIQUE\\s+)?INDEX|(?:CREATE|ALTER|DROP)\\s+TABLE)\\s+(?:(?:IF (?:NOT )?EXISTS)\\s+)?[\\w.\"`\\[\\]-]+")

func surfaces(r *Report, f gitdiff.File) {
	for _, line := range strings.Split(f.Diff, "\n") {
		if len(line) < 2 || !strings.ContainsRune("+-", rune(line[0])) {
			continue
		}
		change := "added"
		if line[0] == '-' {
			change = "removed"
		}
		src := strings.TrimSpace(line[1:])
		api := method.FindString(src)
		if m := handler.FindStringSubmatch(src); m != nil {
			if strings.EqualFold(m[1], "HandleFunc") {
				api = m[2]
			} else if strings.HasPrefix(m[2], "/") {
				api = strings.ToUpper(m[1]) + " " + m[2]
			}
		}
		if api != "" {
			r.APIChanges = append(r.APIChanges, Surface{f.Path, change, api})
		}
		for _, s := range ddl.FindAllString(src, -1) {
			r.SchemaChanges = append(r.SchemaChanges, Surface{f.Path, change, s})
		}
	}
}
