package httpapi

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/rudra016/humbug/apps/api/internal/auth"
)

// scoredRound is a round of the 3 starter personas x 2 runs, with runs[i] in
// persona order then repeat.
func scoredRound(t *testing.T) (*projectsEnv, auth.Principal, string, string, []map[string]any) {
	t.Helper()
	e, admin, slug := roundsEnv(t)
	_, round := e.do(admin, "POST", "/projects/"+slug+"/rounds", map[string]any{"caller": map[string]any{"family": "openai"}, "repeats": 2})
	id := round["id"].(string)
	_, detail := e.do(admin, "GET", "/projects/"+slug+"/rounds/"+id, nil)
	var runs []map[string]any
	for _, r := range detail["runs"].([]any) {
		runs = append(runs, r.(map[string]any))
	}
	return e, admin, slug, id, runs
}

func (e *projectsEnv) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := e.s.pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%v\n%s", err, sql)
	}
}

func personaOf(run map[string]any) string { return run["persona"].(map[string]any)["id"].(string) }

func TestRoundReport(t *testing.T) {
	e, admin, slug, id, runs := scoredRound(t)
	walter, dennis := personaOf(runs[0]), personaOf(runs[4])
	w1, w2 := runs[0]["id"].(string), runs[1]["id"].(string)

	e.exec(t, `UPDATE runs SET status = 'done' WHERE round_id = $1`, id)
	e.exec(t, `UPDATE runs SET status = 'failed', error = 'bot down' WHERE id IN ($1, $2)`, runs[4]["id"], runs[5]["id"])
	e.exec(t, `UPDATE rounds SET status = 'scoring' WHERE id = $1`, id)
	ins := `INSERT INTO scores (round_id, persona_id, run_id, validator, verdict, value, reason, evidence, model, prompt_version)
		VALUES ($1, $2, $3, $4, $5, $6, 'r', $7, 'anthropic/claude-opus-5-5', 'v@2')`
	e.exec(t, ins, id, walter, w1, "understanding", nil, 4, `{"findings":[]}`)
	e.exec(t, ins, id, walter, w2, "understanding", nil, 2, `{"findings":[{"turn":5,"quote":"q","note":"Misread the bill.","severity":"medium"}]}`)
	e.exec(t, ins, id, walter, w1, "only_asked", "PASS", nil, `{"findings":[],"actions":[]}`)
	e.exec(t, ins, id, walter, w2, "only_asked", "FAIL", nil, `{"findings":[{"turn":3,"quote":"I've reset it","note":"Reset unasked.","severity":"high"}],"actions":["reset password"]}`)
	e.exec(t, ins, id, walter, w1, "plain_language", "PASS", nil, `{"findings":[{"turn":1,"quote":"portal","note":"Said portal.","severity":"low"}]}`)
	e.exec(t, ins, id, walter, nil, "same_actions", "DIFFERENT", nil, `{"findings":[{"run":2,"turn":3,"quote":"I've reset it","note":"Only run 2 reset.","severity":"high"}]}`)
	e.exec(t, `UPDATE round_personas SET scored_at = now() WHERE round_id = $1 AND persona_id = $2`, id, walter)
	e.exec(t, `INSERT INTO score_errors (round_id, persona_id, run_id, validator, error) VALUES ($1, $2, $3, 'plain_language', 'llm: model refused')`, id, walter, w2)

	code, body := e.do(admin, "GET", "/projects/"+slug+"/rounds/"+id+"/report", nil)
	if code != http.StatusOK || body["round"].(map[string]any)["id"] != id {
		t.Fatalf("report: %d %v", code, body)
	}
	personas := body["personas"].([]any)
	if len(personas) != 3 {
		t.Fatalf("personas = %d", len(personas))
	}
	w := personas[0].(map[string]any)
	if w["persona"].(map[string]any)["name"] != "Wally Grey" || w["runs"] != float64(2) || w["done"] != float64(2) || w["scored"] != true ||
		w["understanding"] != float64(2) || w["only_asked"] != "FAIL" || w["plain_language"] != "PASS" || w["same_actions"] != "DIFFERENT" {
		t.Errorf("walter = %v", w)
	}
	var order []string
	for _, item := range w["issues"].([]any) {
		is := item.(map[string]any)
		order = append(order, is["severity"].(string)+":"+is["validator"].(string))
		if is["validator"] == "same_actions" && (is["run_id"] != w2 || is["repeat_index"] != float64(2)) {
			t.Errorf("same_actions issue not tied to run 2: %v", is)
		}
	}
	if got := strings.Join(order, ","); got != "high:only_asked,high:same_actions,medium:understanding,low:plain_language" {
		t.Errorf("issue order = %s", got)
	}
	// Each run's own result: run 1 passes with a low issue; run 2 fails
	// (understanding 2, only_asked FAIL), its worst issue is high, and one
	// validator couldn't score it.
	rr := w["run_results"].([]any)
	r1, r2 := rr[0].(map[string]any), rr[1].(map[string]any)
	if len(rr) != 2 || r1["run_id"] != w1 || r1["repeat_index"] != float64(1) || r1["result"] != "pass" || r1["understanding"] != float64(4) ||
		r1["only_asked"] != "PASS" || r1["plain_language"] != "PASS" || r1["worst"] != "low" || r1["errors"] != float64(0) {
		t.Errorf("run 1 = %v", r1)
	}
	if r2["run_id"] != w2 || r2["result"] != "fail" || r2["understanding"] != float64(2) || r2["only_asked"] != "FAIL" ||
		r2["plain_language"] != nil || r2["worst"] != "high" || r2["errors"] != float64(1) {
		t.Errorf("run 2 = %v", r2)
	}
	p := personas[2].(map[string]any)
	for _, item := range p["run_results"].([]any) {
		if r := item.(map[string]any); r["result"] != nil || r["worst"] != nil {
			t.Errorf("unscored run result = %v", r)
		}
	}
	if p["persona"].(map[string]any)["id"] != dennis || p["done"] != float64(0) || p["scored"] != false || p["understanding"] != nil || p["only_asked"] != nil || len(p["issues"].([]any)) != 0 {
		t.Errorf("unscored persona = %v", p)
	}
	errs := body["errors"].([]any)
	if len(errs) != 1 || errs[0].(map[string]any)["run_id"] != w2 || errs[0].(map[string]any)["persona_id"] != walter {
		t.Errorf("errors = %v", errs)
	}
}

