package httpapi

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rudra016/humbug/apps/api/internal/auth"
	"github.com/rudra016/humbug/apps/api/internal/store"
)

// serve runs req through the v1 routes as p and keeps the raw response
// (do decodes JSON; the brief is markdown).
func (e *projectsEnv) serve(p auth.Principal, req *http.Request) *httptest.ResponseRecorder {
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			next.ServeHTTP(w, req.WithContext(auth.WithPrincipal(req.Context(), p)))
		})
	})
	e.s.v1Routes(r)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func i32(v int32) *int32 { return &v }

func TestRenderBriefLayout(t *testing.T) {
	got := renderBrief(briefInput{
		Project:    "Kettle Co support",
		Bot:        "Chat completions at https://bot.example.com/v1",
		RoundLabel: "Round 4",
		Issues: []briefIssue{{
			Title:    "Never explains what the customer portal is",
			Summary:  "Two personas asked what the portal was; the next reply repeated the word.",
			Severity: "high",
			Cause:    "prompt",
			Personas: []string{"Wally Grey", "Dana"},
			Evidence: []briefEvidence{
				{Persona: "Wally Grey", Repeat: i32(2), Turn: i32(2), Quote: "What's a\n customer portal?", Note: "The next reply didn't explain."},
				{Persona: "Dana", Quote: "Where do I find it?"},
			},
			Total: 4,
		}},
		Artifacts: 1,
	})
	want := `# Humbug fix brief: Kettle Co support

Bot: Chat completions at https://bot.example.com/v1
Open issues found in Round 4. Humbug tested the bot with simulated customers; these are the problems they ran into.

## 1. Never explains what the customer portal is

High severity. Likely cause: the bot's instructions (system prompt).
Two personas asked what the portal was; the next reply repeated the word.
Seen with: Wally Grey, Dana.

- Wally Grey, run 2, message 3: “What's a customer portal?”
  The next reply didn't explain.
- Dana: “Where do I find it?”
- and 2 more in Humbug.

One more open issue looks like a problem with the test, not the bot, and is left out. Review it in Humbug.

---

Please fix these in the bot, starting with the highest severity. Change the bot, not the test: don't edit Humbug's personas or their briefs. When the bot is running the new version, run a recheck in Humbug so the same personas talk to it again and confirm each fix.
`
	if got != want {
		t.Errorf("brief layout changed:\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}

	empty := renderBrief(briefInput{Project: "P", Bot: "a local command"})
	if !strings.Contains(empty, "No open issues to fix.") || strings.Contains(empty, "Please fix") {
		t.Errorf("empty brief = %q", empty)
	}
}

func TestBotLineHidesSecrets(t *testing.T) {
	for cfg, want := range map[string]string{
		`{"type":"chat_completions","url":"https://bot.example.com/v1/chat?key=sk-secret","headers":{"Authorization":"Bearer x"}}`: "Chat completions at https://bot.example.com/v1/chat",
		`{"type":"http","url":"http://localhost:8090/say"}`:                                                                        "HTTP at http://localhost:8090/say",
		`{"type":"command","command":"API_KEY=secret python bot.py"}`:                                                              "a local command",
		`{"type":"http","url":"not a url"}`:                                                                                        "HTTP endpoint",
	} {
		if got := botLine([]byte(cfg)); got != want {
			t.Errorf("botLine(%s) = %q, want %q", cfg, got, want)
		}
	}
}

func TestBriefEndpoint(t *testing.T) {
	e, admin, slug := roundsEnv(t)
	ctx := context.Background()
	base := "/projects/" + slug
	_, r1 := e.do(admin, "POST", base+"/rounds", map[string]any{"caller": map[string]any{"family": "openai"}, "repeats": 1})
	round1 := r1["id"].(string)
	_, detail := e.do(admin, "GET", base+"/rounds/"+round1, nil)
	run := detail["runs"].([]any)[0].(map[string]any)

	var projectID, roundID, runID, personaID pgtype.UUID
	if err := e.s.pool.QueryRow(ctx, `SELECT project_id FROM rounds WHERE id = $1`, round1).Scan(&projectID); err != nil {
		t.Fatal(err)
	}
	_ = roundID.Scan(round1)
	_ = runID.Scan(run["id"].(string))
	_ = personaID.Scan(run["persona"].(map[string]any)["id"].(string))
	add := func(title, cause string) {
		id, err := e.s.q.InsertIssue(ctx, store.InsertIssueParams{ProjectID: projectID, Title: title, Severity: "medium", Cause: cause, FirstRoundID: roundID, Model: "m", PromptVersion: "triage@1"})
		if err != nil {
			t.Fatal(err)
		}
		if err := e.s.q.InsertIssueEvidence(ctx, store.InsertIssueEvidenceParams{IssueID: id, RoundID: roundID, RunID: runID, PersonaID: personaID, Turn: i32(0), Quote: "Hello?"}); err != nil {
			t.Fatal(err)
		}
	}
	add("Gives the wrong opening hours", "data")
	add("Persona repeats itself", "test_artifact")

	get := func(path string) (int, string, string) {
		req := httptest.NewRequest("GET", path, nil)
		rec := e.serve(admin, req)
		body, _ := io.ReadAll(rec.Body)
		return rec.Code, rec.Header().Get("Content-Type"), string(body)
	}
	for _, path := range []string{base + "/brief", base + "/brief?round=" + round1} {
		code, ctype, body := get(path)
		if code != http.StatusOK || !strings.HasPrefix(ctype, "text/markdown") {
			t.Fatalf("%s: %d %s", path, code, ctype)
		}
		if !strings.Contains(body, "## 1. Gives the wrong opening hours") || strings.Contains(body, "Persona repeats itself") ||
			!strings.Contains(body, "One more open issue looks like a problem with the test") || !strings.Contains(body, "message 1: “Hello?”") {
			t.Errorf("%s brief:\n%s", path, body)
		}
	}
	if code, _, _ := get(base + "/brief?round=not-a-uuid"); code != http.StatusNotFound {
		t.Errorf("bad round: %d", code)
	}
}
