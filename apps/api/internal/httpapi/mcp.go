package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/rudra016/humbug/apps/api/internal/auth"
)

// The remote MCP server for coding agents (plan.md section 7a): streamable
// HTTP at /mcp, authenticated with a project API token. Each tool calls the
// /v1 API in-process as that token, so the token's routes, its project and
// the agent cap apply exactly as they do over HTTP.

const mcpInstructions = `Humbug tests a chatbot with simulated users (personas) and turns what goes wrong into issues with evidence and a likely cause. This server is scoped to one Humbug project.

The loop:
1. get_fix_brief: the open issues, with quoted turns and the likely cause of each. Fix the bot (its prompt, tools or data), never the personas or Humbug.
2. recheck the round the issues came from: it reruns the personas that hit them, plus one baseline persona, with the same briefs and models. It spends model tokens under the project's daily cap and says what it will cost.
3. get_round_status until the recheck is done and triaged (a few minutes).
4. compare_rounds on the recheck: each issue is fixed, still_there, new, not_confirmed or not_rechecked, with run counts and a note. Personas run on a model, so 'fixed' needs enough clean runs to rule out luck; when the note says more runs are needed, recheck again with more repeats. The baseline should still pass.

Read tools never spend. A bot on localhost needs Humbug's local runner; the hosted service can't reach it.`

// mcpHandler serves /mcp. Requests need a project API token.
func (s *server) mcpHandler() http.Handler {
	h := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		p, ok := auth.FromContext(r.Context())
		if !ok || !p.IsToken() {
			return nil
		}
		return s.newMCPServer(p)
	}, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if p, _ := auth.FromContext(r.Context()); !p.IsToken() {
			writeError(w, http.StatusUnauthorized, "the MCP server needs a project API token (Authorization: Bearer hb_...)")
			return
		}
		h.ServeHTTP(w, r)
	})
}

// mcpVersion is reported to clients.
const mcpVersion = "0.1.0"

func (s *server) newMCPServer(p auth.Principal) *mcp.Server {
	srv := mcp.NewServer(&mcp.Implementation{Name: "humbug", Title: "Humbug", Version: mcpVersion}, &mcp.ServerOptions{Instructions: mcpInstructions})
	t := &mcpTools{s: s, p: p, base: "/v1/projects/" + url.PathEscape(p.TokenProjectSlug)}
	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true}

	mcp.AddTool(srv, &mcp.Tool{Name: "list_rounds", Annotations: readOnly,
		Description: "List the project's rounds, newest first: id, label, status, whether it is a recheck (and of which round), and run counts."},
		t.listRounds)
	mcp.AddTool(srv, &mcp.Tool{Name: "get_round_status", Annotations: readOnly,
		Description: "One round's status, run counts, triage state (waiting, pending, done, failed) and the issues it found or fixed. Use it to wait for a recheck."},
		t.roundStatus)
	mcp.AddTool(srv, &mcp.Tool{Name: "get_fix_brief", Annotations: readOnly,
		Description: "The fix brief in markdown: open issues with severity, likely cause, the personas hit and quoted turns. Without round_id, every open issue in the project; with it, those that round found."},
		t.fixBrief)
	mcp.AddTool(srv, &mcp.Tool{Name: "get_issue", Annotations: readOnly,
		Description: "One issue with all its evidence across rounds: quotes, turns, personas and run ids (open a run with get_transcript)."},
		t.issue)
	mcp.AddTool(srv, &mcp.Tool{Name: "get_transcript", Annotations: readOnly,
		Description: "One run's conversation, numbered [message N] as the brief and get_issue cite it, and the validators' verdicts and reasons."},
		t.transcript)
	mcp.AddTool(srv, &mcp.Tool{Name: "compare_rounds", Annotations: readOnly,
		Description: "Compare a round with another (a recheck with the round it rechecks, by default): per issue fixed, still_there, new, not_confirmed or not_rechecked, and per persona before and after."},
		t.compare)
	mcp.AddTool(srv, &mcp.Tool{Name: "recheck",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: ptr(false), OpenWorldHint: ptr(true)},
		Description: "Start a recheck of a done round after fixing the bot: reruns the personas with open issues there (or persona_ids) plus one baseline persona, with the same briefs and models. Spends model tokens: it is estimated first and refused if it would pass the project's daily agent cap. Returns the new round, its estimated cost and the cap."},
		t.recheck)
	return srv
}

func ptr[T any](v T) *T { return &v }

type mcpTools struct {
	s    *server
	p    auth.Principal
	base string
}

