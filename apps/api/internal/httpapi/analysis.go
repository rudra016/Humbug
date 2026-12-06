package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rudra016/humbug/apps/api/internal/jobs"
	"github.com/rudra016/humbug/apps/api/internal/keys"
	"github.com/rudra016/humbug/apps/api/internal/models"
	"github.com/rudra016/humbug/apps/api/internal/store"
)

// Project analysis (docs/api.md): an agent probes the bot and writes a profile.

type analysisJSON struct {
	ID           string          `json:"id"`
	Version      int32           `json:"version"`
	Status       string          `json:"status"`
	Model        json.RawMessage `json:"model"`
	Probes       json.RawMessage `json:"probes"`
	Profile      json.RawMessage `json:"profile"`
	Error        *string         `json:"error"`
	InputTokens  int32           `json:"input_tokens"`
	OutputTokens int32           `json:"output_tokens"`
	CreatedAt    time.Time       `json:"created_at"`
	StartedAt    *time.Time      `json:"started_at"`
	FinishedAt   *time.Time      `json:"finished_at"`
}

func toAnalysisJSON(a store.ProjectAnalysis) analysisJSON {
	profile := json.RawMessage(a.Profile)
	if len(profile) == 0 {
		profile = json.RawMessage("null")
	}
	return analysisJSON{
		ID: a.ID.String(), Version: a.Version, Status: a.Status, Model: a.Model, Probes: a.Probes, Profile: profile,
		Error: a.Error, InputTokens: a.InputTokens, OutputTokens: a.OutputTokens,
		CreatedAt: a.CreatedAt.Time, StartedAt: timePtr(a.StartedAt), FinishedAt: timePtr(a.FinishedAt),
	}
}

var (
	errAnalysisActive = errors.New("an analysis is already running")
)

// staleAnalysis is how long an analysis may stay queued or running before
// it's taken as stopped (its job takes at most 5 minutes once it starts).
const staleAnalysis = 15 * time.Minute

// failStaleAnalyses marks the project's stopped analyses failed, so they
// don't block the next one.
func failStaleAnalyses(ctx context.Context, q *store.Queries, projectID pgtype.UUID) error {
	n, err := q.FailStaleAnalyses(ctx, store.FailStaleAnalysesParams{
		ProjectID:   projectID,
		StaleBefore: pgtype.Timestamptz{Time: time.Now().Add(-staleAnalysis), Valid: true},
	})
	if n > 0 {
		slog.WarnContext(ctx, "stale analysis marked failed", "project_id", projectID.String(), "analyses", n)
	}
	return err
}

// modelProblem is why the analysis model can't be used (the fields.model
// message).
type modelProblem string

func (e modelProblem) Error() string { return string(e) }

// queueAnalysis creates the next analysis of project and its job, in one tx.
// The model is the one asked for when the plan offers it, else the plan's
// first analysis model with a key.
func (s *server) queueAnalysis(r *http.Request, project store.Project, userID *string, want *callerJSON) (store.ProjectAnalysis, error) {
	sources, allowance, err := keys.Sources(r.Context(), s.q, s.cfg, project.WorkspaceID)
	if err != nil {
		return store.ProjectAnalysis{}, err
	}
	var m models.Model
	if want != nil && strings.TrimSpace(want.Family) != "" {
		var problem string
		m, problem = s.cfg.Models.Find(allowance.Plan, models.Analysis, strings.TrimSpace(want.Family), strings.TrimSpace(want.Model))
		switch {
		case problem != "":
			return store.ProjectAnalysis{}, modelProblem(problem)
		case sources[m.Family] == "":
			return store.ProjectAnalysis{}, modelProblem(keys.Problem(s.cfg, m.Family, allowance))
		}
	} else {
		var ok bool
		if m, ok = s.cfg.Models.Pick(allowance.Plan, models.Analysis, hasKey(sources), nil); !ok {
			return store.ProjectAnalysis{}, modelProblem(noKeyProblem(s, allowance, models.Analysis))
		}
	}
	model := asCaller(m)
	raw, _ := json.Marshal(model)
	var out store.ProjectAnalysis
	err = s.inTxTx(r.Context(), func(q *store.Queries, tx pgx.Tx) error {
		if err := failStaleAnalyses(r.Context(), q, project.ID); err != nil {
			return err
		}
		a, err := q.CreateAnalysis(r.Context(), store.CreateAnalysisParams{ProjectID: project.ID, Model: raw, CreatedBy: userID})
		if errors.Is(err, pgx.ErrNoRows) {
			return errAnalysisActive
		}
		if err != nil {
			return err
		}
		args := jobs.AnalyzeArgs{AnalysisID: a.ID.String()}
		opts := args.InsertOpts()
		if s.jobQueue != "" {
			opts.Queue = s.jobQueue
		}
		if _, err := s.jobs.InsertTx(r.Context(), tx, args, &opts); err != nil {
			return err
		}
		out = a
		return nil
	})
	return out, err
}

// analyzeAfterCreate starts the first analysis of a new project, if it can.
// A bot that signs in is left for the owner: its secrets are saved after the
// project, and its login wants a passing Test connection first.
func (s *server) analyzeAfterCreate(r *http.Request, project store.Project, userID *string) {
	if signsIn(project.BotConfig) {
		return
	}
	var problem modelProblem
	if _, err := s.queueAnalysis(r, project, userID, nil); err != nil && !errors.As(err, &problem) {
		slog.ErrorContext(r.Context(), "queue first analysis", "project", project.Slug, "err", err)
	}
}

func (s *server) startAnalysis(w http.ResponseWriter, r *http.Request) {
	project, p, ok := s.loadProject(w, r, true)
	if !ok {
		return
	}
	// The body is optional: {model?: {family, model?}}.
	var req struct {
		Model *callerJSON `json:"model"`
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, 4<<10))
	if err != nil {
		writeError(w, http.StatusBadRequest, "could not read the body")
		return
	}
	if len(bytes.TrimSpace(raw)) > 0 {
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if dec.Decode(&req) != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}
	}
	missing, err := s.missingSecretsProblem(r.Context(), project)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not start the analysis")
		return
	}
	if missing != "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid analysis", "fields": map[string]string{"bot_config": missing}})
		return
	}
	a, err := s.queueAnalysis(r, project, &p.UserID, req.Model)
	var problem modelProblem
	switch {
	case errors.As(err, &problem):
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid analysis", "fields": map[string]string{"model": string(problem)}})
	case errors.Is(err, errAnalysisActive):
		writeError(w, http.StatusConflict, err.Error())
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not start the analysis")
	default:
		writeJSON(w, http.StatusAccepted, toAnalysisJSON(a))
	}
}

func (s *server) getAnalysis(w http.ResponseWriter, r *http.Request) {
	project, _, ok := s.loadProject(w, r, false)
	if !ok {
		return
	}
	if err := failStaleAnalyses(r.Context(), s.q, project.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "could not load the analysis")
		return
	}
	a, err := s.q.GetLatestAnalysis(r.Context(), project.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "this project hasn't been analyzed yet")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load the analysis")
		return
	}
	writeJSON(w, http.StatusOK, toAnalysisJSON(a))
}
