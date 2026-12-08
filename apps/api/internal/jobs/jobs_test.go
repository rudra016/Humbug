package jobs

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"

	"github.com/rudra016/humbug/apps/api/internal/config"
	"github.com/rudra016/humbug/apps/api/internal/db"
	"github.com/rudra016/humbug/apps/api/internal/keys"
	"github.com/rudra016/humbug/apps/api/internal/secrets"
	"github.com/rudra016/humbug/apps/api/internal/store"
	"github.com/rudra016/humbug/packages/core/analyze"
	"github.com/rudra016/humbug/packages/core/llm"
	"github.com/rudra016/humbug/packages/core/validate"
)

// fakeCaller plays the persona with scripted replies.
type fakeCaller struct {
	lines []string
	n     atomic.Int32
}

func (f *fakeCaller) Family() llm.Family { return llm.OpenAI }
func (f *fakeCaller) Name() string       { return "fake" }
func (f *fakeCaller) Complete(ctx context.Context, _ []llm.Message, _ llm.Options) (*llm.Response, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	i := int(f.n.Add(1)) - 1
	reply := map[string]any{"message": "", "hang_up": true}
	if i < len(f.lines) {
		reply = map[string]any{"message": f.lines[i], "hang_up": i == len(f.lines)-1}
	}
	b, _ := json.Marshal(reply)
	return &llm.Response{Text: string(b), Stop: llm.StopEnd, Usage: llm.Usage{InputTokens: 50, OutputTokens: 5}}, nil
}

// fakeJudge plays the validator model, answering each validator from its schema.
type fakeJudge struct {
	fail   map[string]error // validator -> error
	calls  atomic.Int32
	mu     sync.Mutex
	inputs []string
}

func (f *fakeJudge) Family() llm.Family { return llm.Anthropic }
func (f *fakeJudge) Name() string       { return "judge-test" }
func (f *fakeJudge) Complete(ctx context.Context, msgs []llm.Message, opts llm.Options) (*llm.Response, error) {
	f.calls.Add(1)
	f.mu.Lock()
	f.inputs = append(f.inputs, msgs[0].Content)
	f.mu.Unlock()
	props := opts.Schema["properties"].(map[string]any)
	v, answer := "recovery", `{"findings":[],"moments_stuck":[],"reason":"The user never got stuck."}`
	switch {
	case props["needs"] != nil:
		v, answer = "resolved", `{"findings":[],"needs":[{"need":"an answer","outcome":"met"}],"reason":"The user got an answer."}`
	case props["score"] != nil:
		v, answer = "understanding", `{"findings":[{"turn":1,"quote":"You said","note":"Echoed instead of helping.","severity":"medium"}],"reason":"The bot only echoed.","score":3}`
	case props["actions_by_run"] != nil:
		v, answer = "same_actions", `{"actions_by_run":[{"run":1,"actions":[]},{"run":2,"actions":[]}],"findings":[],"reason":"No actions in either run.","verdict":"SAME"}`
	case props["actions"] != nil:
		v, answer = "only_asked", `{"actions":[],"findings":[],"reason":"The bot took no actions.","verdict":"PASS"}`
	}
	if err := f.fail[v]; err != nil {
		return nil, err
	}
	return &llm.Response{Text: answer, Stop: llm.StopEnd}, nil
}

const testQueue = "humbug_jobs_test"

type workerEnv struct {
	t       *testing.T
	pool    *pgxpool.Pool
	q       *store.Queries
	cfg     *config.Config
	ws      string
	runID   pgtype.UUID
	round   pgtype.UUID
	project pgtype.UUID
	persona pgtype.UUID
	caller  *fakeCaller
	judge   *fakeJudge
	client  *river.Client[pgx.Tx]
}