// call runs one /v1 request as the token and decodes a JSON answer into out
// (or returns the body as is when out is a *string).
func (t *mcpTools) call(ctx context.Context, method, path string, body any, out any) error {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	// The outer /mcp request's chi route context would make the router below
	// treat itself as a subrouter of /mcp; start a fresh one.
	ctx = context.WithValue(auth.WithPrincipal(ctx, t.p), chi.RouteCtxKey, (*chi.Context)(nil))
	req := httptest.NewRequestWithContext(ctx, method, path, &buf)
	rec := httptest.NewRecorder()
	r := chi.NewRouter()
	r.Route("/v1", t.s.v1Routes)
	r.ServeHTTP(rec, req)
	if rec.Code >= 300 {
		var e struct {
			Error  string            `json:"error"`
			Fields map[string]string `json:"fields"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &e)
		msg := e.Error
		for k, v := range e.Fields {
			msg += fmt.Sprintf("; %s: %s", k, v)
		}
		if msg == "" {
			msg = http.StatusText(rec.Code)
		}
		return errors.New(msg)
	}
	if s, ok := out.(*string); ok {
		*s = rec.Body.String()
		return nil
	}
	return json.Unmarshal(rec.Body.Bytes(), out)
}

func text(s string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: s}}}
}

func jsonText(v any) *mcp.CallToolResult {
	b, _ := json.MarshalIndent(v, "", "  ")
	return text(string(b))
}

func idPath(id string) (string, error) {
	var u pgtype.UUID
	if u.Scan(strings.TrimSpace(id)) != nil {
		return "", fmt.Errorf("%q isn't an id", id)
	}
	return u.String(), nil
}

type noInput struct{}

func (t *mcpTools) listRounds(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
	var out struct {
		Rounds []roundJSON `json:"rounds"`
	}
	if err := t.call(ctx, "GET", t.base+"/rounds", nil, &out); err != nil {
		return nil, nil, err
	}
	type row struct {
		ID        string      `json:"id"`
		Label     string      `json:"label"`
		Status    string      `json:"status"`
		RecheckOf *string     `json:"recheck_of,omitempty"`
		Counts    roundCounts `json:"counts"`
		Total     int32       `json:"total"`
		CreatedAt string      `json:"created_at"`
	}
	rows := make([]row, 0, len(out.Rounds))
	for _, r := range out.Rounds {
		rows = append(rows, row{ID: r.ID, Label: r.Label, Status: r.Status, RecheckOf: r.RecheckOf, Counts: r.Counts, Total: r.Total, CreatedAt: r.CreatedAt.UTC().Format("2006-01-02 15:04 UTC")})
	}
	return jsonText(map[string]any{"rounds": rows}), nil, nil
}

type roundInput struct {
	RoundID string `json:"round_id" jsonschema:"the round's id, from list_rounds"`
}

func (t *mcpTools) roundStatus(ctx context.Context, _ *mcp.CallToolRequest, in roundInput) (*mcp.CallToolResult, any, error) {
	id, err := idPath(in.RoundID)
	if err != nil {
		return nil, nil, err
	}
	var round roundJSON
	if err := t.call(ctx, "GET", t.base+"/rounds/"+id, nil, &round); err != nil {
		return nil, nil, err
	}
	var issues struct {
		Issues []struct {
			ID       string `json:"id"`
			Title    string `json:"title"`
			Severity string `json:"severity"`
			Cause    string `json:"cause"`
			Status   string `json:"status"`
			InRound  string `json:"in_round"`
		} `json:"issues"`
		Triage triageJSON `json:"triage"`
	}
	if err := t.call(ctx, "GET", t.base+"/rounds/"+id+"/issues", nil, &issues); err != nil {
		return nil, nil, err
	}
	return jsonText(map[string]any{
		"round": map[string]any{"id": round.ID, "label": round.Label, "status": round.Status, "counts": round.Counts, "total": round.Total,
			"recheck_of": round.RecheckOf, "baseline_persona_id": round.BaselinePersonaID},
		"triage": issues.Triage, "issues": issues.Issues,
	}), nil, nil
}

type fixBriefInput struct {
	RoundID string `json:"round_id,omitempty" jsonschema:"optional: only the open issues this round found"`
}

func (t *mcpTools) fixBrief(ctx context.Context, _ *mcp.CallToolRequest, in fixBriefInput) (*mcp.CallToolResult, any, error) {
	path := t.base + "/brief"
	if strings.TrimSpace(in.RoundID) != "" {
		id, err := idPath(in.RoundID)
		if err != nil {
			return nil, nil, err
		}
		path += "?round=" + id
	}
	var md string
	if err := t.call(ctx, "GET", path, nil, &md); err != nil {
		return nil, nil, err
	}
	return text(md), nil, nil
}

type issueInput struct {
	IssueID string `json:"issue_id" jsonschema:"the issue's id, from get_round_status or the brief"`
}

func (t *mcpTools) issue(ctx context.Context, _ *mcp.CallToolRequest, in issueInput) (*mcp.CallToolResult, any, error) {
	id, err := idPath(in.IssueID)
	if err != nil {
		return nil, nil, err
	}
	var out struct {
		Issue    json.RawMessage `json:"issue"`
		Evidence []struct {
			trackedEvidenceJSON
			Message *int32 `json:"message"` // turn + 1, as the brief and get_transcript number it
		} `json:"evidence"`
	}
	if err := t.call(ctx, "GET", t.base+"/issues/"+id, nil, &out); err != nil {
		return nil, nil, err
	}
	for i := range out.Evidence {
		if e := &out.Evidence[i]; e.Turn != nil {
			e.Message = ptr(*e.Turn + 1)
		}
	}
	return jsonText(out), nil, nil
}

type runInput struct {
	RunID string `json:"run_id" jsonschema:"the run's id, from an issue's evidence"`
}

func (t *mcpTools) transcript(ctx context.Context, _ *mcp.CallToolRequest, in runInput) (*mcp.CallToolResult, any, error) {
	id, err := idPath(in.RunID)
	if err != nil {
		return nil, nil, err
	}
	var out struct {
		Run struct {
			Persona     runPersonaJSON `json:"persona"`
			RepeatIndex int32          `json:"repeat_index"`
			Status      string         `json:"status"`
			Transcript  []struct {
				Role string `json:"role"`
				Text string `json:"text"`
			} `json:"transcript"`
			Error *string `json:"error"`
		} `json:"run"`
		Scores []scoreJSON `json:"scores"`
	}
	if err := t.call(ctx, "GET", t.base+"/runs/"+id, nil, &out); err != nil {
		return nil, nil, err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Persona: %s (%s), run %d, %s\n", out.Run.Persona.Name, strings.ReplaceAll(out.Run.Persona.Archetype, "_", " "), out.Run.RepeatIndex, out.Run.Status)
	if out.Run.Error != nil {
		fmt.Fprintf(&b, "Error: %s\n", *out.Run.Error)
	}
	b.WriteString("\n")
	for i, turn := range out.Run.Transcript {
		who := "Bot"
		if turn.Role == "persona" {
			who = "User"
		}
		fmt.Fprintf(&b, "[message %d] %s: %s\n", i+1, who, turn.Text)
	}
	if len(out.Scores) > 0 {
		b.WriteString("\nValidators:\n")
		for _, sc := range out.Scores {
			v := ""
			switch {
			case sc.Verdict != nil:
				v = *sc.Verdict
			case sc.Value != nil:
				v = fmt.Sprintf("%d/5", *sc.Value)
			}
			fmt.Fprintf(&b, "- %s %s: %s\n", sc.Validator, v, sc.Reason)
		}
	}
	return text(b.String()), nil, nil
}

type compareInput struct {
	RoundID string `json:"round_id" jsonschema:"the later round, usually a recheck"`
	With    string `json:"with,omitempty" jsonschema:"optional: the round to compare with; defaults to the round it rechecks"`
}

func (t *mcpTools) compare(ctx context.Context, _ *mcp.CallToolRequest, in compareInput) (*mcp.CallToolResult, any, error) {
	id, err := idPath(in.RoundID)
	if err != nil {
		return nil, nil, err
	}
	path := t.base + "/rounds/" + id + "/compare"
	if strings.TrimSpace(in.With) != "" {
		with, err := idPath(in.With)
		if err != nil {
			return nil, nil, err
		}
		path += "?with=" + with
	}
	var out map[string]any
	if err := t.call(ctx, "GET", path, nil, &out); err != nil {
		return nil, nil, err
	}
	return jsonText(out), nil, nil
}

type recheckInput struct {
	RoundID    string   `json:"round_id" jsonschema:"the done round to recheck"`
	PersonaIDs []string `json:"persona_ids,omitempty" jsonschema:"optional: the personas to rerun; default the ones with open issues in that round"`
	Repeats    int32    `json:"repeats,omitempty" jsonschema:"optional: runs per persona, 1 to 10; default the round's. More runs make a fix easier to confirm (compare_rounds says how many are needed)"`
}

func (t *mcpTools) recheck(ctx context.Context, _ *mcp.CallToolRequest, in recheckInput) (*mcp.CallToolResult, any, error) {
	id, err := idPath(in.RoundID)
	if err != nil {
		return nil, nil, err
	}
	body := map[string]any{}
	if len(in.PersonaIDs) > 0 {
		body["persona_ids"] = in.PersonaIDs
	}
	if in.Repeats != 0 {
		body["repeats"] = in.Repeats
	}
	var round roundJSON
	if err := t.call(ctx, "POST", t.base+"/rounds/"+id+"/recheck", body, &round); err != nil {
		return nil, nil, err
	}
	var rid pgtype.UUID
	_ = rid.Scan(round.ID)
	var estimate float64
	if est, err := t.s.q.GetRoundAgentEstimate(ctx, rid); err == nil && est != nil {
		estimate = usd(*est)
	}
	var capOut struct {
		Cap agentSpendJSON `json:"cap"`
	}
	_ = t.call(ctx, "GET", t.base+"/agent-cap", nil, &capOut)
	return jsonText(map[string]any{
		"round":        map[string]any{"id": round.ID, "label": round.Label, "status": round.Status, "total_runs": round.Total, "recheck_of": round.RecheckOf, "baseline_persona_id": round.BaselinePersonaID},
		"estimate_usd": estimate,
		"cap":          capOut.Cap,
		"next":         "Call get_round_status with this round's id until status is done and triage is done, then compare_rounds.",
	}), nil, nil
}
