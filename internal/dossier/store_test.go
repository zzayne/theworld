package dossier

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestSaveLoadUpdate(t *testing.T) {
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
	updated, e := Save(ctx, dir, Dossier{Key: "icloud", Theme: "Preview", VerificationStatus: "passed"}, "human")
	if e != nil || updated.ID != d.ID || updated.Requirement != d.Requirement || updated.RecordedBy != "human" {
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
	if _, e = Save(ctx, dir, Dossier{Theme: "Preview", VerificationStatus: "maybe"}, "human"); e == nil {
		t.Fatal("invalid status accepted")
	}
	if _, e = Save(ctx, dir, Dossier{Theme: "Preview", Decision: "bogus"}, "human"); e == nil {
		t.Fatal("invalid decision accepted")
	}
	withExtras, e := Save(ctx, dir, Dossier{Key: "icloud", Theme: "Preview", Decision: "approved", Uncovered: "No device test", TourStops: []TourStop{{Title: "Entry", File: "api.go", WhyLook: "Check auth"}}}, "human")
	if e != nil || withExtras.Decision != "approved" || withExtras.Uncovered != "No device test" || len(withExtras.TourStops) != 1 {
		t.Fatal(withExtras, e)
	}
	cleared, e := Save(ctx, dir, Dossier{Key: "icloud", Theme: "Preview", ClearFields: []string{"uncovered"}}, "human")
	if e != nil || cleared.Uncovered != "" || cleared.Decision != "approved" {
		t.Fatal(cleared, e)
	}
}