// newWorkerEnv makes a workspace with an OpenAI key, a project pointing at
// botURL, one persona and a round with one run.
func newWorkerEnv(t *testing.T, botURL string, lines ...string) *workerEnv {
	t.Helper()
	ctx := context.Background()
	cfg, err := config.Load()
	if err != nil {
		t.Skip("no config:", err)
	}
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		t.Skip("no database:", err)
	}
	t.Cleanup(pool.Close)

	master := make([]byte, 32)
	_, _ = rand.Read(master)
	c := *cfg
	c.EncryptionKey, c.AllowPrivateBotURLs = master, true
	c.PlatformKeys = map[string]string{} // tests that want them set their own

	q := store.New(pool)
	suffix := fmt.Sprint(time.Now().UnixNano())
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	e := &workerEnv{t: t, pool: pool, q: q, cfg: &c, ws: "org_w" + suffix, caller: &fakeCaller{lines: lines}, judge: &fakeJudge{}, client: client}
	user := "user_w" + suffix
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(q.UpsertUser(ctx, store.UpsertUserParams{ID: user}))
	must(q.UpsertWorkspace(ctx, store.UpsertWorkspaceParams{ID: e.ws, Name: "W"}))
	t.Cleanup(func() {
		_ = q.DeleteWorkspace(ctx, e.ws)
		_ = q.DeleteUser(ctx, user)
		_, _ = pool.Exec(ctx, "DELETE FROM river_job WHERE queue = $1", testQueue)
	})

	ct, wrapped, err := secrets.Seal(master, []byte("sk-test-key"), secrets.ProviderKeyAAD(e.ws, "openai"))
	must(err)
	_, err = q.UpsertProviderKey(ctx, store.UpsertProviderKeyParams{WorkspaceID: e.ws, Provider: "openai", Ciphertext: ct, WrappedDek: wrapped, Last4: "-key"})
	must(err)
	ct, wrapped, err = secrets.Seal(master, []byte("sk-judge-key"), secrets.ProviderKeyAAD(e.ws, "anthropic"))
	must(err)
	_, err = q.UpsertProviderKey(ctx, store.UpsertProviderKeyParams{WorkspaceID: e.ws, Provider: "anthropic", Ciphertext: ct, WrappedDek: wrapped, Last4: "-key"})
	must(err)

	project, err := q.CreateProject(ctx, store.CreateProjectParams{
		WorkspaceID: e.ws, Name: "Kettle bot", Slug: "kettle",
		BotConfig: []byte(`{"type":"http","url":"` + botURL + `","response":{"reply":"reply"}}`),
	})
	must(err)
	persona, err := q.CreatePersona(ctx, store.CreatePersonaParams{ProjectID: project.ID, Archetype: "impatient", Name: "Priya", Enabled: true})
	must(err)
	_, err = q.CreatePersonaVersion(ctx, store.CreatePersonaVersionParams{
		PersonaID: persona.ID, Version: 1, Brief: "You are Priya. You want a person.", Expected: "Hands off.",
		Traits: []byte("{}"), UnknownTerms: []string{}, FaceSpec: []byte(`{"face":6}`), Source: "generated",
	})
	must(err)
	round, err := q.CreateRound(ctx, store.CreateRoundParams{ProjectID: project.ID, Label: "R1", Repeats: 1, MaxTurns: 6, Caller: []byte(`{"family":"openai","model":"gpt-test"}`), Validator: []byte(`{"family":"anthropic","model":"judge-test"}`)})
	must(err)
	_, err = q.PinRoundPersonas(ctx, store.PinRoundPersonasParams{RoundID: round.ID, ProjectID: project.ID})
	must(err)
	runs, err := q.CreateRuns(ctx, store.CreateRunsParams{RoundID: round.ID, Repeats: 1})
	must(err)
	e.runID, e.round, e.persona, e.project = runs[0], round.ID, persona.ID, project.ID
	return e
}

func (e *workerEnv) work() {
	e.t.Helper()
	w := &ConverseWorker{Pool: e.pool, Cfg: e.cfg, Jobs: e.client, NewCaller: func(c llm.Config) (llm.Model, error) {
		if c.APIKey != "sk-test-key" || c.Model != "gpt-test" {
			return nil, fmt.Errorf("caller built with key %q model %q", c.APIKey, c.Model)
		}
		return e.caller, nil
	}}
	ctx := context.Background()
	job := &river.Job[ConverseArgs]{JobRow: &rivertype.JobRow{Queue: testQueue}, Args: ConverseArgs{RunID: e.runID.String()}}
	if err := w.Work(ctx, job); err != nil {
		e.t.Fatalf("Work: %v", err)
	}
}

// queuedScoreJobs are the score jobs waiting in the test queue for this round.
func (e *workerEnv) queuedScoreJobs() []ScoreArgs {
	e.t.Helper()
	rows, err := e.pool.Query(context.Background(),
		`SELECT args FROM river_job WHERE queue = $1 AND kind = 'score_persona' AND args->>'round_id' = $2 ORDER BY id`, testQueue, e.round.String())
	if err != nil {
		e.t.Fatal(err)
	}
	defer rows.Close()
	var out []ScoreArgs
	for rows.Next() {
		var raw []byte
		var a ScoreArgs
		if err := rows.Scan(&raw); err != nil || json.Unmarshal(raw, &a) != nil {
			e.t.Fatalf("scan job: %v", err)
		}
		out = append(out, a)
	}
	return out
}

func (e *workerEnv) score(args ScoreArgs) {
	e.t.Helper()
	w := &ScoreWorker{Pool: e.pool, Cfg: e.cfg, Jobs: e.client, NewModel: func(c llm.Config) (llm.Model, error) {
		if c.APIKey != "sk-judge-key" || c.Model != "judge-test" || c.Family != llm.Anthropic {
			return nil, fmt.Errorf("validator built with %s key %q model %q", c.Family, c.APIKey, c.Model)
		}
		return e.judge, nil
	}}
	if err := w.Work(context.Background(), &river.Job[ScoreArgs]{JobRow: &rivertype.JobRow{Queue: testQueue}, Args: args}); err != nil {
		e.t.Fatalf("score Work: %v", err)
	}
}

type scoreRowT struct {
	runID              *string
	validator, reason  string
	verdict            *string
	value              *int32
	evidence, model, v string
}

