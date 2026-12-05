package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rudra016/humbug/apps/api/internal/jobs"
	"github.com/rudra016/humbug/apps/api/internal/store"
)

// Round report (docs/api.md, Scores): one PersonaReport per persona.

type issueJSON struct {
	RunID       *string `json:"run_id"`
	RepeatIndex *int32  `json:"repeat_index"`
	Validator   string  `json:"validator"`
	Turn        *int    `json:"turn"`
	Quote       string  `json:"quote"`
	Note        string  `json:"note"`
	Severity    string  `json:"severity"`
}

type personaReportJSON struct {
	Persona       runPersonaJSON `json:"persona"`
	Runs          int            `json:"runs"`
	Done          int            `json:"done"`
	Scored        bool           `json:"scored"`
	Understanding *int32         `json:"understanding"`
	OnlyAsked     *string        `json:"only_asked"`
	SameActions   *string        `json:"same_actions"`
	PlainLanguage *string        `json:"plain_language"`
	Issues        []issueJSON    `json:"issues"`
}

type scoreErrorJSON struct {
	PersonaID string  `json:"persona_id"`
	RunID     *string `json:"run_id"`
	Validator string  `json:"validator"`
	Error     string  `json:"error"`
}

var severityOrder = map[string]int{"high": 0, "medium": 1, "low": 2}

// worse keeps FAIL over PASS.
func worse(cur *string, v *string) *string {
	if v == nil || (cur != nil && *cur == "FAIL") {
		return cur
	}
	return v
}

func uuidString(id pgtype.UUID) *string {
	if !id.Valid {
		return nil
	}
	s := id.String()
	return &s
}

