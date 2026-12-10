// Package tickets fetches, normalizes, and caches external issue-tracker context
// retrieved through user-configured external MCP servers.
package tickets

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/zzayne/theworld/internal/extmcp"
	"github.com/zzayne/theworld/internal/sessions"
)

// Context holds normalized background retrieved for a ticket ID from an external MCP server.
type Context struct {
	ID            string `json:"id"`
	Title         string `json:"title,omitempty"`
	Status        string `json:"status,omitempty"`
	Priority      string `json:"priority,omitempty"`
	Assignee      string `json:"assignee,omitempty"`
	URL           string `json:"url,omitempty"`
	Summary       string `json:"summary,omitempty"`
	Body          string `json:"body,omitempty"`
	ConnectorID   string `json:"connector_id,omitempty"`
	ConnectorName string `json:"connector_name,omitempty"`
	FetchedAt     string `json:"fetched_at,omitempty"`
	Error         string `json:"error,omitempty"`
}

func cacheLocation(ctx context.Context, dir string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--path-format=absolute", "--git-common-dir")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return filepath.Join(strings.TrimSuffix(string(out), "\n"), "theworld", "tickets.json"), nil
}

func loadFile(path string) (map[string]Context, error) {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return map[string]Context{}, nil
	}
	if err != nil {
		return nil, err
	}
	var rows []Context
	if err := json.Unmarshal(b, &rows); err != nil {
		return nil, err
	}
	out := make(map[string]Context, len(rows))
	for _, r := range rows {
		if key := canonicalID(r.ID); key != "" {
			out[key] = r
		}
	}
	return out, nil
}

// LoadCache reads cached ticket contexts from <git-common-dir>/theworld/tickets.json.
func LoadCache(ctx context.Context, dir string) (map[string]Context, error) {
	p, err := cacheLocation(ctx, dir)
	if err != nil {
		return nil, err
	}
	return loadFile(p)
}

var cacheWrites sync.Mutex

// SaveCache merges updated ticket contexts into <git-common-dir>/theworld/tickets.json.
func SaveCache(ctx context.Context, dir string, items []Context) error {
	if len(items) == 0 {
		return nil
	}
	p, err := cacheLocation(ctx, dir)
	if err != nil {
		return err
	}
	folder := filepath.Dir(p)
	if err := os.MkdirAll(folder, 0700); err != nil {
		return err
	}
	cacheWrites.Lock()
	defer cacheWrites.Unlock()
	lock, err := os.OpenFile(p+".lock", os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fmt.Errorf("acquire ticket cache lock: %w", err)
	}
	defer os.Remove(lock.Name())
	lock.Close()

	existing, err := loadFile(p)
	if err != nil {
		return err
	}
	for _, item := range items {
		key := canonicalID(item.ID)
		if key == "" || item.Error != "" {
			continue
		}
		existing[key] = item
	}
	rows := make([]Context, 0, len(existing))
	keys := make([]string, 0, len(existing))
	for k := range existing {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		rows = append(rows, existing[k])
	}
	tmp, err := os.CreateTemp(folder, "tickets-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0600); err != nil {
		tmp.Close()
		return err
	}
	if err := json.NewEncoder(tmp).Encode(rows); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), p)
}

func canonicalID(id string) string {
	return strings.ToUpper(strings.TrimSpace(id))
}

// MatchConnector finds the first enabled connector configured to query ticketID.
func MatchConnector(connectors []extmcp.Connector, ticketID string) (extmcp.Connector, bool) {
	for _, c := range connectors {
		if !c.Enabled || strings.TrimSpace(c.Tool) == "" {
			continue
		}
		if c.MatchesTicket(ticketID) {
			return c, true
		}
	}
	return extmcp.Connector{}, false
}

// FetchOne invokes a specific connector to retrieve and normalize one ticket.
func FetchOne(ctx context.Context, c extmcp.Connector, ticketID string) (Context, error) {
	ticketID = strings.TrimSpace(ticketID)
	if ticketID == "" {
		return Context{}, fmt.Errorf("ticket id required")
	}
	args := extmcp.RenderArguments(c.Arguments, ticketID)
	res, err := extmcp.CallTool(ctx, c, c.Tool, args)
	if err != nil {
		return Context{
			ID:            ticketID,
			URL:           c.ExpandURL(ticketID),
			ConnectorID:   c.ID,
			ConnectorName: c.Name,
			Error:         sessions.Redact(err.Error()),
		}, err
	}
	return Normalize(ticketID, c, res), nil
}

