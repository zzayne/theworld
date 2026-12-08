// Package ui serves a frozen report and embedded local assets.
package ui

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"slices"
	"strings"
	"sync"

	"github.com/zzayne/theworld/internal/ai"
	"github.com/zzayne/theworld/internal/analyzer"
	"github.com/zzayne/theworld/internal/dossier"
	"github.com/zzayne/theworld/internal/gates"
	"github.com/zzayne/theworld/internal/gitdiff"
)

//go:embed assets/*
var assets embed.FS

func Handler(r analyzer.Report, host string) http.Handler {
	baseline := analyzer.Analyze(r.Snapshot)
	baseline.Brief = r.Brief
	var mu sync.RWMutex
	var running sync.Mutex
	m := http.NewServeMux()
	static, _ := fs.Sub(assets, "assets")
	m.Handle("GET /", http.FileServerFS(static))
	root := r.Root
	writeReport := func(w http.ResponseWriter, report analyzer.Report) {
		w.Header().Set("Content-Type", "application/json")
		engines := ai.AvailableEngines()
		ready := slices.ContainsFunc(engines, func(e ai.EngineInfo) bool { return e.Available })
		json.NewEncoder(w).Encode(struct {
			analyzer.Report
			Options      gitdiff.Options
			SynthEngines []ai.EngineInfo
			AIConfigured bool
		}{report, report.Options, engines, ready})
	}
	reloadDossiers := func(w http.ResponseWriter, q *http.Request) {
		rows, err := dossier.Load(q.Context(), root)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		s := baseline.Snapshot
		s.Dossiers = rows
		fresh := analyzer.Analyze(s)
		fresh.Brief = baseline.Brief
		baseline = fresh
		r = fresh.WithGates(r.Gates)
		writeReport(w, r)
	}
	requestedTheme := func(w http.ResponseWriter, q *http.Request, engine *string) *analyzer.ThemeDossier {
		var req struct {
			ID, Key, Engine string
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, q.Body, 1<<16)).Decode(&req); err != nil {
			http.Error(w, err.Error(), 400)
			return nil
		}
		if engine != nil {
			*engine = req.Engine
		}
		mu.RLock()
		var target *analyzer.ThemeDossier
		for i := range r.Themes {
			t := r.Themes[i]
			if (req.ID != "" && t.ID == req.ID) || (req.Key != "" && t.Key == req.Key) {
				cp := t
				target = &cp
				break
			}
		}
		mu.RUnlock()
		if target == nil {
			http.Error(w, "Theme not found", 404)
			return nil
		}
		return target
	}
	m.HandleFunc("POST /api/themes/verify", func(w http.ResponseWriter, q *http.Request) {
		if q.Header.Get("X-Theworld-Action") != "verify" || !running.TryLock() {
			http.Error(w, "Missing verify header or busy", 409)
			return
		}
		defer running.Unlock()
		target := requestedTheme(w, q, nil)
		if target == nil {
			return
		}

		if len(target.Verification.Targets) == 0 {
			http.Error(w, "本主题没有可运行的单测目标", 400)
			return
		}
		checks, err := gates.RunTargets(q.Context(), root, target.Verification.Targets)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		passed := 0
		for _, ck := range checks {
			if ck.Status == "passed" {
				passed++
			}
		}
		status := "passed"
		if passed != len(checks) {
			status = "failed"
		}
		key := target.RecordKey
		if key == "" {
			key = target.Key
		}
		d := dossier.Dossier{
			Key: key, Theme: target.Title, Files: target.Files,
			ExecutedChecks:     checks,
			VerificationMethod: strings.Join(target.Verification.TestCommands, "\n"),
			VerificationResult: fmt.Sprintf("当前工作区单测 · %d 项通过，%d 项失败", passed, len(checks)-passed),
			VerificationStatus: status,
		}
		if _, err := dossier.Save(q.Context(), root, d, "theworld"); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		reloadDossiers(w, q)
	})
	m.HandleFunc("POST /api/themes/synthesize", func(w http.ResponseWriter, q *http.Request) {
		if q.Header.Get("X-Theworld-Action") != "synthesize" || !running.TryLock() {
			http.Error(w, "Missing synthesize header or busy", 409)
			return
		}
		defer running.Unlock()
		var engine string
		target := requestedTheme(w, q, &engine)
		if target == nil {
			return
		}
		in := ai.SynthesizeInput{Theme: *target}
		for _, f := range baseline.Files {
			if slices.Contains(target.Files, f.Path) {
				in.Files = append(in.Files, f)
			}
		}
		for _, ep := range baseline.Snapshot.Sessions {
			for _, ref := range target.Sessions {
				if ref.Agent == ep.Agent && ref.SessionID == ep.SessionID && ref.TurnID == ep.TurnID {
					in.Sessions = append(in.Sessions, ep)
					break
				}
			}
		}
		draft, usedEngine, err := ai.SynthesizeThemeWithEngine(q.Context(), engine, in)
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
		d.Uncovered = draft.Uncovered
		d.TourStops = draft.TourStops
		d.VerificationMethod = draft.VerificationMethod
		d.VerificationResult = draft.VerificationResult
		d.VerificationStatus = draft.VerificationStatus
		if _, err := dossier.Save(q.Context(), root, d, "ai-"+usedEngine); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		reloadDossiers(w, q)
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
		reloadDossiers(w, q)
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
		writeReport(w, r)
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
		opts := baseline.Options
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
		s, err := gitdiff.ReadWorkbench(q.Context(), baseline.Root, opts)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		fresh := analyzer.Analyze(s)
		mu.Lock()
		baseline = fresh
		r = fresh
		mu.Unlock()
		writeReport(w, fresh)
	})
	m.HandleFunc("POST /api/run-gates", func(w http.ResponseWriter, q *http.Request) {
		if q.Header.Get("X-Theworld-Action") != "run" || !running.TryLock() {
			http.Error(w, "Missing action header or gates busy", 409)
			return
		}
		defer running.Unlock()
		g, e := gates.Run(q.Context(), baseline.Root)
		if e != nil {
			http.Error(w, e.Error(), 500)
			return
		}
		mu.Lock()
		r = baseline.WithGates(g)
		mu.Unlock()
		w.WriteHeader(204)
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
