package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/rudra016/humbug/apps/api/internal/store"
	"github.com/rudra016/humbug/packages/core/llm"
	"github.com/rudra016/humbug/packages/core/triage"
)

// fakeTriager answers triage with one issue quoting the bot's echo, plus a
// quote that isn't in the transcript. match is the known ref it claims.
type fakeTriager struct {
	mu     sync.Mutex
	match  string
	inputs []string
}

func (f *fakeTriager) Family() llm.Family { return llm.Anthropic }
func (f *fakeTriager) Name() string       { return "judge-test" }
func (f *fakeTriager) Complete(_ context.Context, msgs []llm.Message, _ llm.Options) (*llm.Response, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.inputs = append(f.inputs, msgs[0].Content)
	return &llm.Response{Stop: llm.StopEnd, Text: fmt.Sprintf(`{"issues":[{"evidence":[
		{"persona":"P1","run":1,"turn":1,"quote":"You said: I want a person.","note":"Echoes instead of handing off."},
		{"persona":"P1","run":1,"turn":3,"quote":"Let me transfer you now","note":"Invented."}],
	  "likely_cause":"prompt","match":%q,"severity":"medium","summary":"The bot repeats the user.","title":"Echoes the user instead of helping"}]}`, f.match)}, nil
}

// newRound starts another round of the same project and makes it current.
func (e *workerEnv) newRound(label string) {
	e.t.Helper()
	ctx := context.Background()
	round, err := e.q.CreateRound(ctx, store.CreateRoundParams{ProjectID: e.project, Label: label, Repeats: 1, MaxTurns: 6,
		Caller: []byte(`{"family":"openai","model":"gpt-test"}`), Validator: []byte(`{"family":"anthropic","model":"judge-test"}`)})
	if err != nil {
		e.t.Fatal(err)
	}
	if _, err := e.q.PinRoundPersonas(ctx, store.PinRoundPersonasParams{RoundID: round.ID, ProjectID: e.project}); err != nil {
		e.t.Fatal(err)
	}
	runs, err := e.q.CreateRuns(ctx, store.CreateRunsParams{RoundID: round.ID, Repeats: 1})
	if err != nil {
		e.t.Fatal(err)
	}
	e.round, e.runID = round.ID, runs[0]
	e.caller.n.Store(0)
}

// runAndScore runs the current round and scores it; it returns the triage
// job scoring queued.
func (e *workerEnv) runAndScore() TriageArgs {
	e.t.Helper()
	e.work()
	e.score(e.queuedScoreJobs()[0])
	var raw []byte
	err := e.pool.QueryRow(context.Background(),
		`SELECT args FROM river_job WHERE queue = $1 AND kind = 'triage_round' AND args->>'round_id' = $2`, testQueue, e.round.String()).Scan(&raw)
	if err != nil {
		e.t.Fatalf("no triage job queued for the round: %v", err)
	}
	var a TriageArgs
	_ = json.Unmarshal(raw, &a)
	return a
}

func (e *workerEnv) triage(m llm.Model, args TriageArgs) {
	e.t.Helper()
	w := &TriageWorker{Pool: e.pool, Cfg: e.cfg, NewModel: func(c llm.Config) (llm.Model, error) {
		if c.APIKey != "sk-judge-key" || c.Model != "judge-test" {
			return nil, fmt.Errorf("triage built with key %q model %q", c.APIKey, c.Model)
		}
		return m, nil
	}}
	if err := w.Work(context.Background(), &river.Job[TriageArgs]{JobRow: &rivertype.JobRow{Queue: testQueue}, Args: args}); err != nil {
		e.t.Fatalf("triage Work: %v", err)
	}
}

type issueRowT struct {
	id, title, status, model, version string
	lastRound                         pgtype.UUID
	fixedRound                        pgtype.UUID
	evidence                          []string // round label: quote @ turn
}

func (e *workerEnv) issues() []issueRowT {
	e.t.Helper()
	ctx := context.Background()
	rows, err := e.pool.Query(ctx, `SELECT id::text, title, status, model, prompt_version, last_round_id, fixed_round_id
		FROM issues WHERE project_id = $1 ORDER BY created_at`, e.project)
	if err != nil {
		e.t.Fatal(err)
	}
	var out []issueRowT
	for rows.Next() {
		var r issueRowT
		if err := rows.Scan(&r.id, &r.title, &r.status, &r.model, &r.version, &r.lastRound, &r.fixedRound); err != nil {
			e.t.Fatal(err)
		}
		out = append(out, r)
	}
	rows.Close()
	for i := range out {
		ev, err := e.pool.Query(ctx, `SELECT ro.label || ': ' || e.quote || ' @ ' || e.turn
			FROM issue_evidence e JOIN rounds ro ON ro.id = e.round_id
			WHERE e.issue_id = $1::uuid AND e.run_id IS NOT NULL ORDER BY ro.created_at`, out[i].id)
		if err != nil {
			e.t.Fatal(err)
		}
		for ev.Next() {
			var s string
			_ = ev.Scan(&s)
			out[i].evidence = append(out[i].evidence, s)
		}
		ev.Close()
	}
	return out
}

