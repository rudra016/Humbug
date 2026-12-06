package httpapi

import (
	"errors"
	"net/http"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rudra016/humbug/apps/api/internal/recheck"
	"github.com/rudra016/humbug/apps/api/internal/store"
)

// Comparing two rounds of a project (plan.md section 7a): usually a recheck
// (after) and the round it rechecks (before).

type compareRoundJSON struct {
	ID                string  `json:"id"`
	Label             string  `json:"label"`
	Status            string  `json:"status"`
	BaselinePersonaID *string `json:"baseline_persona_id"`
}

// compareIssueJSON is an issue with what happened to it between the rounds:
//   - fixed: the after round confirmed it fixed (the fixed rule);
//   - still_there: both rounds hold evidence for it;
//   - new: only the after round does;
//   - not_confirmed: a persona that showed it ran again without it, but the
//     issue isn't fixed (the baseline failed, a run didn't finish, or triage
//     hasn't run yet);
//   - not_rechecked: none of the personas that showed it ran again.
type compareIssueJSON struct {
	trackedIssueJSON
	Change      string `json:"change"`
	BeforeCount int32  `json:"before_count"`
	AfterCount  int32  `json:"after_count"`
	// Runs counts the runs of the personas that showed the issue before and
	// ran again (hb-103); Note says what they show in words. Both are absent
	// when none of those personas ran again.
	Runs *recheck.Stats `json:"runs,omitempty"`
	Note string         `json:"note,omitempty"`
}

// compareSideJSON is one persona's runs in one round.
type compareSideJSON struct {
	Runs     int     `json:"runs"`
	Passed   int     `json:"passed"`
	Failed   int     `json:"failed"`
	Result   *string `json:"result"`   // pass, fail or mixed; null until scored
	Resolved *string `json:"resolved"` // the worst run's
	Findings int     `json:"findings"`
}

type comparePersonaJSON struct {
	Persona  runPersonaJSON   `json:"persona"`
	Baseline bool             `json:"baseline"`
	Before   *compareSideJSON `json:"before"`
	After    *compareSideJSON `json:"after"`
}

// compareRounds is GET /rounds/{id}/compare?with={before}: {id} is the after
// round; without with, the round it rechecks.
func (s *server) compareRounds(w http.ResponseWriter, r *http.Request) {
	project, _, ok := s.loadProject(w, r, false)
	if !ok {
		return
	}
	after, ok := s.roundOr404(w, r, project.ID)
	if !ok {
		return
	}
	withID := r.URL.Query().Get("with")
	if withID == "" && after.RecheckOf != nil {
		withID = *after.RecheckOf
	}
	if withID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "nothing to compare with", "fields": map[string]string{"with": "give the round to compare with; this round isn't a recheck"}})
		return
	}
	var beforeID, afterID pgtype.UUID
	_ = afterID.Scan(after.ID)
	if beforeID.Scan(withID) != nil || beforeID == afterID {
		writeError(w, http.StatusNotFound, "round to compare with not found")
		return
	}
	row, err := s.q.GetRound(r.Context(), store.GetRoundParams{ProjectID: project.ID, ID: beforeID})
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "round to compare with not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load the round")
		return
	}
	before := roundFromGet(row)

	beforeReports, _, err := s.roundReport(r, before.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not build the comparison")
		return
	}
	afterReports, _, err := s.roundReport(r, after.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not build the comparison")
		return
	}
	rows, err := s.q.ListCompareIssues(r.Context(), store.ListCompareIssuesParams{ProjectID: project.ID, BeforeID: beforeID, AfterID: afterID})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list the issues")
		return
	}

	statRows, err := s.q.RecheckIssueStats(r.Context(), store.RecheckIssueStatsParams{RoundID: afterID, SourceRoundID: beforeID})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not count the runs")
		return
	}
	stats := map[pgtype.UUID]recheck.Stats{}
	for _, row := range statRows {
		stats[row.ID] = recheck.FromRow(row)
	}
	ranAfter := map[string]bool{}
	baselinePassed := false
	for i, rp := range afterReports {
		ranAfter[rp.Persona.ID] = true
		if after.BaselinePersonaID != nil && *after.BaselinePersonaID == rp.Persona.ID {
			side := compareSide(&afterReports[i])
			baselinePassed = side.Result != nil && *side.Result == "pass"
		}
	}
	issues := make([]compareIssueJSON, 0, len(rows))
	summary := map[string]int{"fixed": 0, "still_there": 0, "new": 0, "not_confirmed": 0, "not_rechecked": 0}
	for _, row := range rows {
		c := compareIssueJSON{
			trackedIssueJSON: toIssueJSON(row.Issue, row.EvidenceCount, row.Personas, row.LastRoundLabel),
			BeforeCount:      row.BeforeCount, AfterCount: row.AfterCount,
		}
		c.Change = issueChange(row, afterID, ranAfter)
		if st, ok := stats[row.Issue.ID]; ok && c.Change != "not_rechecked" {
			c.Runs = &st
			c.Note = st.Note(c.Change, baselinePassed)
		}
		summary[c.Change]++
		issues = append(issues, c)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"before":   compareRound(before),
		"after":    compareRound(after),
		"issues":   issues,
		"personas": comparePersonas(beforeReports, afterReports, after.BaselinePersonaID),
		"summary":  summary,
	})
}