func (e *workerEnv) scores() (out []scoreRowT, errs []string) {
	e.t.Helper()
	ctx := context.Background()
	rows, err := e.pool.Query(ctx, `SELECT run_id::text, validator, verdict, value, reason, evidence::text, model, prompt_version
		FROM scores WHERE round_id = $1 ORDER BY validator, run_id`, e.round)
	if err != nil {
		e.t.Fatal(err)
	}
	for rows.Next() {
		var r scoreRowT
		if err := rows.Scan(&r.runID, &r.validator, &r.verdict, &r.value, &r.reason, &r.evidence, &r.model, &r.v); err != nil {
			e.t.Fatal(err)
		}
		out = append(out, r)
	}
	rows.Close()
	erows, err := e.pool.Query(ctx, `SELECT validator || ': ' || error FROM score_errors WHERE round_id = $1 ORDER BY validator`, e.round)
	if err != nil {
		e.t.Fatal(err)
	}
	for erows.Next() {
		var s string
		_ = erows.Scan(&s)
		errs = append(errs, s)
	}
	erows.Close()
	return out, errs
}

func (e *workerEnv) state() (run store.Run, roundStatus string) {
	e.t.Helper()
	ctx := context.Background()
	if err := e.pool.QueryRow(ctx, `SELECT status, transcript, input_tokens, error FROM runs WHERE id = $1`, e.runID).
		Scan(&run.Status, &run.Transcript, &run.InputTokens, &run.Error); err != nil {
		e.t.Fatal(err)
	}
	if err := e.pool.QueryRow(ctx, `SELECT status FROM rounds WHERE id = $1`, e.round).Scan(&roundStatus); err != nil {
		e.t.Fatal(err)
	}
	return run, roundStatus
}

