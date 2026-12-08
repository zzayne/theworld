package gates

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/zzayne/theworld/internal/sessions"
)

type Target struct {
	Tool, Path string
	Tests      []string
}

var testName = regexp.MustCompile(`^Test[A-Za-z0-9_]*$`)
var literalArg = regexp.MustCompile(`^[A-Za-z0-9_./-]+$`)

func (t Target) argv() ([]string, error) {
	p := t.Path
	if !filepath.IsLocal(p) || strings.ContainsAny(p, "\x00\r\n") || strings.HasPrefix(p, "-") || strings.Contains(p, "..") || filepath.IsAbs(p) || filepath.Clean(p) != p {
		return nil, fmt.Errorf("invalid test path %q", p)
	}
	switch t.Tool {
	case "go":
		pkg := "./" + p
		if p == "." {
			pkg = "."
		}
		args := []string{"go", "test", pkg}
		for _, name := range t.Tests {
			if !testName.MatchString(name) {
				return nil, fmt.Errorf("invalid test name")
			}
		}
		if names := strings.Join(t.Tests, "|"); names != "" && len(names) <= 512 {
			args = []string{"go", "test", "-v", pkg, "-run", "^(" + names + ")$"}
		}
		return args, nil
	case "node":
		if strings.HasSuffix(p, ".test.js") || strings.HasSuffix(p, ".test.mjs") {
			return []string{"node", "--test", p}, nil
		}
	case "swift":
		if p == "." {
			return []string{"swift", "test"}, nil
		}
	}
	return nil, fmt.Errorf("invalid test target")
}
func (t Target) Command() string {
	args, err := t.argv()
	if err != nil {
		return ""
	}
	for i, arg := range args {
		if len(args) == 6 && i == 5 {
			args[i] = fmt.Sprintf("%q", arg)
		} else if !literalArg.MatchString(arg) {
			args[i] = "'" + strings.ReplaceAll(arg, "'", "'\"'\"'") + "'"
		}
	}
	return strings.Join(args, " ")
}
func RunTargets(ctx context.Context, root string, targets []Target) ([]sessions.Check, error) {
	base, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, err
	}
	var commands [][]string
	for _, t := range targets {
		args, err := t.argv()
		if err != nil {
			return nil, err
		}
		resolved, err := filepath.EvalSymlinks(filepath.Join(base, t.Path))
		if err != nil {
			return nil, err
		}
		rel, err := filepath.Rel(base, resolved)
		if err != nil || rel != "." && !filepath.IsLocal(rel) {
			return nil, fmt.Errorf("test path outside repository")
		}
		commands = append(commands, args)
	}
	var checks []sessions.Check
	for i, args := range commands {
		start := time.Now()
		c, cancel := context.WithTimeout(ctx, 90*time.Second)
		cmd := exec.CommandContext(c, args[0], args[1:]...)
		cmd.Dir = root
		if args[0] == "go" {
			cmd.Env = append(os.Environ(), "GOFLAGS="+strings.TrimSpace(os.Getenv("GOFLAGS")+" -count=1"))
		}
		cmd.WaitDelay = time.Second
		isolate(cmd)
		var log tail
		cmd.Stdout = &log
		cmd.Stderr = &log
		status := "passed"
		if err := cmd.Run(); err != nil {
			status = "failed"
			fmt.Fprintf(&log, "\n%v", err)
		} else if args[0] == "go" && (strings.Contains(string(log), "[no tests to run]") || strings.Contains(string(log), "[no test files]")) {
			status = "failed"
			fmt.Fprint(&log, "\nNo matching tests executed")
		}
		cancel()
		checks = append(checks, sessions.Check{Command: targets[i].Command(), Status: status, Output: strings.TrimSpace(string(log)), DurationMS: time.Since(start).Milliseconds(), Timestamp: start.UTC().Format(time.RFC3339)})
	}
	return checks, nil
}
