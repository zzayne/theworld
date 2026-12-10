// Package ui serves a frozen report and embedded local assets.
package ui

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/zzayne/theworld/internal/ai"
	"github.com/zzayne/theworld/internal/analyzer"
	"github.com/zzayne/theworld/internal/dossier"
	"github.com/zzayne/theworld/internal/extmcp"
	"github.com/zzayne/theworld/internal/gitdiff"
	"github.com/zzayne/theworld/internal/tickets"
)

//go:embed assets/*
var assets embed.FS

type workbenchReport struct {
	analyzer.Report
	CapturedAt       string
	Options          gitdiff.Options
	SynthEngines     []ai.EngineInfo
	AIConfigured     bool
	Connectors       []extmcp.Connector
	ConnectorsPath   string
	FetchableTickets map[string]bool
}

func workbenchData(report analyzer.Report, capturedAt string) workbenchReport {
	engines := ai.AvailableEngines()
	cfgPath, _ := extmcp.GlobalConfigPath()
	fetchable := map[string]bool{}
	for _, id := range analyzer.AllTicketIDs(report) {
		if _, ok := tickets.MatchConnector(report.Connectors, id); ok {
			fetchable[strings.ToUpper(id)] = true
		}
	}
	return workbenchReport{
		Report: report, CapturedAt: capturedAt, Options: report.Options, SynthEngines: engines,
		AIConfigured: slices.ContainsFunc(engines, func(e ai.EngineInfo) bool { return e.Available }),
		Connectors:   extmcp.Redacted(report.Connectors), ConnectorsPath: cfgPath, FetchableTickets: fetchable,
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func Handler(r analyzer.Report, host string) http.Handler {
	capturedAt := time.Now().Format(time.RFC3339)
	var mu sync.RWMutex
	var running sync.Mutex
	m := http.NewServeMux()
	static, _ := fs.Sub(assets, "assets")
	m.Handle("GET /", http.FileServerFS(static))
	m.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	root := r.Root
	reload := func(ctx context.Context) (workbenchReport, error) {
		mu.Lock()
		defer mu.Unlock()
		s := r.Snapshot
		var err error
		if s.Dossiers, err = dossier.Load(ctx, root); err != nil {
			return workbenchReport{}, err
		}
		if s.Tickets, err = tickets.LoadCache(ctx, root); err != nil {
			return workbenchReport{}, err
		}
		if s.Connectors, err = extmcp.Load(ctx, root); err != nil {
			return workbenchReport{}, err
		}
		fresh := analyzer.Analyze(s)
		fresh.Brief = r.Brief
		r = fresh
		return workbenchData(r, capturedAt), nil
	}
	reloadReport := func(w http.ResponseWriter, q *http.Request) {
		report, err := reload(q.Context())
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, report)
	}
	m.HandleFunc("POST /api/themes/synthesize", func(w http.ResponseWriter, q *http.Request) {
		if q.Header.Get("X-Theworld-Action") != "synthesize" || !running.TryLock() {
			http.Error(w, "Missing synthesize header or busy", 409)
			return
		}
		defer running.Unlock()
		var req struct{ ID, Key, Engine, Language string }
		if err := json.NewDecoder(http.MaxBytesReader(w, q.Body, 1<<16)).Decode(&req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		mu.RLock()
		report := r
		mu.RUnlock()
		i := slices.IndexFunc(report.Themes, func(t analyzer.ThemeDossier) bool {
			return req.ID != "" && t.ID == req.ID || req.Key != "" && t.Key == req.Key
		})
		if i < 0 {
			http.Error(w, "Theme not found", 404)
			return
		}
		target := report.Themes[i]
		in := ai.SynthesizeInput{Theme: target, Language: req.Language}
		for _, f := range report.Files {
			if slices.Contains(target.Files, f.Path) {
				if shared, ok := target.SharedFiles[f.Path]; ok {
					f = shared
				}
				in.Files = append(in.Files, f)
			}
		}
		for _, turn := range target.Turns {
			for _, ep := range report.Snapshot.Sessions {
				if turn.Agent == ep.Agent && turn.SessionID == ep.SessionID && turn.TurnID == ep.TurnID {
					in.Sessions = append(in.Sessions, ep)
					break
				}
			}
		}
		draft, usedEngine, err := ai.SynthesizeThemeWithEngine(q.Context(), req.Engine, in)
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		commits := make([]string, 0, len(target.Commits))
		for _, c := range target.Commits {
			commits = append(commits, c.Hash)
		}
		d := dossier.Dossier{
			Key:             target.Key,
			Theme:           target.Title,
			Requirement:     draft.Requirement,
			Approach:        draft.Approach,
			ApproachBullets: draft.ApproachBullets,
			Files:           target.Files,
			Commits:         commits,
		}
		if target.RecordedBy != "" {
			d.Key = target.RecordKey
		}
		if title := strings.TrimSpace(draft.Title); title != "" {
			if d.Key == "" {
				d.Key = target.Title
			}
			d.Theme = title
		}
		d.TourStops = draft.TourStops
		if _, err := dossier.Save(q.Context(), root, d, "ai-"+usedEngine); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		reloadReport(w, q)
	})
	m.HandleFunc("POST /api/dossiers", func(w http.ResponseWriter, q *http.Request) {
		if q.Header.Get("X-Theworld-Action") != "save" || !running.TryLock() {
			http.Error(w, "Missing save header or busy", 409)
			return
		}
		defer running.Unlock()
		var d dossier.Dossier
		if err := json.NewDecoder(http.MaxBytesReader(w, q.Body, 1<<20)).Decode(&d); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		if _, err := dossier.Save(q.Context(), root, d, "human"); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		reloadReport(w, q)
	})
	m.HandleFunc("GET /api/commit-file", func(w http.ResponseWriter, q *http.Request) {
		query := q.URL.Query()
		hash, file := query.Get("commit"), query.Get("file")
		mu.RLock()
		allowed := slices.ContainsFunc(r.Themes, func(t analyzer.ThemeDossier) bool {
			if t.ID != query.Get("theme") {
				return false
			}
			for _, c := range t.Commits {
				if c.Hash == hash && slices.Contains(c.Files, file) {
					return true
				}
			}
			for _, turn := range t.Turns {
				if slices.Contains(turn.Commits, hash) && slices.Contains(turn.Files, file) {
					return true
				}
			}
			return false
		})
		mu.RUnlock()
		if !allowed || hash == "" || file == "" {
			http.NotFound(w, q)
			return
		}
		// A transcript can cite a commit from an archived worktree. If Git no
		// longer has the object, the drawer can still show the current scope.
		files, err := gitdiff.CommitFile(q.Context(), root, hash, file)
		if err != nil || len(files) == 0 {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		f := files[0]
		f.Layer = analyzer.Layer(f.Path)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(f)
	})
	m.HandleFunc("GET /api/connectors", func(w http.ResponseWriter, q *http.Request) {
		conns, err := extmcp.Load(q.Context(), root)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		cfgPath, _ := extmcp.GlobalConfigPath()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"config_path": cfgPath,
			"connectors":  extmcp.Redacted(conns),
		})
	})
	m.HandleFunc("POST /api/connectors", func(w http.ResponseWriter, q *http.Request) {
		if q.Header.Get("X-Theworld-Action") != "save-connector" || !running.TryLock() {
			http.Error(w, "Missing save-connector header or busy", 409)
			return
		}
		defer running.Unlock()
		var c extmcp.Connector
		if err := json.NewDecoder(http.MaxBytesReader(w, q.Body, 1<<18)).Decode(&c); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		if _, err := extmcp.Upsert(c); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		reloadReport(w, q)
	})
	m.HandleFunc("POST /api/connectors/delete", func(w http.ResponseWriter, q *http.Request) {
		if q.Header.Get("X-Theworld-Action") != "delete-connector" || !running.TryLock() {
			http.Error(w, "Missing delete-connector header or busy", 409)
			return
		}
		defer running.Unlock()
		var req struct {
			ID string `json:"id"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, q.Body, 1<<16)).Decode(&req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		if err := extmcp.Delete(req.ID); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		reloadReport(w, q)
	})
	m.HandleFunc("POST /api/connectors/discover", func(w http.ResponseWriter, q *http.Request) {
		if q.Header.Get("X-Theworld-Action") != "discover-connector" {
			http.Error(w, "Missing discover-connector header", 409)
			return
		}
		var c extmcp.Connector
		if err := json.NewDecoder(http.MaxBytesReader(w, q.Body, 1<<18)).Decode(&c); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		c = extmcp.ResolveSecrets(q.Context(), root, c)
		tools, err := extmcp.Discover(q.Context(), c)
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"tools": tools})
	})
	m.HandleFunc("POST /api/connectors/test", func(w http.ResponseWriter, q *http.Request) {
		if q.Header.Get("X-Theworld-Action") != "test-connector" {
			http.Error(w, "Missing test-connector header", 409)
			return
		}
		var req struct {
			Connector extmcp.Connector `json:"connector"`
			TicketID  string           `json:"ticket_id"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, q.Body, 1<<18)).Decode(&req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		req.Connector = extmcp.ResolveSecrets(q.Context(), root, req.Connector)
		res, err := tickets.FetchOne(q.Context(), req.Connector, req.TicketID)
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"ticket": res})
	})
	m.HandleFunc("POST /api/tickets/fetch", func(w http.ResponseWriter, q *http.Request) {
		if q.Header.Get("X-Theworld-Action") != "fetch-tickets" {
			http.Error(w, "Missing fetch-tickets header", 409)
			return
		}
		var req struct {
			IDs   []string `json:"ids"`
			Force bool     `json:"force"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, q.Body, 1<<16)).Decode(&req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		conns, err := extmcp.Load(q.Context(), root)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		fetched, err := tickets.FetchForIDs(q.Context(), root, conns, req.IDs, req.Force)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		report, err := reload(q.Context())
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, map[string]any{"fetched": fetched, "report": report})
	})
	m.HandleFunc("GET /api/history", func(w http.ResponseWriter, q *http.Request) {
		h, err := gitdiff.History(q.Context(), root, 40)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(h)
	})
	m.HandleFunc("GET /api/report", func(w http.ResponseWriter, q *http.Request) {
		mu.RLock()
		defer mu.RUnlock()
		writeJSON(w, workbenchData(r, capturedAt))
	})
	m.HandleFunc("GET /api/export.md", func(w http.ResponseWriter, q *http.Request) {
		mu.RLock()
		defer mu.RUnlock()
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		w.Write([]byte(r.Markdown()))
	})
	m.HandleFunc("POST /api/refresh", func(w http.ResponseWriter, q *http.Request) {
		if q.Header.Get("X-Theworld-Action") != "refresh" || !running.TryLock() {
			http.Error(w, "Missing refresh header or workbench busy", 409)
			return
		}
		defer running.Unlock()
		mu.RLock()
		opts := r.Options
		mu.RUnlock()
		body, err := io.ReadAll(http.MaxBytesReader(w, q.Body, 65536))
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		if len(bytes.TrimSpace(body)) > 0 {
			var scope *gitdiff.Options
			decoder := json.NewDecoder(bytes.NewReader(body))
			decoder.DisallowUnknownFields()
			if !json.Valid(body) || decoder.Decode(&scope) != nil || scope == nil {
				http.Error(w, "Invalid refresh scope", 400)
				return
			}
			opts = *scope
		}
		s, err := gitdiff.ReadWorkbench(q.Context(), root, opts)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		fresh := analyzer.Analyze(s)
		mu.Lock()
		r = fresh
		capturedAt = time.Now().Format(time.RFC3339)
		report := workbenchData(fresh, capturedAt)
		mu.Unlock()
		writeJSON(w, report)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if q.Host != host || q.Header.Get("Origin") != "" && q.Header.Get("Origin") != "http://"+host || strings.EqualFold(q.Header.Get("Sec-Fetch-Site"), "cross-site") {
			http.Error(w, "Local requests only", 403)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; object-src 'none'")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		m.ServeHTTP(w, q)
	})
}
