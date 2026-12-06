package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rudra016/humbug/apps/api/internal/jobs"
	"github.com/rudra016/humbug/apps/api/internal/store"
)

// Issues are problems rounds found in the bot, tracked across rounds
// (plan.md section 7a, docs/api.md "Issues"). Triage writes them; people read,
// dismiss and reopen them here.

const maxDismissReason = 500

var issueStatuses = map[string]bool{"open": true, "fixed": true, "dismissed": true}

type trackedIssueJSON struct {
	ID              string           `json:"id"`
	Title           string           `json:"title"`
	Summary         string           `json:"summary"`
	Severity        string           `json:"severity"`
	Cause           string           `json:"cause"`
	Status          string           `json:"status"`
	DismissedReason *string          `json:"dismissed_reason"`
	FirstRoundID    *string          `json:"first_round_id"`
	LastRoundID     *string          `json:"last_round_id"`
	LastRoundLabel  *string          `json:"last_round_label"`
	FixedRoundID    *string          `json:"fixed_round_id"`
	Personas        []runPersonaJSON `json:"personas"`
	EvidenceCount   int32            `json:"evidence_count"`
	Model           string           `json:"model"`
	PromptVersion   string           `json:"prompt_version"`
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at"`
	// Only on GET /rounds/{id}/issues: found (the round holds evidence) or
	// fixed (the round confirmed the fix).
	InRound string `json:"in_round,omitempty"`
}

type trackedEvidenceJSON struct {
	ID          string         `json:"id"`
	RoundID     string         `json:"round_id"`
	RoundLabel  string         `json:"round_label"`
	RunID       *string        `json:"run_id"`
	RepeatIndex *int32         `json:"repeat_index"`
	Persona     runPersonaJSON `json:"persona"`
	Turn        *int32         `json:"turn"`
	Quote       string         `json:"quote"`
	Note        string         `json:"note"`
	Validator   *string        `json:"validator"`
}

func toIssueJSON(i store.Issue, evidence int32, personas []byte, lastLabel *string) trackedIssueJSON {
	var ps []runPersonaJSON
	_ = json.Unmarshal(personas, &ps)
	if ps == nil {
		ps = []runPersonaJSON{}
	}
	return trackedIssueJSON{
		ID: i.ID.String(), Title: i.Title, Summary: i.Summary, Severity: i.Severity, Cause: i.Cause,
		Status: i.Status, DismissedReason: i.DismissedReason,
		FirstRoundID: uuidString(i.FirstRoundID), LastRoundID: uuidString(i.LastRoundID),
		LastRoundLabel: lastLabel, FixedRoundID: uuidString(i.FixedRoundID),
		Personas: ps, EvidenceCount: evidence, Model: i.Model, PromptVersion: i.PromptVersion,
		CreatedAt: i.CreatedAt.Time, UpdatedAt: i.UpdatedAt.Time,
	}
}

// GET /projects/{slug}/issues?status=open|fixed|dismissed
func (s *server) listIssues(w http.ResponseWriter, r *http.Request) {
	project, _, ok := s.loadProject(w, r, false)
	if !ok {
		return
	}
	var status *string
	if v := r.URL.Query().Get("status"); v != "" {
		if !issueStatuses[v] {
			writeError(w, http.StatusBadRequest, "status must be open, fixed or dismissed")
			return
		}
		status = &v
	}
	rows, err := s.q.ListIssues(r.Context(), store.ListIssuesParams{ProjectID: project.ID, Status: status})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list issues")
		return
	}
	out := make([]trackedIssueJSON, 0, len(rows))
	for _, row := range rows {
		out = append(out, toIssueJSON(row.Issue, row.EvidenceCount, row.Personas, row.LastRoundLabel))
	}
	writeJSON(w, http.StatusOK, map[string]any{"issues": out})
}

// GET /projects/{slug}/issues/{id}: the issue and its evidence.
func (s *server) getIssue(w http.ResponseWriter, r *http.Request) {
	project, _, ok := s.loadProject(w, r, false)
	if !ok {
		return
	}
	s.writeIssue(w, r, project.ID, http.StatusOK)
}

type dismissIssueRequest struct {
	Reason string `json:"reason"`
}

// POST /projects/{slug}/issues/{id}/dismiss {reason}
func (s *server) dismissIssue(w http.ResponseWriter, r *http.Request) {
	project, p, ok := s.loadProject(w, r, true)
	if !ok {
		return
	}
	id, ok := issueID(w, r)
	if !ok {
		return
	}
	var req dismissIssueRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 8<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	reason := strings.TrimSpace(req.Reason)
	switch {
	case reason == "":
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid dismissal", "fields": map[string]string{"reason": "Say why, for example 'test artifact' or 'intended behaviour'."}})
		return
	case utf8.RuneCountInString(reason) > maxDismissReason:
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid dismissal", "fields": map[string]string{"reason": "Keep it under 500 characters."}})
		return
	}
	user := p.UserID
	n, err := s.q.DismissIssue(r.Context(), store.DismissIssueParams{ProjectID: project.ID, ID: id, DismissedReason: &reason, StatusBy: &user})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not dismiss the issue")
		return
	}
	if n == 0 {
		writeError(w, http.StatusNotFound, "issue not found")
		return
	}
	s.writeIssue(w, r, project.ID, http.StatusOK)
}

