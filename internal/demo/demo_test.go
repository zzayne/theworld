package demo

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// Apply the exact patches that readers open in the drawer. The tests in the
// guide must catch the bug on the original handler and pass on its replacement.
func TestCardGallery(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("testdata/card-gallery")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOWORK", "off")
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOTOOLCHAIN", "local")
	run := func(input, name string, args ...string) string {
		t.Helper()
		cmd := exec.Command(name, args...)
		cmd.Dir, cmd.Stdin = dir, strings.NewReader(input)
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s %v: %v\n%s", name, args, err, output)
		}
		return string(output)
	}
	doc, err := Walkthrough("en")
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Files) != 2 || doc.Files[1].Path != "api/preview_test.go" {
		t.Fatal("missing demo patches")
	}
	run(doc.Files[1].Diff, "git", "apply", "--no-index", "-")
	before := exec.Command("go", "test", "-count=1", "-v", "./api")
	before.Dir = dir
	output, err := before.CombinedOutput()
	if err == nil {
		t.Fatal("regression test passed on the original handler")
	}
	for _, fragment := range []string{"FAIL: TestCardPreviews/forest", "PASS: TestCardPreviews/ocean", "FAIL: TestCardPreviews/missing", "got 302, want 404", `got "/images/ocean.webp"`} {
		if !strings.Contains(string(output), fragment) {
			t.Fatalf("missing %q in %s", fragment, output)
		}
	}
	run(doc.Files[0].Diff, "git", "apply", "--no-index", "-")
	run("", "go", "test", "-count=1", "./api")
	run("", "go", "vet", "./api")
	for _, lang := range []string{"en", "zh"} {
		d, err := Walkthrough(lang)
		if err != nil {
			t.Fatal(err)
		}
		theme := d.Themes[0]
		if d.Language != lang || len(theme.Examples) != 3 || len(theme.Decisions) != 1 || theme.Decisions[0].StopID != "lookup" {
			t.Fatalf("incomplete %s walkthrough", lang)
		}
		for i, id := range []string{"forest", "ocean", "missing"} {
			item := theme.Examples[i]
			want := "302 → /images/" + id + ".webp"
			if id == "missing" {
				want = "404"
			}
			if item.Input != "GET /previews/"+id || item.Before != "302 → /images/ocean.webp" || !strings.HasPrefix(item.After, want) || item.StopID != "test" {
				t.Fatalf("unexpected %s behavior: %+v", lang, item)
			}
		}
	}
}
