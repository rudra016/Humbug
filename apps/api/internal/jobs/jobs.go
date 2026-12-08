// Package jobs defines the River job kinds and their workers.
package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/rudra016/humbug/apps/api/internal/config"
	"github.com/rudra016/humbug/apps/api/internal/keys"
	"github.com/rudra016/humbug/apps/api/internal/secrets"
	"github.com/rudra016/humbug/apps/api/internal/store"
	"github.com/rudra016/humbug/packages/core/bot"
	"github.com/rudra016/humbug/packages/core/converse"
	"github.com/rudra016/humbug/packages/core/llm"
)

// ConverseArgs runs one conversation: one persona against the bot, one repeat.
type ConverseArgs struct {
	RunID string `json:"run_id"`
	// Restarts counts how often a worker shutdown cut this run off and put
	// it back in the queue (maxRestarts).
	Restarts int `json:"restarts,omitempty"`
}

// maxRestarts is how often a run cut off by a worker shutdown starts again
// before it fails.
const maxRestarts = 2

// errRestarted is the run's error once it has been cut off too often.
const errRestarted = "Humbug restarted while this conversation was running, more than once. Retry the run."

func (ConverseArgs) Kind() string { return "converse" }

// InsertOpts: one attempt. A conversation isn't safe to replay on its own
// (the bot may have acted on it); a failed run is retried by a person.
func (ConverseArgs) InsertOpts() river.InsertOpts { return river.InsertOpts{MaxAttempts: 1} }

// ConverseWorker plays one run with packages/core/converse and stores the
// transcript as it grows.
type ConverseWorker struct {
	river.WorkerDefaults[ConverseArgs]
	Pool *pgxpool.Pool
	Cfg  *config.Config
	// NewCaller builds the caller model; tests swap it. Defaults to llm.New.
	NewCaller func(llm.Config) (llm.Model, error)
	// Jobs queues score jobs when the job's context has no River client (tests).
	Jobs Inserter
}

// Timeout bounds one conversation: max 40 turns at up to a minute per bot reply.
func (w *ConverseWorker) Timeout(*river.Job[ConverseArgs]) time.Duration { return 45 * time.Minute }

func (w *ConverseWorker) Work(ctx context.Context, job *river.Job[ConverseArgs]) error {
	var runID pgtype.UUID
	if err := runID.Scan(job.Args.RunID); err != nil {
		return river.JobCancel(fmt.Errorf("bad run id %q", job.Args.RunID))
	}
	q := store.New(w.Pool)
	info, err := q.GetRunForWork(ctx, runID)
	if errors.Is(err, pgx.ErrNoRows) {
		return river.JobCancel(errors.New("run no longer exists"))
	}
	if err != nil {
		return err
	}
	started, err := q.StartRun(ctx, runID)
	if err != nil {
		return err
	}
	if started == 0 {
		return nil // cancelled before it started
	}
	ctx = keys.WithRound(ctx, info.RoundID)
	// Writes below must land even if the job's context is cancelled (worker
	// shutting down), or the run would stay "running" forever.
	bg := context.WithoutCancel(ctx)
	if err := q.MarkRoundRunning(bg, info.RoundID); err != nil {
		slog.ErrorContext(ctx, "mark round running", "round_id", info.RoundID.String(), "err", err)
	}
	defer func() {
		if err := finishRound(bg, w.Pool, info.RoundID, queueOf(job.JobRow), w.Jobs); err != nil {
			slog.ErrorContext(ctx, "finish round", "round_id", info.RoundID.String(), "err", err)
		}
	}()

	res, setupErr := w.converse(ctx, q, runID, info)
	status, errText := "done", (*string)(nil)
	switch {
	case setupErr != nil:
		status, errText = "failed", ptr(setupErr.Error())
	case !res.OK():
		status, errText = "failed", ptr(res.Error)
	}
	// The job's own context was cancelled: the worker is shutting down (a
	// deploy), not the bot failing or a person cancelling (that cancels the
	// conversation, not the job). Start the run again on the next worker.
	if status == "failed" && errors.Is(ctx.Err(), context.Canceled) {
		if job.Args.Restarts < maxRestarts {
			err := w.requeue(bg, job, runID)
			if err == nil {
				slog.InfoContext(bg, "run requeued after shutdown", "run_id", job.Args.RunID, "restarts", job.Args.Restarts+1)
				return nil
			}
			slog.ErrorContext(bg, "requeue run after shutdown", "run_id", job.Args.RunID, "err", err)
		} else {
			errText = ptr(errRestarted)
		}
	}
	if res == nil {
		res = &converse.Result{}
	}
	transcript := marshalTranscript(res.Transcript)
	if err := q.FinishRun(bg, store.FinishRunParams{
		ID: runID, Status: status, Transcript: transcript,
		InputTokens: int32(res.Usage.InputTokens), OutputTokens: int32(res.Usage.OutputTokens), Error: errText,
	}); err != nil {
		return err
	}
	slog.InfoContext(ctx, "run finished", "run_id", job.Args.RunID, "status", status, "turns", len(res.Transcript), "ended", res.Ended)
	return nil
}

