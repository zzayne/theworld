// Package ai generates engineering summaries for change walkthroughs.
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
	Title           string   `json:"title,omitempty"`
	Requirement     string   `json:"requirement"`
	Approach        string   `json:"approach"`
	ApproachBullets []string `json:"approach_bullets"`

	TourStops []dossier.TourStop `json:"tour_stops,omitempty"`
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
	fmt.Fprintf(&meta, "Themes %d · API declarations %d · SQL declarations %d", len(r.Themes), len(r.APIChanges), len(r.SchemaChanges))
	return chat(ctx, "Write a concise developer walkthrough of the architectural layers in reading order. Describe how the observed layers relate. Mark inferred intent as inference.", meta.String())
}

func SynthesizeTheme(ctx context.Context, t analyzer.ThemeDossier) (ThemeDraft, error) {
	draft, _, err := SynthesizeThemeWithEngine(ctx, "api", SynthesizeInput{Theme: t})
	return draft, err
}
