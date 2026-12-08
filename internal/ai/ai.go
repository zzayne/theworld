// Package ai generates engineering summaries from review evidence.
package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/zzayne/theworld/internal/analyzer"
	"github.com/zzayne/theworld/internal/dossier"
)

type ThemeDraft struct {
	Requirement        string             `json:"requirement"`
	Approach           string             `json:"approach"`
	ApproachBullets    []string           `json:"approach_bullets"`
	VerificationMethod string             `json:"verification_method,omitempty"`
	VerificationResult string             `json:"verification_result,omitempty"`
	VerificationStatus string             `json:"verification_status,omitempty"`
	Uncovered          string             `json:"uncovered,omitempty"`
	TourStops          []dossier.TourStop `json:"tour_stops,omitempty"`
}

func Configured() bool {
	return strings.TrimSpace(os.Getenv("THEWORLD_AI_KEY")) != "" ||
		strings.TrimSpace(os.Getenv("OPENAI_API_KEY")) != "" ||
		strings.TrimSpace(os.Getenv("THEWORLD_AI_URL")) != ""
}

func endpoint() (url, model, key string) {
	url = os.Getenv("THEWORLD_AI_URL")
	if url == "" {
		url = "https://api.openai.com/v1"
	}
	url = strings.TrimRight(url, "/")
	if !strings.HasSuffix(url, "/chat/completions") {
		url += "/chat/completions"
	}
	model = os.Getenv("THEWORLD_AI_MODEL")
	if model == "" {
		model = "gpt-4o-mini"
	}
	key = os.Getenv("THEWORLD_AI_KEY")
	if key == "" {
		key = os.Getenv("OPENAI_API_KEY")
	}
	return url, model, key
}

func chat(ctx context.Context, system, user string) (string, error) {
	url, model, key := endpoint()
	b, _ := json.Marshal(map[string]any{
		"model": model,
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": user},
		},
	})
	req, e := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(b))
	if e != nil {
		return "", e
	}
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	client := http.Client{Timeout: 40 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, e := client.Do(req)
	if e != nil {
		return "", e
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("AI endpoint returned %s", resp.Status)
	}
	var v struct {
		Choices []struct{ Message struct{ Content string } }
	}
	e = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&v)
	if e != nil || len(v.Choices) == 0 {
		return "", fmt.Errorf("invalid AI response")
	}
	return v.Choices[0].Message.Content, nil
}

func Brief(ctx context.Context, r analyzer.Report) (string, error) {
	var meta strings.Builder
	for _, m := range r.Matrix {
		fmt.Fprintf(&meta, "%s %d files +%d -%d\n", m.Layer, m.Files, m.Added, m.Deleted)
	}
	for _, f := range r.Findings {
		evidence := f.Evidence
		if strings.HasPrefix(evidence, "Dependency added: ") {
			evidence = "Third-party dependency added"
		}
		fmt.Fprintln(&meta, f.Severity, evidence)
	}
	return chat(ctx, "Summarize likely architectural intent and review blind spots. Distinguish inference from observations.", meta.String())
}

func SynthesizeTheme(ctx context.Context, t analyzer.ThemeDossier) (ThemeDraft, error) {
	draft, _, err := SynthesizeThemeWithEngine(ctx, "api", SynthesizeInput{Theme: t})
	return draft, err
}
