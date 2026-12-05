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
	"github.com/rudra016/humbug/apps/api/internal/store"
	"github.com/rudra016/humbug/packages/core/converse"
)

// Default caller models per family. Gemini has none: name one.
var defaultCallerModel = map[string]string{
	"anthropic": "claude-opus-5-5",
	"openai":    "gpt-4.1-mini",
}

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
	var caller callerJSON
	_ = json.Unmarshal(r.Caller, &caller)
	return roundJSON{
		ID: r.ID.String(), Label: r.Label, Status: r.Status, Repeats: r.Repeats, MaxTurns: r.MaxTurns,
		Caller: caller, Counts: c, Total: total, CreatedAt: r.CreatedAt.Time,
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
	Label    string     `json:"label"`
	Repeats  *int32     `json:"repeats"`
	MaxTurns *int32     `json:"max_turns"`
	Caller   callerJSON `json:"caller"`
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
	switch {
	case !slices.Contains(providers, caller.Family):
		fields["caller"] = "family must be anthropic, openai or gemini"
	case caller.Model == "" && defaultCallerModel[caller.Family] == "":
		fields["caller"] = "name a " + caller.Family + " model"
	default:
		if caller.Model == "" {
			caller.Model = defaultCallerModel[caller.Family]
		}
		_, err := s.q.GetProviderKey(r.Context(), store.GetProviderKeyParams{WorkspaceID: p.WorkspaceID, Provider: caller.Family})
		if errors.Is(err, pgx.ErrNoRows) {
			fields["caller"] = "this workspace has no " + caller.Family + " key: add one in settings"
		} else if err != nil {
			writeError(w, http.StatusInternalServerError, "could not check provider keys")
			return
		}
	}
	if len(fields) > 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid round", "fields": fields})
		return
	}

	errNoPersonas := errors.New("no enabled personas")
	var out roundJSON
	err := s.inTxTx(r.Context(), func(q *store.Queries, tx pgx.Tx) error {
		if req.Label == "" {
			n, err := q.CountRounds(r.Context(), project.ID)
			if err != nil {
				return err
			}
			req.Label = fmt.Sprintf("Round %d", n+1)
		}
		callerRaw, _ := json.Marshal(caller)
		round, err := q.CreateRound(r.Context(), store.CreateRoundParams{
			ProjectID: project.ID, Label: req.Label, Repeats: repeats, MaxTurns: maxTurns,
			Caller: callerRaw, CreatedBy: &p.UserID,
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
		"scores": []any{},
	})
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