func TestTriageWorker(t *testing.T) {
	srv := botServer(t, func(_ int, msg string) string { return fmt.Sprintf(`{"reply":"You said: %s"}`, msg) })
	e := newWorkerEnv(t, srv.URL, "I want a person.", "Thanks, bye.")
	ctx := context.Background()

	// Scoring the round queues its triage; the understanding finding is medium,
	// so the model is asked.
	args := e.runAndScore()
	m := &fakeTriager{}
	e.triage(m, args)
	got := e.issues()
	if len(got) != 1 || got[0].title != "Echoes the user instead of helping" || got[0].status != "open" ||
		got[0].model != "anthropic/judge-test" || got[0].version != triage.PromptVersion {
		t.Fatalf("issues = %+v", got)
	}
	// The invented quote is dropped.
	if len(got[0].evidence) != 1 || got[0].evidence[0] != "R1: You said: I want a person. @ 1" {
		t.Fatalf("evidence = %v", got[0].evidence)
	}
	if !strings.Contains(m.inputs[0], "finding [medium] understanding at [1]: Echoed instead of helping.") ||
		!strings.Contains(m.inputs[0], "Known issues in this project: none.") {
		t.Errorf("triage input:\n%s", m.inputs[0])
	}
	// Every call (caller, validators, triage) is recorded against the round.
	var roles []string
	rows, err := e.pool.Query(ctx, `SELECT DISTINCT role FROM llm_usage WHERE round_id = $1 ORDER BY role`, e.round)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var r string
		_ = rows.Scan(&r)
		roles = append(roles, r)
	}
	rows.Close()
	if strings.Join(roles, ",") != "caller,validator" {
		t.Errorf("usage roles for the round = %v", roles)
	}
	tr, err := e.q.GetRoundTriage(ctx, e.round)
	if err != nil || !tr.TriagedAt.Valid || tr.TriageError != nil {
		t.Fatalf("round triage = %+v, %v", tr, err)
	}

	// Triage again: the round's issues are replaced, not doubled.
	e.triage(m, args)
	again := e.issues()
	if len(again) != 1 || len(again[0].evidence) != 1 {
		t.Fatalf("after a second triage: %+v", again)
	}
	first := again[0]

	// Mark it fixed; the next round sees it again and matches it as I1.
	if _, err := e.pool.Exec(ctx, `UPDATE issues SET status = 'fixed', fixed_round_id = last_round_id WHERE id = $1::uuid`, first.id); err != nil {
		t.Fatal(err)
	}
	e.newRound("R2")
	args = e.runAndScore()
	m2 := &fakeTriager{match: "I1"}
	e.triage(m2, args)
	if !strings.Contains(m2.inputs[0], "I1 [fixed, prompt] Echoes the user instead of helping") {
		t.Errorf("known issue missing from input:\n%s", m2.inputs[0])
	}
	after := e.issues()
	if len(after) != 1 || after[0].id != first.id {
		t.Fatalf("recurring problem duplicated: %+v", after)
	}
	if after[0].status != "open" || after[0].fixedRound.Valid || after[0].lastRound != e.round {
		t.Errorf("recurring issue = %+v", after[0])
	}
	if strings.Join(after[0].evidence, "|") != "R1: You said: I want a person. @ 1|R2: You said: I want a person. @ 1" {
		t.Errorf("evidence = %v", after[0].evidence)
	}
}

func TestTriageWorkerSkipsACleanRound(t *testing.T) {
	srv := botServer(t, func(int, string) string { return `{"reply":"Connecting you to a person."}` })
	e := newWorkerEnv(t, srv.URL, "I want a person.")
	args := e.runAndScore()
	// Only the understanding finding could need review; make it low.
	if _, err := e.pool.Exec(context.Background(),
		`UPDATE scores SET evidence = jsonb_set(evidence, '{findings,0,severity}', '"low"') WHERE round_id = $1 AND validator = 'understanding'`, e.round); err != nil {
		t.Fatal(err)
	}
	m := &fakeTriager{}
	e.triage(m, args)
	if len(m.inputs) != 0 || len(e.issues()) != 0 {
		t.Fatalf("clean round: %d model calls, issues %+v", len(m.inputs), e.issues())
	}
	if tr, _ := e.q.GetRoundTriage(context.Background(), e.round); !tr.TriagedAt.Valid {
		t.Error("clean round not marked triaged")
	}
}

