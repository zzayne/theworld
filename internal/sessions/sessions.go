// Package sessions collects read-only local AI coding session transcripts
// (Codex, Claude Code, Antigravity) scoped strictly to a target repository
// (including its active and archived git worktrees), extracting user
// requirements, agent modification summaries, touched files, git branches,
// and executed verification commands with observed results.
package sessions

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
)

// Check represents a verification/test/build command actually executed by an agent.
type Check struct {
	DurationMS int64  `json:"duration_ms,omitempty"`
	Command    string `json:"command"`
	Status     string `json:"status"` // "passed" | "failed"
	Output     string `json:"output,omitempty"`
	Timestamp  string `json:"timestamp,omitempty"`
}

// Episode represents a cohesive unit of work (session or turn) from a local agent.
type Episode struct {
	Agent          string   `json:"agent"` // "codex" | "claude" | "antigravity"
	SessionID      string   `json:"session_id"`
	TurnID         string   `json:"turn_id,omitempty"`
	SessionPath    string   `json:"session_path,omitempty"`
	RepoRoot       string   `json:"repo_root,omitempty"`
	Cwd            string   `json:"cwd,omitempty"`
	Branch         string   `json:"branch,omitempty"`
	StartedAt      string   `json:"started_at,omitempty"`
	EndedAt        string   `json:"ended_at,omitempty"`
	Prompt         string   `json:"prompt,omitempty"`
	Summary        string   `json:"summary,omitempty"`
	SummaryBullets []string `json:"summary_bullets,omitempty"`
	Files          []string `json:"files,omitempty"`
	Commits        []string `json:"commits,omitempty"`
	Checks         []Check  `json:"checks,omitempty"`
}

// SourceStats reports diagnostic counts for one local agent store.
type SourceStats struct {
	Agent   string `json:"agent"`
	Dir     string `json:"dir"`
	Exists  bool   `json:"exists"`
	Scanned int    `json:"scanned"`
	Matched int    `json:"matched"`
}

// Diagnostics explains how local sessions were discovered for a repository.
type Diagnostics struct {
	RepoRoot  string        `json:"repo_root"`
	RepoName  string        `json:"repo_name"`
	RemoteURL string        `json:"remote_url,omitempty"`
	Worktrees []string      `json:"worktrees"`
	Sources   []SourceStats `json:"sources"`
	Episodes  []Episode     `json:"episodes"`
}

// Options configures local session discovery. Zero values use standard home paths.
type Options struct {
	CodexDir       string
	ClaudeDir      string
	AntigravityDir string
	Worktrees      []string // optional override/extra worktree roots
	RemoteURL      string   // optional override for normalized git remote URL
	MaxAge         time.Duration
	MaxFilesPerSrc int // max matched episodes per source (default 80)
	Disabled       bool
}

type repoMatcher struct {
	repoRoot  string
	repoName  string
	remoteKey string
	roots     []string // repoRoot + all active git worktree roots (canonicalized)
}

func newRepoMatcher(ctx context.Context, repoRoot string, opts Options) repoMatcher {
	canon := cleanPath(repoRoot)
	roots := []string{canon}
	for _, wt := range opts.Worktrees {
		if c := cleanPath(wt); c != "" && !slices.Contains(roots, c) {
			roots = append(roots, c)
		}
	}
	for _, wt := range discoverWorktrees(ctx, canon) {
		if c := cleanPath(wt); c != "" && !slices.Contains(roots, c) {
			roots = append(roots, c)
		}
	}
	remote := opts.RemoteURL
	if remote == "" {
		remote = discoverRemoteURL(ctx, canon)
	}
	return repoMatcher{
		repoRoot:  canon,
		repoName:  filepath.Base(canon),
		remoteKey: normalizeRemoteURL(remote),
		roots:     roots,
	}
}

func (m repoMatcher) matchCwd(cwd, remoteURL string) (string, bool) {
	c := cleanPath(cwd)
	if c != "" {
		for _, r := range m.roots {
			if pathWithin(c, r) {
				return r, true
			}
		}
	}
	if m.remoteKey != "" && remoteURL != "" && normalizeRemoteURL(remoteURL) == m.remoteKey {
		if c != "" {
			return c, true
		}
		return m.repoRoot, true
	}
	// Match archived/deleted worktrees of the same repo (e.g. ~/.codex/worktrees/<id>/<repoName>,
	// <parent>/.claude/worktrees/<name>, or sibling worktree dir carrying the repoName).
	if c != "" && m.repoName != "" {
		low := strings.ToLower(filepath.ToSlash(c))
		lowName := strings.ToLower(m.repoName)
		if strings.EqualFold(filepath.Base(c), m.repoName) && (strings.Contains(low, "/worktrees/") || strings.Contains(low, "/.codex/") || strings.Contains(low, "/.claude/")) {
			return c, true
		}
		if strings.Contains(low, "/"+lowName+"/") && strings.Contains(low, "worktree") {
			return c, true
		}
		// Subdirectory inside an archived worktree: .../<worktree>/<repoName>/sub/dir
		if idx := strings.Index(low, "/"+lowName+"/"); idx >= 0 && (strings.Contains(low[:idx], "worktree") || strings.Contains(low[:idx], "/.codex/")) {
			prefix := filepath.FromSlash(filepath.ToSlash(c)[:idx+1+len(m.repoName)])
			return cleanPath(prefix), true
		}
	}
	return "", false
}

func (m repoMatcher) toRel(p, matchedRoot string) string {
	p = strings.TrimSpace(strings.Trim(p, `"'`+"`"))
	if p == "" {
		return ""
	}
	if filepath.IsAbs(p) {
		c := cleanPath(p)
		candidates := make([]string, 0, len(m.roots)+1)
		if matchedRoot != "" {
			candidates = append(candidates, matchedRoot)
		}
		candidates = append(candidates, m.roots...)
		for _, root := range candidates {
			if root != "" && pathWithin(c, root) {
				rel, err := filepath.Rel(root, c)
				if err == nil && rel != "." && !strings.HasPrefix(rel, "..") {
					return filepath.ToSlash(rel)
				}
			}
		}
		return ""
	}
	p = filepath.ToSlash(filepath.Clean(p))
	if p == "." || strings.HasPrefix(p, "../") || strings.HasPrefix(p, "/") {
		return ""
	}
	return p
}

// Collect reads local agent session logs matching repoRoot.
// Collection is strictly read-only and best-effort: unreadable or malformed files
// are skipped so Git analysis is never blocked.
func Collect(ctx context.Context, repoRoot string, opts Options) ([]Episode, error) {
	diag, err := Inspect(ctx, repoRoot, opts)
	if err != nil {
		return nil, err
	}
	return diag.Episodes, nil
}

