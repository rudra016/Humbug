package httpapi

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rudra016/humbug/apps/api/internal/auth"
	"github.com/rudra016/humbug/apps/api/internal/store"
)

// Project API tokens for coding agents and the daily cap on the rechecks
// they start (plan.md section 7a).

// agentRoutes are the only routes an API token may call: reading a project's
// rounds, runs, issues and brief, and starting a recheck.
var agentRoutes = func() *chi.Mux {
	m := chi.NewRouter()
	ok := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
	for _, path := range []string{
		"/projects/{slug}", "/projects/{slug}/analysis", "/projects/{slug}/personas",
		"/projects/{slug}/rounds", "/projects/{slug}/rounds/{id}", "/projects/{slug}/rounds/{id}/report",
		"/projects/{slug}/rounds/{id}/events", "/projects/{slug}/rounds/{id}/issues", "/projects/{slug}/rounds/{id}/compare",
		"/projects/{slug}/runs/{id}", "/projects/{slug}/brief", "/projects/{slug}/issues", "/projects/{slug}/issues/{issue}",
		"/projects/{slug}/agent-cap",
	} {
		m.Get(path, ok)
	}
	m.Post("/projects/{slug}/rounds/{id}/recheck", ok)
	return m
}()

// agentGate refuses API tokens on every route outside agentRoutes.
func agentGate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, _ := auth.FromContext(r.Context())
		if p.IsToken() {
			path := r.URL.Path
			if rctx := chi.RouteContext(r.Context()); rctx != nil && rctx.RoutePath != "" {
				path = rctx.RoutePath
			} else if i := strings.Index(path, "/projects"); i >= 0 {
				path = path[i:]
			}
			if !agentRoutes.Match(chi.NewRouteContext(), r.Method, path) {
				writeError(w, http.StatusForbidden, "API tokens can read rounds, issues and briefs and start rechecks; this needs a signed-in person")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

type tokenJSON struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Prefix     string     `json:"prefix"`
	CreatedBy  *string    `json:"created_by"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
}

// agentSpendJSON is the cap and what agent rechecks have used of it today.
type agentSpendJSON struct {
	DailyUSD      float64 `json:"daily_usd"`
	SpentTodayUSD float64 `json:"spent_today_usd"`
	// EstimateUSD is what the refused recheck was estimated to cost.
	EstimateUSD *float64 `json:"estimate_usd,omitempty"`
}

func usd(micro int64) float64 { return math.Round(float64(micro)/1e4) / 100 }

// tokenAdmin loads the project for managing tokens and the cap: signed-in
// owners and admins only.
func (s *server) tokenAdmin(w http.ResponseWriter, r *http.Request) (store.Project, auth.Principal, bool) {
	project, p, ok := s.loadProject(w, r, true)
	if !ok {
		return project, p, false
	}
	if !canManageKeys(p) {
		writeError(w, http.StatusForbidden, "only workspace owners and admins can manage API tokens and the agent cap")
		return project, p, false
	}
	return project, p, true
}

func (s *server) listTokens(w http.ResponseWriter, r *http.Request) {
	project, _, ok := s.tokenAdmin(w, r)
	if !ok {
		return
	}
	rows, err := s.q.ListProjectTokens(r.Context(), project.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list tokens")
		return
	}
	out := make([]tokenJSON, 0, len(rows))
	for _, t := range rows {
		out = append(out, tokenJSON{ID: t.ID.String(), Name: t.Name, Prefix: t.Prefix, CreatedBy: t.CreatedBy, CreatedAt: t.CreatedAt.Time, LastUsedAt: timePtr(t.LastUsedAt)})
	}
	spend, err := s.agentSpend(r.Context(), s.q, project.ID, project.AgentDailyCapMicrousd)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read agent spend")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tokens": out, "cap": spend})
}

const maxTokenName = 60

func (s *server) createToken(w http.ResponseWriter, r *http.Request) {
	project, p, ok := s.tokenAdmin(w, r)
	if !ok {
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if !decodeBody(w, r, &req, 4<<10) {
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" || utf8.RuneCountInString(req.Name) > maxTokenName {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid token", "fields": map[string]string{"name": fmt.Sprintf("1 to %d characters, such as the agent or machine it's for", maxTokenName)}})
		return
	}
	secret, prefix, hash, err := auth.NewToken()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not make a token")
		return
	}
	var by *string
	if p.UserID != "" {
		by = &p.UserID
	}
	t, err := s.q.CreateProjectToken(r.Context(), store.CreateProjectTokenParams{ProjectID: project.ID, Name: req.Name, Prefix: prefix, TokenHash: hash, CreatedBy: by})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not save the token")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"token":  tokenJSON{ID: t.ID.String(), Name: t.Name, Prefix: t.Prefix, CreatedBy: t.CreatedBy, CreatedAt: t.CreatedAt.Time},
		"secret": secret,
	})
}

func (s *server) revokeToken(w http.ResponseWriter, r *http.Request) {
	project, _, ok := s.tokenAdmin(w, r)
	if !ok {
		return
	}
	var id pgtype.UUID
	if id.Scan(chi.URLParam(r, "token")) != nil {
		writeError(w, http.StatusNotFound, "token not found")
		return
	}
	n, err := s.q.RevokeProjectToken(r.Context(), store.RevokeProjectTokenParams{ProjectID: project.ID, ID: id})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not revoke the token")
		return
	}
	if n == 0 {
		writeError(w, http.StatusNotFound, "token not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// maxAgentCapUSD keeps a typo from removing the cap.
const maxAgentCapUSD = 1000

// setAgentCap is PUT /agent-cap {daily_usd}; GET /agent-cap reads it (tokens
// too, so an agent can see what it has left).
func (s *server) setAgentCap(w http.ResponseWriter, r *http.Request) {
	project, _, ok := s.tokenAdmin(w, r)
	if !ok {
		return
	}
	var req struct {
		DailyUSD *float64 `json:"daily_usd"`
	}
	if !decodeBody(w, r, &req, 1<<10) {
		return
	}
	if req.DailyUSD == nil || *req.DailyUSD < 0 || *req.DailyUSD > maxAgentCapUSD || math.IsNaN(*req.DailyUSD) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid cap", "fields": map[string]string{"daily_usd": fmt.Sprintf("dollars per day, 0 to %d (0 stops agent rechecks)", maxAgentCapUSD)}})
		return
	}
	micro := int64(math.Round(*req.DailyUSD * 1e6))
	if err := s.q.SetAgentCap(r.Context(), store.SetAgentCapParams{ID: project.ID, AgentDailyCapMicrousd: micro}); err != nil {
		writeError(w, http.StatusInternalServerError, "could not set the cap")
		return
	}
	spend, err := s.agentSpend(r.Context(), s.q, project.ID, micro)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read agent spend")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"cap": spend})
}

func (s *server) getAgentCap(w http.ResponseWriter, r *http.Request) {
	project, _, ok := s.loadProject(w, r, false)
	if !ok {
		return
	}
	spend, err := s.agentSpend(r.Context(), s.q, project.ID, project.AgentDailyCapMicrousd)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read agent spend")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"cap": spend})
}

func (s *server) agentSpend(ctx context.Context, q *store.Queries, projectID pgtype.UUID, capMicro int64) (agentSpendJSON, error) {
	spent, err := s.agentSpentToday(ctx, q, projectID)
	return agentSpendJSON{DailyUSD: usd(capMicro), SpentTodayUSD: usd(spent)}, err
}

// agentSpentToday is what today's agent rechecks cost: the recorded usage of
// finished ones, and for those still going the larger of their usage so far
// and their estimate.
func (s *server) agentSpentToday(ctx context.Context, q *store.Queries, projectID pgtype.UUID) (int64, error) {
	rounds, err := q.AgentRoundsToday(ctx, projectID)
	if err != nil {
		return 0, err
	}
	usage, err := q.AgentUsageToday(ctx, projectID)
	if err != nil {
		return 0, err
	}
	actual := map[pgtype.UUID]int64{}
	for _, u := range usage {
		actual[u.RoundID] += s.cfg.Models.CostMicroUSD(u.Provider, u.Model, u.InputTokens, u.OutputTokens)
	}
	var total int64
	for _, rd := range rounds {
		cost := actual[rd.ID]
		if !finishedStatus(rd.Status) && rd.AgentEstimateMicrousd != nil {
			cost = max(cost, *rd.AgentEstimateMicrousd)
		}
		total += cost
	}
	return total, nil
}

func finishedStatus(status string) bool {
	return status == "done" || status == "failed" || status == "cancelled"
}

// fallbackRunMicroUSD estimates a run of a round whose usage wasn't recorded
// (rounds from before usage was tied to rounds): about one caller
// conversation and four validator calls on gpt-4.1.
const fallbackRunMicroUSD = 50_000

// estimateRecheck is the source round's recorded cost per finished run times
// the recheck's runs.
func (s *server) estimateRecheck(ctx context.Context, q *store.Queries, plan roundPlan) (int64, error) {
	usage, err := q.RoundUsage(ctx, plan.recheckOf)
	if err != nil {
		return 0, err
	}
	var cost int64
	for _, u := range usage {
		cost += s.cfg.Models.CostMicroUSD(u.Provider, u.Model, u.InputTokens, u.OutputTokens)
	}
	done, err := q.CountRoundRuns(ctx, plan.recheckOf)
	if err != nil {
		return 0, err
	}
	perRun := int64(fallbackRunMicroUSD)
	if cost > 0 && done > 0 {
		perRun = (cost + int64(done) - 1) / int64(done)
	}
	personas := int64(len(plan.personas))
	if plan.baseline.Valid {
		personas++
	}
	return perRun * personas * int64(plan.repeats), nil
}

type agentCapError struct{ spend agentSpendJSON }

func (e *agentCapError) Error() string {
	return fmt.Sprintf("this recheck would cost about $%.2f, and agent rechecks have used $%.2f of this project's $%.2f daily cap; an owner can raise the cap, or try again tomorrow (UTC)",
		*e.spend.EstimateUSD, e.spend.SpentTodayUSD, e.spend.DailyUSD)
}

// checkAgentCap, inside the transaction that starts a recheck for an API
// token, locks the project (so concurrent rechecks queue) and refuses one
// that would take today's agent spend past the cap. It returns the estimate.
func (s *server) checkAgentCap(ctx context.Context, q *store.Queries, projectID pgtype.UUID, plan roundPlan) (int64, error) {
	if !plan.recheckOf.Valid {
		return 0, errors.New("API tokens can only start rechecks")
	}
	capMicro, err := q.LockProjectForCap(ctx, projectID)
	if err != nil {
		return 0, err
	}
	estimate, err := s.estimateRecheck(ctx, q, plan)
	if err != nil {
		return 0, err
	}
	spent, err := s.agentSpentToday(ctx, q, projectID)
	if err != nil {
		return 0, err
	}
	if spent+estimate > capMicro {
		est := usd(estimate)
		return 0, &agentCapError{agentSpendJSON{DailyUSD: usd(capMicro), SpentTodayUSD: usd(spent), EstimateUSD: &est}}
	}
	return estimate, nil
}