// roundReport builds every persona's report, in persona order, and the
// validator errors.
func (s *server) roundReport(r *http.Request, roundID string) ([]personaReportJSON, []scoreErrorJSON, error) {
	var id pgtype.UUID
	_ = id.Scan(roundID)
	ctx := r.Context()
	sums, err := s.runSummaries(r, roundID)
	if err != nil {
		return nil, nil, err
	}
	scoring, err := s.q.ListRoundScoring(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	scores, err := s.q.ListRoundScores(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	errRows, err := s.q.ListRoundScoreErrors(ctx, id)
	if err != nil {
		return nil, nil, err
	}

	var order []string
	reports := map[string]*personaReportJSON{}
	runOf := map[string]map[int32]string{} // persona -> repeat -> run id
	for _, sum := range sums {
		p := reports[sum.Persona.ID]
		if p == nil {
			p = &personaReportJSON{Persona: sum.Persona, Issues: []issueJSON{}}
			reports[sum.Persona.ID] = p
			runOf[sum.Persona.ID] = map[int32]string{}
			order = append(order, sum.Persona.ID)
		}
		p.Runs++
		if sum.Status == "done" {
			p.Done++
		}
		runOf[sum.Persona.ID][sum.RepeatIndex] = sum.ID
	}
	for _, sc := range scoring {
		if p := reports[sc.PersonaID.String()]; p != nil {
			p.Scored = sc.ScoredAt.Valid
		}
	}

	for _, row := range scores {
		sc := row.Score
		p := reports[sc.PersonaID.String()]
		if p == nil {
			continue
		}
		switch sc.Validator {
		case "understanding":
			if sc.Value != nil && (p.Understanding == nil || *sc.Value < *p.Understanding) {
				p.Understanding = sc.Value
			}
		case "only_asked":
			p.OnlyAsked = worse(p.OnlyAsked, sc.Verdict)
		case "plain_language":
			p.PlainLanguage = worse(p.PlainLanguage, sc.Verdict)
		case "same_actions":
			p.SameActions = sc.Verdict
		}

		var ev struct {
			Findings []struct {
				Turn     *int   `json:"turn"`
				Run      int32  `json:"run"`
				Quote    string `json:"quote"`
				Note     string `json:"note"`
				Severity string `json:"severity"`
			} `json:"findings"`
		}
		_ = json.Unmarshal(sc.Evidence, &ev)
		for _, f := range ev.Findings {
			is := issueJSON{Validator: sc.Validator, Turn: f.Turn, Quote: f.Quote, Note: f.Note, Severity: f.Severity,
				RunID: uuidString(sc.RunID), RepeatIndex: row.RepeatIndex}
			if is.RunID == nil && f.Run > 0 { // same_actions: the finding names its run
				if runID, ok := runOf[sc.PersonaID.String()][f.Run]; ok {
					rep := f.Run
					is.RunID, is.RepeatIndex = &runID, &rep
				}
			}
			p.Issues = append(p.Issues, is)
		}
	}

	out := make([]personaReportJSON, 0, len(order))
	for _, pid := range order {
		p := reports[pid]
		sort.SliceStable(p.Issues, func(i, j int) bool {
			a, b := p.Issues[i], p.Issues[j]
			if severityOrder[a.Severity] != severityOrder[b.Severity] {
				return severityOrder[a.Severity] < severityOrder[b.Severity]
			}
			if ra, rb := repeatKey(a.RepeatIndex), repeatKey(b.RepeatIndex); ra != rb {
				return ra < rb
			}
			return turnKey(a.Turn) < turnKey(b.Turn)
		})
		out = append(out, *p)
	}

	errs := make([]scoreErrorJSON, 0, len(errRows))
	for _, e := range errRows {
		errs = append(errs, scoreErrorJSON{PersonaID: e.PersonaID.String(), RunID: uuidString(e.RunID), Validator: e.Validator, Error: e.Error})
	}
	return out, errs, nil
}

func repeatKey(r *int32) int32 {
	if r == nil {
		return 1 << 30
	}
	return *r
}

func turnKey(t *int) int {
	if t == nil {
		return 1 << 30
	}
	return *t
}

func (s *server) getReport(w http.ResponseWriter, r *http.Request) {
	project, _, ok := s.loadProject(w, r, false)
	if !ok {
		return
	}
	round, ok := s.roundOr404(w, r, project.ID)
	if !ok {
		return
	}
	personas, errs, err := s.roundReport(r, round.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not build the report")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"round": round, "personas": personas, "errors": errs})
}

// rescoreRound deletes a done round's scores and scores every persona again
// with the round's validator.
func (s *server) rescoreRound(w http.ResponseWriter, r *http.Request) {
	project, p, ok := s.loadProject(w, r, true)
	if !ok {
		return
	}
	if !canManageKeys(p) {
		writeError(w, http.StatusForbidden, "only workspace owners and admins can rescore a round")
		return
	}
	round, ok := s.roundOr404(w, r, project.ID)
	if !ok {
		return
	}
	var id pgtype.UUID
	_ = id.Scan(round.ID)
	errNotDone := errors.New("not done")
	err := s.inTxTx(r.Context(), func(q *store.Queries, tx pgx.Tx) error {
		n, err := q.StartRescore(r.Context(), id)
		if err != nil {
			return err
		}
		if n == 0 {
			return errNotDone
		}
		for _, step := range []func() error{
			func() error { return q.DeleteRoundScores(r.Context(), id) },
			func() error { return q.DeleteRoundScoreErrors(r.Context(), id) },
			func() error { return q.ResetRoundScoring(r.Context(), id) },
			func() error { return jobs.EnqueueScoring(r.Context(), tx, s.jobs, id, s.jobQueue) },
		} {
			if err := step(); err != nil {
				return err
			}
		}
		return nil
	})
	if errors.Is(err, errNotDone) {
		writeError(w, http.StatusConflict, "only done rounds with a validator can be rescored")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not rescore the round")
		return
	}
	if round, ok = s.roundOr404(w, r, project.ID); ok {
		writeJSON(w, http.StatusOK, round)
	}
}