// Inspect collects local agent sessions and returns source-level diagnostics.
func Inspect(ctx context.Context, repoRoot string, opts Options) (Diagnostics, error) {
	if opts.Disabled || os.Getenv("THEWORLD_NO_SESSIONS") == "1" {
		return Diagnostics{RepoRoot: cleanPath(repoRoot)}, nil
	}
	if strings.TrimSpace(repoRoot) == "" {
		return Diagnostics{}, nil
	}
	m := newRepoMatcher(ctx, repoRoot, opts)
	diag := Diagnostics{
		RepoRoot:  m.repoRoot,
		RepoName:  m.repoName,
		RemoteURL: m.remoteKey,
		Worktrees: m.roots,
	}

	home, _ := os.UserHomeDir()
	if opts.CodexDir == "" {
		if root := os.Getenv("CODEX_HOME"); root != "" {
			opts.CodexDir = filepath.Join(root, "sessions")
		} else if home != "" {
			opts.CodexDir = filepath.Join(home, ".codex", "sessions")
		}
	}
	if opts.ClaudeDir == "" && home != "" {
		opts.ClaudeDir = filepath.Join(home, ".claude", "projects")
	}
	if opts.AntigravityDir == "" && home != "" {
		opts.AntigravityDir = filepath.Join(home, ".gemini", "antigravity", "brain")
	}
	if opts.MaxAge <= 0 {
		opts.MaxAge = 45 * 24 * time.Hour
	}
	if opts.MaxFilesPerSrc <= 0 {
		opts.MaxFilesPerSrc = 80
	}
	cutoff := time.Now().Add(-opts.MaxAge)

	var out []Episode
	if opts.CodexDir != "" {
		eps, st := collectCodex(ctx, opts.CodexDir, m, cutoff, opts.MaxFilesPerSrc)
		diag.Sources = append(diag.Sources, st)
		out = append(out, eps...)
	}
	if opts.ClaudeDir != "" {
		eps, st := collectClaude(ctx, opts.ClaudeDir, m, cutoff, opts.MaxFilesPerSrc)
		diag.Sources = append(diag.Sources, st)
		out = append(out, eps...)
	}
	if opts.AntigravityDir != "" {
		eps, st := collectAntigravity(ctx, opts.AntigravityDir, m, cutoff, opts.MaxFilesPerSrc)
		diag.Sources = append(diag.Sources, st)
		out = append(out, eps...)
	}

	sort.Slice(out, func(i, j int) bool {
		ti, tj := out[i].EndedAt, out[j].EndedAt
		if ti == "" {
			ti = out[i].StartedAt
		}
		if tj == "" {
			tj = out[j].StartedAt
		}
		return ti > tj
	})
	diag.Episodes = out
	return diag, nil
}

func discoverWorktrees(ctx context.Context, repoRoot string) []string {
	cmd := exec.CommandContext(ctx, "git", "worktree", "list", "--porcelain")
	cmd.Dir = repoRoot
	out, err := cmd.Output()
	if err != nil {
		return nil
	}
	var res []string
	for _, line := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(line, "worktree ") {
			p := strings.TrimSpace(strings.TrimPrefix(line, "worktree "))
			if p != "" {
				res = append(res, p)
			}
		}
	}
	return res
}

func discoverRemoteURL(ctx context.Context, repoRoot string) string {
	cmd := exec.CommandContext(ctx, "git", "remote", "get-url", "origin")
	cmd.Dir = repoRoot
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func normalizeRemoteURL(u string) string {
	u = strings.TrimSpace(strings.ToLower(u))
	if u == "" {
		return ""
	}
	u = strings.TrimSuffix(u, ".git")
	u = strings.TrimPrefix(u, "https://")
	u = strings.TrimPrefix(u, "http://")
	u = strings.TrimPrefix(u, "ssh://")
	if strings.HasPrefix(u, "git@") {
		u = strings.TrimPrefix(u, "git@")
		u = strings.Replace(u, ":", "/", 1)
	}
	if idx := strings.Index(u, "@"); idx >= 0 {
		u = u[idx+1:]
	}
	return strings.TrimRight(u, "/")
}

func cleanPath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	if abs, err := filepath.Abs(p); err == nil {
		p = abs
	}
	if resolved, err := filepath.EvalSymlinks(p); err == nil {
		return filepath.Clean(resolved)
	}
	var tail []string
	cur := filepath.Clean(p)
	for {
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		tail = append([]string{filepath.Base(cur)}, tail...)
		cur = parent
		if resolved, err := filepath.EvalSymlinks(cur); err == nil {
			parts := append([]string{resolved}, tail...)
			return filepath.Clean(filepath.Join(parts...))
		}
	}
	return filepath.Clean(p)
}

func pathWithin(candidate, root string) bool {
	if candidate == "" || root == "" {
		return false
	}
	if candidate == root {
		return true
	}
	return strings.HasPrefix(candidate, root+string(filepath.Separator))
}

var nonAlnumRe = regexp.MustCompile(`[^a-zA-Z0-9-]+`)

// claudeEncodePath mirrors Claude Code's ~/.claude/projects/<encoded-cwd> naming
// where slashes, dots, spaces, and underscores become dashes.
func claudeEncodePath(p string) string {
	return strings.ToLower(nonAlnumRe.ReplaceAllString(p, "-"))
}

type fileEntry struct {
	path  string
	mtime time.Time
}

func recentFiles(root string, match func(path string, d fs.DirEntry) bool, cutoff time.Time, limit int) []fileEntry {
	var list []fileEntry
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			name := d.Name()
			if name == "chunks" || name == ".git" || name == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if !match(p, d) {
			return nil
		}
		info, err := d.Info()
		if err != nil || info.Size() == 0 || info.ModTime().Before(cutoff) {
			return nil
		}
		list = append(list, fileEntry{path: p, mtime: info.ModTime()})
		return nil
	})
	sort.Slice(list, func(i, j int) bool { return list[i].mtime.After(list[j].mtime) })
	if limit > 0 && len(list) > limit {
		list = list[:limit]
	}
	return list
}

func scanJSONL(ctx context.Context, path string, fn func(line []byte) bool) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return
	}
	// Freeze the length of a live transcript. Skip oversized individual events
	// (usually media), but keep reading the later edits, checks and final reply.
	reader := bufio.NewReaderSize(io.LimitReader(f, info.Size()), 64*1024)
	var line []byte
	skipping := false
	for ctx.Err() == nil {
		part, err := reader.ReadSlice('\n')
		if len(line)+len(part) > 8<<20 {
			skipping = true
		}
		if !skipping {
			line = append(line, part...)
		}
		if err == bufio.ErrBufferFull {
			continue
		}
		if row := bytes.TrimSpace(line); !skipping && len(row) > 0 && !fn(row) {
			return
		}
		if err != nil {
			return
		}
		line = line[:0]
		skipping = false
	}
}

