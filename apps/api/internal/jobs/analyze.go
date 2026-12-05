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

	"github.com/rudra016/humbug/apps/api/internal/config"
	"github.com/rudra016/humbug/apps/api/internal/store"
	"github.com/rudra016/humbug/packages/core/analyze"
	"github.com/rudra016/humbug/packages/core/bot"
	"github.com/rudra016/humbug/packages/core/llm"
)

// AnalyzeArgs runs one project analysis (docs/api.md, Project analysis).
type AnalyzeArgs struct {
	AnalysisID string `json:"analysis_id"`
}

func (AnalyzeArgs) Kind() string { return "analyze" }

// InsertOpts: one attempt. The probes talk to the user's bot; a person can
// start another analysis.
func (AnalyzeArgs) InsertOpts() river.InsertOpts { return river.InsertOpts{MaxAttempts: 1} }

type AnalyzeWorker struct {
	river.WorkerDefaults[AnalyzeArgs]
	Pool *pgxpool.Pool
	Cfg  *config.Config
	// NewModel builds the agent's model; tests swap it. Defaults to llm.New.
	NewModel func(llm.Config) (llm.Model, error)
}

func (w *AnalyzeWorker) Timeout(*river.Job[AnalyzeArgs]) time.Duration { return 5 * time.Minute }

func (w *AnalyzeWorker) Work(ctx context.Context, job *river.Job[AnalyzeArgs]) error {
	var id pgtype.UUID
	if err := id.Scan(job.Args.AnalysisID); err != nil {
		return river.JobCancel(fmt.Errorf("bad analysis id %q", job.Args.AnalysisID))
	}
	q := store.New(w.Pool)
	info, err := q.GetAnalysisForWork(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return river.JobCancel(errors.New("analysis no longer exists"))
	}
	if err != nil {
		return err
	}
	if n, err := q.StartAnalysis(ctx, id); err != nil || n == 0 {
		return err
	}

	bg := context.WithoutCancel(ctx)
	res, runErr := w.analyze(ctx, q, id, info)
	status, errText := "done", (*string)(nil)
	if runErr != nil {
		status, errText = "failed", ptr(runErr.Error())
	}
	if res == nil {
		res = &analyze.Result{}
	}
	var profile []byte
	if res.Profile != nil {
		profile, _ = json.Marshal(res.Profile)
	}
	if err := q.FinishAnalysis(bg, store.FinishAnalysisParams{
		ID: id, Status: status, Probes: marshalProbes(res.Probes), Profile: profile, Error: errText,
		PromptVersion: analyze.PromptVersion,
		InputTokens:   int32(res.Usage.InputTokens), OutputTokens: int32(res.Usage.OutputTokens),
	}); err != nil {
		return err
	}
	if profile != nil {
		if err := q.SetProjectProfile(bg, store.SetProjectProfileParams{ID: info.ProjectAnalysis.ProjectID, BotProfile: profile}); err != nil {
			return err
		}
	}
	slog.InfoContext(ctx, "analysis finished", "analysis_id", job.Args.AnalysisID, "status", status, "probes", len(res.Probes))
	return nil
}

func (w *AnalyzeWorker) analyze(ctx context.Context, q *store.Queries, id pgtype.UUID, info store.GetAnalysisForWorkRow) (*analyze.Result, error) {
	model, err := loadModel(ctx, q, w.Cfg, info.WorkspaceID, info.ProjectAnalysis.Model, "analysis", w.NewModel)
	if err != nil {
		return nil, err
	}
	noSecrets := func(string) (string, bool) { return "", false }
	b, err := bot.New(info.BotConfig, bot.Options{Env: noSecrets, DenyPrivateNetworks: !w.Cfg.AllowPrivateBotURLs})
	if err != nil {
		return nil, fmt.Errorf("the bot config can't be used for hosted runs: %w", err)
	}
	in := analyze.Input{Name: info.ProjectName}
	if info.BotContext != nil {
		in.Context = *info.BotContext
	}
	var probes []analyze.Probe
	return analyze.Run(ctx, model, b, in, analyze.Options{OnProbe: func(p analyze.Probe) {
		probes = append(probes, p)
		_ = q.SaveAnalysisProbes(ctx, store.SaveAnalysisProbesParams{ID: id, Probes: marshalProbes(probes)})
	}})
}

func marshalProbes(ps []analyze.Probe) []byte {
	if ps == nil {
		ps = []analyze.Probe{}
	}
	b, _ := json.Marshal(ps)
	return b
}
