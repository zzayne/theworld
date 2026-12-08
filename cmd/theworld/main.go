package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/zzayne/theworld/internal/ai"
	"github.com/zzayne/theworld/internal/analyzer"
	"github.com/zzayne/theworld/internal/gates"
	"github.com/zzayne/theworld/internal/gitdiff"
	"github.com/zzayne/theworld/internal/integrate"
	"github.com/zzayne/theworld/internal/mcp"
	"github.com/zzayne/theworld/internal/policy"
	"github.com/zzayne/theworld/internal/sessions"
	"github.com/zzayne/theworld/internal/ui"
	skill "github.com/zzayne/theworld/skills/theworld"
)

func main() {
	n, e := run(os.Args[1:])
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	os.Exit(n)
}
func run(args []string) (int, error) {
	if len(args) == 0 {
		return 1, fmt.Errorf("usage: theworld init|freeze|check|ui|sessions|mcp|skill|version")
	}
	ctx := context.Background()
	switch args[0] {
	case "init":
		return initRepo(ctx, args[1:])
	case "sessions":
		return inspectSessions(ctx, args[1:])
	case "version":
		fmt.Println("theworld 0.1.0")
		return 0, nil
	case "skill", "mcp":
		if len(args) >= 2 && args[1] == "install" {
			return 0, integrate.Install(args[0], args[2:], os.Stdout)
		}
		if args[0] == "skill" && len(args) == 2 && args[1] == "print" {
			b, e := skill.Read()
			if e != nil {
				return 1, e
			}
			_, e = os.Stdout.Write(b)
			return 0, e
		}
		if args[0] != "mcp" || !(len(args) == 1 || len(args) == 2 && args[1] == "serve") {
			return 1, fmt.Errorf("unknown %s subcommand", args[0])
		}
		return 0, mcp.Serve(ctx, ".", os.Stdin, os.Stdout)
	case "ui", "check", "freeze":
	default:
		return 1, fmt.Errorf("unknown command %q", args[0])
	}
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "Usage: theworld %s [options]\n", args[0])
		fs.PrintDefaults()
		fmt.Fprintln(fs.Output(), "Examples:\n  theworld freeze --since today\n  theworld freeze --since 7d --author me\n  theworld ui --since 2026-12-01 --until 2026-12-08")
	}
	var o gitdiff.Options
	fs.StringVar(&o.Since, "since", "", "start of commit window (today, yesterday, 7d, or Git date)")
	fs.StringVar(&o.Until, "until", "", "end of commit window (inclusive)")
	fs.StringVar(&o.Author, "author", "", "Git author pattern, or me for the configured identity")
	fs.StringVar(&o.Base, "base", "", "base commit")
	fs.StringVar(&o.Head, "head", "", "head commit")
	fs.StringVar(&o.Commit, "commit", "", "inspect one commit")
	fs.IntVar(&o.Commits, "commits", 0, "number of commits back")
	fs.BoolVar(&o.Staged, "staged", false, "index changes only")
	fs.BoolVar(&o.NoSessions, "no-sessions", false, "disable automatic local agent session collection")
	checks := fs.Bool("run-gates", false, "execute checkout verification commands")
	audit := fs.Bool("ai", false, "request architectural brief")
	format := fs.String("format", "text", "text, json or markdown")
	fail := fs.String("fail-on", "", "high or critical")
	open := fs.Bool("open", false, "open UI in default browser")
	port := fs.Int("port", 4173, "loopback port")
	if e := fs.Parse(args[1:]); e != nil {
		if e == flag.ErrHelp {
			return 0, nil
		}
		return 1, e
	}
	if fs.NArg() != 0 || (*fail != "" && *fail != "high" && *fail != "critical") || (*format != "text" && *format != "markdown" && *format != "json") {
		return 1, fmt.Errorf("invalid arguments")
	}
	read := gitdiff.Read
	if args[0] == "ui" {
		read = gitdiff.ReadWorkbench
	}
	s, e := read(ctx, ".", o)
	if e != nil {
		return 1, e
	}
	// When launching the interactive UI with no explicit scope flags and a clean
	// working tree, automatically surface recent themes (today, then last 20 commits).
	if args[0] == "ui" && (o == gitdiff.Options{} || o == gitdiff.Options{NoSessions: true}) && len(s.Files) == 0 && len(s.Commits) == 0 {
		for _, fallback := range []gitdiff.Options{{Since: "today", NoSessions: o.NoSessions}, {Commits: 20, NoSessions: o.NoSessions}} {
			if alt, err := read(ctx, ".", fallback); err == nil && (len(alt.Commits) > 0 || len(alt.Files) > 0) {
				s = alt
				break
			}
		}
	}
	r := analyzer.Analyze(s)
	if *checks {
		results, e := gates.Run(ctx, s.Root)
		if e != nil {
			return 1, e
		}
		r = r.WithGates(results)
	}
	if *audit {
		r.Brief, e = ai.Brief(ctx, r)
		if e != nil {
			return 1, e
		}
	}
	if args[0] == "ui" {
		l, e := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", *port))
		if e != nil {
			return 1, e
		}
		host := l.Addr().String()
		fmt.Fprintln(os.Stderr, "The World at http://"+host)
		if *open {
			if err := openBrowser("http://" + host); err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
		}
		srv := http.Server{Handler: ui.Handler(r, host), ReadHeaderTimeout: 5 * time.Second}
		return 0, srv.Serve(l)
	}
	switch *format {
	case "json":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if e = enc.Encode(r); e != nil {
			return 1, e
		}
	case "markdown":
		fmt.Print(r.Markdown())
	default:
		plain := strings.NewReplacer("## ", "", "# ", "", "- [ ] ", "☐ ").Replace(r.Markdown())
		if _, off := os.LookupEnv("NO_COLOR"); args[0] == "freeze" && !off && terminal(os.Stdout) {
			plain = colorize(plain, r.Verdict)
		}
		fmt.Print(plain)
	}
	for _, g := range r.Gates {
		if g.Status != "passed" {
			return 1, nil
		}
	}
	for _, f := range r.Findings {
		if *fail != "" && (f.Severity == "critical" || *fail == "high" && f.Severity == "high") {
			return 2, nil
		}
	}
	return 0, nil
}