// ---------- Secret redaction & text cleaning ----------

var (
	secretPatterns = []*regexp.Regexp{
		regexp.MustCompile(`-----BEGIN [A-Z ]+PRIVATE KEY-----[\s\S]*?-----END [A-Z ]+PRIVATE KEY-----`),
		regexp.MustCompile(`\b(?:sk-[A-Za-z0-9_-]{16,}|ghp_[A-Za-z0-9_-]{16,}|github_pat_[A-Za-z0-9_]{16,}|AKIA[0-9A-Z]{16})\b`),
		regexp.MustCompile(`(?i)\b(Bearer\s+)[A-Za-z0-9._~+/=-]{12,}`),
		regexp.MustCompile(`(?i)\b([A-Z0-9_]*(?:API_KEY|SECRET|PASSWORD|ACCESS_TOKEN|AUTH_TOKEN|TOKEN|PASSWD)["']?\s*[:=]\s*)(?:"[^"\n]*"|'[^'\n]*'|[^\s,;}]+)`),
	}
	commitHashRe   = regexp.MustCompile(`(?m)(?:\[[\w./-]+\s+([0-9a-f]{7,40})\]|\bcommit\s+([0-9a-f]{7,40})\b)`)
	gitCommitCmdRe = regexp.MustCompile(`^git\s+commit(?:\s|$)`)
	patchFileRe    = regexp.MustCompile(`(?m)^\*\*\* (?:Update|Add|Delete) File:\s*(.+)$`)
	shellWriteRe   = regexp.MustCompile(`(?m)(?:(?:cat|tee|cp)\s+(?:-[a-zA-Z]+\s+)*>\s*['"]?([A-Za-z0-9_./-]+\.[A-Za-z0-9_]+)['"]?|Path\(\s*['"]([A-Za-z0-9_./-]+\.[A-Za-z0-9_]+)['"]\s*\)|open\(\s*['"]([A-Za-z0-9_./-]+\.[A-Za-z0-9_]+)['"]\s*,\s*['"][wa])`)
	execCmdRe      = regexp.MustCompile(`exec_command\(\{[^}]*cmd:\s*` + "`" + `([\s\S]*?)` + "`")
	execCmdQuoteRe = regexp.MustCompile(`exec_command\(\{[^}]*cmd:\s*"((?:\\.|[^"\\])*)"`)
	exitCodeRe     = regexp.MustCompile(`(?im)(?:Command exited with code|Process exited with code|Exit code:?)\s*(-?\d+)`)
	userReqTagRe   = regexp.MustCompile(`(?s)<USER_REQUEST>\s*(.*?)\s*</USER_REQUEST>`)
	mdFileLinkRe   = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
	xmlTagBlockRe  = regexp.MustCompile(`(?s)<(?:system-reminder|ide_opened_file|ide_selection|command-name|command-message|command-args|local-command-stdout|local-command-caveat|environment_context|permissions|INSTRUCTIONS|CONTEXT_SUMMARY|SYSTEM_MESSAGE|task-notification|available-deferred-tools|user-prompt-submit-hook)[^>]*>.*?</(?:system-reminder|ide_opened_file|ide_selection|command-name|command-message|command-args|local-command-stdout|local-command-caveat|environment_context|permissions|INSTRUCTIONS|CONTEXT_SUMMARY|SYSTEM_MESSAGE|task-notification|available-deferred-tools|user-prompt-submit-hook)>`)
	xmlOpenTailRe  = regexp.MustCompile(`(?s)<(?:system-reminder|ide_opened_file|ide_selection|environment_context|permissions|INSTRUCTIONS|CONTEXT_SUMMARY|SYSTEM_MESSAGE|task-notification|available-deferred-tools)[^>]*>[\s\S]*$`)
	bgTaskStartRe  = regexp.MustCompile(`task id:\s*([^\s\n]+)`)
	bgTaskFinishRe = regexp.MustCompile(`Task id "([^"]+)" finished with result:\s*([\s\S]*)`)
)

// Redact removes recognized credential values before evidence leaves its source.
func Redact(s string) string {
	for i, re := range secretPatterns {
		switch i {
		case 2, 3:
			s = re.ReplaceAllString(s, "${1}[REDACTED]")
		default:
			s = re.ReplaceAllString(s, "[REDACTED]")
		}
	}
	return s
}

func stripHarnessNoise(s string) string {
	s = xmlTagBlockRe.ReplaceAllString(s, " ")
	s = xmlOpenTailRe.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

func isTrivialAck(s string) bool {
	t := strings.TrimSpace(strings.ToLower(s))
	t = strings.Trim(t, "。.,!！?？~～ ")
	if t == "" {
		return true
	}
	for _, ack := range []string{
		"ok", "okay", "yes", "y", "go", "lgtm", "sure", "continue", "proceed", "done", "thanks", "thx",
		"可以", "好的", "好", "行", "继续", "开工", "按推荐开工", "按方案开工", "确认", "同意", "没问题", "开始", "执行", "提交", "push",
		"1", "2", "3", "4", "1 吧", "2 吧", "3 吧",
	} {
		if t == ack {
			return true
		}
	}
	return false
}

func pickBestPrompt(prompts []string) string {
	var substantive []string
	for _, p := range prompts {
		p = strings.TrimSpace(p)
		if p == "" || isTrivialAck(p) {
			continue
		}
		substantive = append(substantive, p)
	}
	if len(substantive) == 0 {
		return ""
	}
	// Prefer the first substantive request (the actual task origin) rather than
	// concatenating unrelated later follow-ups.
	return truncateRunes(substantive[0], 320)
}

func cleanPrompt(s string, maxRunes int) string {
	s = stripHarnessNoise(s)
	if payload, ok := strings.CutPrefix(s, "<send_user_message_question_reply>"); ok {
		payload, _, _ = strings.Cut(payload, "</send_user_message_question_reply>")
		var replies []struct{ Question, Answer string }
		if json.Unmarshal([]byte(payload), &replies) != nil {
			return ""
		}
		var answers []string
		for _, reply := range replies {
			if reply.Answer != "" {
				answers = append(answers, strings.TrimSpace(reply.Question+" "+reply.Answer))
			}
		}
		s = strings.Join(answers, "\n")
	}
	s = strings.TrimSpace(Redact(s))
	s = mdFileLinkRe.ReplaceAllString(s, "$1")
	s = strings.ReplaceAll(s, "\r\n", "\n")
	for strings.Contains(s, "\n\n\n") {
		s = strings.ReplaceAll(s, "\n\n\n", "\n\n")
	}
	return truncateRunes(strings.TrimSpace(s), maxRunes)
}

func cleanSummary(s string) (string, []string) {
	s = strings.TrimSpace(Redact(s))
	s = mdFileLinkRe.ReplaceAllString(s, "$1")
	s = strings.ReplaceAll(s, "\r\n", "\n")
	lines := strings.Split(s, "\n")
	var paras []string
	var bullets []string
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "```") {
			continue
		}
		if strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* ") {
			b := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(line, "- "), "* "))
			b = strings.ReplaceAll(b, "**", "")
			if b != "" && len(bullets) < 5 {
				bullets = append(bullets, truncateRunes(b, 180))
			}
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		clean := strings.ReplaceAll(line, "**", "")
		if len(paras) < 1 {
			paras = append(paras, clean)
		}
	}
	summary := strings.Join(paras, " ")
	if summary == "" && len(bullets) > 0 {
		summary = bullets[0]
	}
	return truncateRunes(summary, 360), bullets
}

