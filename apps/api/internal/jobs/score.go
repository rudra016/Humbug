package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/rudra016/humbug/apps/api/internal/config"
	"github.com/rudra016/humbug/apps/api/internal/keys"
	"github.com/rudra016/humbug/apps/api/internal/store"
	"github.com/rudra016/humbug/packages/core/analyze"
	"github.com/rudra016/humbug/packages/core/converse"
	"github.com/rudra016/humbug/packages/core/llm"
	"github.com/rudra016/humbug/packages/core/validate"
)

// ScoreArgs scores one persona of a round: every validator on each of its
// done runs, then same actions across them. Gen is the persona's score_gen
// when the job was queued; a retry since then makes the job a no-op.
type ScoreArgs struct {
	RoundID   string `json:"round_id"`
	PersonaID string `json:"persona_id"`
	Gen       int32  `json:"gen"`
}

func (ScoreArgs) Kind() string { return "score_persona" }

// InsertOpts: validators have no side effects, so a crashed job can run again.
func (ScoreArgs) InsertOpts() river.InsertOpts { return river.InsertOpts{MaxAttempts: 3} }

// Inserter is what enqueuing needs from a River client.
type Inserter interface {
	InsertManyTx(ctx context.Context, tx pgx.Tx, params []river.InsertManyParams) ([]*rivertype.JobInsertResult, error)
}

// finishRound moves a round on once its last run has finished, and queues
// the score jobs if it went to scoring. Jobs go in through the River client in
// the job's context, else through fallback (tests).
func finishRound(ctx context.Context, pool *pgxpool.Pool, roundID pgtype.UUID, queue string, fallback Inserter) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		q := store.New(tx)
		status, err := q.FinishRoundIfDone(ctx, roundID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // runs still going, or another worker moved the round
		}
		if err != nil || status != "scoring" {
			return err
		}
		var ins Inserter = fallback
		if client, err := river.ClientFromContextSafely[pgx.Tx](ctx); err == nil {
			ins = client
		}
		if ins == nil {
			return errors.New("can't queue scoring: no River client")
		}
		return EnqueueScoring(ctx, tx, ins, roundID, queue)
	})
}

// EnqueueScoring queues a score job for every persona of a scoring round that
// isn't scored yet, inside tx. With none left, it finishes the round.
func EnqueueScoring(ctx context.Context, tx pgx.Tx, ins Inserter, roundID pgtype.UUID, queue string) error {
	q := store.New(tx)
	personas, err := q.ListUnscoredPersonas(ctx, roundID)
	if err != nil {
		return err
	}
	if len(personas) == 0 {
		return finishScoring(ctx, tx, ins, roundID, queue)
	}
	params := make([]river.InsertManyParams, 0, len(personas))
	for _, p := range personas {
		args := ScoreArgs{RoundID: roundID.String(), PersonaID: p.PersonaID.String(), Gen: p.ScoreGen}
		opts := args.InsertOpts()
		if queue != "" {
			opts.Queue = queue
		}
		params = append(params, river.InsertManyParams{Args: args, InsertOpts: &opts})
	}
	_, err = ins.InsertManyTx(ctx, tx, params)
	return err
}

// finishScoring marks a scoring round done once every persona is scored, and
// queues its triage in the same transaction.
func finishScoring(ctx context.Context, tx pgx.Tx, ins Inserter, roundID pgtype.UUID, queue string) error {
	n, err := store.New(tx).FinishScoringIfDone(ctx, roundID)
	if err != nil || n == 0 {
		return err
	}
	return enqueueTriage(ctx, tx, ins, roundID, queue)
}

// ScoreWorker runs the validators for one persona and stores the scores.
type ScoreWorker struct {
	river.WorkerDefaults[ScoreArgs]
	Pool *pgxpool.Pool
	Cfg  *config.Config
	// NewModel builds the validator model; tests swap it. Defaults to llm.New.
	NewModel func(llm.Config) (llm.Model, error)
	// Jobs queues triage when the River client isn't in the context (tests).
	Jobs Inserter
}

// Timeout: up to 10 runs, each three validator calls of a minute or two.
func (w *ScoreWorker) Timeout(*river.Job[ScoreArgs]) time.Duration { return 15 * time.Minute }

// At most this many of a persona's runs are scored at once (3 calls each).
const scoreParallelRuns = 3

type scoreError struct {
	runID     pgtype.UUID
	validator string
	err       error
}