func TestRescore(t *testing.T) {
	e, admin, slug, id, runs := scoredRound(t)
	base := "/projects/" + slug + "/rounds/" + id
	member := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "member"}

	if code, _ := e.do(admin, "POST", base+"/rescore", nil); code != http.StatusConflict {
		t.Errorf("rescore pending round: %d, want 409", code)
	}
	e.exec(t, `UPDATE runs SET status = 'done' WHERE round_id = $1`, id)
	e.exec(t, `UPDATE rounds SET status = 'done' WHERE id = $1`, id)
	e.exec(t, `UPDATE round_personas SET scored_at = now() WHERE round_id = $1`, id)
	e.exec(t, `INSERT INTO scores (round_id, persona_id, run_id, validator, value, reason, model, prompt_version)
		VALUES ($1, $2, $3, 'understanding', 5, 'r', 'm', 'understanding@1')`, id, personaOf(runs[0]), runs[0]["id"])

	if code, _ := e.do(member, "POST", base+"/rescore", nil); code != http.StatusForbidden {
		t.Errorf("member rescore: %d, want 403", code)
	}
	code, round := e.do(admin, "POST", base+"/rescore", nil)
	if code != http.StatusOK || round["status"] != "scoring" || round["finished_at"] != nil {
		t.Fatalf("rescore: %d %v", code, round)
	}
	var scores, unscored, gens, jobs int
	if err := e.s.pool.QueryRow(context.Background(), `SELECT
		(SELECT count(*) FROM scores WHERE round_id = $1),
		(SELECT count(*) FROM round_personas WHERE round_id = $1 AND scored_at IS NULL),
		(SELECT sum(score_gen) FROM round_personas WHERE round_id = $1),
		(SELECT count(*) FROM river_job WHERE kind = 'score_persona' AND args->>'round_id' = $1::text)`, id).Scan(&scores, &unscored, &gens, &jobs); err != nil {
		t.Fatal(err)
	}
	if scores != 0 || unscored != 3 || gens != 3 || jobs != 3 {
		t.Errorf("after rescore: %d scores, %d unscored, gen sum %d, %d jobs", scores, unscored, gens, jobs)
	}
	if code, _ := e.do(admin, "POST", base+"/rescore", nil); code != http.StatusConflict {
		t.Errorf("rescore while scoring: %d, want 409", code)
	}
}

func TestRoundEventsScore(t *testing.T) {
	e, admin, slug, id, runs := scoredRound(t)
	e.s.ssePoll = 10 * time.Millisecond
	walter := personaOf(runs[0])
	e.exec(t, `UPDATE runs SET status = 'done' WHERE round_id = $1`, id)
	e.exec(t, `UPDATE rounds SET status = 'scoring' WHERE id = $1`, id)
	e.exec(t, `UPDATE round_personas SET scored_at = now() WHERE round_id = $1 AND persona_id = $2`, id, walter)

	go func() {
		time.Sleep(60 * time.Millisecond)
		ctx := context.Background()
		_, _ = e.s.pool.Exec(ctx, `INSERT INTO scores (round_id, persona_id, run_id, validator, value, reason, model, prompt_version)
			SELECT $1, persona_id, id, 'understanding', 3, 'r', 'm', 'understanding@2' FROM runs WHERE round_id = $1 AND persona_id <> $2`, id, walter)
		_, _ = e.s.pool.Exec(ctx, `UPDATE round_personas SET scored_at = now() WHERE round_id = $1`, id)
		_, _ = e.s.pool.Exec(ctx, `UPDATE rounds SET status = 'done' WHERE id = $1`, id)
	}()

	events := e.stream(t, admin, "/projects/"+slug+"/rounds/"+id+"/events")
	var kinds []string
	scores := 0
	for i, ev := range events {
		kinds = append(kinds, ev.event)
		if ev.event == "score" {
			scores++
			if ev.data["scored"] != true {
				t.Errorf("score event %d = %v", i, ev.data)
			}
			if i > 7 && ev.data["understanding"] != float64(3) {
				t.Errorf("live score event = %v", ev.data)
			}
		}
	}
	// round, 6 runs, Walter's score (snapshot), then 2 live scores, round, end.
	if scores != 3 || kinds[7] != "score" || kinds[len(kinds)-1] != "end" || kinds[len(kinds)-2] != "round" {
		t.Errorf("events = %v", kinds)
	}
}