func truncateRunes(s string, maxRunes int) string {
	if maxRunes <= 0 {
		return s
	}
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	return strings.TrimSpace(string(r[:maxRunes])) + "…"
}

func isBoilerplatePrompt(s string) bool {
	t := strings.TrimSpace(s)
	if t == "" {
		return true
	}
	for _, p := range []string{
		"<environment_context",
		"# AGENTS.md",
		"<permissions",
		"<INSTRUCTIONS",
		"<CONTEXT_SUMMARY",
		"<SYSTEM_MESSAGE",
		"<command-name>",
		"<local-command-",
		"<task-notification>",
		"You are Codex",
	} {
		if strings.HasPrefix(t, p) {
			return true
		}
	}
	return false
}

var verificationCommands = []string{
	"go test", "go vet", "go build",
	"npm test", "npm run test", "npm run build", "npm run lint", "npm run typecheck", "npm run check",
	"pnpm test", "pnpm build", "pnpm lint", "yarn test", "yarn build",
	"vitest", "jest", "playwright", "pytest", "unittest",
	"cargo test", "cargo check", "cargo clippy",
	"swift test", "swift build", "xcodebuild", "xcodegen",
	"task release-check", "task bubbles-ui-check", "task deploy-verify", "task test",
	"make test", "make check", "rspec", "phpunit", "mvn test", "gradle test",
}

func isVerificationCommand(cmd string) bool {
	c := strings.ToLower(strings.TrimSpace(cmd))
	for _, kw := range verificationCommands {
		if strings.Contains(c, kw) {
			return true
		}
	}
	return false
}

var (
	cdPrefixRe   = regexp.MustCompile(`^(?:\(?\s*cd\s+[^\s&;]+\s*&&\s*)+`)
	envPrefixRe  = regexp.MustCompile(`^(?:[A-Z_][A-Z0-9_]*=[^\s]+\s+)+`)
	redirNoiseRe = regexp.MustCompile(`\s*(?:2>&1\s*)?(?:\|\s*(?:tail|head|grep|tee)\b.*|2>&1|>/dev/null)$`)
)

func compactCommand(line string) string {
	s := strings.TrimSpace(line)
	s = strings.TrimPrefix(s, "(")
	s = strings.TrimSuffix(s, ")")
	s = cdPrefixRe.ReplaceAllString(s, "")
	s = envPrefixRe.ReplaceAllString(s, "")
	s = redirNoiseRe.ReplaceAllString(s, "")
	// Split chained shell commands and keep the verification segment.
	for _, seg := range strings.Split(s, "&&") {
		seg = strings.TrimSpace(seg)
		if isVerificationCommand(seg) {
			s = seg
			break
		}
	}
	return truncateRunes(strings.TrimSpace(s), 96)
}

func summarizeCommand(cmd string) string {
	cmd = strings.TrimSpace(Redact(cmd))
	var matched []string
	for _, line := range strings.Split(cmd, "\n") {
		l := strings.TrimSpace(line)
		if isVerificationCommand(l) {
			matched = append(matched, l)
		}
	}
	if len(matched) > 0 {
		for _, l := range matched {
			if !strings.HasPrefix(l, "const ") && !strings.HasPrefix(l, "import ") {
				return compactCommand(l)
			}
		}
		if strings.Contains(strings.ToLower(cmd), "playwright") {
			return "playwright e2e verification"
		}
		return compactCommand(matched[0])
	}
	first, _, _ := strings.Cut(cmd, "\n")
	return compactCommand(first)
}

func summarizeCheckOutput(out string) string {
	out = strings.TrimSpace(Redact(out))
	if out == "" {
		return ""
	}
	lines := strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n")
	var picked []string
	for _, raw := range lines {
		l := strings.TrimSpace(raw)
		if l == "" || strings.HasPrefix(l, "Created At:") || strings.HasPrefix(l, "Completed At:") || strings.HasPrefix(l, "Script completed") || strings.HasPrefix(l, "Wall time") || l == "Output:" {
			continue
		}
		low := strings.ToLower(l)
		if strings.Contains(low, "pass") || strings.Contains(low, "fail") || strings.HasPrefix(l, "ok ") || strings.HasPrefix(l, "ok\t") || strings.Contains(low, "error") || strings.Contains(low, "✔") || strings.Contains(low, "✖") || strings.Contains(low, "verified") {
			picked = append(picked, l)
			if len(picked) >= 4 {
				break
			}
		}
	}
	if len(picked) == 0 {
		for i := len(lines) - 1; i >= 0 && len(picked) < 3; i-- {
			l := strings.TrimSpace(lines[i])
			if l != "" && !strings.HasPrefix(l, "Command exited") && !strings.HasPrefix(l, "Created At:") && !strings.HasPrefix(l, "Completed At:") && !strings.HasPrefix(l, "Tool is running") && !strings.HasPrefix(l, "Task logs") && !strings.HasPrefix(l, "Log:") {
				picked = append([]string{l}, picked...)
			}
		}
	}
	return truncateRunes(strings.Join(picked, " | "), 240)
}

func inferCheckStatus(out string, explicitErr bool) string {
	if explicitErr {
		return "failed"
	}
	if m := exitCodeRe.FindStringSubmatch(out); m != nil {
		if m[1] == "0" {
			return "passed"
		}
		return "failed"
	}
	low := strings.ToLower(out)
	if strings.Contains(low, "\nfail\t") || strings.Contains(low, "--- fail:") || strings.Contains(low, "assertionerror") || strings.Contains(low, "error:") {
		return "failed"
	}
	return "passed"
}

func dedupeChecks(checks []Check, maxKeep int) []Check {
	seen := map[string]bool{}
	var out []Check
	for _, ck := range slices.Backward(checks) {
		if !seen[ck.Command] {
			seen[ck.Command] = true
			out = append(out, ck)
			if len(out) == maxKeep {
				break
			}
		}
	}
	slices.Reverse(out)
	return out
}

