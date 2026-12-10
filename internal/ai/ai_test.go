package ai

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zzayne/theworld/internal/analyzer"
	"github.com/zzayne/theworld/internal/dossier"
	"github.com/zzayne/theworld/internal/gitdiff"
	"github.com/zzayne/theworld/internal/sessions"
	"github.com/zzayne/theworld/internal/testutil"
	"github.com/zzayne/theworld/internal/tickets"
)

func TestOnlyAggregateMetadata(t *testing.T) {
	const private = "private-fixture"
	s := testutil.HTTP(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if strings.Contains(string(b), private) || !strings.Contains(string(b), "auth-security") || r.URL.Path != "/v1/chat/completions" {
			t.Errorf("unexpected payload %s", b)
		}
		io.WriteString(w, `{"choices":[{"message":{"content":"Follow the permissions layer."}}]}`)
	})
	t.Setenv("THEWORLD_AI_URL", s+"/v1")
	t.Setenv("THEWORLD_AI_KEY", "fixture")
	r := analyzer.Analyze(gitdiff.Snapshot{Root: private, Files: []gitdiff.File{{Path: "auth/" + private, Diff: "+password = \"" + private + "\""}}})
	b, e := Brief(context.Background(), r)
	if e != nil || b != "Follow the permissions layer." {
		t.Fatal(b, e)
	}
}

func TestEvidenceIncludesSixStopsAndMatchedTurnFiles(t *testing.T) {
	in := SynthesizeInput{Language: "en"}
	for i, name := range strings.Fields("first second third fourth fifth sixth seventh") {
		file := name + ".go"
		in.Files = append(in.Files, gitdiff.File{Path: file, Diff: "@@ -0,0 +1 @@\n+" + strings.Repeat("x", 1000) + name})
		in.Theme.Files = append(in.Theme.Files, file)
		if i > 0 {
			in.Theme.TourStops = append(in.Theme.TourStops, dossier.TourStop{File: file})
		}
		in.Sessions = append(in.Sessions, sessions.Episode{Prompt: "Request " + name, Summary: "Approach " + name, Files: []string{name + ".session"}})
	}
	prompt := evidence(in)
	if strings.Count(prompt, "Diff:") != 6 || strings.Contains(prompt, "Diff: first.go") || !strings.Contains(prompt, strings.Repeat("x", 1000)+"seventh") {
		t.Fatal("incorrect diff selection or excerpt length")
	}
	for _, ep := range in.Sessions {
		for _, want := range []string{ep.Prompt, ep.Summary, ep.Files[0]} {
			if !strings.Contains(prompt, want) {
				t.Fatalf("missing turn evidence %q", want)
			}
		}
	}
}

func TestLocalEngines(t *testing.T) {
	contexts := []tickets.Context{
		{ID: "ENG-42", Title: "Preview controls", Status: "Open", Priority: "High", Body: "Use the keyboard. API_KEY=privateTicketCredential"},
		{ID: "ENG-43", Summary: "Retain focus after playback."},
	}
	checkTickets := func(t *testing.T, prompt string) {
		t.Helper()
		for _, want := range []string{"ENG-42", "Preview controls", "Open", "High", "Use the keyboard.", "ENG-43", contexts[1].Summary} {
			if !strings.Contains(prompt, want) {
				t.Errorf("model evidence missing %q", want)
			}
		}
		if strings.Contains(prompt, "privateTicketCredential") {
			t.Error("ticket credential present in model evidence")
		}
	}
	checkTickets(t, evidence(SynthesizeInput{Theme: analyzer.ThemeDossier{Tickets: contexts}}))
	for _, tc := range []struct{ name, engine, script string }{
		{"codex", "codex", `test "$#" = 10 && test "$1 $2 $3 $4 $5 $6 $7 $8 ${10}" = 'exec -s read-only --ephemeral --skip-git-repo-check -c model_reasoning_effort="low" -o -' || exit 2
cat > "$CAPTURE"
printf '%s' "$ANSWER" > "$9"`},
		{"claude", "claude", `test "$#" = 6 && test "$1 $2 $3 $4 $5" = "-p --output-format text --no-session-persistence --tools" && test -z "$6" || exit 3
cat > "$CAPTURE"
printf '%s' "$ANSWER"`},
		{"old claude", "claude", `if test "$#" = 6; then echo "unknown option --tools" >&2; touch "$CAPTURE.retry"; exit 1; fi
test -f "$CAPTURE.retry" && test "$*" = "-p --output-format text" || exit 4
cat > "$CAPTURE"
printf '%s' "$ANSWER"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			bin := filepath.Join(dir, tc.engine)
			capture := filepath.Join(dir, "prompt")
			if err := os.WriteFile(bin, []byte("#!/bin/sh\n"+tc.script), 0700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("THEWORLD_"+strings.ToUpper(tc.engine)+"_BIN", bin)
			t.Setenv("CAPTURE", capture)
			t.Setenv("ANSWER", "Result:\n```json\n"+`{"requirement":"需求","approach":"修改","title":"入口","tour_stops":[{"file":"main.go","role":"core"},{"file":"fake.go"}]}`+"\n```")
			in := SynthesizeInput{Theme: analyzer.ThemeDossier{Files: []string{"main.go"}, Tickets: contexts}, Files: []gitdiff.File{{Path: "main.go", Diff: "+func Example()"}}, Sessions: []sessions.Episode{{Prompt: "Please fix example. API_KEY=privateCredential"}}}
			draft, engine, err := SynthesizeThemeWithEngine(context.Background(), tc.engine, in)
			if err != nil || engine != tc.engine || draft.Title != "入口" || len(draft.TourStops) != 1 || draft.TourStops[0].File != "main.go" || draft.TourStops[0].Role != "core" {
				t.Fatalf("%+v %s %v", draft, engine, err)
			}
			b, err := os.ReadFile(capture)
			checkTickets(t, string(b))
			if err != nil || !strings.Contains(string(b), "Please fix example") || !strings.Contains(string(b), "+func Example()") || strings.Contains(string(b), "privateCredential") {
				t.Fatalf("unexpected prompt: %s %v", b, err)
			}
		})
	}
}
