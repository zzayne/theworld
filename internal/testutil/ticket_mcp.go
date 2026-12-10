package testutil

import (
	"encoding/json"
	"net/http"
	"testing"
)

// TicketMCP starts a local Streamable HTTP server with a lookup tool taking an issue_key.
func TicketMCP(t *testing.T, authorization string) string {
	t.Helper()
	srv := HTTPServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Authorization") != authorization {
			http.Error(w, "expected authenticated POST", http.StatusUnauthorized)
			return
		}
		var req struct {
			ID     json.RawMessage
			Method string
			Params struct {
				Name      string
				Arguments map[string]string
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		var result any
		switch req.Method {
		case "initialize":
			w.Header().Set("Mcp-Session-Id", "ticket-session")
			result = map[string]any{
				"protocolVersion": "2025-06-18",
				"capabilities":    map[string]any{"tools": struct{}{}},
				"serverInfo":      map[string]string{"name": "tickets", "version": "1"},
			}
		case "notifications/initialized":
			w.WriteHeader(http.StatusAccepted)
			return
		case "tools/list":
			schema := map[string]any{
				"type":       "object",
				"properties": map[string]any{"issue_key": map[string]string{"type": "string"}},
				"required":   []string{"issue_key"},
			}
			result = map[string]any{"tools": []map[string]any{{"name": "lookup", "inputSchema": schema}}}
		case "tools/call":
			id := req.Params.Arguments["issue_key"]
			if req.Params.Name != "lookup" || id == "" {
				http.Error(w, "expected lookup(issue_key)", http.StatusBadRequest)
				return
			}
			result = map[string]any{"structuredContent": map[string]string{"title": "Details for " + id, "status": "Open", "description": "Ticket from the mock tracker."}}
		default:
			http.Error(w, "unexpected method", http.StatusBadRequest)
			return
		}
		if req.Method != "initialize" && r.Header.Get("Mcp-Session-Id") != "ticket-session" {
			http.Error(w, "missing session", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
	}))
	return srv.URL
}
