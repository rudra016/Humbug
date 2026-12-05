package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/rudra016/humbug/apps/api/internal/jobs"
	"github.com/rudra016/humbug/apps/api/internal/keys"
	"github.com/rudra016/humbug/apps/api/internal/store"
	"github.com/rudra016/humbug/packages/core/converse"
	"github.com/rudra016/humbug/packages/core/llm"
)

// Default caller models per family.
var defaultCallerModel = map[string]string{
	"anthropic": "claude-opus-5-5",
	"openai":    "gpt-4.1-mini",
	"gemini":    "gemini-3.5-flash-lite",
	"groq":      "openai/gpt-oss-20b",
}

// Validator models per family, best first, from the golden set
// (packages/core/validate/testdata/golden). A round takes the first whose
// maker differs from the caller's: on Groq, OpenAI's gpt-oss-120b judges
// everyone but OpenAI-made callers, which get Qwen. Gemini's isn't measured.
var validatorModels = map[string][]string{
	"anthropic": {"claude-opus-5-5"},
	"openai":    {"gpt-4.1"},
	"gemini":    {"gemini-3.5-flash-lite"},
	"groq":      {"openai/gpt-oss-120b", "qwen/qwen3.8-27b"},
}

// defaultValidatorModel is each family's best validator model (also the
// analysis model).
var defaultValidatorModel = func() map[string]string {
	out := map[string]string{}
	for f, ms := range validatorModels {
		out[f] = ms[0]
	}
	return out
}()

// manualOnly families are never picked on their own as a validator or for
// analysis: Groq is for local testing and the demo bot, and validators stay
// on strong models (owner, 2026-12-05). Ask for one by name to use it. The
// full per-tier policy is hb-56.
var manualOnly = map[string]bool{"groq": true}

const errOneFamily = "Validators must come from a different model maker than the caller. Add a key for another provider."

const (
	defaultRoundTurns = 16
	maxRoundLabel     = 80
)

type callerJSON struct {
	Family string `json:"family"`
	Model  string `json:"model"`
}

type roundCounts struct {
	Queued    int32 `json:"queued"`
	Running   int32 `json:"running"`
	Done      int32 `json:"done"`
	Failed    int32 `json:"failed"`
	Cancelled int32 `json:"cancelled"`
}

type roundJSON struct {
	ID         string      `json:"id"`
	Label      string      `json:"label"`
	Status     string      `json:"status"`
	Repeats    int32       `json:"repeats"`
	MaxTurns   int32       `json:"max_turns"`
	Caller     callerJSON  `json:"caller"`
	Validator  *callerJSON `json:"validator"`
	Counts     roundCounts `json:"counts"`
	Total      int32       `json:"total"`
	CreatedAt  time.Time   `json:"created_at"`
	StartedAt  *time.Time  `json:"started_at"`
	FinishedAt *time.Time  `json:"finished_at"`
}

type runPersonaJSON struct {
	ID        string `json:"id"`
	Archetype string `json:"archetype"`
	Name      string `json:"name"`
	Face      int    `json:"face"`
}

type runSummaryJSON struct {
	ID           string         `json:"id"`
	Persona      runPersonaJSON `json:"persona"`
	RepeatIndex  int32          `json:"repeat_index"`
	Status       string         `json:"status"`
	Turns        int32          `json:"turns"`
	InputTokens  int32          `json:"input_tokens"`
	OutputTokens int32          `json:"output_tokens"`
	Error        *string        `json:"error"`
	StartedAt    *time.Time     `json:"started_at"`
	FinishedAt   *time.Time     `json:"finished_at"`
}

type runJSON struct {
	ID           string          `json:"id"`
	Persona      runPersonaJSON  `json:"persona"`
	RepeatIndex  int32           `json:"repeat_index"`
	Status       string          `json:"status"`
	Transcript   json.RawMessage `json:"transcript"`
	InputTokens  int32           `json:"input_tokens"`
	OutputTokens int32           `json:"output_tokens"`
	CostMicrousd int64           `json:"cost_microusd"`
	Error        *string         `json:"error"`
	StartedAt    *time.Time      `json:"started_at"`
	FinishedAt   *time.Time      `json:"finished_at"`
}

func timePtr(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}

