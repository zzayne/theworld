// Package demo serves a self-contained example from the synthetic card gallery.
package demo

import (
	"embed"
	"encoding/json"
	"fmt"

	"github.com/zzayne/theworld/internal/analyzer"
	"github.com/zzayne/theworld/internal/gitdiff"
	"github.com/zzayne/theworld/internal/render"
)

//go:embed changes.json en.json zh.json
var fixtures embed.FS

func load(name string, v any) error {
	b, err := fixtures.ReadFile(name)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

// Walkthrough uses the same analyzer and renderer as a local change, without
// opening a checkout, looking up an author, or reading anyone's sessions.
func Walkthrough(language string) (render.Document, error) {
	var guide render.GuideInput
	if err := load(language+".json", &guide); err != nil {
		return render.Document{}, err
	}
	var files []gitdiff.File
	if err := load("changes.json", &files); err != nil {
		return render.Document{}, err
	}
	for i := range files {
		files[i].Symbols = gitdiff.Symbols(files[i].Diff)
	}
	report := analyzer.Analyze(gitdiff.Snapshot{Files: files, Range: "Demo"})
	doc := render.BuildDocument(report, &guide, render.Meta{})
	doc.Repo = "card-gallery"
	if len(doc.Warnings) != 0 {
		return render.Document{}, fmt.Errorf("demo: %v", doc.Warnings)
	}
	return doc, nil
}