func extractCommitHashes(text string) []string {
	var out []string
	for _, m := range commitHashRe.FindAllStringSubmatch(text, -1) {
		h := m[1]
		if h == "" {
			h = m[2]
		}
		if len(h) >= 7 && !slices.Contains(out, h) {
			out = append(out, h)
		}
	}
	return out
}

func addUnique(xs []string, v string) []string {
	if v != "" && !slices.Contains(xs, v) {
		return append(xs, v)
	}
	return xs
}

// ---------- 1. Codex CLI / Desktop (~/.codex/sessions/YYYY/MM/DD/*.jsonl) ----------

func collectCodex(ctx context.Context, root string, m repoMatcher, cutoff time.Time, maxMatched int) ([]Episode, SourceStats) {
	st := SourceStats{Agent: "codex", Dir: root}
	if _, err := os.Stat(root); err != nil {
		return nil, st
	}
	st.Exists = true
	// Scan line 1 across up to 600 recent sessions (~15ms total) before applying
	// the per-repo matched cap, so high activity in other repos never hides older sessions.
	entries := recentFiles(root, func(p string, d fs.DirEntry) bool {
		return strings.HasSuffix(d.Name(), ".jsonl")
	}, cutoff, 600)
	st.Scanned = len(entries)

	var out []Episode
	for _, fe := range entries {
		if ctx.Err() != nil || len(out) >= maxMatched {
			break
		}
		turns := parseCodexSession(ctx, fe.path, m)
		// Each transcript is chronological. Apply the cap from its newest end.
		remaining := maxMatched - len(out)
		if len(turns) > remaining {
			turns = turns[len(turns)-remaining:]
		}
		out = append(out, turns...)
	}
	st.Matched = len(out)
	return out, st
}

func parseCodexSession(ctx context.Context, path string, m repoMatcher) []Episode {
	ep := Episode{Agent: "codex", SessionPath: path}
	matchedRoot := ""
	pendingCmds := map[string]string{}
	var prompts []string
	var finalAnswer string
	var editSummary string
	var lastAssistant string
	turnHadEdit := false
	lineIdx := 0

	var turns []Episode
	var nativeChecks, legacyChecks []Check
	hasCommandEvents := false
	finishTurn := func() {
		if hasCommandEvents {
			ep.Checks = append(ep.Checks, nativeChecks...)
		} else {
			ep.Checks = append(ep.Checks, legacyChecks...)
		}
		ep.Prompt = pickBestPrompt(prompts)
		rawSummary := editSummary
		if rawSummary == "" {
			rawSummary = finalAnswer
		}
		if rawSummary == "" {
			rawSummary = lastAssistant
		}
		ep.Summary, ep.SummaryBullets = cleanSummary(rawSummary)
		for _, h := range extractCommitHashes(rawSummary) {
			ep.Commits = addUnique(ep.Commits, h)
		}
		ep.Checks = dedupeChecks(ep.Checks, 6)
		if matchedRoot != "" && (ep.Prompt != "" || ep.Summary != "" || len(ep.Checks) > 0 || len(ep.Files) > 0) {
			turns = append(turns, ep)
		}
		ep = Episode{Agent: ep.Agent, SessionID: ep.SessionID, SessionPath: path, RepoRoot: ep.RepoRoot, Cwd: ep.Cwd, Branch: ep.Branch}
		prompts = nil
		editSummary, finalAnswer, lastAssistant = "", "", ""
		turnHadEdit = false
		hasCommandEvents = false
		nativeChecks, legacyChecks = nil, nil
		clear(pendingCmds)
	}
	scanJSONL(ctx, path, func(line []byte) bool {
		lineIdx++
		var row struct {
			Type      string          `json:"type"`
			Timestamp string          `json:"timestamp"`
			Payload   json.RawMessage `json:"payload"`
		}
		if json.Unmarshal(line, &row) != nil {
			return true
		}
		if row.Type == "session_meta" {
			var meta struct {
				ID        string `json:"id"`
				Cwd       string `json:"cwd"`
				Timestamp string `json:"timestamp"`
				Git       struct {
					Branch        string `json:"branch"`
					CommitHash    string `json:"commit_hash"`
					RepositoryURL string `json:"repository_url"`
				} `json:"git"`
			}
			if json.Unmarshal(row.Payload, &meta) == nil {
				ep.SessionID = meta.ID
				ep.Cwd = meta.Cwd
				ep.Branch = meta.Git.Branch
				ep.StartedAt = meta.Timestamp
				if ep.StartedAt == "" {
					ep.StartedAt = row.Timestamp
				}
				if root, ok := m.matchCwd(meta.Cwd, meta.Git.RepositoryURL); ok {
					matchedRoot = root
					ep.RepoRoot = m.repoRoot
				} else {
					return false
				}
			}
			return true
		}
		if matchedRoot == "" {
			if lineIdx > 5 {
				return false
			}
			return true
		}
		switch row.Type {
		case "event_msg":
			var ev struct {
				Type             string             `json:"type"`
				TurnID           string             `json:"turn_id"`
				Message          string             `json:"message"`
				LastAgentMessage string             `json:"last_agent_message"`
				Item             codexCompletedItem `json:"item"`
			}
			if json.Unmarshal(row.Payload, &ev) != nil {
				return true
			}
			switch ev.Type {
			case "task_started":
				finishTurn()
				ep.TurnID = ev.TurnID
				ep.StartedAt = row.Timestamp
			case "item_completed":
				switch ev.Item.Type {
				case "CommandExecution":
					hasCommandEvents = true
					cmd := codexCommandLine(ev.Item.Command)
					if ck, ok := ev.Item.check(cmd, matchedRoot, row.Timestamp); ok {
						nativeChecks = append(nativeChecks, ck)
					} else if gitCommitCmdRe.MatchString(cmd) && ev.Item.Exit != nil && *ev.Item.Exit == 0 {
						if _, ok := ev.Item.repoDir(matchedRoot); ok {
							for _, hash := range extractCommitHashes(ev.Item.Output) {
								ep.Commits = addUnique(ep.Commits, hash)
							}
						}
					}
				case "FileChange":
					if ev.Item.Status == "completed" {
						for _, p := range ev.Item.changedPaths() {
							if rel := m.toRel(p, matchedRoot); rel != "" {
								ep.Files = addUnique(ep.Files, rel)
								turnHadEdit = true
							}
						}
					}
				}
			case "user_message":
				cleaned := cleanPrompt(ev.Message, 320)
				if cleaned != "" && !isBoilerplatePrompt(cleaned) {
					prompts = addUnique(prompts, cleaned)
					turnHadEdit = false
				}
			case "task_complete":
				if strings.TrimSpace(ev.LastAgentMessage) != "" {
					finalAnswer = ev.LastAgentMessage
					if turnHadEdit {
						editSummary = ev.LastAgentMessage
					}
				}
			}
		case "response_item":
			var item struct {
				Type      string          `json:"type"`
				Role      string          `json:"role"`
				Phase     string          `json:"phase"`
				Name      string          `json:"name"`
				CallID    string          `json:"call_id"`
				Input     string          `json:"input"`
				Arguments string          `json:"arguments"`
				Output    json.RawMessage `json:"output"`
				Content   []struct {
					Type string `json:"type"`
					Text string `json:"text"`
				} `json:"content"`
			}
			if json.Unmarshal(row.Payload, &item) != nil {
				return true
			}
			switch item.Type {
			case "message":
				var sb strings.Builder
				for _, c := range item.Content {
					sb.WriteString(c.Text)
				}
				txt := strings.TrimSpace(sb.String())
				if txt == "" {
					return true
				}
				if item.Role == "user" {
					cleaned := cleanPrompt(txt, 320)
					if cleaned != "" && !isBoilerplatePrompt(cleaned) {
						prompts = addUnique(prompts, cleaned)
						turnHadEdit = false
					}
				} else if item.Role == "assistant" {
					lastAssistant = txt
					if item.Phase == "final_answer" {
						finalAnswer = txt
						if turnHadEdit {
							editSummary = txt
						}
					} else if turnHadEdit {
						editSummary = txt
					}
				}
			case "custom_tool_call", "function_call":
				raw := item.Input
				if raw == "" {
					raw = item.Arguments
				}
				cmd := ""
				if item.Name == "apply_patch" {
					turnHadEdit = true
					for _, mm := range patchFileRe.FindAllStringSubmatch(raw, -1) {
						ep.Files = addUnique(ep.Files, m.toRel(mm[1], matchedRoot))
					}
				} else if item.Name == "exec_command" || item.Name == "shell_command" || item.Name == "shell" || item.Name == "exec" {
					cmd = extractCodexCommand(raw)
					if cmd != "" && item.CallID != "" {
						pendingCmds[item.CallID] = cmd
					}
				}
				for _, mm := range shellWriteRe.FindAllStringSubmatch(cmd, -1) {
					p := mm[1]
					if p == "" {
						p = mm[2]
					}
					if p == "" {
						p = mm[3]
					}
					if rel := m.toRel(p, matchedRoot); rel != "" {
						ep.Files = addUnique(ep.Files, rel)
						turnHadEdit = true
					}
				}
			case "custom_tool_call_output", "function_call_output":
				outText := decodeToolOutput(item.Output)
				if cmd, ok := pendingCmds[item.CallID]; ok {
					delete(pendingCmds, item.CallID)
					if gitCommitCmdRe.MatchString(cmd) {
						for _, h := range extractCommitHashes(outText) {
							ep.Commits = addUnique(ep.Commits, h)
						}
					}
					if ck, ok := legacyCodexCheck(cmd, outText, row.Timestamp); ok {
						legacyChecks = append(legacyChecks, ck)
					}
				}
			}
		}
		if row.Timestamp != "" {
			ep.EndedAt = row.Timestamp
		}
		return true
	})
	finishTurn()
	return turns
}

