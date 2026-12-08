// Package dossier persists supervisor notes shared by a repository's worktrees.
package dossier

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/zzayne/theworld/internal/sessions"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type TourStop struct {
	Title   string `json:"title"`
	File    string `json:"file"`
	Symbol  string `json:"symbol,omitempty"`
	WhyLook string `json:"why_look,omitempty"`
}

type Dossier struct {
	VerificationRecorded                  bool             `json:"verification_recorded,omitempty"`
	ExecutedChecks                        []sessions.Check `json:"executed_checks,omitempty"`
	ID, Theme, Key, Requirement, Approach string
	ApproachBullets                       []string   `json:"approach_bullets,omitempty"`
	VerificationMethod                    string     `json:"verification_method,omitempty"`
	VerificationResult                    string     `json:"verification_result,omitempty"`
	VerificationStatus                    string     `json:"verification_status,omitempty"`
	Uncovered                             string     `json:"uncovered,omitempty"`
	Decision                              string     `json:"decision,omitempty"`
	TourStops                             []TourStop `json:"tour_stops,omitempty"`
	Commits, Files                        []string
	RecordedBy, UpdatedAt                 string
	ClearFields                           []string `json:"clear_fields,omitempty"`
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
	switch d.VerificationStatus {
	case "", "passed", "partial", "failed", "unverified":
	default:
		return d, fmt.Errorf("invalid verification status")
	}
	switch d.Decision {
	case "", "pending", "approved", "changes":
	default:
		return d, fmt.Errorf("invalid decision")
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
			hasVerification := old.VerificationMethod != "" || old.VerificationResult != "" || (old.VerificationStatus != "" && old.VerificationStatus != "unverified")
			recorded := old.VerificationRecorded || len(old.ExecutedChecks) > 0 || (hasVerification && !strings.HasPrefix(old.RecordedBy, "ai-"))
			if strings.HasPrefix(by, "ai-") && recorded {
				d.VerificationMethod = old.VerificationMethod
				d.VerificationResult = old.VerificationResult
				d.VerificationStatus = old.VerificationStatus
				d.VerificationRecorded = true
			}
			for _, field := range []struct {
				name string
				dst  *string
				src  string
			}{
				{"requirement", &d.Requirement, old.Requirement},
				{"approach", &d.Approach, old.Approach},
				{"verification_method", &d.VerificationMethod, old.VerificationMethod},
				{"verification_result", &d.VerificationResult, old.VerificationResult},
				{"verification_status", &d.VerificationStatus, old.VerificationStatus},
				{"uncovered", &d.Uncovered, old.Uncovered},
				{"decision", &d.Decision, old.Decision},
			} {
				if *field.dst == "" && !cleared(field.name) {
					*field.dst = field.src
				}
			}
			if d.ExecutedChecks == nil && d.VerificationStatus == old.VerificationStatus {
				d.ExecutedChecks = old.ExecutedChecks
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
	if d.VerificationStatus == "" {
		d.VerificationStatus = "unverified"
	}
	if d.Decision == "" {
		d.Decision = "pending"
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