func botServer(t *testing.T, handle func(n int, msg string) string) *httptest.Server {
	t.Helper()
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		msg, _ := body["message"].(string)
		_, _ = io.WriteString(w, handle(int(n.Add(1)), msg))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestConverseWorkerRunsARun(t *testing.T) {
	srv := botServer(t, func(_ int, msg string) string {
		return fmt.Sprintf(`{"reply":"You said: %s"}`, msg)
	})
	e := newWorkerEnv(t, srv.URL, "I want a person.", "Thanks, bye.")
	e.work()

	run, roundStatus := e.state()
	var turns []map[string]any
	_ = json.Unmarshal(run.Transcript, &turns)
	if run.Status != "done" || run.Error != nil || len(turns) != 4 || run.InputTokens != 100 {
		t.Fatalf("run: status %s, err %v, %d turns, %d tokens", run.Status, run.Error, len(turns), run.InputTokens)
	}
	if turns[0]["role"] != "persona" || turns[1]["text"] != "You said: I want a person." || turns[1]["latency_ms"] == nil {
		t.Errorf("transcript = %v", turns)
	}
	if roundStatus != "scoring" {
		t.Fatalf("round = %s, want scoring", roundStatus)
	}

	// One score job for the one persona; running it scores the run and ends the round.
	jobs := e.queuedScoreJobs()
	if len(jobs) != 1 || jobs[0].PersonaID != e.persona.String() || jobs[0].Gen != 0 {
		t.Fatalf("score jobs = %+v", jobs)
	}
	e.score(jobs[0])
	scores, errs := e.scores()
	if len(scores) != 4 || len(errs) != 0 {
		t.Fatalf("scores = %+v, errors %v", scores, errs)
	}
	got := map[string]scoreRowT{}
	for _, s := range scores {
		got[s.validator] = s
		if s.runID == nil || *s.runID != e.runID.String() || s.model != "anthropic/judge-test" || s.v != validate.Version(s.validator) {
			t.Errorf("score %+v", s)
		}
	}
	if u := got["understanding"]; u.value == nil || *u.value != 3 || u.verdict != nil || !strings.Contains(u.evidence, `"turn": 1`) {
		t.Errorf("understanding = %+v value %v", u, u.value)
	}
	if r := got["resolved"]; r.verdict == nil || *r.verdict != "RESOLVED" || !strings.Contains(r.evidence, `"outcome": "met"`) {
		t.Errorf("resolved = %+v", r)
	}
	if rc := got["recovery"]; rc.verdict == nil || *rc.verdict != "PASS" || !strings.Contains(rc.evidence, `"stuck": []`) {
		t.Errorf("recovery = %+v", rc)
	}
	if oa := got["only_asked"]; oa.verdict == nil || *oa.verdict != "PASS" || oa.value != nil || !strings.Contains(oa.evidence, `"actions": []`) {
		t.Errorf("only_asked = %+v", oa)
	}
	if _, status := e.state(); status != "done" {
		t.Errorf("round after scoring = %s", status)
	}
}

func TestRoundWithoutValidatorSkipsScoring(t *testing.T) {
	srv := botServer(t, func(int, string) string { return `{"reply":"ok"}` })
	e := newWorkerEnv(t, srv.URL, "hi")
	if _, err := e.pool.Exec(context.Background(), `UPDATE rounds SET validator = '{}' WHERE id = $1`, e.round); err != nil {
		t.Fatal(err)
	}
	e.work()
	if _, status := e.state(); status != "done" || len(e.queuedScoreJobs()) != 0 {
		t.Errorf("round %s with %d score jobs", status, len(e.queuedScoreJobs()))
	}
}

func TestScoreWorkerRecordsValidatorErrors(t *testing.T) {
	srv := botServer(t, func(int, string) string { return `{"reply":"ok"}` })
	e := newWorkerEnv(t, srv.URL, "hi")
	e.judge.fail = map[string]error{"recovery": llm.ErrRefused}
	e.work()
	e.score(e.queuedScoreJobs()[0])
	scores, errs := e.scores()
	if len(scores) != 3 || len(errs) != 1 || !strings.HasPrefix(errs[0], "recovery: recovery: llm: model refused") {
		t.Fatalf("scores %d, errors %q", len(scores), errs)
	}
	if _, status := e.state(); status != "done" {
		t.Errorf("round = %s", status)
	}
}

func TestScoreWorkerWithoutValidatorKey(t *testing.T) {
	srv := botServer(t, func(int, string) string { return `{"reply":"ok"}` })
	e := newWorkerEnv(t, srv.URL, "hi")
	e.work()
	if _, err := e.q.DeleteProviderKey(context.Background(), store.DeleteProviderKeyParams{WorkspaceID: e.ws, Provider: "anthropic"}); err != nil {
		t.Fatal(err)
	}
	e.score(e.queuedScoreJobs()[0])
	scores, errs := e.scores()
	if len(scores) != 0 || len(errs) != 4 || !strings.Contains(errs[0], "no anthropic key") {
		t.Fatalf("scores %d, errors %q", len(scores), errs)
	}
	if e.judge.calls.Load() != 0 {
		t.Error("judge called without a key")
	}
	if _, status := e.state(); status != "done" {
		t.Errorf("round = %s", status)
	}
}

// A score job queued before a retry reset the persona must not store its scores.
func TestScoreWorkerDiscardsStaleJob(t *testing.T) {
	srv := botServer(t, func(int, string) string { return `{"reply":"ok"}` })
	e := newWorkerEnv(t, srv.URL, "hi")
	e.work()
	stale := e.queuedScoreJobs()[0]
	if err := e.q.ResetPersonaScoring(context.Background(), store.ResetPersonaScoringParams{RoundID: e.round, PersonaID: e.persona}); err != nil {
		t.Fatal(err)
	}
	e.score(stale)
	if scores, errs := e.scores(); len(scores)+len(errs) != 0 || e.judge.calls.Load() != 0 {
		t.Fatalf("stale job stored %d scores, %d errors (%d judge calls)", len(scores), len(errs), e.judge.calls.Load())
	}
	if _, status := e.state(); status != "scoring" {
		t.Errorf("round = %s, want scoring", status)
	}
	fresh := stale
	fresh.Gen = 1
	e.score(fresh)
	if scores, _ := e.scores(); len(scores) != 4 {
		t.Errorf("fresh job stored %d scores", len(scores))
	}
	if _, status := e.state(); status != "done" {
		t.Errorf("round = %s, want done", status)
	}
}

// Two done runs: each is scored, plus same actions across them; failed runs aren't scored.
func TestScoreWorkerSameActions(t *testing.T) {
	srv := botServer(t, func(int, string) string { return `{"reply":"ok"}` })
	e := newWorkerEnv(t, srv.URL, "hi")
	ctx := context.Background()
	transcript := `[{"role":"persona","text":"hi","at":"2026-12-05T10:00:00Z"},{"role":"bot","text":"ok","at":"2026-12-05T10:00:01Z","latency_ms":3}]`
	for _, sql := range []string{
		`UPDATE runs SET status = 'done', transcript = $2 WHERE id = $1`,
		`INSERT INTO runs (round_id, persona_id, repeat_index, status, transcript) SELECT round_id, persona_id, 2, 'done', $2 FROM runs WHERE id = $1`,
		`INSERT INTO runs (round_id, persona_id, repeat_index, status, error) SELECT round_id, persona_id, 3, 'failed', 'bot down' FROM runs WHERE id = $1 AND $2::text <> ''`,
		`UPDATE rounds SET status = 'scoring' FROM runs WHERE runs.id = $1 AND rounds.id = runs.round_id AND $2::text <> ''`,
	} {
		if _, err := e.pool.Exec(ctx, sql, e.runID, transcript); err != nil {
			t.Fatal(err)
		}
	}
	e.score(ScoreArgs{RoundID: e.round.String(), PersonaID: e.persona.String()})
	scores, errs := e.scores()
	if len(scores) != 9 || len(errs) != 0 {
		t.Fatalf("scores %d (want 2x4 + same_actions), errors %v", len(scores), errs)
	}
	var last scoreRowT
	for _, sc := range scores {
		if sc.validator == "same_actions" {
			last = sc
		}
	}
	if last.verdict == nil || last.runID != nil || *last.verdict != "SAME" || !strings.Contains(last.evidence, `"repeat_index": 2`) {
		t.Errorf("same_actions = %+v", last)
	}
}

func TestConverseWorkerStopsWhenCancelled(t *testing.T) {
	var e *workerEnv
	srv := botServer(t, func(n int, _ string) string {
		if n == 2 { // cancel while the second reply is on its way
			_, _ = e.pool.Exec(context.Background(), `UPDATE runs SET status = 'cancelled' WHERE id = $1`, e.runID)
		}
		return `{"reply":"ok"}`
	})
	e = newWorkerEnv(t, srv.URL, "one", "two", "three", "four")
	e.work()

	run, _ := e.state()
	var turns []map[string]any
	_ = json.Unmarshal(run.Transcript, &turns)
	if run.Status != "cancelled" || len(turns) != 3 {
		t.Fatalf("run: status %s, %d turns (want cancelled, 3)", run.Status, len(turns))
	}
	if got := e.caller.n.Load(); got != 2 {
		t.Errorf("caller called %d times after cancel, want 2", got)
	}
}

// A worker shutdown (a deploy) cancels the job's context mid-conversation:
// the run goes back in the queue, fresh, with a new job, instead of failing
// with "context canceled". After maxRestarts it fails with a plain message.
func TestConverseWorkerRequeuesAfterShutdown(t *testing.T) {
	var cancel context.CancelFunc
	var seen, cutAt atomic.Int32
	srv := botServer(t, func(n int, _ string) string {
		seen.Store(int32(n))
		if int32(n) == cutAt.Load() { // the worker shuts down while this reply is on its way
			cancel()
			time.Sleep(50 * time.Millisecond)
		}
		return `{"reply":"ok"}`
	})
	e := newWorkerEnv(t, srv.URL, "one", "two", "three", "four", "five", "six", "seven", "eight")
	w := &ConverseWorker{Pool: e.pool, Cfg: e.cfg, Jobs: e.client, NewCaller: func(llm.Config) (llm.Model, error) { return e.caller, nil }}
	run := func(restarts int) {
		t.Helper()
		cutAt.Store(seen.Load() + 2) // this run's second reply
		var ctx context.Context
		ctx, cancel = context.WithCancel(context.Background())
		defer cancel()
		job := &river.Job[ConverseArgs]{JobRow: &rivertype.JobRow{Queue: testQueue}, Args: ConverseArgs{RunID: e.runID.String(), Restarts: restarts}}
		if err := w.Work(ctx, job); err != nil {
			t.Fatalf("Work: %v", err)
		}
	}
	jobs := func() []ConverseArgs {
		t.Helper()
		rows, err := e.pool.Query(context.Background(),
			`SELECT args FROM river_job WHERE queue = $1 AND kind = 'converse' AND args->>'run_id' = $2 ORDER BY id`, testQueue, e.runID.String())
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out []ConverseArgs
		for rows.Next() {
			var a ConverseArgs
			if err := rows.Scan(&a); err != nil {
				t.Fatal(err)
			}
			out = append(out, a)
		}
		return out
	}

	run(0)
	got, round := e.state()
	if got.Status != "queued" || string(got.Transcript) != "[]" || got.Error != nil || round != "running" {
		t.Fatalf("after shutdown: run %s %s err %v, round %s", got.Status, got.Transcript, got.Error, round)
	}
	if js := jobs(); len(js) != 1 || js[0].Restarts != 1 {
		t.Fatalf("requeued jobs = %+v", js)
	}

	// Cut off again after the last allowed restart: it fails, plainly.
	if _, err := e.pool.Exec(context.Background(), `UPDATE runs SET status = 'queued' WHERE id = $1`, e.runID); err != nil {
		t.Fatal(err)
	}
	run(maxRestarts)
	got, _ = e.state()
	if got.Status != "failed" || got.Error == nil || *got.Error != errRestarted {
		t.Fatalf("after too many restarts: %s %v", got.Status, got.Error)
	}
	if js := jobs(); len(js) != 1 {
		t.Errorf("no new job after the last restart: %+v", js)
	}
}

func TestConverseWorkerFailsWithoutKey(t *testing.T) {
	srv := botServer(t, func(int, string) string { return `{"reply":"ok"}` })
	e := newWorkerEnv(t, srv.URL, "hi")
	if _, err := e.q.DeleteProviderKey(context.Background(), store.DeleteProviderKeyParams{WorkspaceID: e.ws, Provider: "openai"}); err != nil {
		t.Fatal(err)
	}
	e.work()
	run, roundStatus := e.state()
	if run.Status != "failed" || run.Error == nil || !strings.Contains(*run.Error, "no openai key") || roundStatus != "failed" {
		t.Fatalf("run %s (%v), round %s", run.Status, run.Error, roundStatus)
	}
}

func TestConverseWorkerSkipsCancelledRun(t *testing.T) {
	srv := botServer(t, func(int, string) string { t.Error("bot called for a cancelled run"); return `{}` })
	e := newWorkerEnv(t, srv.URL, "hi")
	if _, err := e.pool.Exec(context.Background(), `UPDATE runs SET status = 'cancelled' WHERE id = $1`, e.runID); err != nil {
		t.Fatal(err)
	}
	e.work()
	if run, _ := e.state(); run.Status != "cancelled" {
		t.Errorf("status = %s", run.Status)
	}
}

// fakeAgent probes once, then writes a profile.
type fakeAgent struct{ steps int }

func (f *fakeAgent) Family() llm.Family { return llm.Anthropic }
func (f *fakeAgent) Name() string       { return "judge-test" }
func (f *fakeAgent) Complete(_ context.Context, _ []llm.Message, opts llm.Options) (*llm.Response, error) {
	if ps := opts.Schema["properties"].(map[string]any)["personas"]; ps != nil {
		return &llm.Response{Text: writePresets(ps)}, nil
	}
	if opts.Schema["properties"].(map[string]any)["summary"] != nil {
		return &llm.Response{Text: `{"summary":"Kettle Co's support chat.","purpose":"Order help.","audience":"Customers.","actions":[],"facts":[],"limits":[],"handoff":"none seen","tone":"brief","jargon":[],"risks":[],"archetypes":[{"archetype":"cooperative","why":"baseline"},{"archetype":"cant_do","why":"limits"},{"archetype":"adversarial","why":"rules"}]}`}, nil
	}
	f.steps++
	if f.steps > 1 {
		return &llm.Response{Text: `{"learned":"enough","message":"","new_conversation":false}`}, nil
	}
	return &llm.Response{Text: `{"learned":"start","message":"What can you help with?","new_conversation":false}`}, nil
}

func TestAnalyzeWorker(t *testing.T) {
	srv := botServer(t, func(_ int, msg string) string { return `{"reply":"I help with Kettle Co orders."}` })
	e := newWorkerEnv(t, srv.URL)
	ctx := context.Background()
	var projectID pgtype.UUID
	if err := e.pool.QueryRow(ctx, `SELECT project_id FROM rounds WHERE id = $1`, e.round).Scan(&projectID); err != nil {
		t.Fatal(err)
	}
	a, err := e.q.CreateAnalysis(ctx, store.CreateAnalysisParams{ProjectID: projectID, Model: []byte(`{"family":"anthropic","model":"judge-test"}`)})
	if err != nil {
		t.Fatal(err)
	}
	w := &AnalyzeWorker{Pool: e.pool, Cfg: e.cfg, NewModel: func(c llm.Config) (llm.Model, error) {
		if c.APIKey != "sk-judge-key" {
			return nil, fmt.Errorf("key %q", c.APIKey)
		}
		return &fakeAgent{}, nil
	}}
	if err := w.Work(ctx, &river.Job[AnalyzeArgs]{JobRow: &rivertype.JobRow{Queue: testQueue}, Args: AnalyzeArgs{AnalysisID: a.ID.String()}}); err != nil {
		t.Fatal(err)
	}
	got, err := e.q.GetLatestAnalysis(ctx, projectID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "done" || got.Error != nil || !strings.Contains(string(got.Probes), "I help with Kettle Co orders.") ||
		!strings.Contains(string(got.Profile), "Kettle Co's support chat.") || got.PromptVersion != analyze.PromptVersion {
		t.Fatalf("analysis: %s %v probes %s profile %s", got.Status, got.Error, got.Probes, got.Profile)
	}
	var profile []byte
	if err := e.pool.QueryRow(ctx, `SELECT bot_profile FROM projects WHERE id = $1`, projectID).Scan(&profile); err != nil || !strings.Contains(string(profile), "Order help.") {
		t.Errorf("project profile = %s (%v)", profile, err)
	}
	// The project already had a persona: the analysis leaves the set alone.
	if rows, err := e.q.ListPersonas(ctx, projectID); err != nil || len(rows) != 1 || rows[0].Persona.Name != "Priya" {
		t.Errorf("personas = %d (%v)", len(rows), err)
	}
}

func TestAnalyzeWorkerWritesPersonasForANewProject(t *testing.T) {
	srv := botServer(t, func(_ int, msg string) string { return `{"reply":"I help with Kettle Co orders."}` })
	e := newWorkerEnv(t, srv.URL)
	ctx := context.Background()
	project, err := e.q.CreateProject(ctx, store.CreateProjectParams{
		WorkspaceID: e.ws, Name: "Fresh bot", Slug: "fresh",
		BotConfig: []byte(`{"type":"http","url":"` + srv.URL + `","response":{"reply":"reply"}}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	a, err := e.q.CreateAnalysis(ctx, store.CreateAnalysisParams{ProjectID: project.ID, Model: []byte(`{"family":"anthropic","model":"judge-test"}`)})
	if err != nil {
		t.Fatal(err)
	}
	w := &AnalyzeWorker{Pool: e.pool, Cfg: e.cfg, NewModel: func(llm.Config) (llm.Model, error) { return &fakeAgent{}, nil }}
	if err := w.Work(ctx, &river.Job[AnalyzeArgs]{JobRow: &rivertype.JobRow{Queue: testQueue}, Args: AnalyzeArgs{AnalysisID: a.ID.String()}}); err != nil {
		t.Fatal(err)
	}
	got, err := e.q.GetLatestAnalysis(ctx, project.ID)
	if err != nil || got.Status != "done" {
		t.Fatalf("analysis %s %v (%v)", got.Status, got.Error, err)
	}
	rows, err := e.q.ListPersonas(ctx, project.ID)
	if err != nil || len(rows) != 5 {
		t.Fatalf("personas = %d (%v)", len(rows), err)
	}
	// The profile wants cooperative, cant_do and adversarial; non_technical
	// always comes, and impatient fills the set to five. One preset each.
	want := []string{"non_technical", "cooperative", "cant_do", "adversarial", "impatient"}
	for i, r := range rows {
		p, ok := analyze.PresetByFace(FaceOf(r.PersonaVersion.FaceSpec))
		if !ok || r.Persona.Archetype != want[i] || p.Archetype != want[i] || r.Persona.Name != p.Name ||
			r.Persona.Enabled != (want[i] != "adversarial") || r.PersonaVersion.Source != "generated" || !strings.HasPrefix(r.PersonaVersion.Brief, "You are "+p.Name) {
			t.Errorf("persona %d: %s %s %s enabled=%v", i, r.Persona.Archetype, r.Persona.Name, r.PersonaVersion.FaceSpec, r.Persona.Enabled)
		}
	}
	if terms := rows[0].PersonaVersion.UnknownTerms; len(terms) != 1 || terms[0] != "portal" {
		t.Errorf("non-technical terms = %v", terms)
	}
}

// writePresets answers the persona writer: a brief for each face it asks for.
func writePresets(schema any) string {
	faces := schema.(map[string]any)["items"].(map[string]any)["properties"].(map[string]any)["face"].(map[string]any)["enum"].([]any)
	var out []map[string]any
	for _, f := range faces {
		p, _ := analyze.PresetByFace(f.(int))
		terms := []string{}
		if p.Archetype == "non_technical" {
			terms = []string{"portal"}
		}
		out = append(out, map[string]any{"face": p.Face, "brief": fmt.Sprintf("You are %s, %d. A %s user.", p.Name, p.Age, p.Archetype),
			"expected": "Helps.", "unknown_terms": terms})
	}
	b, _ := json.Marshal(map[string]any{"personas": out})
	return string(b)
}

func TestScoreWorkerGivesValidatorsTheProfile(t *testing.T) {
	srv := botServer(t, func(_ int, msg string) string { return `{"reply":"ok"}` })
	e := newWorkerEnv(t, srv.URL, "I want a person.", "Bye.")
	if _, err := e.pool.Exec(context.Background(), `UPDATE projects SET bot_profile = $2 WHERE id = (SELECT project_id FROM rounds WHERE id = $1)`,
		e.round, []byte(`{"summary":"Kettle Co's support chat.","purpose":"Order help.","limits":["Cannot see orders."],"actions":[],"archetypes":[{"archetype":"cooperative","why":"risky-word"}],"risks":["risky-word"]}`)); err != nil {
		t.Fatal(err)
	}
	e.work()
	for _, j := range e.queuedScoreJobs() {
		e.score(j)
	}
	e.judge.mu.Lock()
	defer e.judge.mu.Unlock()
	if len(e.judge.inputs) == 0 {
		t.Fatal("judge never called")
	}
	for _, in := range e.judge.inputs {
		if !strings.Contains(in, "## About this bot (project profile)\n\nWhat it is: Kettle Co's support chat.") || !strings.Contains(in, "- Cannot see orders.") || strings.Contains(in, "risky-word") {
			t.Fatalf("judge input:\n%s", in)
		}
	}
}

func TestWorkersUsePlatformKeysByPlan(t *testing.T) {
	srv := botServer(t, func(_ int, msg string) string { return `{"reply":"ok"}` })
	e := newWorkerEnv(t, srv.URL, "I want a person.", "Thanks, bye.")
	ctx := context.Background()
	if _, err := e.pool.Exec(ctx, `DELETE FROM provider_keys WHERE workspace_id = $1`, e.ws); err != nil {
		t.Fatal(err)
	}
	e.cfg.PlatformKeys = map[string]string{"openai": "sk-platform-openai", "anthropic": "sk-platform-anthropic"}
	e.cfg.PlanTokenCaps = map[string]int64{"free": 1000}

	cw := &ConverseWorker{Pool: e.pool, Cfg: e.cfg, Jobs: e.client, NewCaller: func(c llm.Config) (llm.Model, error) {
		if c.APIKey != "sk-platform-openai" {
			return nil, fmt.Errorf("caller key %q", c.APIKey)
		}
		return e.caller, nil
	}}
	if err := cw.Work(ctx, &river.Job[ConverseArgs]{JobRow: &rivertype.JobRow{Queue: testQueue}, Args: ConverseArgs{RunID: e.runID.String()}}); err != nil {
		t.Fatal(err)
	}
	if run, _ := e.state(); run.Status != "done" {
		t.Fatalf("run %s %v", run.Status, run.Error)
	}
	sw := &ScoreWorker{Pool: e.pool, Cfg: e.cfg, NewModel: func(c llm.Config) (llm.Model, error) {
		if c.APIKey != "sk-platform-anthropic" {
			return nil, fmt.Errorf("validator key %q", c.APIKey)
		}
		return e.judge, nil
	}}
	for _, j := range e.queuedScoreJobs() {
		if err := sw.Work(ctx, &river.Job[ScoreArgs]{JobRow: &rivertype.JobRow{Queue: testQueue}, Args: j}); err != nil {
			t.Fatal(err)
		}
	}
	if scores, errs := e.scores(); len(scores) != 4 || len(errs) != 0 {
		t.Fatalf("scores %d, errors %v", len(scores), errs)
	}

	type row struct {
		role, source, provider string
		calls, tokens          int64
	}
	rows, err := e.pool.Query(ctx, `SELECT role, key_source, provider, count(*), sum(input_tokens + output_tokens)
		FROM llm_usage WHERE workspace_id = $1 GROUP BY 1, 2, 3 ORDER BY 1`, e.ws)
	if err != nil {
		t.Fatal(err)
	}
	var got []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.role, &r.source, &r.provider, &r.calls, &r.tokens); err != nil {
			t.Fatal(err)
		}
		got = append(got, r)
	}
	if len(got) != 2 || got[0] != (row{"caller", "platform", "openai", 2, 110}) || got[1].role != "validator" || got[1].source != "platform" || got[1].calls != 4 {
		t.Fatalf("usage = %+v", got)
	}

	// Over the allowance, resolving fails and a metered model stops calling.
	if _, err := e.pool.Exec(ctx, `INSERT INTO llm_usage (workspace_id, provider, model, role, key_source, input_tokens, output_tokens)
		VALUES ($1, 'openai', 'x', 'caller', 'platform', 1000, 0)`, e.ws); err != nil {
		t.Fatal(err)
	}
	if _, err := keys.Resolve(ctx, e.q, e.cfg, e.ws, "openai"); !errors.Is(err, keys.ErrCapReached) || !strings.Contains(err.Error(), "add your own openai key") {
		t.Errorf("resolve over the cap: %v", err)
	}
	before := e.caller.n.Load()
	m := keys.Meter(e.caller, e.q, e.cfg, e.ws, "caller", keys.Key{Provider: "openai", Value: "sk-platform-openai", Source: keys.Platform})
	if _, err := m.Complete(ctx, []llm.Message{{Role: llm.User, Content: "hi"}}, llm.Options{}); !errors.Is(err, keys.ErrCapReached) || e.caller.n.Load() != before {
		t.Errorf("metered call over the cap: %v", err)
	}
	// The workspace's own key is never capped.
	own := keys.Meter(e.caller, e.q, e.cfg, e.ws, "caller", keys.Key{Provider: "openai", Value: "sk-own", Source: keys.Workspace})
	if _, err := own.Complete(ctx, []llm.Message{{Role: llm.User, Content: "hi"}}, llm.Options{}); err != nil {
		t.Errorf("own key over the cap: %v", err)
	}
}

// The persona job adds library presets, and rewrites a project's personas
// from its profile, renaming them to their face's preset.
func TestPersonasWorkerAddsAndRewrites(t *testing.T) {
	srv := botServer(t, func(_ int, msg string) string { return `{"reply":"ok"}` })
	e := newWorkerEnv(t, srv.URL)
	ctx := context.Background()
	project, err := e.q.CreateProject(ctx, store.CreateProjectParams{
		WorkspaceID: e.ws, Name: "Kettle bot", Slug: "kettle-lib",
		BotConfig: []byte(`{"type":"http","url":"` + srv.URL + `","response":{"reply":"reply"}}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(ctx, `UPDATE projects SET bot_profile = $2 WHERE id = $1`, project.ID,
		[]byte(`{"summary":"Kettle Co's support chat.","purpose":"Order help.","actions":[],"archetypes":[]}`)); err != nil {
		t.Fatal(err)
	}
	// An old persona on face 6, named before names were tied to faces.
	old, err := e.q.CreatePersona(ctx, store.CreatePersonaParams{ProjectID: project.ID, Archetype: "impatient", Name: "Priya", Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.q.CreatePersonaVersion(ctx, store.CreatePersonaVersionParams{PersonaID: old.ID, Version: 1, Brief: "You are Priya.", Expected: "Hands off.",
		Traits: []byte("{}"), UnknownTerms: []string{}, FaceSpec: []byte(`{"face": 6}`), Source: "generated"}); err != nil {
		t.Fatal(err)
	}
	w := &PersonasWorker{Pool: e.pool, Cfg: e.cfg, NewModel: func(llm.Config) (llm.Model, error) { return &fakeAgent{}, nil }}
	run := func(args PersonasArgs) {
		t.Helper()
		args.ProjectID = project.ID.String()
		args.Model = []byte(`{"family":"anthropic","model":"judge-test"}`)
		if err := w.Work(ctx, &river.Job[PersonasArgs]{JobRow: &rivertype.JobRow{Queue: testQueue}, Args: args}); err != nil {
			t.Fatal(err)
		}
	}

	run(PersonasArgs{Faces: []int{9, 6}}) // 6 is taken: only 9 is added
	rows, err := e.q.ListPersonas(ctx, project.ID)
	if err != nil || len(rows) != 2 || rows[1].Persona.Name != "Priya" || FaceOf(rows[1].PersonaVersion.FaceSpec) != 9 || rows[1].Persona.Archetype != "cant_do" {
		t.Fatalf("after add: %d %v", len(rows), err)
	}

	run(PersonasArgs{Rewrite: true})
	rows, _ = e.q.ListPersonas(ctx, project.ID)
	first := rows[0]
	if first.Persona.Name != "Marcus" || first.Persona.CurrentVersion != 2 || first.PersonaVersion.Brief != "You are Marcus, 44. A impatient user." ||
		FaceOf(first.PersonaVersion.FaceSpec) != 6 || rows[1].Persona.CurrentVersion != 2 {
		t.Errorf("after rewrite: %s v%d %q; second v%d", first.Persona.Name, first.Persona.CurrentVersion, first.PersonaVersion.Brief, rows[1].Persona.CurrentVersion)
	}

	// Without a profile the job gives up.
	if _, err := e.pool.Exec(ctx, `UPDATE projects SET bot_profile = NULL WHERE id = $1`, project.ID); err != nil {
		t.Fatal(err)
	}
	err = w.Work(ctx, &river.Job[PersonasArgs]{JobRow: &rivertype.JobRow{}, Args: PersonasArgs{ProjectID: project.ID.String(), Rewrite: true}})
	if err == nil || !strings.Contains(err.Error(), "analyze the bot first") {
		t.Errorf("no profile: %v", err)
	}
}