func faceOf(spec []byte) int {
	var fs faceSpec
	_ = json.Unmarshal(spec, &fs)
	return fs.Face
}

func toRoundJSON(r store.Round, c roundCounts, total int32) roundJSON {
	var caller, validator callerJSON
	_ = json.Unmarshal(r.Caller, &caller)
	_ = json.Unmarshal(r.Validator, &validator)
	var v *callerJSON
	if validator.Family != "" {
		v = &validator
	}
	return roundJSON{
		ID: r.ID.String(), Label: r.Label, Status: r.Status, Repeats: r.Repeats, MaxTurns: r.MaxTurns,
		Caller: caller, Validator: v, Counts: c, Total: total, CreatedAt: r.CreatedAt.Time,
		StartedAt: timePtr(r.StartedAt), FinishedAt: timePtr(r.FinishedAt),
	}
}

func roundFromList(row store.ListRoundsRow) roundJSON {
	return toRoundJSON(row.Round, roundCounts{row.Queued, row.Running, row.Done, row.Failed, row.Cancelled}, row.Total)
}

func roundFromGet(row store.GetRoundRow) roundJSON {
	return toRoundJSON(row.Round, roundCounts{row.Queued, row.Running, row.Done, row.Failed, row.Cancelled}, row.Total)
}

func summaryFromRun(row store.GetRunInProjectRow) runSummaryJSON {
	var turns []converse.Turn
	_ = json.Unmarshal(row.Run.Transcript, &turns)
	r := row.Run
	return runSummaryJSON{
		ID: r.ID.String(), RepeatIndex: r.RepeatIndex, Status: r.Status, Turns: int32(len(turns)),
		Persona:     runPersonaJSON{ID: r.PersonaID.String(), Archetype: row.Archetype, Name: row.PersonaName, Face: faceOf(row.FaceSpec)},
		InputTokens: r.InputTokens, OutputTokens: r.OutputTokens, Error: r.Error,
		StartedAt: timePtr(r.StartedAt), FinishedAt: timePtr(r.FinishedAt),
	}
}

type createRoundRequest struct {
	Label     string      `json:"label"`
	Repeats   *int32      `json:"repeats"`
	MaxTurns  *int32      `json:"max_turns"`
	Caller    callerJSON  `json:"caller"`
	Validator *callerJSON `json:"validator"`
}

func (s *server) createRound(w http.ResponseWriter, r *http.Request) {
	project, p, ok := s.loadProject(w, r, true)
	if !ok {
		return
	}
	var req createRoundRequest
	if !decodeBody(w, r, &req, 8<<10) {
		return
	}
	req.Label = strings.TrimSpace(req.Label)
	fields := map[string]string{}
	if utf8.RuneCountInString(req.Label) > maxRoundLabel {
		fields["label"] = fmt.Sprintf("at most %d characters", maxRoundLabel)
	}
	repeats := int32(3)
	if req.Repeats != nil {
		repeats = *req.Repeats
	}
	if repeats < 1 || repeats > 10 {
		fields["repeats"] = "between 1 and 10"
	}
	maxTurns := botMaxTurns(project.BotConfig)
	if req.MaxTurns != nil {
		maxTurns = *req.MaxTurns
	}
	if maxTurns < 2 || maxTurns > 40 {
		fields["max_turns"] = "between 2 and 40"
	}
	caller := callerJSON{Family: strings.TrimSpace(req.Caller.Family), Model: strings.TrimSpace(req.Caller.Model)}
	sources, allowance, err := keys.Sources(r.Context(), s.q, s.cfg, p.WorkspaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not check provider keys")
		return
	}
	switch {
	case !slices.Contains(providers, caller.Family):
		fields["caller"] = "family must be one of " + strings.Join(providers, ", ")
	case caller.Model == "" && defaultCallerModel[caller.Family] == "":
		fields["caller"] = "name a " + caller.Family + " model"
	default:
		if caller.Model == "" {
			caller.Model = defaultCallerModel[caller.Family]
		}
		if sources[caller.Family] == "" {
			fields["caller"] = keys.Problem(s.cfg, caller.Family, allowance)
		}
	}
	validator, problem := s.pickValidator(sources, allowance, caller, req.Validator)
	if problem != "" {
		fields["validator"] = problem
	}
	if len(fields) > 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid round", "fields": fields})
		return
	}

	errNoPersonas := errors.New("no enabled personas")
	var out roundJSON
	err = s.inTxTx(r.Context(), func(q *store.Queries, tx pgx.Tx) error {
		if req.Label == "" {
			n, err := q.CountRounds(r.Context(), project.ID)
			if err != nil {
				return err
			}
			req.Label = fmt.Sprintf("Round %d", n+1)
		}
		callerRaw, _ := json.Marshal(caller)
		validatorRaw, _ := json.Marshal(validator)
		round, err := q.CreateRound(r.Context(), store.CreateRoundParams{
			ProjectID: project.ID, Label: req.Label, Repeats: repeats, MaxTurns: maxTurns,
			Caller: callerRaw, Validator: validatorRaw, CreatedBy: &p.UserID,
		})
		if err != nil {
			return err
		}
		pinned, err := q.PinRoundPersonas(r.Context(), store.PinRoundPersonasParams{RoundID: round.ID, ProjectID: project.ID})
		if err != nil {
			return err
		}
		if len(pinned) == 0 {
			return errNoPersonas
		}
		runIDs, err := q.CreateRuns(r.Context(), store.CreateRunsParams{RoundID: round.ID, Repeats: repeats})
		if err != nil {
			return err
		}
		if err := s.enqueueRuns(r, tx, runIDs); err != nil {
			return err
		}
		row, err := q.GetRound(r.Context(), store.GetRoundParams{ProjectID: project.ID, ID: round.ID})
		out = roundFromGet(row)
		return err
	})
	if errors.Is(err, errNoPersonas) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid round", "fields": map[string]string{"personas": "enable at least one persona"}})
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create round")
		return
	}
	writeJSON(w, http.StatusCreated, out)
}

