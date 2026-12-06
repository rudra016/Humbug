package httpapi

import (
	"context"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rudra016/humbug/apps/api/internal/store"
)

func TestCompareRounds(t *testing.T) {
	e, admin, slug := roundsEnv(t)
	ctx := context.Background()
	base := "/projects/" + slug

	// Source round: A fails, B and C pass.
	_, src := e.do(admin, "POST", base+"/rounds", map[string]any{"caller": map[string]any{"family": "openai"}, "repeats": 1})
	srcID := src["id"].(string)
	_, detail := e.do(admin, "GET", base+"/rounds/"+srcID, nil)
	srcRuns := detail["runs"].([]any)
	run := func(runs []any, i int) map[string]any { return runs[i].(map[string]any) }
	pA, pB, pC := personaOf(run(srcRuns, 0)), personaOf(run(srcRuns, 1)), personaOf(run(srcRuns, 2))
	finish := func(roundID string, runs []any, verdicts map[string]string) {
		e.exec(t, `UPDATE runs SET status = 'done' WHERE round_id = $1`, roundID)
		e.exec(t, `UPDATE rounds SET status = 'done' WHERE id = $1`, roundID)
		for i := range runs {
			r := run(runs, i)
			e.exec(t, `INSERT INTO scores (round_id, persona_id, run_id, validator, verdict, reason, evidence, model, prompt_version)
				VALUES ($1, $2, $3, 'resolved', $4, 'r', '{"findings":[]}', 'm', 'resolved@2')`, roundID, personaOf(r), r["id"], verdicts[personaOf(r)])
		}
	}
	finish(srcID, srcRuns, map[string]string{pA: "UNRESOLVED", pB: "RESOLVED", pC: "RESOLVED"})

	var projectID pgtype.UUID
	if err := e.s.pool.QueryRow(ctx, `SELECT project_id FROM rounds WHERE id = $1`, srcID).Scan(&projectID); err != nil {
		t.Fatal(err)
	}
	uuid := func(s string) pgtype.UUID {
		var u pgtype.UUID
		_ = u.Scan(s)
		return u
	}
	issue := func(title string) pgtype.UUID {
		id, err := e.s.q.InsertIssue(ctx, store.InsertIssueParams{ProjectID: projectID, Title: title, Summary: ".", Severity: "high", Cause: "prompt",
			FirstRoundID: uuid(srcID), Model: "m", PromptVersion: "triage@1"})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	evidence := func(issue pgtype.UUID, roundID string, r map[string]any) {
		if err := e.s.q.InsertIssueEvidence(ctx, store.InsertIssueEvidenceParams{IssueID: issue, RoundID: uuid(roundID), RunID: uuid(r["id"].(string)),
			PersonaID: uuid(personaOf(r)), Quote: "q", Note: "n"}); err != nil {
			t.Fatal(err)
		}
	}
	fixed, still, fresh, unconfirmed, unrechecked := issue("Fixed one"), issue("Still there"), issue("New one"), issue("Baseline saw it"), issue("Only C saw it")
	evidence(fixed, srcID, run(srcRuns, 0))
	evidence(still, srcID, run(srcRuns, 0))
	evidence(unconfirmed, srcID, run(srcRuns, 1))
	evidence(unrechecked, srcID, run(srcRuns, 2))

	// The recheck runs A with one of B and C as the baseline; the test calls
	// that one B.
	code, rc := e.do(admin, "POST", base+"/rounds/"+srcID+"/recheck", map[string]any{"persona_ids": []string{pA}})
	if code != http.StatusCreated {
		t.Fatalf("recheck: %d %v", code, rc)
	}
	rcID, baseline := rc["id"].(string), rc["baseline_persona_id"].(string)
	if baseline == pC { // keep the fixture's roles: B is the baseline, C isn't rerun
		pB, pC = pC, pB
		unconfirmed, unrechecked = unrechecked, unconfirmed
	}
	_, detail = e.do(admin, "GET", base+"/rounds/"+rcID, nil)
	rcRuns := detail["runs"].([]any)
	finish(rcID, rcRuns, map[string]string{pA: "RESOLVED", pB: "RESOLVED"})
	for i := range rcRuns {
		if personaOf(run(rcRuns, i)) == pA {
			evidence(still, rcID, run(rcRuns, i))
			evidence(fresh, rcID, run(rcRuns, i))
		}
	}
	e.exec(t, `UPDATE issues SET status = 'fixed', fixed_round_id = $2 WHERE id = $1`, fixed, rcID)

	code, cmp := e.do(admin, "GET", base+"/rounds/"+rcID+"/compare", nil)
	if code != http.StatusOK {
		t.Fatalf("compare: %d %v", code, cmp)
	}
	if cmp["before"].(map[string]any)["id"] != srcID || cmp["after"].(map[string]any)["baseline_persona_id"] != pB {
		t.Errorf("rounds = %v / %v", cmp["before"], cmp["after"])
	}
	changes := map[string]string{}
	byID := map[string]map[string]any{}
	for _, raw := range cmp["issues"].([]any) {
		is := raw.(map[string]any)
		changes[is["id"].(string)] = is["change"].(string)
		byID[is["id"].(string)] = is
	}
	// Run counts and a note for issues a rerun persona showed (hb-103); none
	// for the baseline's or a persona that didn't run again.
	if is := byID[still.String()]; is["note"] != "Seen in 1 of 1 runs before, 1 of 1 now." ||
		is["runs"].(map[string]any)["after_hits"] != float64(1) || is["runs"].(map[string]any)["luck"] != nil {
		t.Errorf("still there: %v / %v", is["runs"], is["note"])
	}
	if is := byID[fixed.String()]; is["runs"] == nil || is["note"] == "" {
		t.Errorf("fixed: %v / %v", is["runs"], is["note"])
	}
	for _, id := range []pgtype.UUID{unconfirmed, unrechecked} {
		if is := byID[id.String()]; is["runs"] != nil || is["note"] != nil {
			t.Errorf("issue %s: runs %v, note %v", id, is["runs"], is["note"])
		}
	}
	want := map[pgtype.UUID]string{fixed: "fixed", still: "still_there", fresh: "new", unconfirmed: "not_confirmed", unrechecked: "not_rechecked"}
	for id, change := range want {
		if changes[id.String()] != change {
			t.Errorf("issue %s: change %q, want %q (all %v)", id, changes[id.String()], change, changes)
		}
	}
	if s := cmp["summary"].(map[string]any); s["fixed"] != float64(1) || s["new"] != float64(1) || s["still_there"] != float64(1) {
		t.Errorf("summary = %v", s)
	}

	// Personas: A (failed, now passes), then the baseline B, then C (not rerun).
	ps := cmp["personas"].([]any)
	if len(ps) != 3 {
		t.Fatalf("personas = %v", ps)
	}
	side := func(i int, key string) map[string]any {
		v, _ := ps[i].(map[string]any)[key].(map[string]any)
		return v
	}
	id := func(i int) string { return ps[i].(map[string]any)["persona"].(map[string]any)["id"].(string) }
	if id(0) != pA || side(0, "before")["result"] != "fail" || side(0, "after")["result"] != "pass" || ps[0].(map[string]any)["baseline"] != false {
		t.Errorf("A = %v", ps[0])
	}
	if id(1) != pB || ps[1].(map[string]any)["baseline"] != true || side(1, "after")["result"] != "pass" {
		t.Errorf("B = %v", ps[1])
	}
	if id(2) != pC || side(2, "after") != nil || side(2, "before")["result"] != "pass" {
		t.Errorf("C = %v", ps[2])
	}

	// with= picks the other round; an ordinary round needs it.
	if code, body := e.do(admin, "GET", base+"/rounds/"+srcID+"/compare", nil); code != http.StatusBadRequest || body["fields"] == nil {
		t.Errorf("compare without with: %d %v", code, body)
	}
	if code, body := e.do(admin, "GET", base+"/rounds/"+srcID+"/compare?with="+rcID, nil); code != http.StatusOK || body["before"].(map[string]any)["id"] != rcID {
		t.Errorf("compare with: %d %v", code, body["before"])
	}
	if code, _ := e.do(admin, "GET", base+"/rounds/"+rcID+"/compare?with="+rcID, nil); code != http.StatusNotFound {
		t.Errorf("compare with itself: %d", code)
	}
	if code, _ := e.do(admin, "GET", base+"/rounds/"+rcID+"/compare?with=nope", nil); code != http.StatusNotFound {
		t.Errorf("compare with a bad id: %d", code)
	}
}
