// Package gitdiff reads repository-relative changes without updating the index.
package gitdiff

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/zzayne/theworld/internal/dossier"
	"github.com/zzayne/theworld/internal/extmcp"
	"github.com/zzayne/theworld/internal/sessions"
	"github.com/zzayne/theworld/internal/tickets"
)

type Options struct {
	Commit     string `json:"commit,omitempty"`
	Since      string `json:"since,omitempty"`
	Until      string `json:"until,omitempty"`
	Author     string `json:"author,omitempty"`
	Base, Head string
	Staged     bool
	Commits    int
	NoSessions bool `json:"no_sessions,omitempty"`
}
type Symbol struct{ Name, Change string }
type File struct {
	Path, Status, Diff string
	Layer              string
	Added, Deleted     int
	Binary             bool
	Symbols            []Symbol
}
type Commit struct {
	Hash, Subject, Author, Date, Body string
	Files                             []string
	Parents                           []string
}
type Snapshot struct {
	SharedChanges map[string]map[string]File `json:"-"`
	Dossiers      []dossier.Dossier          `json:"-"`
	Sessions      []sessions.Episode         `json:"-"`
	Tickets       map[string]tickets.Context `json:"-"`
	Connectors    []extmcp.Connector         `json:"-"`
	Commits       []Commit
	Options       Options `json:"-"`
	Root, Range   string
	Files         []File
}

func git(ctx context.Context, dir string, args ...string) (string, error) {
	c := exec.CommandContext(ctx, "git", append([]string{"--literal-pathspecs", "-c", "color.ui=false"}, args...)...)
	c.Dir = dir
	c.Env = append(os.Environ(), "LC_ALL=C")
	b, e := c.Output()
	if e != nil {
		return "", fmt.Errorf("git %s: %w", args[0], e)
	}
	return string(b), nil
}
func Read(ctx context.Context, dir string, o Options) (Snapshot, error) {
	s, err := read(ctx, dir, o)
	if err != nil {
		return s, err
	}
	err = captureShared(ctx, &s)
	return s, err
}

// ReadWorkbench includes the full scope membership for interactive browsing.
func ReadWorkbench(ctx context.Context, dir string, o Options) (Snapshot, error) {
	return Read(ctx, dir, o)
}

func isTempRepo(root string) bool {
	if os.Getenv("THEWORLD_SCAN_TEMP_SESSIONS") == "1" {
		return false
	}
	tmp := filepath.Clean(os.TempDir())
	if resolved, err := filepath.EvalSymlinks(tmp); err == nil {
		tmp = resolved
	}
	r := filepath.Clean(root)
	if resolved, err := filepath.EvalSymlinks(r); err == nil {
		r = resolved
	}
	return r == tmp || strings.HasPrefix(r, tmp+string(filepath.Separator))
}