// pickValidator chooses the round's validator model: the one asked for, or
// the first family with a usable key (anthropic, openai, gemini; the
// workspace's own or the platform's; never a manualOnly one) that has a
// validator model from another maker than the caller's. problem is the fields.validator message when
// there's no valid choice.
func (s *server) pickValidator(sources map[string]keys.Source, allowance keys.Allowance, caller callerJSON, req *callerJSON) (v callerJSON, problem string) {
	apart := func(v callerJSON) bool {
		return llm.CheckSeparation(llm.Family(caller.Family), caller.Model, llm.Family(v.Family), v.Model) == nil
	}
	// firstApart is the family's best validator model from another maker, or "".
	firstApart := func(family string) string {
		for _, m := range validatorModels[family] {
			if apart(callerJSON{Family: family, Model: m}) {
				return m
			}
		}
		return ""
	}
	if req != nil && strings.TrimSpace(req.Family) != "" {
		v = callerJSON{Family: strings.TrimSpace(req.Family), Model: strings.TrimSpace(req.Model)}
		switch {
		case !slices.Contains(providers, v.Family):
			return v, "family must be one of " + strings.Join(providers, ", ")
		case v.Model == "" && len(validatorModels[v.Family]) == 0:
			return v, "name a " + v.Family + " model"
		}
		if v.Model == "" {
			if v.Model = firstApart(v.Family); v.Model == "" {
				v.Model = defaultValidatorModel[v.Family]
			}
		}
		switch {
		case !apart(v):
			return v, errOneFamily
		case sources[v.Family] == "":
			return v, keys.Problem(s.cfg, v.Family, allowance)
		}
		return v, ""
	}
	for _, f := range providers {
		if sources[f] == "" || manualOnly[f] {
			continue
		}
		if m := firstApart(f); m != "" {
			return callerJSON{Family: f, Model: m}, ""
		}
	}
	return v, errOneFamily
}

// enqueueRuns adds one converse job per run inside tx, so jobs exist only if
// the runs do.
func (s *server) enqueueRuns(r *http.Request, tx pgx.Tx, runIDs []pgtype.UUID) error {
	params := make([]river.InsertManyParams, 0, len(runIDs))
	for _, id := range runIDs {
		args := jobs.ConverseArgs{RunID: id.String()}
		opts := args.InsertOpts()
		if s.jobQueue != "" {
			opts.Queue = s.jobQueue
		}
		params = append(params, river.InsertManyParams{Args: args, InsertOpts: &opts})
	}
	_, err := s.jobs.InsertManyTx(r.Context(), tx, params)
	return err
}

