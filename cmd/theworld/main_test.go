package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zzayne/theworld/internal/analyzer"
	"github.com/zzayne/theworld/internal/dossier"
	"github.com/zzayne/theworld/internal/extmcp"
	"github.com/zzayne/theworld/internal/testutil"
	"github.com/zzayne/theworld/internal/tickets"
)

func runOutput(t *testing.T, args ...string) []byte {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "stdout")
	if err != nil {
		t.Fatal(err)
	}
	orig := os.Stdout
	os.Stdout = f
	defer func() {
		os.Stdout = orig
		f.Close()
	}()
	if code, err := run(args); err != nil || code != 0 {
		t.Fatalf("%v: exit %d, %v", args, code, err)
	}
	b, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestConnectorsAndFetchTickets(t *testing.T) {
	const secret = "cli-ticket-credential"
	t.Setenv("THEWORLD_CONNECTORS_FILE", filepath.Join(t.TempDir(), "connectors.json"))
	t.Setenv("THEWORLD_NO_SESSIONS", "1")
	dir := t.TempDir()
	t.Chdir(dir)
	if err := exec.Command("git", "init", "-q").Run(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("preview.go", []byte("package preview\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := dossier.Save(t.Context(), dir, dossier.Dossier{Theme: "ENG-42 Preview", Files: []string{"preview.go"}}, "human"); err != nil {
		t.Fatal(err)
	}
	conn := extmcp.Connector{ID: "tracker", Enabled: true, URL: testutil.TicketMCP(t, "Bearer "+secret),
		Headers: map[string]string{"Authorization": "Bearer " + secret}, Tool: "lookup", Arguments: map[string]any{"issue_key": "{{ticket}}"}}
	if _, err := extmcp.Upsert(conn); err != nil {
		t.Fatal(err)
	}
	runJSON := func(out any, args ...string) {
		t.Helper()
		data := runOutput(t, args...)
		if strings.Contains(string(data), secret) {
			t.Fatalf("%v exposed the connector credential", args)
		}
		if err := json.Unmarshal(data, out); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
	}
	var cfg extmcp.Config
	runJSON(&cfg, "connectors", "list", "--format", "json")
	if len(cfg.Connectors) != 1 || cfg.Connectors[0].ID != conn.ID || cfg.Connectors[0].Headers["Authorization"] != "Bearer "+extmcp.SecretMask {
		t.Fatal("expected a masked tracker connector")
	}
	var tools []extmcp.ToolInfo
	runJSON(&tools, "connectors", "discover", "--format", "json", conn.ID)
	if len(tools) != 1 || tools[0].Name != conn.Tool {
		t.Fatalf("tools: %+v", tools)
	}
	var trial tickets.Context
	runJSON(&trial, "connectors", "test", "--format", "json", conn.ID, "ENG-99")
	if trial.ID != "ENG-99" || trial.Title != "Details for ENG-99" {
		t.Fatalf("trial: %+v", trial)
	}
	var offline, fetched analyzer.Report
	runJSON(&offline, "tour", "--format", "json")
	if len(offline.Themes) != 1 || len(offline.Themes[0].Tickets) != 0 {
		t.Fatalf("expected an uncached theme: %+v", offline.Themes)
	}
	runJSON(&fetched, "tour", "--fetch-tickets", "--format", "json")
	if len(fetched.Themes) != 1 || len(fetched.Themes[0].Tickets) != 1 {
		t.Fatalf("expected one attached ticket: %+v", fetched.Themes)
	}
	got := fetched.Themes[0].Tickets[0]
	if got.ID != "ENG-42" || got.Title != "Details for ENG-42" || got.ConnectorID != conn.ID {
		t.Fatalf("fetched ticket: %+v", got)
	}
}

func TestTourAndAliasOutput(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if err := exec.Command("git", "init", "-q").Run(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("go.mod", []byte("module demo\n"), 0600); err != nil {
		t.Fatal(err)
	}
	outputs := map[string]string{}
	for _, command := range []string{"tour", "freeze"} {
		for _, format := range []string{"text", "markdown", "json"} {
			b := runOutput(t, command, "--format", format)
			if len(b) == 0 || strings.Contains(string(b), "\033") || format == "json" && !json.Valid(b) {
				t.Fatal(format, string(b))
			}
			if command == "tour" {
				outputs[format] = string(b)
			} else if string(b) != outputs[format] {
				t.Fatalf("alias differs for %s", format)
			}
		}
	}
}

func TestCommitFlag(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Chdir(t.TempDir())
	for _, args := range [][]string{{"init", "-q"}, {"-c", "user.name=Test", "-c", "user.email=t@example.org", "commit", "--allow-empty", "-qm", "root"}} {
		if err := exec.Command("git", args...).Run(); err != nil {
			t.Fatal(err)
		}
	}
	hash, err := exec.Command("git", "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	if code, err := run([]string{"tour", "--no-sessions", "--commit", strings.TrimSpace(string(hash))}); err != nil || code != 0 {
		t.Fatal(code, err)
	}
}