func initRepo(ctx context.Context, args []string) (int, error) {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	force := fs.Bool("force", false, "replace existing policy")
	if err := fs.Parse(args); err != nil {
		return 1, err
	}
	if fs.NArg() != 0 {
		return 1, fmt.Errorf("unexpected init arguments")
	}
	data, err := policy.Init(ctx, ".", *force)
	fmt.Print(data)
	return 0, err
}

func inspectSessions(ctx context.Context, args []string) (int, error) {
	fs := flag.NewFlagSet("sessions", flag.ContinueOnError)
	format := fs.String("format", "text", "text or json")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0, nil
		}
		return 1, err
	}
	root, err := gitdiff.Root(ctx, ".")
	if err != nil {
		return 1, err
	}
	diag, err := sessions.Inspect(ctx, root, sessions.Options{})
	if err != nil {
		return 1, err
	}
	if *format == "json" {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return 0, enc.Encode(diag)
	}
	fmt.Printf("Repo: %s (%s)\n", diag.RepoName, diag.RepoRoot)
	if diag.RemoteURL != "" {
		fmt.Printf("Remote: %s\n", diag.RemoteURL)
	}
	fmt.Printf("Worktrees (%d): %s\n", len(diag.Worktrees), strings.Join(diag.Worktrees, ", "))
	fmt.Println("\nSources:")
	for _, s := range diag.Sources {
		state := "missing"
		if s.Exists {
			state = fmt.Sprintf("scanned %d, matched %d", s.Scanned, s.Matched)
		}
		fmt.Printf("  %-12s %s (%s)\n", s.Agent, state, s.Dir)
	}
	fmt.Printf("\nMatched episodes (%d):\n", len(diag.Episodes))
	for i, ep := range diag.Episodes {
		if i >= 20 {
			fmt.Printf("  ... and %d more\n", len(diag.Episodes)-20)
			break
		}
		ts := ep.EndedAt
		if ts == "" {
			ts = ep.StartedAt
		}
		if len(ts) > 19 {
			ts = ts[:19]
		}
		prompt := strings.ReplaceAll(ep.Prompt, "\n", " ")
		if r := []rune(prompt); len(r) > 64 {
			prompt = string(r[:64]) + "…"
		}
		branch := ep.Branch
		if branch == "" {
			branch = "-"
		}
		fmt.Printf("  [%s] %s | branch=%s | files=%d checks=%d | %s\n", ep.Agent, ts, branch, len(ep.Files), len(ep.Checks), prompt)
	}
	return 0, nil
}
func openBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", "", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}

var tokens = regexp.MustCompile(`(?:\+|-)\d+|\b(?:critical|high|medium|low|added|removed|modified)\b|API changes|Schema changes|Commits`)

func colorize(s, verdict string) string {
	colors := map[string]string{"critical": "31;1", "high": "31", "medium": "33", "low": "36", "added": "2", "removed": "2", "modified": "2"}
	s = tokens.ReplaceAllStringFunc(s, func(v string) string {
		color := colors[v]
		if color == "" {
			color = "36;1"
			if v[0] == '+' {
				color = "32"
			} else if v[0] == '-' {
				color = "31"
			}
		}
		return "\033[" + color + "m" + v + "\033[0m"
	})
	badge := map[string]string{"CLEAR": "42;30", "HOLD": "41;97", "REVIEW_REQUIRED": "43;30"}[verdict]
	return strings.Replace(s, verdict, "\033["+badge+"m "+verdict+" \033[0m", 1)
}