// botMaxTurns reads max_turns from a bot config without resolving secrets.
func botMaxTurns(cfg []byte) int32 {
	var c struct {
		MaxTurns int32 `json:"max_turns"`
	}
	if json.Unmarshal(cfg, &c) == nil && c.MaxTurns >= 2 && c.MaxTurns <= 40 {
		return c.MaxTurns
	}
	return defaultRoundTurns
}

func (s *server) listRounds(w http.ResponseWriter, r *http.Request) {
	project, _, ok := s.loadProject(w, r, false)
	if !ok {
		return
	}
	rows, err := s.q.ListRounds(r.Context(), project.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list rounds")
		return
	}
	out := make([]roundJSON, 0, len(rows))
	for _, row := range rows {
		out = append(out, roundFromList(row))
	}
	writeJSON(w, http.StatusOK, map[string]any{"rounds": out})
}

func (s *server) getRound(w http.ResponseWriter, r *http.Request) {
	project, _, ok := s.loadProject(w, r, false)
	if !ok {
		return
	}
	round, ok := s.roundOr404(w, r, project.ID)
	if !ok {
		return
	}
	runs, err := s.runSummaries(r, round.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load runs")
		return
	}
	writeJSON(w, http.StatusOK, struct {
		roundJSON
		Runs []runSummaryJSON `json:"runs"`
	}{round, runs})
}

func (s *server) cancelRound(w http.ResponseWriter, r *http.Request) {
	project, _, ok := s.loadProject(w, r, true)
	if !ok {
		return
	}
	round, ok := s.roundOr404(w, r, project.ID)
	if !ok {
		return
	}
	var id pgtype.UUID
	_ = id.Scan(round.ID)
	err := s.inTx(r.Context(), func(q *store.Queries) error {
		if err := q.CancelRoundRuns(r.Context(), id); err != nil {
			return err
		}
		return q.CancelRound(r.Context(), id)
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not cancel round")
		return
	}
	if round, ok = s.roundOr404(w, r, project.ID); ok {
		writeJSON(w, http.StatusOK, round)
	}
}

func (s *server) getRun(w http.ResponseWriter, r *http.Request) {
	project, _, ok := s.loadProject(w, r, false)
	if !ok {
		return
	}
	row, ok := s.runOr404(w, r, project.ID)
	if !ok {
		return
	}
	run := row.Run
	sum := summaryFromRun(row)
	rows, err := s.q.ListRunScores(r.Context(), store.ListRunScoresParams{RunID: run.ID, RoundID: run.RoundID, PersonaID: run.PersonaID})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load scores")
		return
	}
	scores := make([]scoreJSON, 0, len(rows))
	for _, sc := range rows {
		scores = append(scores, toScoreJSON(sc))
	}
	transcript := json.RawMessage(run.Transcript)
	if len(transcript) == 0 {
		transcript = json.RawMessage("[]")
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"run": runJSON{
			ID: sum.ID, Persona: sum.Persona, RepeatIndex: sum.RepeatIndex, Status: sum.Status,
			Transcript: transcript, InputTokens: sum.InputTokens, OutputTokens: sum.OutputTokens,
			CostMicrousd: run.CostMicrousd, Error: sum.Error, StartedAt: sum.StartedAt, FinishedAt: sum.FinishedAt,
		},
		"scores": scores,
	})
}

type scoreJSON struct {
	ID            string          `json:"id"`
	RunID         *string         `json:"run_id"`
	PersonaID     string          `json:"persona_id"`
	Validator     string          `json:"validator"`
	Verdict       *string         `json:"verdict"`
	Value         *int32          `json:"value"`
	Reason        string          `json:"reason"`
	Evidence      json.RawMessage `json:"evidence"`
	Model         string          `json:"model"`
	PromptVersion string          `json:"prompt_version"`
	CreatedAt     time.Time       `json:"created_at"`
}

