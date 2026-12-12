package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/zzayne/theworld/internal/analyzer"
	"github.com/zzayne/theworld/internal/demo"
	"github.com/zzayne/theworld/internal/gitdiff"
	"github.com/zzayne/theworld/internal/integrate"
	"github.com/zzayne/theworld/internal/render"
	"github.com/zzayne/theworld/internal/sessions"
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

const usage = `Usage: theworld <command> [options]

  demo      Try a built-in walkthrough outside any repository
  collect   Gather a Git change for your agent
  render    Check a guide or turn it into a standalone HTML file
  skill     Print or install the agent instructions
  sessions  Inspect local session matches
  version   Print the CLI version

Try 'theworld demo --open' or 'theworld render --help'.`

func run(args []string) (int, error) {
	if len(args) == 0 {
		return 1, fmt.Errorf("%s", usage)
	}
	ctx := context.Background()
	switch args[0] {
	case "help", "--help", "-h":
		fmt.Println(usage)
		return 0, nil
	case "demo":
		return demoCommand(args[1:])
	case "collect":
		return collect(ctx, args[1:])
	case "render":
		return renderHTML(ctx, args[1:])
	case "sessions":
		return inspectSessions(ctx, args[1:])
	case "version":
		fmt.Println("theworld 0.2.4")
		return 0, nil
	case "skill":
		return skillCommand(args[1:])
	default:
		return 1, fmt.Errorf("unknown command %q", args[0])
	}
}

func demoCommand(args []string) (int, error) {
	fs := flag.NewFlagSet("demo", flag.ContinueOnError)
	lang := fs.String("lang", "en", "zh or en")
	out := fs.String("out", "", "HTML path, or - for stdout")
	open := fs.Bool("open", false, "open the HTML file in the default browser")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0, nil
		}
		return 1, err
	}
	if fs.NArg() != 0 || (*lang != "zh" && *lang != "en") {
		return 1, fmt.Errorf("usage: theworld demo [--lang en|zh] [--out path] [--open]")
	}
	if *out == "-" && *open {
		return 1, fmt.Errorf("--open cannot be combined with --out -")
	}
	doc, err := demo.Walkthrough(*lang)
	if err != nil {
		return 1, err
	}
	return outputHTML(doc, *out, "card-gallery", *open)
}

func skillCommand(args []string) (int, error) {
	if len(args) == 0 {
		return 1, fmt.Errorf("usage: theworld skill install|print")
	}
	switch args[0] {
	case "install":
		return 0, integrate.Install(args[1:], os.Stdout)
	case "print":
		if len(args) != 1 {
			return 1, fmt.Errorf("usage: theworld skill print")
		}
		b, err := skill.Read()
		if err != nil {
			return 1, err
		}
		_, err = os.Stdout.Write(b)
		return 0, err
	default:
		return 1, fmt.Errorf("unknown skill subcommand %q", args[0])
	}
}

func addScope(fs *flag.FlagSet, o *gitdiff.Options) {
	fs.StringVar(&o.Since, "since", "", "start of commit window (today, yesterday, 7d, or Git date)")
	fs.StringVar(&o.Until, "until", "", "end of commit window (inclusive)")
	fs.StringVar(&o.Author, "author", "", "Git author pattern, or me for the configured identity")
	fs.StringVar(&o.Base, "base", "", "base commit")
	fs.StringVar(&o.Head, "head", "", "head commit")
	fs.StringVar(&o.Commit, "commit", "", "inspect one commit")
	fs.IntVar(&o.Commits, "commits", 0, "number of commits back")
	fs.BoolVar(&o.Staged, "staged", false, "index changes only")
	fs.BoolVar(&o.NoSessions, "no-sessions", false, "disable automatic local agent session collection")
}

func collect(ctx context.Context, args []string) (int, error) {
	fs := flag.NewFlagSet("collect", flag.ContinueOnError)
	var o gitdiff.Options
	addScope(fs, &o)
	withDiff := fs.Bool("with-diff", false, "include unified diffs in the JSON payload")
	file := fs.String("file", "", "return one changed file, including its diff")
	format := fs.String("format", "json", "json or markdown")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0, nil
		}
		return 1, err
	}
	if fs.NArg() != 0 || (*format != "json" && *format != "markdown") {
		return 1, fmt.Errorf("invalid arguments")
	}
	o.File = *file
	o.SkipSnapshotID = *format == "markdown"
	snap, err := gitdiff.Read(ctx, ".", o)
	if err != nil {
		return 1, err
	}
	report := analyzer.Analyze(snap)
	if *format == "markdown" && *file == "" && !*withDiff {
		fmt.Print(report.Markdown())
		return 0, nil
	}
	payload, err := analyzer.Collect(report, analyzer.CollectOptions{WithDiff: *withDiff, File: *file})
	if err != nil {
		return 1, err
	}
	if *format == "markdown" {
		fmt.Print(fileMarkdown(payload))
		return 0, nil
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return 0, enc.Encode(payload)
}

