package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/rudra016/humbug/apps/api/internal/auth"
)

type headerTransport struct {
	token string
	base  http.RoundTripper
}

func (h headerTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+h.token)
	return h.base.RoundTrip(r)
}

// mcpSession connects the SDK's client to /mcp with a token.
func (e *projectsEnv) mcpSession(token string) (*mcp.ClientSession, error) {
	e.t.Helper()
	r := chi.NewRouter()
	r.With(auth.New("", nil, e.s.q).Require).Handle("/mcp", e.s.mcpHandler())
	srv := httptest.NewServer(r)
	e.t.Cleanup(srv.Close)
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	return client.Connect(context.Background(), &mcp.StreamableClientTransport{
		Endpoint: srv.URL + "/mcp", MaxRetries: -1, DisableStandaloneSSE: true,
		HTTPClient: &http.Client{Transport: headerTransport{token: token, base: http.DefaultTransport}},
	}, nil)
}

func callText(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) (string, bool) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	var b strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			b.WriteString(tc.Text)
		}
	}
	return b.String(), res.IsError
}

func TestMCPServer(t *testing.T) {
	e, admin, slug := roundsEnv(t)
	base := "/projects/" + slug

	// A done round with a failing persona and an open issue, and a token.
	_, src := e.do(admin, "POST", base+"/rounds", map[string]any{"caller": map[string]any{"family": "openai"}, "repeats": 1})
	srcID := src["id"].(string)
	_, detail := e.do(admin, "GET", base+"/rounds/"+srcID, nil)
	runs := detail["runs"].([]any)
	runA := runs[0].(map[string]any)
	e.exec(t, `UPDATE runs SET status = 'done', transcript = '[{"role":"persona","text":"What is a portal?"},{"role":"bot","text":"Log in to the portal."}]' WHERE round_id = $1`, srcID)
	e.exec(t, `UPDATE rounds SET status = 'done' WHERE id = $1`, srcID)
	for i, raw := range runs {
		r := raw.(map[string]any)
		verdict := "RESOLVED"
		if i == 0 {
			verdict = "UNRESOLVED"
		}
		e.exec(t, `INSERT INTO scores (round_id, persona_id, run_id, validator, verdict, reason, evidence, model, prompt_version)
			VALUES ($1, $2, $3, 'resolved', $4, 'The user left without help.', '{"findings":[]}', 'm', 'resolved@2')`, srcID, personaOf(r), r["id"], verdict)
	}
	e.exec(t, `WITH i AS (INSERT INTO issues (project_id, title, summary, severity, cause, first_round_id, last_round_id, model, prompt_version)
			SELECT project_id, 'Never explains the portal', 'Users who ask get the word back.', 'high', 'prompt', id, id, 'm', 'triage@1' FROM rounds WHERE id = $1 RETURNING id)
		INSERT INTO issue_evidence (issue_id, round_id, run_id, persona_id, turn, quote, note) SELECT i.id, $1, $2, $3, 1, 'Log in to the portal.', 'Repeats the word.' FROM i`,
		srcID, runA["id"], personaOf(runA))
	_, made := e.do(admin, "POST", base+"/tokens", map[string]any{"name": "agent"})
	secret := made["secret"].(string)

	// Without a token, no session.
	if _, err := e.mcpSession("hb_wrong"); err == nil {
		t.Fatal("connected with a bad token")
	}
	cs, err := e.mcpSession(secret)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	if !strings.Contains(cs.InitializeResult().Instructions, "Fix the bot") {
		t.Errorf("instructions = %q", cs.InitializeResult().Instructions)
	}
	tools, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tl := range tools.Tools {
		names = append(names, tl.Name)
	}
	if strings.Join(names, ",") != "compare_rounds,get_fix_brief,get_issue,get_round_status,get_transcript,list_rounds,recheck" {
		t.Errorf("tools = %v", names)
	}

	if out, isErr := callText(t, cs, "list_rounds", nil); isErr || !strings.Contains(out, srcID) {
		t.Errorf("list_rounds: %s", out)
	}
	if out, isErr := callText(t, cs, "get_fix_brief", map[string]any{"round_id": srcID}); isErr || !strings.Contains(out, "Never explains the portal") || !strings.Contains(out, "Log in to the portal.") {
		t.Errorf("brief: %s", out)
	}
	out, isErr := callText(t, cs, "get_round_status", map[string]any{"round_id": srcID})
	var status struct {
		Issues []struct{ ID string } `json:"issues"`
	}
	if isErr || json.Unmarshal([]byte(out), &status) != nil || len(status.Issues) != 1 {
		t.Fatalf("status: %s", out)
	}
	if out, isErr := callText(t, cs, "get_issue", map[string]any{"issue_id": status.Issues[0].ID}); isErr || !strings.Contains(out, "Repeats the word.") || !strings.Contains(out, `"message": 2`) {
		t.Errorf("issue: %s", out)
	}
	if out, isErr := callText(t, cs, "get_transcript", map[string]any{"run_id": runA["id"]}); isErr ||
		!strings.Contains(out, "[message 2] Bot: Log in to the portal.") || !strings.Contains(out, "resolved UNRESOLVED: The user left without help.") {
		t.Errorf("transcript: %s", out)
	}
	if out, isErr := callText(t, cs, "get_issue", map[string]any{"issue_id": "nope"}); !isErr || !strings.Contains(out, "isn't an id") {
		t.Errorf("bad id: %v %s", isErr, out)
	}

	// The recheck states its cost; then compare works on it.
	out, isErr = callText(t, cs, "recheck", map[string]any{"round_id": srcID})
	var rc struct {
		Round struct {
			ID string `json:"id"`
		} `json:"round"`
		EstimateUSD float64        `json:"estimate_usd"`
		Cap         agentSpendJSON `json:"cap"`
	}
	if isErr || json.Unmarshal([]byte(out), &rc) != nil || rc.EstimateUSD != 0.1 || rc.Cap.DailyUSD != 2 || rc.Cap.SpentTodayUSD != 0.1 {
		t.Fatalf("recheck: %s", out)
	}
	if out, isErr := callText(t, cs, "compare_rounds", map[string]any{"round_id": rc.Round.ID}); isErr || !strings.Contains(out, `"not_confirmed"`) {
		t.Errorf("compare: %s", out)
	}

	// Over the cap, the recheck is a tool error with the reason.
	e.do(admin, "PUT", base+"/agent-cap", map[string]any{"daily_usd": 0.15})
	if out, isErr := callText(t, cs, "recheck", map[string]any{"round_id": srcID}); !isErr || !strings.Contains(out, "daily cap") {
		t.Errorf("over cap: %v %s", isErr, out)
	}
}