func toScoreJSON(sc store.Score) scoreJSON {
	out := scoreJSON{
		ID: sc.ID.String(), PersonaID: sc.PersonaID.String(), Validator: sc.Validator,
		Verdict: sc.Verdict, Value: sc.Value, Reason: sc.Reason, Evidence: sc.Evidence,
		Model: sc.Model, PromptVersion: sc.PromptVersion, CreatedAt: sc.CreatedAt.Time,
	}
	if sc.RunID.Valid {
		id := sc.RunID.String()
		out.RunID = &id
	}
	if len(out.Evidence) == 0 {
		out.Evidence = json.RawMessage("{}")
	}
	return out
}

func (s *server) retryRun(w http.ResponseWriter, r *http.Request) {
	project, _, ok := s.loadProject(w, r, true)
	if !ok {
		return
	}
	row, ok := s.runOr404(w, r, project.ID)
	if !ok {
		return
	}
	errNotRetryable := errors.New("not retryable")
	err := s.inTxTx(r.Context(), func(q *store.Queries, tx pgx.Tx) error {
		run, err := q.RequeueRun(r.Context(), row.Run.ID)
		if errors.Is(err, pgx.ErrNoRows) {
			return errNotRetryable
		}
		if err != nil {
			return err
		}
		if err := q.ReopenRound(r.Context(), run.RoundID); err != nil {
			return err
		}
		// The persona is scored again once this run finishes.
		ids := store.DeletePersonaScoresParams{RoundID: run.RoundID, PersonaID: run.PersonaID}
		if err := q.DeletePersonaScores(r.Context(), ids); err != nil {
			return err
		}
		if err := q.DeletePersonaScoreErrors(r.Context(), store.DeletePersonaScoreErrorsParams(ids)); err != nil {
			return err
		}
		if err := q.ResetPersonaScoring(r.Context(), store.ResetPersonaScoringParams{RoundID: run.RoundID, PersonaID: run.PersonaID}); err != nil {
			return err
		}
		return s.enqueueRuns(r, tx, []pgtype.UUID{run.ID})
	})
	if errors.Is(err, errNotRetryable) {
		writeError(w, http.StatusConflict, "only failed or cancelled runs can be retried")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not retry run")
		return
	}
	if row, ok = s.runOr404(w, r, project.ID); ok {
		writeJSON(w, http.StatusOK, summaryFromRun(row))
	}
}

func (s *server) roundOr404(w http.ResponseWriter, r *http.Request, projectID pgtype.UUID) (roundJSON, bool) {
	var id pgtype.UUID
	if err := id.Scan(chi.URLParam(r, "id")); err != nil {
		writeError(w, http.StatusNotFound, "round not found")
		return roundJSON{}, false
	}
	row, err := s.q.GetRound(r.Context(), store.GetRoundParams{ProjectID: projectID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "round not found")
		return roundJSON{}, false
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load round")
		return roundJSON{}, false
	}
	return roundFromGet(row), true
}

func (s *server) runOr404(w http.ResponseWriter, r *http.Request, projectID pgtype.UUID) (store.GetRunInProjectRow, bool) {
	var id pgtype.UUID
	if err := id.Scan(chi.URLParam(r, "id")); err != nil {
		writeError(w, http.StatusNotFound, "run not found")
		return store.GetRunInProjectRow{}, false
	}
	row, err := s.q.GetRunInProject(r.Context(), store.GetRunInProjectParams{ProjectID: projectID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "run not found")
		return row, false
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load run")
		return row, false
	}
	return row, true
}

func (s *server) runSummaries(r *http.Request, roundID string) ([]runSummaryJSON, error) {
	var id pgtype.UUID
	_ = id.Scan(roundID)
	rows, err := s.q.ListRunSummaries(r.Context(), id)
	if err != nil {
		return nil, err
	}
	out := make([]runSummaryJSON, 0, len(rows))
	for _, row := range rows {
		out = append(out, runSummaryJSON{
			ID: row.ID.String(), RepeatIndex: row.RepeatIndex, Status: row.Status, Turns: row.Turns,
			Persona:     runPersonaJSON{ID: row.PersonaID.String(), Archetype: row.Archetype, Name: row.PersonaName, Face: faceOf(row.FaceSpec)},
			InputTokens: row.InputTokens, OutputTokens: row.OutputTokens, Error: row.Error,
			StartedAt: timePtr(row.StartedAt), FinishedAt: timePtr(row.FinishedAt),
		})
	}
	return out, nil
}