// requeue puts a run cut off by a shutdown back in the queue, fresh, with a
// new job for the next worker. errNotRunning when the run has moved on.
func (w *ConverseWorker) requeue(ctx context.Context, job *river.Job[ConverseArgs], runID pgtype.UUID) error {
	return pgx.BeginFunc(ctx, w.Pool, func(tx pgx.Tx) error {
		n, err := store.New(tx).RequeueInterruptedRun(ctx, runID)
		if err != nil {
			return err
		}
		if n == 0 {
			return errNotRunning
		}
		var ins Inserter = w.Jobs
		if client, err := river.ClientFromContextSafely[pgx.Tx](ctx); err == nil {
			ins = client
		}
		if ins == nil {
			return errors.New("no River client to queue the run again")
		}
		args := ConverseArgs{RunID: job.Args.RunID, Restarts: job.Args.Restarts + 1}
		opts := args.InsertOpts()
		opts.Queue = queueOf(job.JobRow)
		_, err = ins.InsertManyTx(ctx, tx, []river.InsertManyParams{{Args: args, InsertOpts: &opts}})
		return err
	})
}

var errNotRunning = errors.New("run is no longer running")

// converse sets up the caller and bot and plays the run. A setup error (no key,
// bad bot config) comes back as the second value.
func (w *ConverseWorker) converse(ctx context.Context, q *store.Queries, runID pgtype.UUID, info store.GetRunForWorkRow) (*converse.Result, error) {
	model, err := loadModel(ctx, q, w.Cfg, info.WorkspaceID, info.Caller, "caller", w.NewCaller)
	if err != nil {
		return nil, err
	}

	env, err := secrets.BotEnv(ctx, q, w.Cfg.EncryptionKey, info.ProjectID)
	if err != nil {
		return nil, fmt.Errorf("the project's bot secrets can't be read: %w", err)
	}
	b, err := bot.New(info.BotConfig, bot.Options{Env: env, DenyPrivateNetworks: !w.Cfg.AllowPrivateBotURLs})
	if err != nil {
		return nil, fmt.Errorf("the bot config can't be used for hosted runs: %w", err)
	}

	persona := converse.ParsePersona(info.Brief, info.PersonaName)
	persona.Name, persona.Title, persona.Hidden = info.PersonaName, info.PersonaName, info.Expected
	persona.UnknownTerms = info.UnknownTerms
	runName := fmt.Sprintf("%s-r%d-%s", info.Archetype, info.RepeatIndex, runID.String()[:8])

	// Save the transcript after every line, so the UI can follow along. When
	// the save finds the run is no longer running (cancelled), stop.
	convCtx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	var turns []converse.Turn
	onTurn := func(t converse.Turn) {
		turns = append(turns, t)
		n, err := q.SaveRunTranscript(ctx, store.SaveRunTranscriptParams{ID: runID, Transcript: marshalTranscript(turns)})
		if err == nil && n == 0 {
			stop(errors.New("run cancelled"))
		}
	}
	res, _ := converse.Run(convCtx, model, b, persona, converse.Setup{
		About: info.ProjectName, Channel: "chat", MaxTurns: int(info.MaxTurns), Run: runName,
	}, onTurn)
	return res, nil
}

func marshalTranscript(turns []converse.Turn) []byte {
	if turns == nil {
		turns = []converse.Turn{}
	}
	b, _ := json.Marshal(turns)
	return b
}

func ptr[T any](v T) *T { return &v }

// loadModel builds the round's caller or validator model from its
// {family, model} spec and the workspace's key for that family.
// maxRetries per family: Groq's free tier is a few calls a minute per model,
// and each 429 says how long to wait, so a call may need several tries.
var maxRetries = map[string]int{"anthropic": 4, "openai": 4, "gemini": 4, "groq": 8}

func loadModel(ctx context.Context, q *store.Queries, cfg *config.Config, workspaceID string, spec []byte, role string,
	newModel func(llm.Config) (llm.Model, error)) (llm.Model, error) {
	var m struct {
		Family string `json:"family"`
		Model  string `json:"model"`
	}
	if err := json.Unmarshal(spec, &m); err != nil || m.Family == "" {
		return nil, fmt.Errorf("the round has no %s model", role)
	}
	// The workspace's key, else the platform's while the plan allows.
	key, err := keys.Resolve(ctx, q, cfg, workspaceID, m.Family)
	if err != nil {
		return nil, err
	}
	if newModel == nil {
		newModel = llm.New
	}
	model, err := newModel(llm.Config{Family: llm.Family(m.Family), Model: m.Model, APIKey: key.Value, MaxRetries: maxRetries[m.Family]})
	if err != nil {
		return nil, err
	}
	model = keys.Meter(model, q, cfg, workspaceID, role, key)
	return llm.Limit(model, workspaceID+"/"+m.Family, cfg.LLMConcurrency[m.Family]), nil
}

func queueOf(row *rivertype.JobRow) string {
	if row == nil || row.Queue == "" {
		return river.QueueDefault
	}
	return row.Queue
}

// Workers registers every worker. The hosted worker and the local runner use it.
func Workers(pool *pgxpool.Pool, cfg *config.Config) *river.Workers {
	w := river.NewWorkers()
	river.AddWorker(w, &ConverseWorker{Pool: pool, Cfg: cfg})
	river.AddWorker(w, &ScoreWorker{Pool: pool, Cfg: cfg})
	river.AddWorker(w, &AnalyzeWorker{Pool: pool, Cfg: cfg})
	river.AddWorker(w, &PersonasWorker{Pool: pool, Cfg: cfg})
	river.AddWorker(w, &TriageWorker{Pool: pool, Cfg: cfg})
	return w
}
