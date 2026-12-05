package jobs

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/rudra016/humbug/apps/api/internal/config"
	"github.com/rudra016/humbug/apps/api/internal/db"
	"github.com/rudra016/humbug/apps/api/internal/secrets"
	"github.com/rudra016/humbug/apps/api/internal/store"
	"github.com/rudra016/humbug/packages/core/llm"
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

type workerEnv struct {
	t      *testing.T
	pool   *pgxpool.Pool
	q      *store.Queries
	cfg    *config.Config
	ws     string
	runID  pgtype.UUID
	round  pgtype.UUID
	caller *fakeCaller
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

	q := store.New(pool)
	suffix := fmt.Sprint(time.Now().UnixNano())
	e := &workerEnv{t: t, pool: pool, q: q, cfg: &c, ws: "org_w" + suffix, caller: &fakeCaller{lines: lines}}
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
	})

	ct, wrapped, err := secrets.Seal(master, []byte("sk-test-key"), secrets.ProviderKeyAAD(e.ws, "openai"))
	must(err)
	_, err = q.UpsertProviderKey(ctx, store.UpsertProviderKeyParams{WorkspaceID: e.ws, Provider: "openai", Ciphertext: ct, WrappedDek: wrapped, Last4: "-key"})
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
	round, err := q.CreateRound(ctx, store.CreateRoundParams{ProjectID: project.ID, Label: "R1", Repeats: 1, MaxTurns: 6, Caller: []byte(`{"family":"openai","model":"gpt-test"}`)})
	must(err)
	_, err = q.PinRoundPersonas(ctx, store.PinRoundPersonasParams{RoundID: round.ID, ProjectID: project.ID})
	must(err)
	runs, err := q.CreateRuns(ctx, store.CreateRunsParams{RoundID: round.ID, Repeats: 1})
	must(err)
	e.runID, e.round = runs[0], round.ID
	return e
}

func (e *workerEnv) work() {
	e.t.Helper()
	w := &ConverseWorker{Pool: e.pool, Cfg: e.cfg, NewCaller: func(c llm.Config) (llm.Model, error) {
		if c.APIKey != "sk-test-key" || c.Model != "gpt-test" {
			return nil, fmt.Errorf("caller built with key %q model %q", c.APIKey, c.Model)
		}
		return e.caller, nil
	}}
	if err := w.Work(context.Background(), &river.Job[ConverseArgs]{Args: ConverseArgs{RunID: e.runID.String()}}); err != nil {
		e.t.Fatalf("Work: %v", err)
	}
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
	if roundStatus != "done" {
		t.Errorf("round = %s, want done", roundStatus)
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
