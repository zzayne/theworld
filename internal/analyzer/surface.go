package analyzer

import (
	"encoding/json"
	"path"
	"regexp"
	"sort"
	"strings"

	"github.com/zzayne/theworld/internal/gitdiff"
)

func ignored(file string, patterns []string) bool {
	for _, p := range patterns {
		p = strings.TrimPrefix(p, "./")
		if p == "" {
			continue
		}
		prefix := strings.TrimSuffix(strings.TrimSuffix(p, "/**"), "/")
		if file == prefix || strings.HasPrefix(file, prefix+"/") {
			return true
		}
		if globPath(strings.Split(p, "/"), strings.Split(file, "/")) {
			return true
		}
	}
	return false
}

// A double star consumes any number of complete path components.
func globPath(pattern, parts []string) bool {
	for len(pattern) > 0 {
		if pattern[0] == "**" {
			if len(pattern) == 1 {
				return true
			}
			for i := range len(parts) + 1 {
				if globPath(pattern[1:], parts[i:]) {
					return true
				}
			}
			return false
		}
		if len(parts) == 0 {
			return false
		}
		ok, _ := path.Match(pattern[0], parts[0])
		if !ok {
			return false
		}
		pattern, parts = pattern[1:], parts[1:]
	}
	return len(parts) == 0
}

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

var requirement = regexp.MustCompile(`^[A-Za-z0-9][\w.-]*`)
var quoted = regexp.MustCompile(`["']([A-Za-z0-9][\w.-]*)[^"']*["']`)

func manifestNames(name, src string) map[string]bool {
	out := map[string]bool{}
	if name == "package.json" {
		var sections map[string]json.RawMessage
		json.Unmarshal([]byte(src), &sections)
		for _, k := range []string{"dependencies", "devDependencies", "peerDependencies", "optionalDependencies"} {
			var deps map[string]any
			json.Unmarshal(sections[k], &deps)
			for dep := range deps {
				out[dep] = true
			}
		}
		return out
	}
	section := ""
	array := false
	block := false
	for _, line := range strings.Split(src, "\n") {
		line = strings.TrimSpace(strings.SplitN(line, "#", 2)[0])
		if line == "" {
			continue
		}
		switch name {
		case "requirements.txt":
			if dep := requirement.FindString(line); dep != "" {
				out[strings.ToLower(dep)] = true
			}
		case "go.mod":
			if line == "require (" {
				block = true
				continue
			}
			if line == ")" {
				block = false
			}
			if !block && !strings.HasPrefix(line, "require ") {
				continue
			}
			v := strings.Fields(strings.TrimPrefix(line, "require "))
			if len(v) >= 2 && strings.HasPrefix(v[1], "v") {
				out[v[0]] = true
			}
		case "Cargo.toml", "pyproject.toml":
			if strings.HasPrefix(line, "[") {
				section = strings.Trim(line, "[]")
				array = false
				continue
			}
			k, v, ok := strings.Cut(line, "=")
			k = strings.Trim(strings.TrimSpace(k), "\"'")
			v = strings.TrimSpace(v)
			if name == "pyproject.toml" && ((section == "project" && k == "dependencies") || section == "project.optional-dependencies" || section == "dependency-groups") && ok && strings.HasPrefix(v, "[") {
				array = true
				line = v
			}
			if array {
				for _, m := range quoted.FindAllStringSubmatch(line, -1) {
					out[strings.ToLower(m[1])] = true
				}
				array = !strings.HasSuffix(line, "]")
				continue
			}
			if ok && (section == "dependencies" || strings.HasSuffix(section, ".dependencies") || strings.HasSuffix(section, "-dependencies")) && k != "python" {
				out[k] = true
			}
		}
	}
	return out
}
func dependencies(f gitdiff.File) []string {
	name := path.Base(f.Path)
	switch name {
	case "go.mod", "package.json", "Cargo.toml", "pyproject.toml", "requirements.txt":
	default:
		return nil
	}
	d := f.ManifestDiff
	if d == "" {
		d = f.Diff
	}
	var old, now strings.Builder
	for _, l := range strings.Split(d, "\n") {
		if len(l) == 0 || strings.HasPrefix(l, "+++ ") || strings.HasPrefix(l, "--- ") {
			continue
		}
		switch l[0] {
		case ' ', '+':
			now.WriteString(l[1:] + "\n")
		}
		switch l[0] {
		case ' ', '-':
			old.WriteString(l[1:] + "\n")
		}
	}
	before := manifestNames(name, old.String())
	var added []string
	for dep := range manifestNames(name, now.String()) {
		if !before[dep] {
			added = append(added, dep)
		}
	}
	sort.Strings(added)
	return added
}