func fileMarkdown(p analyzer.CollectPayload) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n%s · %d files (+%d / -%d)\n", p.Repo, p.Range, len(p.Files), p.Added, p.Deleted)
	for _, f := range p.Files {
		fmt.Fprintf(&b, "\n## `%s`\n\n%s · +%d / -%d\n", f.Path, f.Layer, f.Added, f.Deleted)
		for _, s := range f.Symbols {
			fmt.Fprintf(&b, "- %s %s\n", s.Change, s.Name)
		}
		if f.Diff != "" {
			fmt.Fprintf(&b, "\n```diff\n%s```\n", f.Diff)
		}
	}
	return b.String()
}

func renderHTML(ctx context.Context, args []string) (int, error) {
	fs := flag.NewFlagSet("render", flag.ContinueOnError)
	var o gitdiff.Options
	addScope(fs, &o)
	in := fs.String("in", "", "guide JSON file, or - for stdin")
	check := fs.Bool("check", false, "verify the guide snapshot_id and references without writing HTML")
	share := fs.Bool("share", false, "export only the guide narrative, verification summary and explicit tour stop patches")
	out := fs.String("out", "", "HTML path, or - for stdout")
	lang := fs.String("lang", "", "zh or en")
	open := fs.Bool("open", false, "open the HTML file in the default browser")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0, nil
		}
		return 1, err
	}
	if fs.NArg() != 0 || (*lang != "" && *lang != "zh" && *lang != "en") {
		return 1, fmt.Errorf("invalid arguments")
	}
	if *out == "-" && *open {
		return 1, fmt.Errorf("--open cannot be combined with --out -")
	}
	if *check && (*out != "" || *open) {
		return 1, fmt.Errorf("--check cannot be combined with --out or --open")
	}
	guide, err := readGuide(*in)
	if err != nil {
		return 1, err
	}
	pinned := guide != nil && guide.SnapshotID != ""
	if *share && !pinned {
		return 1, fmt.Errorf("--share requires --in with a snapshot_id from theworld collect")
	}
	if *share {
		o.NoSessions = true
	}
	if *check && !pinned {
		return 1, fmt.Errorf("--check requires --in with a snapshot_id from theworld collect")
	}
	o.SkipSnapshotID = !pinned
	snap, err := gitdiff.Read(ctx, ".", o)
	if err != nil {
		return 1, err
	}
	if pinned && guide.SnapshotID != snap.SnapshotID {
		return 1, fmt.Errorf("guide snapshot_id does not match %q. Check the scope flags, run theworld collect again and review the guide against the updated changes", snap.Range)
	}
	if !pinned && !o.HasExplicitScope() && len(snap.Files) == 0 && len(snap.Commits) == 0 {
		for _, fallback := range []gitdiff.Options{{Since: "today"}, {Commits: 20}} {
			fallback.NoSessions, fallback.SkipSnapshotID = o.NoSessions, true
			alt, err := gitdiff.Read(ctx, ".", fallback)
			if err == nil && (len(alt.Commits) > 0 || len(alt.Files) > 0) {
				snap = alt
				fmt.Fprintf(os.Stderr, "theworld: clean working tree, rendering %s\n", snap.Range)
				break
			}
		}
	}
	report := analyzer.Analyze(snap)
	var doc render.Document
	if *share {
		doc = render.BuildShared(report, guide, render.Meta{Language: *lang})
	} else {
		doc = render.BuildDocument(report, guide, render.Meta{Branch: repoBranch(ctx, snap.Root), Language: *lang})
	}
	for _, warning := range doc.Warnings {
		fmt.Fprintln(os.Stderr, "theworld: warning:", warning)
	}
	if (*check || *share) && len(doc.Warnings) > 0 {
		return 1, fmt.Errorf("guide check failed with %d warning(s)", len(doc.Warnings))
	}
	if *check {
		printGuideGaps(guide, *share)
		if *share {
			printSharePreview(doc, len(snap.Files))
			return 0, nil
		}
		fmt.Fprintf(os.Stdout, "Guide checked against %s (%d files)\n", snap.Range, len(snap.Files))
		return 0, nil
	}
	name := renderName(snap.Root)
	if *share {
		name = "shared"
	}
	return outputHTML(doc, *out, name, *open)
}