func read(ctx context.Context, dir string, o Options) (Snapshot, error) {
	s := Snapshot{Range: "Working tree", Files: []File{}}
	root, e := git(ctx, dir, "rev-parse", "--show-toplevel")
	if e != nil {
		return s, e
	}
	s.Root = strings.TrimSuffix(root, "\n")
	s.Options = o
	s.Dossiers, e = dossier.Load(ctx, s.Root)
	if e != nil {
		return s, e
	}
	if !o.NoSessions && !isTempRepo(s.Root) {
		s.Sessions, _ = sessions.Collect(ctx, s.Root, sessions.Options{})
	}
	s.Tickets, _ = tickets.LoadCache(ctx, s.Root)
	s.Connectors, _ = extmcp.Load(ctx, s.Root)
	run := func(a ...string) (string, error) { return git(ctx, s.Root, a...) }
	ref := func(v string) (string, error) {
		x, e := run("rev-parse", "--verify", "--end-of-options", v+"^{commit}")
		return strings.TrimSpace(x), e
	}
	a := []string{"diff", "--no-ext-diff", "--no-textconv", "--no-renames", "--no-color"}
	if o.Commit != "" {
		if o != (Options{Commit: o.Commit, NoSessions: o.NoSessions}) {
			return s, fmt.Errorf("incompatible revision options")
		}
		hash, err := ref(o.Commit)
		if err != nil {
			return s, err
		}
		data, err := run("log", "-1", "--no-show-signature", "--format=%h%x00%s%x00%an%x00%aI%x00%P%x00%b", hash, "--")
		if err != nil {
			return s, err
		}
		fields := strings.Split(strings.TrimSuffix(data, "\n"), "\x00")
		s.Commits = []Commit{{hash, fields[1], fields[2], fields[3], fields[5], nil, strings.Fields(fields[4])}}
		s.Range = "commit " + fields[0]
		base := ""
		if parents := strings.Fields(fields[4]); len(parents) > 0 {
			base = parents[0]
		} else {
			base, err = run("hash-object", "-t", "tree", "--stdin")
			if err != nil {
				return s, err
			}
		}
		s.Files, err = readFiles(run, append(a, strings.TrimSpace(base), hash))
		for _, f := range s.Files {
			s.Commits[0].Files = append(s.Commits[0].Files, f.Path)
		}
		return s, err
	}
	if o.Commits < 0 || o.Staged && (o.Base != "" || o.Head != "" || o.Commits != 0) || o.Commits != 0 && (o.Base != "" || o.Head != "") {
		return s, fmt.Errorf("incompatible revision options")
	}
	working := !o.Staged && o.Base == "" && o.Head == "" && o.Commits == 0
	if o.Since != "" || o.Until != "" || o.Author != "" {
		if !working {
			return s, fmt.Errorf("--since, --until and --author cannot be combined with --staged, --base, --head or --commits")
		}
		return timeSnapshot(s, run, time.Now())
	}
	if working {
		if h, e := ref("HEAD"); e == nil {
			a = append(a, h)
		} else {
			empty, err := run("hash-object", "-t", "tree", "--stdin")
			if err != nil {
				return s, err
			}
			a = append(a, strings.TrimSpace(empty))
		}
	} else if o.Staged {
		a = append(a, "--cached")
		s.Range = "Staged"
	} else {
		if o.Commits > 0 {
			o.Base = fmt.Sprintf("HEAD~%d", o.Commits)
		}
		if o.Head == "" {
			o.Head = "HEAD"
		}
		if o.Base == "" {
			o.Base = "HEAD"
		}
		newest, err := ref(o.Head)
		if err != nil {
			return s, err
		}
		base, err := ref(o.Base)
		logRange := base + ".." + newest
		if err != nil {
			if o.Commits == 0 {
				return s, err
			}
			// A count reaching past HEAD's first-parent history includes the root.
			base, err = run("hash-object", "-t", "tree", "--stdin")
			if err != nil {
				return s, err
			}
			base = strings.TrimSpace(base)
			logRange = newest
		}
		a = append(a, base, newest)
		args := []string{"log", "--no-show-signature", "-z", "--format=%H%x00%s%x00%an%x00%aI%x00%b%x00%P"}
		log, err := run(append(args, logRange, "--")...)
		if err != nil {
			return s, err
		}
		fields := strings.Split(log, "\x00")
		for len(fields) >= 6 {
			c, err := rangeCommit(run, fields)
			if err != nil {
				return s, err
			}
			s.Commits = append(s.Commits, c)
			fields = fields[6:]
		}
		s.Range = o.Base + ".." + o.Head
	}
	files, err := readFiles(run, a)
	if err != nil {
		return s, err
	}
	s.Files = files
	if working {
		u, e := run("ls-files", "--others", "--exclude-standard", "-z")
		if e != nil {
			return s, e
		}
		for _, p := range strings.Split(u, "\x00") {
			if p == "" {
				continue
			}
			f := File{Path: p, Status: "?"}
			name := filepath.Join(s.Root, p)
			st, e := os.Lstat(name)
			if e != nil {
				return s, e
			}
			if st.Mode().IsRegular() {
				stream, e := os.Open(name)
				if e != nil {
					return s, e
				}
				reader := bufio.NewReaderSize(stream, 8192)
				prefix, peekErr := reader.Peek(8192)
				f.Binary = bytes.IndexByte(prefix, 0) >= 0
				var b []byte
				if peekErr != nil && peekErr != io.EOF {
					e = peekErr
				} else if !f.Binary {
					b, e = io.ReadAll(reader)
				}
				stream.Close()
				if e != nil {
					return s, e
				}

				if !f.Binary && len(b) > 0 {
					lines := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
					f.Added = len(lines)
					f.Diff = fmt.Sprintf("@@ -0,0 +1,%d @@\n+", len(lines)) + strings.Join(lines, "\n+") + "\n"
					if b[len(b)-1] != '\n' {
						f.Diff += "\\ No newline at end of file\n"
					}
				}
			}
			if st.Mode()&os.ModeSymlink != 0 {
				target, e := os.Readlink(name)
				if e != nil {
					return s, e
				}
				f.Added = 1
				f.Diff = "@@ -0,0 +1 @@\n+" + target + "\n"
			}
			f.Symbols = Symbols(f.Diff)
			s.Files = append(s.Files, f)
		}
	}
	sort.Slice(s.Files, func(i, j int) bool { return s.Files[i].Path < s.Files[j].Path })
	return s, nil
}