// matchTriager answers with one issue matched to the known issue titled
// title (found in the prompt), quoting the bot's echo; or no issues.
type matchTriager struct {
	title string
	calls int
}

func (f *matchTriager) Family() llm.Family { return llm.Anthropic }
func (f *matchTriager) Name() string       { return "judge-test" }
func (f *matchTriager) Complete(_ context.Context, msgs []llm.Message, _ llm.Options) (*llm.Response, error) {
	f.calls++
	if f.title == "" {
		return &llm.Response{Stop: llm.StopEnd, Text: `{"issues":[]}`}, nil
	}
	ref := ""
	for _, line := range strings.Split(msgs[0].Content, "\n") {
		if strings.Contains(line, "] "+f.title+":") {
			ref = strings.Fields(line)[0]
		}
	}
	return &llm.Response{Stop: llm.StopEnd, Text: fmt.Sprintf(`{"issues":[{"evidence":[{"persona":"P1","run":1,"turn":1,"quote":"Still not helping.","note":"n"}],
	  "likely_cause":"prompt","match":%q,"severity":"high","summary":"s","title":"%s"}]}`, ref, f.title)}, nil
}

func TestTriageRecheckFixedRule(t *testing.T) {
	e := newWorkerEnv(t, "http://127.0.0.1:1")
	ctx := context.Background()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	// A second persona, B, for the baseline.
	b, err := e.q.CreatePersona(ctx, store.CreatePersonaParams{ProjectID: e.project, Archetype: "cooperative", Name: "Bo", Enabled: true})
	must(err)
	_, err = e.q.CreatePersonaVersion(ctx, store.CreatePersonaVersionParams{
		PersonaID: b.ID, Version: 1, Brief: "You are Bo.", Expected: "Helps.", Traits: []byte("{}"), UnknownTerms: []string{}, FaceSpec: []byte(`{"face":3}`), Source: "generated",
	})
	must(err)
	a := e.persona

	// finish marks the round's runs done with a short transcript and scores
	// each persona's run resolved or not.
	finish := func(round pgtype.UUID, verdicts map[pgtype.UUID]string) {
		t.Helper()
		_, err := e.pool.Exec(ctx, `UPDATE runs SET status = 'done', transcript = '[{"role":"persona","text":"Help me."},{"role":"bot","text":"Still not helping."}]' WHERE round_id = $1`, round)
		must(err)
		_, err = e.pool.Exec(ctx, `UPDATE rounds SET status = 'done' WHERE id = $1`, round)
		must(err)
		_, err = e.pool.Exec(ctx, `DELETE FROM scores WHERE round_id = $1`, round)
		must(err)
		for persona, v := range verdicts {
			_, err := e.pool.Exec(ctx, `INSERT INTO scores (round_id, persona_id, run_id, validator, verdict, reason, evidence, model, prompt_version)
				SELECT round_id, persona_id, id, 'resolved', $3, 'r', '{"findings":[],"needs":[]}', 'm', 'resolved@2' FROM runs WHERE round_id = $1 AND persona_id = $2`, round, persona, v)
			must(err)
		}
	}

	// The source round: A unresolved, B resolved.
	e.newRound("S")
	src := e.round
	finish(src, map[pgtype.UUID]string{a: "UNRESOLVED", b.ID: "RESOLVED"})
	var runA, runB pgtype.UUID
	must(e.pool.QueryRow(ctx, `SELECT id FROM runs WHERE round_id = $1 AND persona_id = $2`, src, a).Scan(&runA))
	must(e.pool.QueryRow(ctx, `SELECT id FROM runs WHERE round_id = $1 AND persona_id = $2`, src, b.ID).Scan(&runB))
	issue := func(title, cause string, run, persona pgtype.UUID) pgtype.UUID {
		id, err := e.q.InsertIssue(ctx, store.InsertIssueParams{ProjectID: e.project, Title: title, Summary: ".", Severity: "high", Cause: cause, FirstRoundID: src, Model: "m", PromptVersion: "triage@1"})
		must(err)
		must(e.q.InsertIssueEvidence(ctx, store.InsertIssueEvidenceParams{IssueID: id, RoundID: src, RunID: run, PersonaID: persona, Quote: "Still not helping.", Note: "n"}))
		return id
	}
	gone := issue("Never helps", "prompt", runA, a)
	artifact := issue("Persona claims a click", "test_artifact", runA, a)
	baselineOnly := issue("Only the baseline saw this", "prompt", runB, b.ID)

	// newRecheck reruns A, with B as the baseline, repeats times.
	newRecheck := func(repeats int32) store.Round {
		t.Helper()
		rc, err := e.q.CreateRound(ctx, store.CreateRoundParams{ProjectID: e.project, Label: "Recheck", Repeats: repeats, MaxTurns: 6, RecheckOf: src,
			Caller: []byte(`{"family":"openai","model":"gpt-test"}`), Validator: []byte(`{"family":"anthropic","model":"judge-test"}`)})
		must(err)
		_, err = e.q.PinRecheckPersonas(ctx, store.PinRecheckPersonasParams{RoundID: rc.ID, SourceRoundID: src, PersonaIds: []pgtype.UUID{a, b.ID}, Baseline: b.ID})
		must(err)
		_, err = e.q.CreateRuns(ctx, store.CreateRunsParams{RoundID: rc.ID, Repeats: repeats})
		must(err)
		return rc
	}
	// Seen in A's only run, so it takes five clean runs to rule out luck
	// (recheck.MissChance(1, 1, 5) is 4.8%). Both resolved now.
	rc := newRecheck(5)
	finish(rc.ID, map[pgtype.UUID]string{a: "RESOLVED", b.ID: "RESOLVED"})

	status := func(id pgtype.UUID) (string, pgtype.UUID) {
		t.Helper()
		var s string
		var fixed pgtype.UUID
		must(e.pool.QueryRow(ctx, `SELECT status, fixed_round_id FROM issues WHERE id = $1`, id).Scan(&s, &fixed))
		return s, fixed
	}
	args := TriageArgs{RoundID: rc.ID.String()}

	// Everything passed: no model call, and the issue A showed is fixed by
	// the recheck. Test artifacts and issues only the baseline showed aren't.
	m := &matchTriager{}
	e.triage(m, args)
	if s, fixed := status(gone); m.calls != 0 || s != "fixed" || fixed != rc.ID {
		t.Fatalf("gone issue: %s fixed by %v, %d calls", s, fixed, m.calls)
	}
	if s, _ := status(artifact); s != "open" {
		t.Errorf("test artifact = %s", s)
	}
	if s, _ := status(baselineOnly); s != "open" {
		t.Errorf("baseline-only issue = %s", s)
	}

	// The baseline fails: the triage again undoes the fix.
	finish(rc.ID, map[pgtype.UUID]string{a: "RESOLVED", b.ID: "UNRESOLVED"})
	e.triage(m, args)
	if s, fixed := status(gone); s != "open" || fixed.Valid {
		t.Fatalf("with a failing baseline: %s fixed by %v", s, fixed)
	}

	// The baseline passes but A's run didn't finish: not fixed.
	finish(rc.ID, map[pgtype.UUID]string{a: "RESOLVED", b.ID: "RESOLVED"})
	_, err = e.pool.Exec(ctx, `UPDATE runs SET status = 'failed' WHERE round_id = $1 AND persona_id = $2`, rc.ID, a)
	must(err)
	e.triage(m, args)
	if s, _ := status(gone); s != "open" {
		t.Fatalf("with an unfinished run: %s", s)
	}

	// Still there: A fails again and triage matches the known issue.
	finish(rc.ID, map[pgtype.UUID]string{a: "UNRESOLVED", b.ID: "RESOLVED"})
	e.triage(&matchTriager{title: "Never helps"}, args)
	var n int
	must(e.pool.QueryRow(ctx, `SELECT count(*) FROM issue_evidence WHERE issue_id = $1 AND round_id = $2`, gone, rc.ID).Scan(&n))
	if s, _ := status(gone); s != "open" || n != 1 {
		t.Fatalf("still there: %s with %d evidence in the recheck", s, n)
	}

	// Back under another name: triage files A's failure as a new issue. The
	// known one has no evidence in the recheck, but A has other evidence, so
	// it isn't fixed.
	e.triage(&matchTriager{title: "Pushes the app on people without it"}, args)
	must(e.pool.QueryRow(ctx, `SELECT count(*) FROM issue_evidence WHERE round_id = $1 AND issue_id <> $2`, rc.ID, gone).Scan(&n))
	if s, _ := status(gone); s != "open" || n != 1 {
		t.Fatalf("renamed: %s, %d other evidence", s, n)
	}

	// Too few runs: one clean run of an issue seen in one of one is a 33%
	// chance of luck.
	short := newRecheck(1)
	finish(short.ID, map[pgtype.UUID]string{a: "RESOLVED", b.ID: "RESOLVED"})
	e.triage(&matchTriager{}, TriageArgs{RoundID: short.ID.String()})
	if s, _ := status(gone); s != "open" {
		t.Fatalf("one clean run: %s", s)
	}
}