func compareRound(r roundJSON) compareRoundJSON {
	return compareRoundJSON{ID: r.ID, Label: r.Label, Status: r.Status, BaselinePersonaID: r.BaselinePersonaID}
}

func issueChange(row store.ListCompareIssuesRow, afterID pgtype.UUID, ranAfter map[string]bool) string {
	switch {
	case row.Issue.Status == "fixed" && row.Issue.FixedRoundID == afterID:
		return "fixed"
	case row.AfterCount > 0 && row.BeforeCount > 0:
		return "still_there"
	case row.AfterCount > 0:
		return "new"
	}
	if slices.ContainsFunc(row.BeforePersonas, func(id pgtype.UUID) bool { return ranAfter[id.String()] }) {
		return "not_confirmed"
	}
	return "not_rechecked"
}

// comparePersonas lists the after round's personas (the baseline last), then
// those only the before round ran.
func comparePersonas(before, after []personaReportJSON, baseline *string) []comparePersonaJSON {
	byID := map[string]*personaReportJSON{}
	for i := range before {
		byID[before[i].Persona.ID] = &before[i]
	}
	var out, base []comparePersonaJSON
	seen := map[string]bool{}
	for i := range after {
		a := &after[i]
		seen[a.Persona.ID] = true
		c := comparePersonaJSON{Persona: a.Persona, After: compareSide(a)}
		if b := byID[a.Persona.ID]; b != nil {
			c.Before = compareSide(b)
		}
		if baseline != nil && *baseline == a.Persona.ID {
			c.Baseline = true
			base = append(base, c)
			continue
		}
		out = append(out, c)
	}
	out = append(out, base...)
	for i := range before {
		if !seen[before[i].Persona.ID] {
			out = append(out, comparePersonaJSON{Persona: before[i].Persona, Before: compareSide(&before[i])})
		}
	}
	return out
}

func compareSide(rp *personaReportJSON) *compareSideJSON {
	side := &compareSideJSON{Runs: rp.Runs, Resolved: rp.Resolved, Findings: len(rp.Issues)}
	for _, rr := range rp.RunResults {
		switch {
		case rr.Result == nil:
		case *rr.Result == "pass":
			side.Passed++
		default:
			side.Failed++
		}
	}
	var res string
	switch {
	case side.Passed > 0 && side.Failed > 0:
		res = "mixed"
	case side.Failed > 0:
		res = "fail"
	case side.Passed > 0:
		res = "pass"
	}
	if res != "" {
		side.Result = &res
	}
	return side
}
