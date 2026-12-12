package sessions

import (
	"encoding/json"
	"maps"
	"net/url"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

var codexExitLine = regexp.MustCompile(`(?im)^(?:Command exited with code|Process exited with code|Exit code:?)\s+(-?\d+)[ \t]*\r?$`)

func legacyCodexCheck(cmd, output, timestamp string) (Check, bool) {
	if !isDirectCheck(cmd) {
		return Check{}, false
	}
	var result struct {
		Output   string `json:"output"`
		Metadata struct {
			Exit *int `json:"exit_code"`
		} `json:"metadata"`
	}
	passed := false
	if strings.HasPrefix(output, "{") && json.Unmarshal([]byte(output), &result) == nil && result.Metadata.Exit != nil {
		passed = *result.Metadata.Exit == 0
		output = result.Output
	} else {
		header, _, _ := strings.Cut(output, "\nOutput:")
		match := codexExitLine.FindStringSubmatch(header)
		if match == nil {
			return Check{}, false
		}
		passed = match[1] == "0"
	}
	status := "failed"
	if passed {
		status = "passed"
	}
	return Check{Command: Redact(strings.TrimSpace(cmd)), Timestamp: timestamp, Status: status, Output: summarizeCheckOutput(output)}, true
}

// Desktop emits an item for each actual process or patch, including calls
// made inside a batch of tools. The outer tool's success describes the batch.
type codexCompletedItem struct {
	Type     string   `json:"type"`
	Status   string   `json:"status"`
	Command  []string `json:"command"`
	Cwd      string   `json:"cwd"`
	Output   string   `json:"aggregated_output"`
	Exit     *int     `json:"exit_code"`
	Duration struct {
		Seconds int64 `json:"secs"`
		Nanos   int64 `json:"nanos"`
	} `json:"duration"`
	Changes map[string]struct {
		MovePath string `json:"move_path"`
	} `json:"changes"`
}

func (item codexCompletedItem) changedPaths() []string {
	paths := slices.Sorted(maps.Keys(item.Changes))
	for _, p := range paths {
		if dest := item.Changes[p].MovePath; dest != "" {
			paths = append(paths, dest)
		}
	}
	return paths
}

func (item codexCompletedItem) repoDir(root string) (string, bool) {
	cwd := item.Cwd
	if cwd == "" {
		return ".", true
	}
	if strings.HasPrefix(cwd, "file:") {
		u, err := url.Parse(cwd)
		if err != nil || (u.Host != "" && u.Host != "localhost") || u.Path == "" {
			return "", false
		}
		cwd = filepath.FromSlash(u.Path)
		if p := strings.TrimPrefix(u.Path, "/"); filepath.VolumeName(p) != "" {
			cwd = filepath.FromSlash(p)
		}
	}
	cwd = cleanPath(cwd)
	if !pathWithin(cwd, root) {
		return "", false
	}
	rel, err := filepath.Rel(root, cwd)
	return filepath.ToSlash(rel), err == nil
}

func codexCommandLine(argv []string) string {
	if len(argv) == 3 && (argv[1] == "-lc" || argv[1] == "-c") {
		switch filepath.Base(argv[0]) {
		case "sh", "bash", "zsh", "fish", "ksh":
			return argv[2]
		}
	}
	return strings.Join(argv, " ")
}

func (item codexCompletedItem) check(cmd, root, timestamp string) (Check, bool) {
	if item.Exit == nil || (item.Status != "completed" && item.Status != "failed") || !isDirectCheck(cmd) {
		return Check{}, false
	}
	dir, ok := item.repoDir(root)
	if !ok {
		return Check{}, false
	}
	if dir != "." {
		cmd = "cd " + strconv.Quote(dir) + " && " + cmd
	}
	status := "passed"
	if *item.Exit != 0 || item.Status == "failed" {
		status = "failed"
	}
	return Check{
		Command: Redact(strings.TrimSpace(cmd)), Timestamp: timestamp,
		Output: summarizeCheckOutput(item.Output), Status: status,
		DurationMS: item.Duration.Seconds*1000 + item.Duration.Nanos/int64(time.Millisecond),
	}, true
}

// Count a shell result only when the exit code belongs to the verification
// command itself. In particular, a search for "go test" or a pipeline ending
// in "tail" does not establish that tests passed.
func isDirectCheck(cmd string) bool {
	cmd = strings.TrimSpace(cmd)
	var quote rune
	escaped := false
	for _, ch := range cmd {
		switch {
		case escaped:
			escaped = false
		case ch == '\\' && quote != '\'':
			escaped = true
		case quote != 0:
			if ch == quote {
				quote = 0
			}
		case ch == '\'' || ch == '"':
			quote = ch
		case strings.ContainsRune(";|&<>\n`", ch):
			return false
		}
	}
	if quote != 0 || escaped {
		return false
	}
	words := strings.Fields(envPrefixRe.ReplaceAllString(cmd, ""))
	if len(words) == 0 {
		return false
	}
	words[0] = filepath.Base(words[0])
	line := strings.Join(words, " ")
	for _, name := range verificationCommands {
		if line == name || strings.HasPrefix(line, name+" ") {
			return true
		}
	}
	return false
}
