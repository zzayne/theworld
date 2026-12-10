// Package dossier persists walkthrough guide notes shared by a repository's worktrees.
package dossier

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type TourStop struct {
	Title   string `json:"title"`
	Role    string `json:"role,omitempty"`
	File    string `json:"file"`
	Symbol  string `json:"symbol,omitempty"`
	WhyLook string `json:"why_look,omitempty"`
}

type Dossier struct {
	ID              string     `json:"ID,omitempty"`
	Theme           string     `json:"Theme"`
	Key             string     `json:"Key,omitempty"`
	Requirement     string     `json:"Requirement,omitempty"`
	Approach        string     `json:"Approach,omitempty"`
	ApproachBullets []string   `json:"approach_bullets,omitempty"`
	TourStops       []TourStop `json:"tour_stops,omitempty"`
	Commits         []string   `json:"Commits,omitempty"`
	Files           []string   `json:"Files,omitempty"`
	RecordedBy      string     `json:"RecordedBy,omitempty"`
	UpdatedAt       string     `json:"UpdatedAt,omitempty"`
	ClearFields     []string   `json:"clear_fields,omitempty"`
}

func location(ctx context.Context, dir string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--path-format=absolute", "--git-common-dir")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return filepath.Join(strings.TrimSuffix(string(out), "\n"), "theworld", "dossiers.json"), nil
}

func load(path string) ([]Dossier, error) {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var rows []Dossier
	err = json.Unmarshal(b, &rows)
	return rows, err
}

func Load(ctx context.Context, dir string) ([]Dossier, error) {
	p, e := location(ctx, dir)
	if e != nil {
		return nil, e
	}
	return load(p)
}

func Save(ctx context.Context, dir string, d Dossier, by string) (Dossier, error) {
	d.Theme = strings.TrimSpace(d.Theme)
	if d.Theme == "" {
		return d, fmt.Errorf("theme required")
	}
	cleared := func(name string) bool { return slices.Contains(d.ClearFields, name) }
	p, e := location(ctx, dir)
	if e != nil {
		return d, e
	}
	folder := filepath.Dir(p)
	if e = os.MkdirAll(folder, 0700); e != nil {
		return d, e
	}
	lock, e := os.OpenFile(p+".lock", os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return d, fmt.Errorf("acquire dossier lock: %w", e)
	}
	defer os.Remove(lock.Name())
	lock.Close()
	rows, e := load(p)
	if e != nil {
		return d, e
	}
	identity := d.Key
	if identity == "" {
		identity = d.Theme
	}
	d.ID = fmt.Sprintf("%x", sha256.Sum256([]byte(identity)))[:20]
	i := len(rows)
	for j, old := range rows {
		if old.ID == d.ID {
			i = j
			for _, field := range []struct {
				name string
				dst  *string
				src  string
			}{
				{"requirement", &d.Requirement, old.Requirement},
				{"approach", &d.Approach, old.Approach},
			} {
				if *field.dst == "" && !cleared(field.name) {
					*field.dst = field.src
				}
			}
			if d.ApproachBullets == nil && !cleared("approach_bullets") {
				d.ApproachBullets = old.ApproachBullets
			}
			if d.TourStops == nil && !cleared("tour_stops") {
				d.TourStops = old.TourStops
			}
			if d.Files == nil {
				d.Files = old.Files
			}
			if d.Commits == nil {
				d.Commits = old.Commits
			}
			break
		}
	}
	d.ClearFields = nil
	d.RecordedBy = by
	d.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	if i == len(rows) {
		rows = append(rows, d)
	} else {
		rows[i] = d
	}
	tmp, e := os.CreateTemp(folder, "dossiers-*")
	if e != nil {
		return d, e
	}
	defer os.Remove(tmp.Name())
	e = json.NewEncoder(tmp).Encode(rows)
	closeErr := tmp.Close()
	if e != nil {
		return d, e
	}
	if closeErr != nil {
		return d, closeErr
	}
	return d, os.Rename(tmp.Name(), p)
}