func (w *ScoreWorker) Work(ctx context.Context, job *river.Job[ScoreArgs]) error {
	var roundID, personaID pgtype.UUID
	if roundID.Scan(job.Args.RoundID) != nil || personaID.Scan(job.Args.PersonaID) != nil {
		return river.JobCancel(fmt.Errorf("bad ids %+v", job.Args))
	}
	q := store.New(w.Pool)
	in, err := q.GetScoringInput(ctx, store.GetScoringInputParams{RoundID: roundID, PersonaID: personaID})
	if errors.Is(err, pgx.ErrNoRows) {
		return river.JobCancel(errors.New("round or persona no longer exists"))
	}
	if err != nil {
		return err
	}
	if in.ScoreGen != job.Args.Gen || in.ScoredAt.Valid {
		return nil // reset by a retry, or already scored
	}
	ctx = keys.WithRound(ctx, roundID)
	runs, err := q.ListDoneRunsForPersona(ctx, store.ListDoneRunsForPersonaParams{RoundID: roundID, PersonaID: personaID})
	if err != nil {
		return err
	}

	scores, failures := w.score(ctx, q, in, runs)
	if err := ctx.Err(); err != nil {
		return err // shutting down or timed out: run again rather than store errors
	}

	stale := errors.New("stale")
	err = pgx.BeginFunc(context.WithoutCancel(ctx), w.Pool, func(tx pgx.Tx) error {
		tq := store.New(tx)
		ids := store.DeletePersonaScoresParams{RoundID: roundID, PersonaID: personaID}
		if err := tq.DeletePersonaScores(ctx, ids); err != nil {
			return err
		}
		if err := tq.DeletePersonaScoreErrors(ctx, store.DeletePersonaScoreErrorsParams(ids)); err != nil {
			return err
		}
		for _, s := range scores {
			if err := tq.InsertScore(ctx, scoreRow(roundID, personaID, s)); err != nil {
				return err
			}
		}
		for _, f := range failures {
			if err := tq.InsertScoreError(ctx, store.InsertScoreErrorParams{
				RoundID: roundID, PersonaID: personaID, RunID: f.runID, Validator: f.validator, Error: f.err.Error(),
			}); err != nil {
				return err
			}
		}
		n, err := tq.MarkPersonaScored(ctx, store.MarkPersonaScoredParams{RoundID: roundID, PersonaID: personaID, ScoreGen: job.Args.Gen})
		if err != nil {
			return err
		}
		if n == 0 {
			return stale
		}
		var ins Inserter = w.Jobs
		if client, err := river.ClientFromContextSafely[pgx.Tx](ctx); err == nil {
			ins = client
		}
		return finishScoring(ctx, tx, ins, roundID, queueOf(job.JobRow))
	})
	if errors.Is(err, stale) {
		slog.InfoContext(ctx, "scores discarded: persona was reset", "round_id", job.Args.RoundID, "persona_id", job.Args.PersonaID)
		return nil
	}
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "persona scored", "round_id", job.Args.RoundID, "persona_id", job.Args.PersonaID,
		"runs", len(runs), "scores", len(scores), "errors", len(failures))
	return nil
}

// score runs every validator. A validator that fails becomes a scoreError;
// so does a model that can't be built, once per validator.
func (w *ScoreWorker) score(ctx context.Context, q *store.Queries, in store.GetScoringInputRow, runs []store.ListDoneRunsForPersonaRow) ([]*validate.Score, []scoreError) {
	if len(runs) == 0 {
		return nil, nil
	}
	ts := make([]validate.Transcript, len(runs))
	for i, r := range runs {
		var turns []converse.Turn
		_ = json.Unmarshal(r.Transcript, &turns)
		ts[i] = validate.Transcript{RunID: r.ID.String(), RepeatIndex: int(r.RepeatIndex), Turns: turns}
	}

	model, err := loadModel(ctx, q, w.Cfg, in.WorkspaceID, in.Validator, "validator", w.NewModel)
	if err != nil {
		var failures []scoreError
		for _, v := range validate.PerRun {
			failures = append(failures, scoreError{validator: v, err: err})
		}
		if len(ts) >= 2 {
			failures = append(failures, scoreError{validator: validate.SameActions, err: err})
		}
		return nil, failures
	}
	c := validate.Case{
		About: in.ProjectName, Persona: in.PersonaName,
		Brief: in.Brief, Expected: in.Expected, UnknownTerms: in.UnknownTerms,
		Project: projectContext(in.BotProfile),
	}

	var (
		mu       sync.Mutex
		scores   []*validate.Score
		failures []scoreError
		wg       sync.WaitGroup
		sem      = make(chan struct{}, scoreParallelRuns)
	)
	record := func(runID pgtype.UUID, validator string, s *validate.Score, err error) {
		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			failures = append(failures, scoreError{runID: runID, validator: validator, err: err})
			return
		}
		scores = append(scores, s)
	}
	for i, t := range ts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			for _, res := range validate.Run(ctx, model, c, t) {
				record(runs[i].ID, res.Validator, res.Score, res.Err)
			}
		}()
	}
	if len(ts) >= 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s, err := validate.Same(ctx, model, c, ts)
			record(pgtype.UUID{}, validate.SameActions, s, err)
		}()
	}
	wg.Wait()
	return scores, failures
}

func scoreRow(roundID, personaID pgtype.UUID, s *validate.Score) store.InsertScoreParams {
	p := store.InsertScoreParams{
		RoundID: roundID, PersonaID: personaID, Validator: s.Validator, Reason: s.Reason,
		Model: s.Model, PromptVersion: s.PromptVersion, Raw: s.Raw,
	}
	if s.RunID != "" {
		_ = p.RunID.Scan(s.RunID)
	}
	if s.Verdict != "" {
		p.Verdict = &s.Verdict
	}
	if s.Value != 0 {
		v := int32(s.Value)
		p.Value = &v
	}
	p.Evidence, _ = json.Marshal(s.Evidence)
	if !json.Valid(p.Raw) {
		p.Raw, _ = json.Marshal(map[string]string{"text": string(s.Raw)})
	}
	return p
}

// projectContext is the project profile as the validators read it; empty
// before the project has been analyzed.
func projectContext(raw []byte) string {
	if len(raw) == 0 {
		return ""
	}
	var p analyze.Profile
	if json.Unmarshal(raw, &p) != nil {
		return ""
	}
	return p.ValidatorContext()
}
