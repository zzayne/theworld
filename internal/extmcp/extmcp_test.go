package extmcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/zzayne/theworld/internal/testutil"
)

func TestStreamableHTTPJSONAndSSE(t *testing.T) {
	t.Setenv("TEST_MCP_TOKEN", "top-secret-token")

	for _, useSSE := range []bool{false, true} {
		t.Run(fmt.Sprintf("sse=%t", useSSE), func(t *testing.T) {
			srv := testutil.HTTPServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer top-secret-token" {
					t.Error("request missing expanded Authorization")
				}
				var req struct {
					ID     json.RawMessage `json:"id"`
					Method string          `json:"method"`
					Params struct {
						Name      string         `json:"name"`
						Arguments map[string]any `json:"arguments"`
					} `json:"params"`
				}
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					http.Error(w, err.Error(), 400)
					return
				}
				if req.Method == "notifications/initialized" {
					w.WriteHeader(http.StatusAccepted)
					return
				}
				if req.Method != "initialize" && r.Header.Get("Mcp-Session-Id") != "sess-42" {
					t.Error("request missing negotiated session ID")
				}
				var result any
				switch req.Method {
				case "initialize":
					w.Header().Set("Mcp-Session-Id", "sess-42")
					result = map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{"tools": map[string]any{}}}
				case "tools/list":
					result = map[string]any{
						"tools": []map[string]any{
							{"name": "get_ticket", "description": "Fetch ticket", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"id": map[string]any{"type": "string"}}}},
						},
					}
				case "tools/call":
					result = map[string]any{
						"content": []map[string]any{
							{"type": "text", "text": fmt.Sprintf(`{"title":"Fix %v","status":"In Progress"}`, req.Params.Arguments["id"])},
						},
					}
				}
				msg, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
				if useSSE {
					w.Header().Set("Content-Type", "text/event-stream")
					fmt.Fprintf(w, "event: message\ndata: %s\n\n", msg)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				w.Write(msg)
			}))

			c := Connector{
				ID:        "cawplan",
				Name:      "CawPlan",
				Enabled:   true,
				Transport: "http",
				URL:       srv.URL,
				Headers:   map[string]string{"Authorization": "Bearer ${TEST_MCP_TOKEN}"},
				Tool:      "get_ticket",
				Arguments: map[string]any{"id": "{{ticket}}"},
			}
			tools, err := Discover(context.Background(), c)
			if err != nil || len(tools) != 1 || tools[0].Name != "get_ticket" {
				t.Fatalf("Discover: %+v, err=%v", tools, err)
			}
			res, err := CallTool(context.Background(), c, c.Tool, RenderArguments(c.Arguments, "CAWP-123"))
			if err != nil || !strings.Contains(res.Text, "Fix CAWP-123") {
				t.Fatalf("CallTool: %+v, err=%v", res, err)
			}
		})
	}
}

func TestLegacySSEAndFallback(t *testing.T) {
	var mu sync.Mutex
	var streamCh chan string

	srv := testutil.HTTPServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/mcp":
			if r.Method == http.MethodPost {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			w.Header().Set("Content-Type", "text/event-stream")
			flusher := w.(http.Flusher)
			ch := make(chan string, 8)
			mu.Lock()
			streamCh = ch
			mu.Unlock()
			fmt.Fprint(w, "event: endpoint\ndata: /messages?session=1\n\n")
			flusher.Flush()
			for {
				select {
				case msg := <-ch:
					fmt.Fprintf(w, "event: message\ndata: %s\n\n", msg)
					flusher.Flush()
				case <-r.Context().Done():
					return
				}
			}
		case "/messages":
			var req struct {
				ID     json.RawMessage `json:"id"`
				Method string          `json:"method"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			w.WriteHeader(http.StatusAccepted)
			if req.Method == "notifications/initialized" {
				return
			}
			var result any
			if req.Method == "initialize" {
				result = map[string]any{"protocolVersion": "2024-11-05"}
			} else {
				result = map[string]any{"tools": []map[string]any{{"name": "lookup_issue"}}}
			}
			msg, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
			mu.Lock()
			ch := streamCh
			mu.Unlock()
			if ch != nil {
				ch <- string(msg)
			}
		}
	}))

	c := Connector{
		ID:        "legacy",
		Name:      "Legacy SSE",
		Enabled:   true,
		Transport: "http", // should auto-fallback on 405
		URL:       srv.URL + "/mcp",
	}
	tools, err := Discover(context.Background(), c)
	if err != nil || len(tools) != 1 || tools[0].Name != "lookup_issue" {
		t.Fatalf("legacy SSE discover: %+v, err=%v", tools, err)
	}
}

func TestConfigUpsertSecretPreservationAndDelete(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "connectors.json")
	t.Setenv("THEWORLD_CONNECTORS_FILE", cfgPath)

	saved, err := Upsert(Connector{
		Name:      "Linear",
		Enabled:   true,
		Transport: "http",
		URL:       "https://mcp.linear.app/mcp",
		Headers: map[string]string{
			"Authorization": "Bearer lin_api_literal_secret",
			"X-Workspace":   "${LINEAR_WORKSPACE}",
		},
		Tool: "get_issue",
	})
	if err != nil || saved.ID != "linear" {
		t.Fatalf("Upsert: %+v, err=%v", saved, err)
	}
	all, err := Load(context.Background(), "")
	if err != nil || len(all) != 1 {
		t.Fatalf("Load: %+v, err=%v", all, err)
	}
	masked := Redacted(all)
	if masked[0].Headers["Authorization"] != "Bearer "+SecretMask {
		t.Fatalf("expected masked bearer token, got %q", masked[0].Headers["Authorization"])
	}
	if masked[0].Headers["X-Workspace"] != "${LINEAR_WORKSPACE}" {
		t.Fatalf("expected env var placeholder preserved, got %q", masked[0].Headers["X-Workspace"])
	}

	// Simulate UI edit submitting back the masked Authorization header.
	edited := masked[0]
	edited.Tool = "get_issue_v2"
	if _, err := Upsert(edited); err != nil {
		t.Fatalf("second Upsert: %v", err)
	}
	reloaded, err := Load(context.Background(), "")
	if err != nil || len(reloaded) != 1 || reloaded[0].Tool != "get_issue_v2" || reloaded[0].Headers["Authorization"] != "Bearer lin_api_literal_secret" {
		t.Fatalf("secret not preserved: %+v, err=%v", reloaded, err)
	}

	if err := Delete("linear"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	after, err := Load(context.Background(), "")
	if err != nil || len(after) != 0 {
		t.Fatalf("expected empty after delete: %+v, err=%v", after, err)
	}
}
