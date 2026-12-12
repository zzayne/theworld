package render

import (
	"embed"
	"encoding/base64"
	"encoding/json"
	"strings"

	"github.com/zzayne/theworld/docs/assets"
	"github.com/zzayne/theworld/internal/analyzer"
)

//go:embed assets/page.html assets/style.css assets/viewer.js
var pageAssets embed.FS

// HTML renders a self-contained page. Diffs are already inside doc.
func HTML(doc Document) (string, error) {
	page, err := pageAssets.ReadFile("assets/page.html")
	if err != nil {
		return "", err
	}
	style, err := pageAssets.ReadFile("assets/style.css")
	if err != nil {
		return "", err
	}
	script, err := pageAssets.ReadFile("assets/viewer.js")
	if err != nil {
		return "", err
	}
	data, err := embedJSON(doc)
	if err != nil {
		return "", err
	}
	return strings.NewReplacer(
		"__THEWORLD_ICON__", "data:image/svg+xml;base64,"+base64.StdEncoding.EncodeToString(assets.IconSVG),
		"__THEWORLD_STYLE__", string(style),
		"__THEWORLD_DATA__", data,
		"__THEWORLD_VIEWER__", string(script),
	).Replace(string(page)), nil
}

// Render builds a document and returns the HTML page.
func Render(report analyzer.Report, guide *GuideInput, meta Meta) (string, error) {
	return HTML(BuildDocument(report, guide, meta))
}

func embedJSON(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return strings.NewReplacer(
		"<", `\u003c`,
		">", `\u003e`,
		"&", `\u0026`,
		"\u2028", `\u2028`,
		"\u2029", `\u2029`,
	).Replace(string(b)), nil
}
