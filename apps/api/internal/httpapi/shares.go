package httpapi

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rudra016/humbug/apps/api/internal/store"
)

// Read-only links to a round's report (plan.md 8, hb-134). Members turn a
// round's link on and off; anyone with the link reads the report and the
// transcripts through /public/reports/{token}, without signing in. The public
// payload leaves out everything about the bot's set-up (URL, config,
// secrets), the workspace, costs and raw error text, which can name the
// bot's URL.

// shareJSON is a round's link: the web's path for it.
type shareJSON struct {
	Token     string    `json:"token"`
	Path      string    `json:"path"`
	CreatedAt time.Time `json:"created_at"`
}

func toShareJSON(s store.RoundShare) *shareJSON {
	return &shareJSON{Token: s.Token, Path: "/r/" + s.Token, CreatedAt: s.CreatedAt.Time}
}

// newShareToken is 128 random bits, URL-safe.
func newShareToken() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// roundShare is the round's link, or nil when it isn't shared.
func (s *server) roundShare(r *http.Request, roundID string) (*shareJSON, error) {
	var id pgtype.UUID
	_ = id.Scan(roundID)
	sh, err := s.q.GetRoundShare(r.Context(), id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return toShareJSON(sh), nil
}

// shareRound turns a round's link on: 201 with the new link, or 200 with
// the one it already has.
func (s *server) shareRound(w http.ResponseWriter, r *http.Request) {
	project, p, ok := s.loadProject(w, r, true)
	if !ok {
		return
	}
	round, ok := s.roundOr404(w, r, project.ID)
	if !ok {
		return
	}
	var id pgtype.UUID
	_ = id.Scan(round.ID)
	var by *string
	if p.UserID != "" {
		by = &p.UserID
	}
	token := newShareToken()
	sh, err := s.q.CreateRoundShare(r.Context(), store.CreateRoundShareParams{RoundID: id, Token: token, CreatedBy: by})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not share the round")
		return
	}
	status := http.StatusOK
	if sh.Token == token {
		status = http.StatusCreated
	}
	writeJSON(w, status, toShareJSON(sh))
}

// unshareRound turns a round's link off; the old link then gives 404.
func (s *server) unshareRound(w http.ResponseWriter, r *http.Request) {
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
	if err := s.q.DeleteRoundShare(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, "could not stop sharing the round")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// sharedRound loads the round behind the URL's token, or writes 404.
func (s *server) sharedRound(w http.ResponseWriter, r *http.Request) (store.GetSharedRoundRow, roundJSON, bool) {
	sh, err := s.q.GetSharedRound(r.Context(), chi.URLParam(r, "token"))
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "this link isn't shared, or was turned off")
		return sh, roundJSON{}, false
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load the report")
		return sh, roundJSON{}, false
	}
	row, err := s.q.GetRound(r.Context(), store.GetRoundParams{ProjectID: sh.ProjectID, ID: sh.RoundID})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load the report")
		return sh, roundJSON{}, false
	}
	round := roundFromGet(row)
	round.RecheckOf = nil // a round the reader can't open
	return sh, round, true
}

// publicRunError replaces a run's error, which can name the bot's URL.
func publicRunError(e *string) *string {
	if e == nil {
		return nil
	}
	msg := "This conversation didn't finish."
	return &msg
}

// getPublicReport is a shared round's report and its runs, for anyone with
// the link.
func (s *server) getPublicReport(w http.ResponseWriter, r *http.Request) {
	sh, round, ok := s.sharedRound(w, r)
	if !ok {
		return
	}
	personas, _, err := s.roundReport(r, round.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not build the report")
		return
	}
	runs, err := s.runSummaries(r, round.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load runs")
		return
	}
	for i := range runs {
		runs[i].Error = publicRunError(runs[i].Error)
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{
		"project":   map[string]string{"name": sh.ProjectName},
		"round":     round,
		"personas":  personas,
		"runs":      runs,
		"shared_at": sh.SharedAt.Time,
	})
}

// publicRunJSON is runJSON without tokens and cost.
type publicRunJSON struct {
	ID          string          `json:"id"`
	Persona     runPersonaJSON  `json:"persona"`
	RepeatIndex int32           `json:"repeat_index"`
	Status      string          `json:"status"`
	Transcript  json.RawMessage `json:"transcript"`
	Error       *string         `json:"error"`
	StartedAt   *time.Time      `json:"started_at"`
	FinishedAt  *time.Time      `json:"finished_at"`
}

// getPublicRun is one run of a shared round: its transcript and scores.
func (s *server) getPublicRun(w http.ResponseWriter, r *http.Request) {
	sh, _, ok := s.sharedRound(w, r)
	if !ok {
		return
	}
	row, ok := s.runOr404(w, r, sh.ProjectID)
	if !ok {
		return
	}
	run := row.Run
	if run.RoundID != sh.RoundID {
		writeError(w, http.StatusNotFound, "run not found")
		return
	}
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
	sum := summaryFromRun(row)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{
		"run": publicRunJSON{
			ID: sum.ID, Persona: sum.Persona, RepeatIndex: sum.RepeatIndex, Status: sum.Status, Transcript: transcript,
			Error: publicRunError(sum.Error), StartedAt: sum.StartedAt, FinishedAt: sum.FinishedAt,
		},
		"scores": scores,
	})
}