// Only flag absent author input. Git can supply filenames but cannot tell us
// what the user asked for or which trade-offs were intentional.
func printGuideGaps(guide *render.GuideInput, share bool) {
	if len(guide.Themes) == 0 {
		fmt.Println("No authored themes. The page will use the automatic Git analysis.")
	}
	for i, theme := range guide.Themes {
		var gaps []string
		if strings.TrimSpace(theme.Why+theme.Input+theme.Requirement) == "" {
			gaps = append(gaps, "original need")
		}
		if strings.TrimSpace(theme.CoreIdea+theme.Approach+theme.PlainIdea) == "" && len(theme.Decisions) == 0 {
			gaps = append(gaps, "design rationale")
		}
		if len(theme.Outputs) == 0 && len(theme.Examples) == 0 {
			gaps = append(gaps, "observable outcomes")
		}
		r := theme.Reliability
		if r == nil || strings.TrimSpace(r.Summary) == "" && len(r.Checks) == 0 && (share || len(r.Verified) == 0) {
			gaps = append(gaps, "verification results")
		}
		if len(gaps) > 0 {
			fmt.Printf("Theme %d leaves these out of the authored guide: %s. Add only what the evidence supports.\n", i+1, strings.Join(gaps, ", "))
		}
	}
}

func printSharePreview(doc render.Document, total int) {
	paths := map[string]bool{}
	fmt.Println("Shared guide includes authored text, verification summaries, caveats and these full file patches:")
	for i, theme := range doc.Themes {
		fmt.Printf("  %d. %q\n", i+1, theme.Title)
		for _, file := range theme.Files {
			paths[file.Path] = true
			note := ""
			if file.Status == "?" {
				note = " (untracked)"
			}
			fmt.Printf("     %q +%d -%d%s\n", file.Path, file.Added, file.Deleted, note)
		}
	}
	fmt.Printf("%d of %d files included. No session history, ticket records, commit history, commands or command output.\n", len(paths), total)
	fmt.Println("Review the text and full patches for sensitive content before sharing.")
}

func outputHTML(doc render.Document, out, name string, open bool) (int, error) {
	page, err := render.HTML(doc)
	if err != nil {
		return 1, err
	}
	if out == "-" {
		_, err = io.WriteString(os.Stdout, page)
		return 0, err
	}
	path, err := writePage(page, out, name)
	if err != nil {
		return 1, err
	}
	fmt.Println(path)
	if open {
		u := url.URL{Scheme: "file", Path: path}
		if err := openBrowser(u.String()); err != nil {
			return 1, err
		}
	}
	return 0, nil
}

func readGuide(path string) (*render.GuideInput, error) {
	if path == "" {
		return nil, nil
	}
	var r io.Reader
	if path == "-" {
		r = os.Stdin
	} else {
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		r = f
	}
	var guide render.GuideInput
	if err := json.NewDecoder(r).Decode(&guide); err != nil {
		return nil, fmt.Errorf("guide json: %w", err)
	}
	return &guide, nil
}

func writePage(page, out, repo string) (string, error) {
	if out == "" {
		pattern := fmt.Sprintf("theworld-%s-%s-*.html", repo, time.Now().Format("20060102-150405"))
		file, err := os.CreateTemp("", pattern)
		if err != nil {
			return "", err
		}
		_, err = file.WriteString(page)
		if closeErr := file.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			os.Remove(file.Name())
			return "", err
		}
		return filepath.Abs(file.Name())
	}
	abs, err := filepath.Abs(out)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0755); err != nil {
		return "", err
	}
	if err := os.WriteFile(abs, []byte(page), 0600); err != nil {
		return "", err
	}
	return abs, nil
}

func renderName(root string) string {
	name := filepath.Base(root)
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), "-.")
	if out == "" {
		return "repo"
	}
	return out
}

func repoBranch(ctx context.Context, root string) string {
	if root == "" {
		return ""
	}
	for _, args := range [][]string{
		{"symbolic-ref", "--quiet", "--short", "HEAD"},
		{"rev-parse", "--short", "HEAD"},
	} {
		c := exec.CommandContext(ctx, "git", append([]string{"-C", root}, args...)...)
		b, err := c.Output()
		if err == nil {
			return strings.TrimSpace(string(b))
		}
	}
	return ""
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
	if fs.NArg() != 0 || (*format != "text" && *format != "json") {
		return 1, fmt.Errorf("invalid arguments")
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

func openBrowser(target string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", "", target)
	case "darwin":
		cmd = exec.Command("open", target)
	default:
		cmd = exec.Command("xdg-open", target)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}