func extractCodexCommand(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if strings.HasPrefix(raw, "{") {
		var obj struct {
			Cmd     string `json:"cmd"`
			Command any    `json:"command"`
		}
		if json.Unmarshal([]byte(raw), &obj) == nil {
			if obj.Cmd != "" {
				return obj.Cmd
			}
			switch v := obj.Command.(type) {
			case string:
				return v
			case []any:
				var parts []string
				for _, x := range v {
					if s, ok := x.(string); ok {
						parts = append(parts, s)
					}
				}
				return codexCommandLine(parts)
			}
		}
	}
	if strings.Count(raw, "exec_command(") != 1 {
		return ""
	}
	if mm := execCmdRe.FindStringSubmatch(raw); mm != nil {
		return mm[1]
	}
	if mm := execCmdQuoteRe.FindStringSubmatch(raw); mm != nil {
		return mm[1]
	}
	return ""
}

func decodeToolOutput(raw json.RawMessage) string {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return ""
	}
	if raw[0] == '"' {
		var s string
		if json.Unmarshal(raw, &s) == nil {
			return s
		}
	}
	if raw[0] == '[' {
		var items []struct {
			Text string `json:"text"`
		}
		if json.Unmarshal(raw, &items) == nil {
			var sb strings.Builder
			for _, x := range items {
				sb.WriteString(x.Text)
			}
			return sb.String()
		}
	}
	return string(raw)
}

// ---------- 2. Claude Code (~/.claude/projects/<encoded-cwd>/*.jsonl) ----------

func collectClaude(ctx context.Context, root string, m repoMatcher, cutoff time.Time, maxMatched int) ([]Episode, SourceStats) {
	st := SourceStats{Agent: "claude", Dir: root}
	dirs, err := os.ReadDir(root)
	if err != nil {
		return nil, st
	}
	st.Exists = true

	encodedRoots := make([]string, 0, len(m.roots))
	for _, r := range m.roots {
		encodedRoots = append(encodedRoots, claudeEncodePath(r))
	}
	encodedName := claudeEncodePath(m.repoName)

	var entries []fileEntry
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		name := strings.ToLower(d.Name())
		matchesDir := false
		for _, enc := range encodedRoots {
			if name == enc || strings.HasPrefix(name, enc+"-") {
				matchesDir = true
				break
			}
		}
		// Also include archived worktree project folders carrying the repo name.
		if !matchesDir && encodedName != "" && strings.Contains(name, "-"+encodedName) && (strings.Contains(name, "worktree") || strings.HasSuffix(name, "-"+encodedName)) {
			matchesDir = true
		}
		if !matchesDir {
			continue
		}
		projDir := filepath.Join(root, d.Name())
		files, err := os.ReadDir(projDir)
		if err != nil {
			continue
		}
		for _, f := range files {
			if f.IsDir() || !strings.HasSuffix(f.Name(), ".jsonl") {
				continue
			}
			info, err := f.Info()
			if err != nil || info.Size() == 0 || info.ModTime().Before(cutoff) {
				continue
			}
			entries = append(entries, fileEntry{path: filepath.Join(projDir, f.Name()), mtime: info.ModTime()})
		}
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].mtime.After(entries[j].mtime) })
	st.Scanned = len(entries)

	var out []Episode
	for _, fe := range entries {
		if ctx.Err() != nil || len(out) >= maxMatched {
			break
		}
		ep, ok := parseClaudeSession(ctx, fe.path, m)
		if ok {
			out = append(out, ep)
		}
	}
	st.Matched = len(out)
	return out, st
}