// FetchForIDs fetches ticket contexts for the requested IDs using matching enabled connectors.
// Already-cached tickets are reused unless force is true. Successful results are persisted to cache.
func FetchForIDs(ctx context.Context, repoDir string, connectors []extmcp.Connector, ids []string, force bool) ([]Context, error) {
	cache, err := LoadCache(ctx, repoDir)
	if err != nil {
		cache = map[string]Context{}
	}
	type task struct {
		id   string
		conn extmcp.Connector
	}
	var tasks []task
	var results []Context
	seen := map[string]bool{}
	for _, raw := range ids {
		id := strings.TrimSpace(raw)
		key := canonicalID(id)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		if !force {
			if cached, ok := cache[key]; ok && cached.Error == "" {
				results = append(results, cached)
				continue
			}
		}
		conn, ok := MatchConnector(connectors, id)
		if !ok {
			continue
		}
		tasks = append(tasks, task{id: id, conn: conn})
	}
	if len(tasks) == 0 {
		return results, nil
	}

	sem := make(chan struct{}, 4)
	var mu sync.Mutex
	var wg sync.WaitGroup
	var fetched []Context
	for _, t := range tasks {
		wg.Add(1)
		sem <- struct{}{}
		go func(t task) {
			defer wg.Done()
			defer func() { <-sem }()
			item, _ := FetchOne(ctx, t.conn, t.id)
			mu.Lock()
			results = append(results, item)
			if item.Error == "" {
				fetched = append(fetched, item)
			}
			mu.Unlock()
		}(t)
	}
	wg.Wait()
	if len(fetched) > 0 && repoDir != "" {
		return results, SaveCache(ctx, repoDir, fetched)
	}
	return results, nil
}

// Normalize converts an MCP CallResult (structured JSON, JSON text, or Markdown/plain text)
// into a clean Ticket Context.
func Normalize(ticketID string, c extmcp.Connector, res extmcp.CallResult) Context {
	tc := Context{
		ID:            ticketID,
		URL:           c.ExpandURL(ticketID),
		ConnectorID:   c.ID,
		ConnectorName: c.Name,
		FetchedAt:     time.Now().UTC().Format(time.RFC3339),
	}
	if res.IsError {
		msg := strings.TrimSpace(sessions.Redact(res.Text))
		if msg == "" {
			msg = "MCP tool returned an error"
		}
		tc.Error = truncateRunes(msg, 300)
		return tc
	}

	var obj map[string]any
	if len(res.StructuredContent) > 0 {
		obj = res.StructuredContent
	} else if trimmed := strings.TrimSpace(res.Text); strings.HasPrefix(trimmed, "{") {
		var parsed map[string]any
		if json.Unmarshal([]byte(trimmed), &parsed) == nil {
			obj = parsed
		}
	}

	if obj != nil {
		obj = unwrapTicketObject(obj)
		tc.Title = firstString(obj, "title", "summary", "name", "subject")
		tc.Status = firstNamed(obj, "status", "state", "workflow_status")
		tc.Priority = firstNamed(obj, "priority", "severity")
		tc.Assignee = firstNamed(obj, "assignee", "owner", "assigned_to")
		if u := firstString(obj, "url", "html_url", "web_url", "link", "permalink"); u != "" {
			tc.URL = u
		}
		desc := firstString(obj, "description", "body", "content", "detail", "details", "markdown")
		if desc == "" && res.Text != "" {
			desc = res.Text
		}
		tc.Body = truncateRunes(strings.TrimSpace(sessions.Redact(desc)), 4000)
		tc.Summary = summarizeBody(tc.Body, tc.Title)
	} else {
		parseTextTicket(&tc, res.Text)
	}

	tc.Title = truncateRunes(strings.TrimSpace(sessions.Redact(tc.Title)), 220)
	tc.Status = truncateRunes(strings.TrimSpace(tc.Status), 48)
	tc.Priority = truncateRunes(strings.TrimSpace(tc.Priority), 48)
	tc.Assignee = truncateRunes(strings.TrimSpace(tc.Assignee), 80)
	tc.Summary = truncateRunes(strings.TrimSpace(sessions.Redact(tc.Summary)), 420)
	return tc
}