// POST /projects/{slug}/issues/{id}/reopen: back to open from fixed or dismissed.
func (s *server) reopenIssue(w http.ResponseWriter, r *http.Request) {
	project, p, ok := s.loadProject(w, r, true)
	if !ok {
		return
	}
	id, ok := issueID(w, r)
	if !ok {
		return
	}
	user := p.UserID
	n, err := s.q.ReopenIssue(r.Context(), store.ReopenIssueParams{ProjectID: project.ID, ID: id, StatusBy: &user})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not reopen the issue")
		return
	}
	if n == 0 {
		writeError(w, http.StatusNotFound, "issue not found")
		return
	}
	s.writeIssue(w, r, project.ID, http.StatusOK)
}

// GET /projects/{slug}/rounds/{id}/issues: what this round found or confirmed fixed.
func (s *server) listRoundIssues(w http.ResponseWriter, r *http.Request) {
	project, _, ok := s.loadProject(w, r, false)
	if !ok {
		return
	}
	round, ok := s.roundOr404(w, r, project.ID)
	if !ok {
		return
	}
	var roundID pgtype.UUID
	_ = roundID.Scan(round.ID)
	rows, err := s.q.ListRoundIssues(r.Context(), store.ListRoundIssuesParams{ProjectID: project.ID, RoundID: roundID})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list the round's issues")
		return
	}
	out := make([]trackedIssueJSON, 0, len(rows))
	for _, row := range rows {
		j := toIssueJSON(row.Issue, row.EvidenceCount, row.Personas, row.LastRoundLabel)
		j.InRound = "found"
		if row.FixedHere {
			j.InRound = "fixed"
		}
		out = append(out, j)
	}
	t, err := s.q.GetRoundTriage(r.Context(), roundID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load the round's triage")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"issues": out, "triage": triageState(t)})
}

// triageJSON says where a round's triage is: waiting (still running or
// scoring), pending (queued or running), done, or failed with the error.
type triageJSON struct {
	Status    string  `json:"status"`
	Error     *string `json:"error"`
	TriagedAt *string `json:"triaged_at"`
}

func triageState(t store.GetRoundTriageRow) triageJSON {
	out := triageJSON{Status: "pending"}
	switch {
	case t.Status != "done":
		out.Status = "waiting"
	case t.TriagedAt.Valid:
		out.Status = "done"
		at := t.TriagedAt.Time.UTC().Format(time.RFC3339)
		out.TriagedAt = &at
	case t.TriageError != nil:
		out.Status = "failed"
		out.Error = t.TriageError
	}
	return out
}

// triageRound queues triage again for a done round: its issues are rebuilt
// from the current scores (owners and admins; it costs one model call).
func (s *server) triageRound(w http.ResponseWriter, r *http.Request) {
	project, p, ok := s.loadProject(w, r, true)
	if !ok {
		return
	}
	if !canManageKeys(p) {
		writeError(w, http.StatusForbidden, "only workspace owners and admins can triage a round again")
		return
	}
	round, ok := s.roundOr404(w, r, project.ID)
	if !ok {
		return
	}
	if round.Status != "done" {
		writeError(w, http.StatusConflict, "only done rounds can be triaged")
		return
	}
	var id pgtype.UUID
	_ = id.Scan(round.ID)
	err := s.inTxTx(r.Context(), func(q *store.Queries, tx pgx.Tx) error {
		if err := q.ResetRoundTriage(r.Context(), id); err != nil {
			return err
		}
		return jobs.EnqueueTriage(r.Context(), tx, s.jobs, id, s.jobQueue)
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not queue triage")
		return
	}
	t, err := s.q.GetRoundTriage(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load the round's triage")
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"triage": triageState(t)})
}

// writeIssue writes {id}'s issue with its evidence, or a 404.
func (s *server) writeIssue(w http.ResponseWriter, r *http.Request, projectID pgtype.UUID, status int) {
	id, ok := issueID(w, r)
	if !ok {
		return
	}
	row, err := s.q.GetIssue(r.Context(), store.GetIssueParams{ProjectID: projectID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "issue not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load the issue")
		return
	}
	ev, err := s.q.ListIssueEvidence(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load the issue's evidence")
		return
	}
	evidence := make([]trackedEvidenceJSON, 0, len(ev))
	for _, e := range ev {
		evidence = append(evidence, trackedEvidenceJSON{
			ID: e.ID.String(), RoundID: e.RoundID.String(), RoundLabel: e.RoundLabel,
			RunID: uuidString(e.RunID), RepeatIndex: e.RepeatIndex,
			Persona: runPersonaJSON{ID: e.PersonaID.String(), Archetype: e.Archetype, Name: e.PersonaName, Face: faceOf(e.FaceSpec)},
			Turn:    e.Turn, Quote: e.Quote, Note: e.Note, Validator: e.Validator,
		})
	}
	writeJSON(w, status, map[string]any{
		"issue":    toIssueJSON(row.Issue, row.EvidenceCount, row.Personas, row.LastRoundLabel),
		"evidence": evidence,
	})
}

func issueID(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if err := id.Scan(chi.URLParam(r, "issue")); err != nil {
		writeError(w, http.StatusNotFound, "issue not found")
		return id, false
	}
	return id, true
}