var decl = regexp.MustCompile(`(?i)^\s*(?:(?:export|default|async|public|private|static|final|open|declare)\s+)*(?:(?:func(?:\s+\([^)]*\))?|function|type|class|const|def|struct|interface)|(?:create|alter|drop)\s+table(?:\s+if\s+(?:not\s+)?exists)?)\s+["\x60]?([\w.$]+)`)
var route = regexp.MustCompile(`(?i)(?:\w+\.(?:get|post|put|delete|patch|HandleFunc)|@\w+\.route)\(\s*["']([^"']+)`)

func Symbols(d string) []Symbol {
	m := map[string]int{}
	hunk := false
	owner := ""
	for _, l := range strings.Split(d, "\n") {
		if strings.HasPrefix(l, "@@") {
			hunk = true
			owner = ""
			if i := strings.Index(l[2:], "@@"); i >= 0 {
				if v := decl.FindStringSubmatch(l[i+4:]); v != nil {
					owner = v[1]
				}
			}
			continue
		}
		if !hunk || len(l) < 2 {
			continue
		}
		bit := map[byte]int{'+': 1, '-': 2}[l[0]]
		if bit == 0 {
			if l[0] == ' ' {
				if v := decl.FindStringSubmatch(l[1:]); v != nil {
					owner = v[1]
				} else if strings.TrimSpace(l[1:]) == "}" {
					owner = ""
				}
			}
			continue
		}
		v := decl.FindStringSubmatch(l[1:])
		if v == nil {
			v = route.FindStringSubmatch(l[1:])
		}
		if v != nil {
			op := strings.ToLower(strings.TrimSpace(l[1:]))
			if bit == 1 && strings.HasPrefix(op, "drop table") {
				bit = 2
			}
			if bit == 1 && strings.HasPrefix(op, "alter table") {
				bit = 3
			}
			m[v[1]] |= bit
			owner = ""
		} else if owner != "" {
			m[owner] |= 3
		}
	}
	out := []Symbol{}
	for k, v := range m {
		out = append(out, Symbol{k, []string{"", "added", "removed", "modified"}[v]})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
func Root(ctx context.Context, dir string) (string, error) {
	s, e := git(ctx, dir, "rev-parse", "--show-toplevel")
	return strings.TrimSuffix(s, "\n"), e
}

type gitRunner func(...string) (string, error)

func readFiles(run gitRunner, a []string) ([]File, error) {
	files := []File{}
	diff := func(extra ...string) (string, error) { return run(append(append([]string{}, a...), extra...)...) }
	names, e := diff("--name-status", "-z", "--")
	if e != nil {
		return nil, e
	}
	stats, e := diff("--numstat", "-z", "--")
	if e != nil {
		return nil, e
	}
	counts := map[string][2]string{}
	for _, row := range strings.Split(stats, "\x00") {
		v := strings.SplitN(row, "\t", 3)
		if len(v) == 3 {
			counts[v[2]] = [2]string{v[0], v[1]}
		}
	}
	n := strings.Split(names, "\x00")
	for i := 0; i+1 < len(n); i += 2 {
		p := n[i+1]
		v := counts[p]
		f := File{Path: p, Status: n[i], Binary: v[0] == "-"}
		f.Added, _ = strconv.Atoi(v[0])
		f.Deleted, _ = strconv.Atoi(v[1])
		f.Diff, e = diff("--unified=3", "--", p)
		if e != nil {
			return nil, e
		}
		f.Symbols = Symbols(f.Diff)
		files = append(files, f)
	}
	return files, nil
}

var relative = regexp.MustCompile(`^([0-9]+)([hdw])$`)

func bound(value string, end bool, now time.Time) (string, error) {
	if strings.HasPrefix(strings.TrimSpace(value), "-") {
		return "", fmt.Errorf("invalid time bound %q", value)
	}
	if !end && (value == "today" || value == "yesterday") {
		if value == "yesterday" {
			now = now.AddDate(0, 0, -1)
		}
		return now.Format(time.DateOnly) + " 00:00:00", nil
	}
	if m := relative.FindStringSubmatch(value); m != nil {
		unit := map[string]int64{"h": 1, "d": 24, "w": 168}[m[2]]
		n, err := strconv.ParseInt(m[1], 10, 64)
		if err != nil || n > int64((1<<63-1)/time.Hour)/unit {
			return "", fmt.Errorf("duration too large: %s", value)
		}
		return now.Add(-time.Duration(n*unit) * time.Hour).Format(time.RFC3339), nil
	}
	if _, err := time.Parse(time.DateOnly, value); err == nil {
		if end {
			return value + " 23:59:59", nil
		}
		return value + " 00:00:00", nil
	}
	return value, nil
}

func timeSnapshot(s Snapshot, run gitRunner, now time.Time) (Snapshot, error) {
	o := s.Options
	args := []string{"log", "--topo-order", "--no-show-signature", "-z", "--format=%H%x00%s%x00%an%x00%aI%x00%b%x00%P"}
	labels := []string{}
	for i, value := range []string{o.Since, o.Until} {
		if value == "" {
			continue
		}
		b, err := bound(value, i == 1, now)
		if err != nil {
			return s, err
		}
		key := []string{"since", "until"}[i]
		args = append(args, "--"+key+"="+b)
		labels = append(labels, key+" "+value)
	}
	if o.Since == "yesterday" && o.Until == "" {
		// Git includes the upper bound. Exclude today's first second.
		midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		args = append(args, "--until="+midnight.Add(-time.Second).Format(time.RFC3339))
	}
	if o.Author != "" {
		author := o.Author
		if author == "me" {
			author = ""
			for _, key := range []string{"user.email", "user.name"} {
				v, err := run("config", "--get", key)
				if err == nil && strings.TrimSpace(v) != "" {
					author = strings.TrimSpace(v)
					break
				}
			}
			if author == "" {
				return s, fmt.Errorf("--author me requires git config user.email or user.name")
			}
			args = append(args, "--fixed-strings")
		}
		args = append(args, "--author="+author)
		labels = append(labels, "author "+o.Author)
	}
	s.Range = strings.Join(labels, " ")
	s.Commits = []Commit{}
	log, err := run(append(args, "HEAD", "--")...)
	if err != nil {
		// An unborn branch has no reachable commits.
		branch, e := run("symbolic-ref", "-q", "HEAD")
		if e != nil {
			return s, err
		}
		_, e = run("show-ref", "--verify", "--quiet", strings.TrimSpace(branch))
		var exit *exec.ExitError
		if !errors.As(e, &exit) || exit.ExitCode() != 1 {
			return s, err
		}
	}
	fields := strings.Split(log, "\x00")
	hashes := []string{}
	for len(fields) >= 6 {
		hashes = append(hashes, fields[0])
		{
			c, err := rangeCommit(run, fields)
			if err != nil {
				return s, err
			}
			s.Commits = append(s.Commits, c)
		}
		fields = fields[6:]
	}
	if len(hashes) == 0 {
		s.Range += " (0 commits)"
		return s, nil
	}
	newest, oldest := hashes[0], hashes[len(hashes)-1]
	s.Range += fmt.Sprintf(" (%d commits: %s..%s)", len(hashes), oldest[:7], newest[:7])
	parents, err := run("rev-list", "--parents", "-1", oldest)
	if err != nil {
		return s, err
	}
	base := "4b825dc642cb6eb9a060e54bf8d69288fbee4904"
	span := newest
	if p := strings.Fields(parents); len(p) > 1 {
		base = p[1]
		span = base + ".." + newest
	}
	contiguous := true
	if o.Author != "" {
		list, e := run("rev-list", span)
		if e != nil {
			return s, e
		}
		members := map[string]bool{}
		for _, h := range strings.Fields(list) {
			members[h] = true
		}
		contiguous = len(members) == len(hashes)
		for _, h := range hashes {
			if !members[h] {
				contiguous = false
				break
			}
		}
	}
	flags := []string{"--no-ext-diff", "--no-textconv", "--no-renames", "--no-color"}
	if contiguous {
		s.Files, err = readFiles(run, append(append([]string{"diff"}, flags...), base, newest))
		return s, err
	}
	byPath := map[string]int{}
	for i := len(hashes) - 1; i >= 0; i-- {
		args := append([]string{"diff-tree", "--root", "--no-commit-id", "-r"}, flags...)
		files, e := readFiles(run, append(args, hashes[i]))
		if e != nil {
			return s, e
		}
		for _, f := range files {
			idx, ok := byPath[f.Path]
			if !ok {
				byPath[f.Path] = len(s.Files)
				s.Files = append(s.Files, f)
				continue
			}
			prev := &s.Files[idx]
			prev.Diff += f.Diff
			prev.Binary = prev.Binary || f.Binary
			prev.Added += f.Added
			prev.Deleted += f.Deleted
			if prev.Status != f.Status {
				prev.Status = "M"
			}
		}
	}
	for i := range s.Files {
		s.Files[i].Symbols = Symbols(s.Files[i].Diff)
	}
	sort.Slice(s.Files, func(i, j int) bool { return s.Files[i].Path < s.Files[j].Path })
	return s, nil
}

func rangeCommit(run gitRunner, fields []string) (Commit, error) {
	c := Commit{Hash: fields[0], Subject: fields[1], Author: fields[2], Date: fields[3], Body: fields[4], Parents: strings.Fields(fields[5])}
	args := []string{"diff-tree", "--root", "--no-renames", "--name-only", "--no-commit-id", "-r", "-z"}
	if len(c.Parents) > 0 {
		args = append(args, c.Parents[0])
	}
	data, err := run(append(args, c.Hash, "--")...)
	if data != "" {
		c.Files = strings.Split(strings.TrimSuffix(data, "\x00"), "\x00")
	}
	return c, err
}

// CommitFile reads a single path at a recorded commit, including root and merge commits.
func CommitFile(ctx context.Context, dir, hash, path string) ([]File, error) {
	parents, err := git(ctx, dir, "rev-list", "--parents", "-n", "1", "--end-of-options", hash, "--")
	if err != nil {
		return nil, err
	}
	ids := strings.Fields(parents)
	if len(ids) == 0 {
		return nil, fmt.Errorf("commit unavailable")
	}
	return commitFiles(ctx, dir, Commit{Hash: ids[0], Parents: ids[1:]}, []string{path})
}

func commitFiles(ctx context.Context, dir string, commit Commit, paths []string) ([]File, error) {
	args := []string{"diff-tree", "--root", "--no-commit-id", "-r", "--no-ext-diff", "--no-textconv", "--no-renames", "--no-color"}
	if len(commit.Parents) > 0 {
		args = append(args, commit.Parents[0])
	}
	args = append(args, commit.Hash)
	return readFiles(func(a ...string) (string, error) {
		if a[len(a)-1] == "--" {
			a = append(a, paths...)
		}
		return git(ctx, dir, a...)
	}, args)
}

// Retain commit-local evidence for paths that could occur in several themes.
// The normal file inspector still uses the net endpoint diff.
func captureShared(ctx context.Context, s *Snapshot) error {
	counts := map[string]int{}
	for _, c := range s.Commits {
		for _, p := range c.Files {
			counts[p]++
		}
	}
	net := map[string]bool{}
	for _, f := range s.Files {
		net[f.Path] = true
	}
	type job struct {
		commit Commit
		paths  []string
	}
	var jobs []job
	for _, c := range s.Commits {
		var paths []string
		for _, p := range c.Files {
			if net[p] && counts[p] > 1 {
				paths = append(paths, p)
			}
		}
		if len(paths) > 0 {
			jobs = append(jobs, job{commit: c, paths: paths})
		}
	}
	if len(jobs) == 0 {
		return nil
	}
	workers := 8
	if len(jobs) < workers {
		workers = len(jobs)
	}
	sem := make(chan struct{}, workers)
	var (
		mu       sync.Mutex
		wg       sync.WaitGroup
		firstErr error
	)
	s.SharedChanges = make(map[string]map[string]File, len(jobs))
	for _, j := range jobs {
		wg.Add(1)
		sem <- struct{}{}
		go func(j job) {
			defer wg.Done()
			defer func() { <-sem }()
			mu.Lock()
			if firstErr != nil {
				mu.Unlock()
				return
			}
			mu.Unlock()
			files, err := commitFiles(ctx, s.Root, j.commit, j.paths)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				if firstErr == nil {
					firstErr = err
				}
				return
			}
			entry := make(map[string]File, len(files))
			for _, f := range files {
				entry[f.Path] = f
			}
			s.SharedChanges[j.commit.Hash] = entry
		}(j)
	}
	wg.Wait()
	return firstErr
}