func parseClaudeSession(ctx context.Context, path string, m repoMatcher) (Episode, bool) {
	ep := Episode{Agent: "claude", SessionPath: path}
	matchedRoot := ""
	pendingBash := map[string]string{}
	var prompts []string
	var editSummary string
	var lastAssistant string
	turnHadEdit := false

	scanJSONL(ctx, path, func(line []byte) bool {
		var row struct {
			Type      string `json:"type"`
			Cwd       string `json:"cwd"`
			GitBranch string `json:"gitBranch"`
			SessionID string `json:"sessionId"`
			Timestamp string `json:"timestamp"`
			Message   struct {
				Role    string          `json:"role"`
				Content json.RawMessage `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal(line, &row) != nil {
			return true
		}
		if row.SessionID != "" && ep.SessionID == "" {
			ep.SessionID = row.SessionID
		}
		if row.GitBranch != "" && ep.Branch == "" {
			ep.Branch = row.GitBranch
		}
		if row.Cwd != "" && matchedRoot == "" {
			ep.Cwd = row.Cwd
			if root, ok := m.matchCwd(row.Cwd, ""); ok {
				matchedRoot = root
				ep.RepoRoot = m.repoRoot
			}
		}
		if row.Timestamp != "" {
			if ep.StartedAt == "" {
				ep.StartedAt = row.Timestamp
			}
			ep.EndedAt = row.Timestamp
		}

		content := bytes.TrimSpace(row.Message.Content)
		if len(content) == 0 {
			return true
		}

		if row.Type == "user" {
			if content[0] == '"' {
				var txt string
				if json.Unmarshal(content, &txt) == nil {
					cleaned := cleanPrompt(txt, 320)
					if cleaned != "" && !isBoilerplatePrompt(cleaned) {
						prompts = addUnique(prompts, cleaned)
						turnHadEdit = false
					}
				}
			} else if content[0] == '[' {
				var blocks []struct {
					Type      string          `json:"type"`
					Text      string          `json:"text"`
					ToolUseID string          `json:"tool_use_id"`
					IsError   bool            `json:"is_error"`
					Content   json.RawMessage `json:"content"`
				}
				if json.Unmarshal(content, &blocks) == nil {
					for _, b := range blocks {
						if b.Type == "text" {
							cleaned := cleanPrompt(b.Text, 320)
							if cleaned != "" && !isBoilerplatePrompt(cleaned) {
								prompts = addUnique(prompts, cleaned)
								turnHadEdit = false
							}
						} else if b.Type == "tool_result" {
							outText := decodeToolOutput(b.Content)
							for _, h := range extractCommitHashes(outText) {
								ep.Commits = addUnique(ep.Commits, h)
								turnHadEdit = true
							}
							if cmd, ok := pendingBash[b.ToolUseID]; ok {
								delete(pendingBash, b.ToolUseID)
								if isVerificationCommand(cmd) {
									ep.Checks = append(ep.Checks, Check{
										Command:   summarizeCommand(cmd),
										Status:    inferCheckStatus(outText, b.IsError),
										Output:    summarizeCheckOutput(outText),
										Timestamp: row.Timestamp,
									})
								}
							}
						}
					}
				}
			}
		} else if row.Type == "assistant" && content[0] == '[' {
			var blocks []struct {
				Type  string          `json:"type"`
				Text  string          `json:"text"`
				ID    string          `json:"id"`
				Name  string          `json:"name"`
				Input json.RawMessage `json:"input"`
			}
			if json.Unmarshal(content, &blocks) == nil {
				var sb strings.Builder
				for _, b := range blocks {
					switch b.Type {
					case "text":
						if strings.TrimSpace(b.Text) != "" {
							sb.WriteString(b.Text)
							sb.WriteByte('\n')
						}
					case "tool_use":
						var inp struct {
							Command  string `json:"command"`
							FilePath string `json:"file_path"`
							Path     string `json:"path"`
						}
						_ = json.Unmarshal(b.Input, &inp)
						if b.Name == "Bash" && inp.Command != "" && b.ID != "" {
							pendingBash[b.ID] = inp.Command
						}
						if b.Name == "Edit" || b.Name == "Write" || b.Name == "MultiEdit" || b.Name == "NotebookEdit" {
							turnHadEdit = true
						}
						for _, fp := range []string{inp.FilePath, inp.Path} {
							if rel := m.toRel(fp, matchedRoot); rel != "" {
								if matchedRoot == "" {
									matchedRoot = m.repoRoot
									ep.RepoRoot = m.repoRoot
								}
								ep.Files = addUnique(ep.Files, rel)
							}
						}
					}
				}
				if s := strings.TrimSpace(sb.String()); s != "" {
					lastAssistant = s
					if turnHadEdit {
						editSummary = s
					}
				}
			}
		}
		return true
	})

	if matchedRoot == "" {
		return Episode{}, false
	}
	ep.Prompt = pickBestPrompt(prompts)
	rawSummary := editSummary
	if rawSummary == "" {
		rawSummary = lastAssistant
	}
	if rawSummary != "" {
		ep.Summary, ep.SummaryBullets = cleanSummary(rawSummary)
		for _, h := range extractCommitHashes(rawSummary) {
			ep.Commits = addUnique(ep.Commits, h)
		}
	}
	if ep.Prompt == "" && ep.Summary == "" && len(ep.Checks) == 0 {
		return Episode{}, false
	}
	ep.Checks = dedupeChecks(ep.Checks, 6)
	return ep, true
}

// ---------- 3. Antigravity (~/.gemini/antigravity/brain/<id>/.system_generated/logs/transcript.jsonl) ----------

func collectAntigravity(ctx context.Context, root string, m repoMatcher, cutoff time.Time, maxMatched int) ([]Episode, SourceStats) {
	st := SourceStats{Agent: "antigravity", Dir: root}
	dirs, err := os.ReadDir(root)
	if err != nil {
		return nil, st
	}
	st.Exists = true
	var entries []fileEntry
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		p := filepath.Join(root, d.Name(), ".system_generated", "logs", "transcript.jsonl")
		info, err := os.Stat(p)
		if err != nil || info.IsDir() || info.Size() == 0 || info.ModTime().Before(cutoff) {
			continue
		}
		entries = append(entries, fileEntry{path: p, mtime: info.ModTime()})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].mtime.After(entries[j].mtime) })
	if len(entries) > 25 {
		entries = entries[:25]
	}
	st.Scanned = len(entries)

	baseNeedle := []byte(m.repoName)
	var out []Episode
	for _, fe := range entries {
		if ctx.Err() != nil || len(out) >= maxMatched {
			break
		}
		raw, err := readTail(fe.path, 2<<20)
		if err != nil || !bytes.Contains(raw, baseNeedle) {
			continue
		}
		eps := parseAntigravityTranscript(fe.path, raw, m)
		out = append(out, eps...)
	}
	st.Matched = len(out)
	return out, st
}

func readTail(path string, maxBytes int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if info.Size() <= maxBytes {
		return io.ReadAll(f)
	}
	if _, err := f.Seek(info.Size()-maxBytes, io.SeekStart); err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}
	if idx := bytes.IndexByte(raw, '\n'); idx >= 0 && idx+1 < len(raw) {
		raw = raw[idx+1:]
	}
	return raw, nil
}

func parseAntigravityTranscript(path string, raw []byte, m repoMatcher) []Episode {
	convID := filepath.Base(filepath.Dir(filepath.Dir(filepath.Dir(path))))
	var episodes []Episode
	var cur *Episode
	var pendingCmds []string
	pendingTasks := map[string]string{}
	var lastReply string

	flush := func() {
		if cur == nil {
			return
		}
		if lastReply != "" {
			cur.Summary, cur.SummaryBullets = cleanSummary(lastReply)
			for _, h := range extractCommitHashes(lastReply) {
				cur.Commits = addUnique(cur.Commits, h)
			}
		}
		if len(cur.Files) > 0 || len(cur.Commits) > 0 || len(cur.Checks) > 0 {
			cur.Checks = dedupeChecks(cur.Checks, 6)
			episodes = append(episodes, *cur)
		}
		cur = nil
		pendingCmds = nil
		lastReply = ""
	}

	scanner := bufio.NewScanner(bytes.NewReader(raw))
	scanner.Buffer(make([]byte, 64*1024), 4<<20)
	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		var row struct {
			Type      string `json:"type"`
			Content   string `json:"content"`
			CreatedAt string `json:"created_at"`
			ToolCalls []struct {
				Name string            `json:"name"`
				Args map[string]string `json:"args"`
			} `json:"tool_calls"`
		}
		if json.Unmarshal(line, &row) != nil {
			continue
		}
		switch row.Type {
		case "USER_INPUT":
			prompt := extractUserRequest(row.Content)
			if prompt == "" {
				continue
			}
			if cur != nil && (len(cur.Files) > 0 || len(cur.Commits) > 0 || len(cur.Checks) > 0) {
				flush()
			}
			if cur == nil {
				p := cleanPrompt(prompt, 320)
				if isTrivialAck(p) {
					p = ""
				}
				cur = &Episode{
					Agent:       "antigravity",
					SessionID:   convID,
					SessionPath: path,
					RepoRoot:    m.repoRoot,
					StartedAt:   row.CreatedAt,
					EndedAt:     row.CreatedAt,
					Prompt:      p,
				}
			} else {
				if cur.Prompt == "" {
					if p := cleanPrompt(prompt, 320); p != "" && !isTrivialAck(p) {
						cur.Prompt = p
					}
				}
				cur.EndedAt = row.CreatedAt
			}
		case "PLANNER_RESPONSE":
			if cur == nil {
				continue
			}
			if row.CreatedAt != "" {
				cur.EndedAt = row.CreatedAt
			}
			if strings.TrimSpace(row.Content) != "" {
				lastReply = row.Content
			}
			pendingCmds = nil
			for _, tc := range row.ToolCalls {
				switch tc.Name {
				case "edit_file", "write_file":
					p := unquoteArg(tc.Args["Path"])
					if rel := m.toRel(p, ""); rel != "" {
						cur.Files = addUnique(cur.Files, rel)
					}
				case "run_command":
					cmd := unquoteArg(tc.Args["CommandLine"])
					if cmd != "" && (strings.Contains(cmd, m.repoName) || len(cur.Files) > 0) {
						pendingCmds = append(pendingCmds, cmd)
					}
				}
			}
		case "GENERIC":
			if cur == nil {
				continue
			}
			if row.CreatedAt != "" {
				cur.EndedAt = row.CreatedAt
			}
			for _, h := range extractCommitHashes(row.Content) {
				cur.Commits = addUnique(cur.Commits, h)
			}
			if len(pendingCmds) > 0 {
				if bm := bgTaskStartRe.FindStringSubmatch(row.Content); bm != nil {
					for _, cmd := range pendingCmds {
						if isVerificationCommand(cmd) {
							pendingTasks[bm[1]] = cmd
						}
					}
				} else {
					for _, cmd := range pendingCmds {
						if isVerificationCommand(cmd) {
							cur.Checks = append(cur.Checks, Check{
								Command:   summarizeCommand(cmd),
								Status:    inferCheckStatus(row.Content, false),
								Output:    summarizeCheckOutput(row.Content),
								Timestamp: row.CreatedAt,
							})
						}
					}
				}
				pendingCmds = nil
			}
		case "SYSTEM_MESSAGE":
			if cur == nil {
				continue
			}
			if mm := bgTaskFinishRe.FindStringSubmatch(row.Content); mm != nil {
				taskID, body := mm[1], mm[2]
				for _, h := range extractCommitHashes(body) {
					cur.Commits = addUnique(cur.Commits, h)
				}
				if cmd, ok := pendingTasks[taskID]; ok {
					delete(pendingTasks, taskID)
					status := inferCheckStatus(body, false)
					out := summarizeCheckOutput(body)
					cur.Checks = append(cur.Checks, Check{
						Command:   summarizeCommand(cmd),
						Status:    status,
						Output:    out,
						Timestamp: row.CreatedAt,
					})
					if strings.Contains(strings.ToLower(cmd), "playwright") && !strings.Contains(strings.ToLower(summarizeCommand(cmd)), "playwright") {
						cur.Checks = append(cur.Checks, Check{
							Command:   "playwright e2e verification",
							Status:    status,
							Output:    out,
							Timestamp: row.CreatedAt,
						})
					}
				}
			}
		}
	}
	flush()
	return episodes
}

func extractUserRequest(content string) string {
	if m := userReqTagRe.FindStringSubmatch(content); m != nil {
		return strings.TrimSpace(m[1])
	}
	if isBoilerplatePrompt(content) {
		return ""
	}
	return strings.TrimSpace(content)
}

func unquoteArg(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		var u string
		if json.Unmarshal([]byte(s), &u) == nil {
			return u
		}
	}
	if strings.HasPrefix(s, `"`) {
		s = strings.TrimPrefix(s, `"`)
		s = strings.TrimSuffix(s, `"`)
		s = strings.NewReplacer(`\n`, "\n", `\t`, "\t", `\"`, `"`, `\\`, `\`).Replace(s)
	}
	return s
}
