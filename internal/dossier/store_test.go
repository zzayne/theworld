package dossier

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestSaveLoadUpdate(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	ctx := context.Background()
	dir := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		b, e := cmd.CombinedOutput()
		if e != nil {
			t.Fatal(e, string(b))
		}
		return string(b)
	}
	git("init", "-q")
	git("-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-qm", "root", "--allow-empty")
	linked := filepath.Join(t.TempDir(), "linked")
	git("worktree", "add", "--detach", linked)
	d, e := Save(ctx, linked, Dossier{Key: "icloud", Theme: "Preview", Requirement: "Show thumbnail", Files: []string{"api.go"}}, "agent")
	if e != nil {
		t.Fatal(e)
	}
	updated, e := Save(ctx, dir, Dossier{Key: "icloud", Theme: "Preview", Approach: "Fetch cached thumbnail first"}, "human")
	if e != nil || updated.ID != d.ID || updated.Requirement != d.Requirement || updated.Approach != "Fetch cached thumbnail first" || updated.RecordedBy != "human" {
		t.Fatal(updated, e)
	}
	rows, e := Load(ctx, linked)
	if e != nil || len(rows) != 1 || rows[0].Files[0] != "api.go" || rows[0].UpdatedAt == "" {
		t.Fatal(rows, e)
	}
	if _, e = os.Stat(filepath.Join(dir, ".git", "theworld", "dossiers.json")); e != nil {
		t.Fatal(e)
	}
	if git("status", "--porcelain") != "" || git("-C", linked, "status", "--porcelain") != "" {
		t.Fatal("dirty worktree")
	}
	withExtras, e := Save(ctx, dir, Dossier{
		Key:             "icloud",
		Theme:           "Preview",
		ApproachBullets: []string{"Cache thumbnail metadata", "Fallback to local decode"},
		TourStops:       []TourStop{{Title: "API entry", Role: "contract", File: "api.go", WhyLook: "Exposes preview endpoint"}},
	}, "human")
	if e != nil || len(withExtras.ApproachBullets) != 2 || len(withExtras.TourStops) != 1 || withExtras.TourStops[0].Role != "contract" {
		t.Fatal(withExtras, e)
	}
	cleared, e := Save(ctx, dir, Dossier{Key: "icloud", Theme: "Preview", ClearFields: []string{"approach"}}, "human")
	if e != nil || cleared.Approach != "" || cleared.Requirement != "Show thumbnail" || len(cleared.TourStops) != 1 {
		t.Fatal(cleared, e)
	}
}
