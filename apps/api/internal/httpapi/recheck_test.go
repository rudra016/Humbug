package httpapi

import (
	"context"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rudra016/humbug/apps/api/internal/store"
)

func TestRecheck(t *testing.T) {
	e, admin, slug := roundsEnv(t)
	ctx := context.Background()
	base := "/projects/" + slug

	// One run per starter persona: A fails, B passes cleanly, C passes with a finding.
	_, src := e.do(admin, "POST", base+"/rounds", map[string]any{"caller": map[string]any{"family": "openai"}, "repeats": 1})
	srcID := src["id"].(string)
	_, detail := e.do(admin, "GET", base+"/rounds/"+srcID, nil)
	runs := detail["runs"].([]any)
	if len(runs) != 3 {
		t.Fatalf("runs = %v", runs)
	}
	run := func(i int) map[string]any { return runs[i].(map[string]any) }
	pA, pB, pC := personaOf(run(0)), personaOf(run(1)), personaOf(run(2))

	// A recheck needs a done round.
	if code, body := e.do(admin, "POST", base+"/rounds/"+srcID+"/recheck", nil); code != http.StatusConflict {
		t.Fatalf("recheck of a pending round: %d %v", code, body)
	}

	e.exec(t, `UPDATE runs SET status = 'done' WHERE round_id = $1`, srcID)
	e.exec(t, `UPDATE rounds SET status = 'done' WHERE id = $1`, srcID)
	score := `INSERT INTO scores (round_id, persona_id, run_id, validator, verdict, reason, evidence, model, prompt_version)
		VALUES ($1, $2, $3, 'resolved', $4, 'r', $5, 'm', 'resolved@2')`
	e.exec(t, score, srcID, pA, run(0)["id"], "UNRESOLVED", `{"findings":[]}`)
	e.exec(t, score, srcID, pB, run(1)["id"], "RESOLVED", `{"findings":[]}`)
	e.exec(t, score, srcID, pC, run(2)["id"], "RESOLVED", `{"findings":[{"turn":1,"quote":"x","note":"n","severity":"low"}]}`)

	var projectID, srcRound pgtype.UUID
	if err := e.s.pool.QueryRow(ctx, `SELECT project_id FROM rounds WHERE id = $1`, srcID).Scan(&projectID); err != nil {
		t.Fatal(err)
	}
	_ = srcRound.Scan(srcID)
	issue := func(cause string, runIdx int) pgtype.UUID {
		id, err := e.s.q.InsertIssue(ctx, store.InsertIssueParams{ProjectID: projectID, Title: cause, Summary: ".", Severity: "high", Cause: cause,
			FirstRoundID: srcRound, Model: "m", PromptVersion: "triage@1"})
		if err != nil {
			t.Fatal(err)
		}
		var runID, personaID pgtype.UUID
		_ = runID.Scan(run(runIdx)["id"].(string))
		_ = personaID.Scan(personaOf(run(runIdx)))
		if err := e.s.q.InsertIssueEvidence(ctx, store.InsertIssueEvidenceParams{IssueID: id, RoundID: srcRound, RunID: runID, PersonaID: personaID, Quote: "q", Note: "n"}); err != nil {
			t.Fatal(err)
		}
		return id
	}
	open := issue("prompt", 0) // A is affected
	issue("test_artifact", 2)  // a test artifact doesn't make C affected

	// B's brief changes after the round; the recheck still runs the old version.
	e.exec(t, `INSERT INTO persona_versions (persona_id, version, brief, expected, traits, unknown_terms, face_spec, source)
		SELECT persona_id, version + 1, brief || ' Edited.', expected, traits, unknown_terms, face_spec, 'edited'
		FROM persona_versions WHERE persona_id = $1 AND version = 1`, pB)
	e.exec(t, `UPDATE personas SET current_version = 2 WHERE id = $1`, pB)

	code, rc := e.do(admin, "POST", base+"/rounds/"+srcID+"/recheck", nil)
	if code != http.StatusCreated {
		t.Fatalf("recheck: %d %v", code, rc)
	}
	if rc["label"] != "Recheck of Round 1" || rc["recheck_of"] != srcID || rc["recheck_of_label"] != "Round 1" ||
		rc["baseline_persona_id"] != pB || rc["total"] != float64(2) || rc["repeats"] != float64(1) ||
		rc["caller"].(map[string]any)["model"] != src["caller"].(map[string]any)["model"] ||
		rc["validator"].(map[string]any)["model"] != src["validator"].(map[string]any)["model"] {
		t.Fatalf("recheck round = %v", rc)
	}
	pinned := map[string]int{}
	rows, err := e.s.pool.Query(ctx, `SELECT persona_id::text, persona_version FROM round_personas WHERE round_id = $1`, rc["id"])
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var id string
		var v int
		_ = rows.Scan(&id, &v)
		pinned[id] = v
	}
	rows.Close()
	if len(pinned) != 2 || pinned[pA] != 1 || pinned[pB] != 1 {
		t.Errorf("pinned = %v, want A and B at version 1", pinned)
	}
	// The list shows the same.
	_, list := e.do(admin, "GET", base+"/rounds", nil)
	if first := list["rounds"].([]any)[0].(map[string]any); first["recheck_of"] != srcID || first["baseline_persona_id"] != pB {
		t.Errorf("listed recheck = %v", first)
	}
	if _, body := e.do(admin, "GET", base+"/rounds/"+srcID, nil); body["recheck_of"] != nil {
		t.Errorf("source round marked as a recheck: %v", body)
	}

	// Chosen personas: C, with B still the baseline; A (failed) never is one.
	code, rc = e.do(admin, "POST", base+"/rounds", map[string]any{"recheck_of": srcID, "persona_ids": []string{pC}, "label": "Only C"})
	if code != http.StatusCreated || rc["label"] != "Only C" || rc["total"] != float64(2) || rc["baseline_persona_id"] != pB {
		t.Fatalf("recheck of C: %d %v", code, rc)
	}
	code, rc = e.do(admin, "POST", base+"/rounds/"+srcID+"/recheck", map[string]any{"persona_ids": []string{pB}})
	if code != http.StatusCreated || rc["total"] != float64(2) || rc["baseline_persona_id"] != pC {
		t.Fatalf("recheck of B: %d %v", code, rc)
	}
	// More repeats than the source, to confirm a fix (hb-103).
	code, rc = e.do(admin, "POST", base+"/rounds/"+srcID+"/recheck", map[string]any{"persona_ids": []string{pA}, "repeats": 5})
	if code != http.StatusCreated || rc["repeats"] != float64(5) || rc["total"] != float64(10) {
		t.Fatalf("recheck with 5 repeats: %d %v", code, rc)
	}
	if code, body := e.do(admin, "POST", base+"/rounds/"+srcID+"/recheck", map[string]any{"repeats": 11}); code != http.StatusBadRequest ||
		body["fields"].(map[string]any)["repeats"] == nil {
		t.Errorf("11 repeats: %d %v", code, body)
	}
	if code, body := e.do(admin, "POST", base+"/rounds/"+srcID+"/recheck", map[string]any{"persona_ids": []string{"nope"}}); code != http.StatusBadRequest || body["fields"] == nil {
		t.Errorf("bad persona id: %d %v", code, body)
	}

	// With no open issues left, the personas must be chosen.
	e.exec(t, `UPDATE issues SET status = 'dismissed', dismissed_reason = 'x' WHERE id = $1`, open)
	if code, body := e.do(admin, "POST", base+"/rounds/"+srcID+"/recheck", nil); code != http.StatusBadRequest ||
		body["fields"].(map[string]any)["persona_ids"] == nil {
		t.Errorf("recheck without open issues: %d %v", code, body)
	}
	if code, _ := e.do(admin, "POST", base+"/rounds/00000000-0000-0000-0000-000000000000/recheck", nil); code != http.StatusNotFound {
		t.Errorf("recheck of a missing round: %d", code)
	}

	// A normal round limited to chosen personas pins their current version.
	code, rc = e.do(admin, "POST", base+"/rounds", map[string]any{"caller": map[string]any{"family": "openai"}, "repeats": 1, "persona_ids": []string{pB}})
	if code != http.StatusCreated || rc["total"] != float64(1) || rc["recheck_of"] != nil || rc["baseline_persona_id"] != nil {
		t.Fatalf("chosen round: %d %v", code, rc)
	}
	var v int
	if err := e.s.pool.QueryRow(ctx, `SELECT persona_version FROM round_personas WHERE round_id = $1`, rc["id"]).Scan(&v); err != nil || v != 2 {
		t.Errorf("chosen round pinned version %d, %v", v, err)
	}
	e.exec(t, `UPDATE personas SET enabled = false WHERE id = $1`, pC)
	if code, body := e.do(admin, "POST", base+"/rounds", map[string]any{"caller": map[string]any{"family": "openai"}, "persona_ids": []string{pC}}); code != http.StatusBadRequest ||
		body["fields"].(map[string]any)["persona_ids"] == nil {
		t.Errorf("disabled persona chosen: %d %v", code, body)
	}
}