func unwrapTicketObject(m map[string]any) map[string]any {
	for range 3 {
		if firstString(m, "title", "summary", "name", "subject", "description", "body") != "" {
			return m
		}
		unwrapped := false
		for _, k := range []string{"data", "ticket", "issue", "result", "item", "fields"} {
			if sub, ok := m[k].(map[string]any); ok {
				m = sub
				unwrapped = true
				break
			}
		}
		if !unwrapped {
			break
		}
	}
	// Handle Jira-style {key, fields: {summary, description, status, ...}}
	if fields, ok := m["fields"].(map[string]any); ok {
		merged := make(map[string]any, len(m)+len(fields))
		for k, v := range m {
			merged[k] = v
		}
		for k, v := range fields {
			merged[k] = v
		}
		return merged
	}
	return m
}

func firstString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	return ""
}

func firstNamed(m map[string]any, keys ...string) string {
	for _, k := range keys {
		v, ok := m[k]
		if !ok || v == nil {
			continue
		}
		switch x := v.(type) {
		case string:
			if s := strings.TrimSpace(x); s != "" {
				return s
			}
		case map[string]any:
			if s := firstString(x, "name", "display_name", "displayName", "label", "title", "email", "username"); s != "" {
				return s
			}
		}
	}
	return ""
}

var (
	mdStatusRe   = regexp.MustCompile(`(?im)^(?:[-*]\s*)?(?:\*\*)?(?:status|state|状态)(?:\*\*)?\s*[:：]\s*(.+)$`)
	mdPriorityRe = regexp.MustCompile(`(?im)^(?:[-*]\s*)?(?:\*\*)?(?:priority|优先级)(?:\*\*)?\s*[:：]\s*(.+)$`)
	mdAssigneeRe = regexp.MustCompile(`(?im)^(?:[-*]\s*)?(?:\*\*)?(?:assignee|owner|负责人|经办人)(?:\*\*)?\s*[:：]\s*(.+)$`)
	httpURLRe    = regexp.MustCompile(`https?://[^\s)>\]"']+`)
)

func parseTextTicket(tc *Context, raw string) {
	cleaned := strings.TrimSpace(strings.ReplaceAll(sessions.Redact(raw), "\r\n", "\n"))
	tc.Body = truncateRunes(cleaned, 4000)
	if cleaned == "" {
		return
	}
	if m := mdStatusRe.FindStringSubmatch(cleaned); m != nil {
		tc.Status = strings.TrimSpace(strings.ReplaceAll(m[1], "**", ""))
	}
	if m := mdPriorityRe.FindStringSubmatch(cleaned); m != nil {
		tc.Priority = strings.TrimSpace(strings.ReplaceAll(m[1], "**", ""))
	}
	if m := mdAssigneeRe.FindStringSubmatch(cleaned); m != nil {
		tc.Assignee = strings.TrimSpace(strings.ReplaceAll(m[1], "**", ""))
	}
	if tc.URL == "" {
		if u := httpURLRe.FindString(cleaned); u != "" {
			tc.URL = u
		}
	}
	lines := strings.Split(cleaned, "\n")
	for _, line := range lines {
		l := strings.TrimSpace(line)
		if l == "" {
			continue
		}
		l = strings.TrimLeft(l, "# ")
		l = strings.TrimSpace(strings.ReplaceAll(l, "**", ""))
		// Strip leading ticket ID prefix like "CAWP-123: Title" or "[CAWP-123] Title"
		for _, prefix := range []string{"[" + tc.ID + "]", tc.ID + ":", tc.ID + "：", tc.ID + " -", tc.ID + " ·", tc.ID + " "} {
			if len(l) > len(prefix) && strings.EqualFold(l[:len(prefix)], prefix) {
				l = strings.TrimSpace(l[len(prefix):])
			}
		}
		if l != "" {
			tc.Title = l
			break
		}
	}
	tc.Summary = summarizeBody(cleaned, tc.Title)
}

func summarizeBody(body, title string) string {
	body = strings.TrimSpace(body)
	if body == "" {
		return ""
	}
	var paras []string
	for _, line := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		l := strings.TrimSpace(line)
		if l == "" || strings.HasPrefix(l, "```") || strings.HasPrefix(l, "#") {
			continue
		}
		if mdStatusRe.MatchString(l) || mdPriorityRe.MatchString(l) || mdAssigneeRe.MatchString(l) {
			continue
		}
		clean := strings.TrimSpace(strings.ReplaceAll(l, "**", ""))
		if clean == "" || strings.EqualFold(clean, title) {
			continue
		}
		paras = append(paras, clean)
		if len([]rune(strings.Join(paras, " "))) >= 280 || len(paras) >= 3 {
			break
		}
	}
	return truncateRunes(strings.Join(paras, " "), 420)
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
