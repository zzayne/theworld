package ai

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zzayne/theworld/internal/analyzer"
	"github.com/zzayne/theworld/internal/gitdiff"
	"github.com/zzayne/theworld/internal/sessions"
)

func TestOnlyAggregateMetadata(t *testing.T) {
	const private = "private-fixture"
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if strings.Contains(string(b), private) || !strings.Contains(string(b), "auth-security") || r.URL.Path != "/v1/chat/completions" {
			t.Errorf("unexpected payload %s", b)
		}
		io.WriteString(w, `{"choices":[{"message":{"content":"Review permissions."}}]}`)
	}))
	defer s.Close()
	t.Setenv("THEWORLD_AI_URL", s.URL+"/v1")
	t.Setenv("THEWORLD_AI_KEY", "fixture")
	r := analyzer.Analyze(gitdiff.Snapshot{Root: private, Files: []gitdiff.File{{Path: "auth/" + private, Diff: "+password = \"" + private + "\""}}})
	b, e := Brief(context.Background(), r)
	if e != nil || b != "Review permissions." {
		t.Fatal(b, e)
	}
}

func TestLocalEngines(t *testing.T) {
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
			t.Setenv("ANSWER", "Result:\n```json\n"+`{"requirement":"需求","approach":"修改","verification_status":"passed","tour_stops":[{"file":"main.go"},{"file":"fake.go"}]}`+"\n```")
			in := SynthesizeInput{Theme: analyzer.ThemeDossier{Files: []string{"main.go"}}, Files: []gitdiff.File{{Path: "main.go", Diff: "+func Example()"}}, Sessions: []sessions.Episode{{Prompt: "Please fix example. API_KEY=privateCredential"}}}
			draft, engine, err := SynthesizeThemeWithEngine(context.Background(), tc.engine, in)
			if err != nil || engine != tc.engine || draft.VerificationStatus != "unverified" || len(draft.TourStops) != 1 || draft.TourStops[0].File != "main.go" {
				t.Fatalf("%+v %s %v", draft, engine, err)
			}
			b, err := os.ReadFile(capture)
			if err != nil || !strings.Contains(string(b), "Please fix example") || !strings.Contains(string(b), "+func Example()") || strings.Contains(string(b), "privateCredential") {
				t.Fatalf("unexpected prompt: %s %v", b, err)
			}
		})
	}
}
