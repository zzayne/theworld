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
	"runtime"
	"strings"
	"time"

	"github.com/zzayne/theworld/internal/ai"
	"github.com/zzayne/theworld/internal/analyzer"
	"github.com/zzayne/theworld/internal/extmcp"
	"github.com/zzayne/theworld/internal/gitdiff"
	"github.com/zzayne/theworld/internal/integrate"
	"github.com/zzayne/theworld/internal/mcp"
	"github.com/zzayne/theworld/internal/sessions"
	"github.com/zzayne/theworld/internal/tickets"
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
		return 1, fmt.Errorf("usage: theworld ui|tour|freeze|sessions|connectors|mcp|skill|version")
	}
	ctx := context.Background()
	switch args[0] {
	case "sessions":
		return inspectSessions(ctx, args[1:])
	case "connectors":
		return manageConnectors(ctx, args[1:])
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
	case "ui", "tour", "freeze":
	default:
		return 1, fmt.Errorf("unknown command %q", args[0])
	}
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "Usage: theworld %s [options]\n", args[0])
		fs.PrintDefaults()
		fmt.Fprintln(fs.Output(), "Examples:\n  theworld tour --since today\n  theworld tour --since 7d --author me\n  theworld ui --since 2026-12-01 --until 2026-12-08")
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
	fetchTickets := fs.Bool("fetch-tickets", false, "fetch uncached ticket context from configured external MCP connectors")
	brief := fs.Bool("ai", false, "request architectural brief")
	format := fs.String("format", "text", "text, json or markdown")
	open := fs.Bool("open", false, "open UI in default browser")
	port := fs.Int("port", 4173, "loopback port")
	if e := fs.Parse(args[1:]); e != nil {
		if e == flag.ErrHelp {
			return 0, nil
		}
		return 1, e
	}
	if fs.NArg() != 0 || (*format != "text" && *format != "markdown" && *format != "json") {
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
	if *fetchTickets {
		if ids := analyzer.AllTicketIDs(r); len(ids) > 0 && len(s.Connectors) > 0 {
			if _, err := tickets.FetchForIDs(ctx, s.Root, s.Connectors, ids, false); err != nil {
				return 1, err
			}
			s.Tickets, e = tickets.LoadCache(ctx, s.Root)
			if e != nil {
				return 1, e
			}
			r = analyzer.Analyze(s)
		}
	}
	if *brief {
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
		fmt.Print(strings.NewReplacer("#### ", "", "### ", "", "## ", "", "# ", "", "**", "").Replace(r.Markdown()))
	}
	return 0, nil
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
		fmt.Printf("  [%s %s] %s | branch=%s | files=%d commands=%d | %s\n", ep.Agent, ep.TurnID, ts, branch, len(ep.Files), len(ep.Checks), prompt)
	}
	return 0, nil
}

func manageConnectors(ctx context.Context, args []string) (int, error) {
	sub := "list"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		sub = args[0]
		args = args[1:]
	}
	fs := flag.NewFlagSet("connectors "+sub, flag.ContinueOnError)
	format := fs.String("format", "text", "text or json")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0, nil
		}
		return 1, err
	}
	root, _ := gitdiff.Root(ctx, ".")
	all, err := extmcp.Load(ctx, root)
	if err != nil {
		return 1, err
	}
	find := func(id string) (extmcp.Connector, error) {
		for _, c := range all {
			if c.ID == id || strings.EqualFold(c.Name, id) {
				return c, nil
			}
		}
		return extmcp.Connector{}, fmt.Errorf("connector %q not found", id)
	}
	switch sub {
	case "list":
		cfgPath, _ := extmcp.GlobalConfigPath()
		safe := extmcp.Redacted(all)
		if *format == "json" {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return 0, enc.Encode(map[string]any{"config_path": cfgPath, "connectors": safe})
		}
		fmt.Printf("Config: %s\n", cfgPath)
		if len(safe) == 0 {
			fmt.Println("No external MCP connectors configured.")
			return 0, nil
		}
		for _, c := range safe {
			state := "disabled"
			if c.Enabled {
				state = "enabled"
			}
			target := c.URL
			if target == "" {
				target = c.Command
			}
			fmt.Printf("  %-14s %-8s %-6s tool=%-18s pattern=%s  %s\n", c.ID, state, c.Transport, c.Tool, c.EffectivePattern(), target)
		}
		return 0, nil
	case "discover":
		if fs.NArg() != 1 {
			return 1, fmt.Errorf("usage: theworld connectors discover <connector-id>")
		}
		c, err := find(fs.Arg(0))
		if err != nil {
			return 1, err
		}
		tools, err := extmcp.Discover(ctx, c)
		if err != nil {
			return 1, err
		}
		if *format == "json" {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return 0, enc.Encode(tools)
		}
		fmt.Printf("Tools on %s (%d):\n", c.Name, len(tools))
		for _, t := range tools {
			fmt.Printf("  - %s", t.Name)
			if t.Description != "" {
				fmt.Printf(" · %s", strings.ReplaceAll(t.Description, "\n", " "))
			}
			fmt.Println()
		}
		return 0, nil
	case "test":
		if fs.NArg() != 2 {
			return 1, fmt.Errorf("usage: theworld connectors test <connector-id> <ticket-id>")
		}
		c, err := find(fs.Arg(0))
		if err != nil {
			return 1, err
		}
		res, err := tickets.FetchOne(ctx, c, fs.Arg(1))
		if *format == "json" {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(res)
			if err != nil {
				return 1, err
			}
			return 0, nil
		}
		if err != nil {
			return 1, err
		}
		fmt.Printf("Ticket: %s\n", res.ID)
		if res.Title != "" {
			fmt.Printf("Title:  %s\n", res.Title)
		}
		if res.Status != "" {
			fmt.Printf("Status: %s\n", res.Status)
		}
		if res.Priority != "" {
			fmt.Printf("Priority: %s\n", res.Priority)
		}
		if res.Assignee != "" {
			fmt.Printf("Assignee: %s\n", res.Assignee)
		}
		if res.URL != "" {
			fmt.Printf("URL:    %s\n", res.URL)
		}
		if res.Summary != "" {
			fmt.Printf("\n%s\n", res.Summary)
		}
		return 0, nil
	default:
		return 1, fmt.Errorf("usage: theworld connectors [list|discover <id>|test <id> <ticket-id>]")
	}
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
