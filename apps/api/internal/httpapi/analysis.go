package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/rudra016/humbug/apps/api/internal/jobs"
	"github.com/rudra016/humbug/apps/api/internal/keys"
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
	errNoAnalysisKey  = errors.New("add a provider key in settings so the bot can be analyzed")
	errAnalysisActive = errors.New("an analysis is already running")
)

// queueAnalysis creates the next analysis of project and its job, in one tx.
func (s *server) queueAnalysis(r *http.Request, project store.Project, userID *string) (store.ProjectAnalysis, error) {
	sources, _, err := keys.Sources(r.Context(), s.q, s.cfg, project.WorkspaceID)
	if err != nil {
		return store.ProjectAnalysis{}, err
	}
	var model callerJSON
	for _, f := range providers {
		if sources[f] != "" && !manualOnly[f] {
			model = callerJSON{Family: f, Model: defaultValidatorModel[f]}
			break
		}
	}
	if model.Family == "" {
		return store.ProjectAnalysis{}, errNoAnalysisKey
	}
	raw, _ := json.Marshal(model)
	var out store.ProjectAnalysis
	err = s.inTxTx(r.Context(), func(q *store.Queries, tx pgx.Tx) error {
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
func (s *server) analyzeAfterCreate(r *http.Request, project store.Project, userID *string) {
	if _, err := s.queueAnalysis(r, project, userID); err != nil && !errors.Is(err, errNoAnalysisKey) {
		slog.ErrorContext(r.Context(), "queue first analysis", "project", project.Slug, "err", err)
	}
}

func (s *server) startAnalysis(w http.ResponseWriter, r *http.Request) {
	project, p, ok := s.loadProject(w, r, true)
	if !ok {
		return
	}
	a, err := s.queueAnalysis(r, project, &p.UserID)
	switch {
	case errors.Is(err, errNoAnalysisKey):
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid analysis", "fields": map[string]string{"model": err.Error()}})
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
