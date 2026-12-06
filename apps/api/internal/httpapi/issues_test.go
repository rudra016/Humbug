package httpapi

import (
	"context"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rudra016/humbug/apps/api/internal/auth"
	"github.com/rudra016/humbug/apps/api/internal/store"
)

func TestIssuesListGetDismissReopen(t *testing.T) {
	e, admin, slug := roundsEnv(t)
	ctx := context.Background()
	base := "/projects/" + slug

	if code, body := e.do(admin, "GET", base+"/issues", nil); code != http.StatusOK || len(body["issues"].([]any)) != 0 {
		t.Fatalf("empty list: %d %v", code, body)
	}

	// Two rounds: the first finds problems, the second confirms one fixed.
	_, r1 := e.do(admin, "POST", base+"/rounds", map[string]any{"caller": map[string]any{"family": "openai"}, "repeats": 1})
	_, r2 := e.do(admin, "POST", base+"/rounds", map[string]any{"caller": map[string]any{"family": "openai"}, "repeats": 1})
	round1, round2 := r1["id"].(string), r2["id"].(string)
	_, detail := e.do(admin, "GET", base+"/rounds/"+round1, nil)
	runs := detail["runs"].([]any)
	runA, runB := runs[0].(map[string]any), runs[1].(map[string]any)

	var projectID, r1ID, r2ID pgtype.UUID
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(e.s.pool.QueryRow(ctx, `SELECT project_id FROM rounds WHERE id = $1`, round1).Scan(&projectID))
	must(r1ID.Scan(round1))
	must(r2ID.Scan(round2))
	uuid := func(s string) pgtype.UUID {
		var u pgtype.UUID
		must(u.Scan(s))
		return u
	}
	turn := int32(2)
	validator := "recovery"

	insert := func(title, severity, cause string) pgtype.UUID {
		id, err := e.s.q.InsertIssue(ctx, store.InsertIssueParams{
			ProjectID: projectID, Title: title, Summary: title + ".", Severity: severity, Cause: cause,
			FirstRoundID: r1ID, Model: "openai/gpt-4.1", PromptVersion: "triage@1",
		})
		must(err)
		return id
	}
	evidence := func(issue pgtype.UUID, run map[string]any) {
		must(e.s.q.InsertIssueEvidence(ctx, store.InsertIssueEvidenceParams{
			IssueID: issue, RoundID: r1ID, RunID: uuid(run["id"].(string)),
			PersonaID: uuid(run["persona"].(map[string]any)["id"].(string)),
			Turn:      &turn, Quote: "What's a customer portal?", Note: "Lost on jargon.", Validator: &validator,
		}))
	}
	low := insert("Signs off abruptly", "low", "prompt")
	evidence(low, runA)
	high := insert("Never explains the customer portal", "high", "prompt")
	evidence(high, runA)
	evidence(high, runB)
	fixed := insert("Wrong opening hours", "medium", "data")
	evidence(fixed, runB)
	_, err := e.s.pool.Exec(ctx, `UPDATE issues SET status = 'fixed', fixed_round_id = $2 WHERE id = $1`, fixed, r2ID)
	must(err)

	// Open first, high before low; fixed last.
	_, body := e.do(admin, "GET", base+"/issues", nil)
	list := body["issues"].([]any)
	if len(list) != 3 {
		t.Fatalf("list = %v", list)
	}
	first := list[0].(map[string]any)
	if first["id"] != high.String() || list[1].(map[string]any)["id"] != low.String() || list[2].(map[string]any)["id"] != fixed.String() {
		t.Fatalf("order = %v", list)
	}
	if first["evidence_count"] != float64(2) || len(first["personas"].([]any)) != 2 || first["last_round_label"] != "Round 1" ||
		first["status"] != "open" || first["cause"] != "prompt" || first["dismissed_reason"] != nil {
		t.Errorf("high = %v", first)
	}
	if p := first["personas"].([]any)[0].(map[string]any); p["name"] == "" || p["face"] == float64(0) || p["archetype"] == "" {
		t.Errorf("persona = %v", p)
	}

	if _, body := e.do(admin, "GET", base+"/issues?status=open", nil); len(body["issues"].([]any)) != 2 {
		t.Errorf("open filter = %v", body)
	}
	if code, _ := e.do(admin, "GET", base+"/issues?status=closed", nil); code != http.StatusBadRequest {
		t.Errorf("bad status: %d", code)
	}

	// One issue with its evidence.
	code, body := e.do(admin, "GET", base+"/issues/"+high.String(), nil)
	ev, _ := body["evidence"].([]any)
	if code != http.StatusOK || body["issue"].(map[string]any)["title"] != "Never explains the customer portal" || len(ev) != 2 {
		t.Fatalf("get: %d %v", code, body)
	}
	if e0 := ev[0].(map[string]any); e0["round_label"] != "Round 1" || e0["turn"] != float64(2) || e0["repeat_index"] == nil ||
		e0["quote"] != "What's a customer portal?" || e0["validator"] != "recovery" || e0["persona"].(map[string]any)["name"] == "" {
		t.Errorf("evidence = %v", e0)
	}
	if code, _ := e.do(admin, "GET", base+"/issues/not-a-uuid", nil); code != http.StatusNotFound {
		t.Errorf("bad id: %d", code)
	}

	// Dismiss needs a reason and a role that can write.
	dismiss := base + "/issues/" + low.String() + "/dismiss"
	if code, body := e.do(admin, "POST", dismiss, map[string]any{"reason": "  "}); code != http.StatusBadRequest || body["fields"] == nil {
		t.Errorf("no reason: %d %v", code, body)
	}
	viewer := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "viewer"}
	if code, _ := e.do(viewer, "POST", dismiss, map[string]any{"reason": "test artifact"}); code != http.StatusForbidden {
		t.Errorf("viewer dismissed: %d", code)
	}
	if code, _ := e.do(viewer, "GET", base+"/issues", nil); code != http.StatusOK {
		t.Errorf("viewer can't read: %d", code)
	}
	member := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "member"}
	code, body = e.do(member, "POST", dismiss, map[string]any{"reason": "Test artifact: the persona never said goodbye."})
	if is := body["issue"].(map[string]any); code != http.StatusOK || is["status"] != "dismissed" || is["dismissed_reason"] != "Test artifact: the persona never said goodbye." {
		t.Fatalf("dismiss: %d %v", code, body)
	}

	// Reopen clears the reason; a fixed issue reopens too and loses its fix round.
	code, body = e.do(member, "POST", base+"/issues/"+low.String()+"/reopen", nil)
	if is := body["issue"].(map[string]any); code != http.StatusOK || is["status"] != "open" || is["dismissed_reason"] != nil {
		t.Fatalf("reopen: %d %v", code, body)
	}

	// Round issues: round 1 found three, round 2 confirmed one fixed.
	_, body = e.do(admin, "GET", base+"/rounds/"+round1+"/issues", nil)
	if found := body["issues"].([]any); len(found) != 3 || found[0].(map[string]any)["in_round"] != "found" {
		t.Errorf("round 1 issues = %v", found)
	}
	_, body = e.do(admin, "GET", base+"/rounds/"+round2+"/issues", nil)
	if got := body["issues"].([]any); len(got) != 1 || got[0].(map[string]any)["in_round"] != "fixed" || got[0].(map[string]any)["id"] != fixed.String() {
		t.Errorf("round 2 issues = %v", got)
	}
	code, body = e.do(member, "POST", base+"/issues/"+fixed.String()+"/reopen", nil)
	if is := body["issue"].(map[string]any); code != http.StatusOK || is["status"] != "open" || is["fixed_round_id"] != nil {
		t.Errorf("reopen fixed: %d %v", code, body)
	}

	// Triage state: round 1 is still running, so its triage waits; a done
	// round can be triaged again by an admin, not a member.
	_, body = e.do(admin, "GET", base+"/rounds/"+round1+"/issues", nil)
	if tr := body["triage"].(map[string]any); tr["status"] != "waiting" {
		t.Errorf("triage of a running round = %v", tr)
	}
	triageURL := base + "/rounds/" + round1 + "/triage"
	if code, _ := e.do(admin, "POST", triageURL, nil); code != http.StatusConflict {
		t.Errorf("triage of a running round: %d", code)
	}
	must2 := func(sql string) {
		t.Helper()
		if _, err := e.s.pool.Exec(ctx, sql, r1ID); err != nil {
			t.Fatal(err)
		}
	}
	must2(`UPDATE rounds SET status = 'done', triage_error = 'triage: model refused' WHERE id = $1`)
	_, body = e.do(admin, "GET", base+"/rounds/"+round1+"/issues", nil)
	if tr := body["triage"].(map[string]any); tr["status"] != "failed" || tr["error"] != "triage: model refused" {
		t.Errorf("failed triage = %v", tr)
	}
	if code, _ := e.do(member, "POST", triageURL, nil); code != http.StatusForbidden {
		t.Errorf("member triaged: %d", code)
	}
	code, body = e.do(admin, "POST", triageURL, nil)
	if tr, _ := body["triage"].(map[string]any); code != http.StatusAccepted || tr["status"] != "pending" || tr["error"] != nil {
		t.Errorf("triage again: %d %v", code, body)
	}
	var queued int
	must(e.s.pool.QueryRow(ctx, `SELECT count(*) FROM river_job WHERE kind = 'triage_round' AND args->>'round_id' = $1`, round1).Scan(&queued))
	if queued != 1 {
		t.Errorf("triage jobs queued = %d", queued)
	}
	_, _ = e.s.pool.Exec(ctx, `DELETE FROM river_job WHERE kind = 'triage_round' AND args->>'round_id' = $1`, round1)
	must2(`UPDATE rounds SET triaged_at = now() WHERE id = $1`)
	_, body = e.do(admin, "GET", base+"/rounds/"+round1+"/issues", nil)
	if tr := body["triage"].(map[string]any); tr["status"] != "done" || tr["triaged_at"] == nil {
		t.Errorf("done triage = %v", tr)
	}

	// Another project can't reach these issues.
	other := e.createProject(admin, "Other bot", httpBot)
	if code, _ := e.do(admin, "GET", "/projects/"+other+"/issues/"+high.String(), nil); code != http.StatusNotFound {
		t.Errorf("cross-project get: %d", code)
	}
	if code, _ := e.do(admin, "POST", "/projects/"+other+"/issues/"+high.String()+"/dismiss", map[string]any{"reason": "x"}); code != http.StatusNotFound {
		t.Errorf("cross-project dismiss: %d", code)
	}
}
