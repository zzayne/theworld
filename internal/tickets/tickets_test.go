package tickets

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/zzayne/theworld/internal/extmcp"
	"github.com/zzayne/theworld/internal/testutil"
)

func TestNormalizeJSONAndMarkdown(t *testing.T) {
	conn := extmcp.Connector{
		ID:          "cawplan",
		Name:        "CawPlan",
		URLTemplate: "https://app.cawplan.com/issue/{{ticket}}",
	}
	jsonRes := extmcp.CallResult{
		Text: `{"data":{"title":"Fix thumbnail cache","status":{"name":"In Progress"},"priority":"High","assignee":{"displayName":"Zayne"},"description":"Avoid reusing stale preview URLs when cards switch. Token sk-secret1234567890abcdef"}}`,
	}
	tc := Normalize("CAWP-42", conn, jsonRes)
	if tc.ID != "CAWP-42" || tc.Title != "Fix thumbnail cache" || tc.Status != "In Progress" || tc.Priority != "High" || tc.Assignee != "Zayne" || tc.URL != "https://app.cawplan.com/issue/CAWP-42" {
		t.Fatalf("unexpected JSON ticket: %+v", tc)
	}
	if strings.Contains(tc.Body, "sk-secret") || !strings.Contains(tc.Body, "[REDACTED]") {
		t.Fatalf("expected secret redacted in ticket body: %q", tc.Body)
	}

	mdRes := extmcp.CallResult{
		Text: "# [ENG-77] Add turn timeline\n\nStatus: Open\nPriority: Medium\nAssignee: Alice\n\nShow chronological agent turns under each theme walkthrough.\nhttps://linear.app/team/issue/ENG-77",
	}
	md := Normalize("ENG-77", extmcp.Connector{ID: "linear", Name: "Linear"}, mdRes)
	if md.Title != "Add turn timeline" || md.Status != "Open" || md.Priority != "Medium" || md.Assignee != "Alice" || md.URL != "https://linear.app/team/issue/ENG-77" || !strings.Contains(md.Summary, "chronological agent turns") {
		t.Fatalf("unexpected markdown ticket: %+v", md)
	}
}

func TestFetchForIDsAndCache(t *testing.T) {
	dir := t.TempDir()
	if err := exec.Command("git", "init", "-q", dir).Run(); err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	srv := testutil.HTTPServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Params struct {
				Arguments map[string]any `json:"arguments"`
			} `json:"params"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.Method == "notifications/initialized" {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		var result any
		if req.Method == "initialize" {
			result = map[string]any{"protocolVersion": "2025-06-18"}
		} else {
			calls.Add(1)
			result = map[string]any{
				"content": []map[string]any{{"type": "text", "text": `{"title":"Ticket ` + req.Params.Arguments["ticket_id"].(string) + `","status":"Open"}`}},
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
	}))

	conns := []extmcp.Connector{{
		ID:            "cawplan",
		Name:          "CawPlan",
		Enabled:       true,
		Transport:     "http",
		URL:           srv.URL,
		TicketPattern: `\bCAWP-\d+\b`,
		Tool:          "ticket_get",
		Arguments:     map[string]any{"ticket_id": "{{ticket}}"},
	}}
	// First fetch calls MCP once and caches.
	got, err := FetchForIDs(context.Background(), dir, conns, []string{"CAWP-101", "OTHER-9"}, false)
	if err != nil || len(got) != 1 || got[0].Title != "Ticket CAWP-101" || calls.Load() != 1 {
		t.Fatalf("first fetch: %+v calls=%d err=%v", got, calls.Load(), err)
	}
	// Second fetch without force uses cache (no extra MCP call).
	got2, err := FetchForIDs(context.Background(), dir, conns, []string{"CAWP-101"}, false)
	if err != nil || len(got2) != 1 || calls.Load() != 1 {
		t.Fatalf("cached fetch: %+v calls=%d err=%v", got2, calls.Load(), err)
	}
	// Forced refresh calls MCP again.
	_, err = FetchForIDs(context.Background(), dir, conns, []string{"CAWP-101"}, true)
	if err != nil || calls.Load() != 2 {
		t.Fatalf("forced fetch: calls=%d err=%v", calls.Load(), err)
	}
	// Another process holds the cache lock. A successful lookup alone cannot
	// produce a refreshed walkthrough until its context has been persisted.
	if err := os.WriteFile(filepath.Join(dir, ".git", "theworld", "tickets.json.lock"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := FetchForIDs(t.Context(), dir, conns, []string{"CAWP-102"}, false); err == nil {
		t.Fatal("expected cache write failure")
	}
}
