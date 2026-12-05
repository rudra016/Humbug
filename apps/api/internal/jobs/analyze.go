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
	res, model, runErr := w.analyze(ctx, q, id, info)
	added := 0
	if runErr == nil && res.Profile != nil {
		// A new project gets personas written for it. A project that already
		// has personas keeps them; the profile still reaches its validators.
		n, err := w.addPersonas(ctx, q, model, info, res)
		if err != nil {
			runErr = fmt.Errorf("the profile is saved, but writing personas failed: %w", err)
		}
		added = n
	}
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
	slog.InfoContext(ctx, "analysis finished", "analysis_id", job.Args.AnalysisID, "status", status, "probes", len(res.Probes), "personas_added", added)
	return nil
}

func (w *AnalyzeWorker) analyze(ctx context.Context, q *store.Queries, id pgtype.UUID, info store.GetAnalysisForWorkRow) (*analyze.Result, llm.Model, error) {
	model, err := loadModel(ctx, q, w.Cfg, info.WorkspaceID, info.ProjectAnalysis.Model, "analysis", w.NewModel)
	if err != nil {
		return nil, nil, err
	}
	noSecrets := func(string) (string, bool) { return "", false }
	b, err := bot.New(info.BotConfig, bot.Options{Env: noSecrets, DenyPrivateNetworks: !w.Cfg.AllowPrivateBotURLs})
	if err != nil {
		return nil, nil, fmt.Errorf("the bot config can't be used for hosted runs: %w", err)
	}
	in := analysisInput(info)
	var probes []analyze.Probe
	res, err := analyze.Run(ctx, model, b, in, analyze.Options{OnProbe: func(p analyze.Probe) {
		probes = append(probes, p)
		_ = q.SaveAnalysisProbes(ctx, store.SaveAnalysisProbesParams{ID: id, Probes: marshalProbes(probes)})
	}})
	return res, model, err
}

func analysisInput(info store.GetAnalysisForWorkRow) analyze.Input {
	in := analyze.Input{Name: info.ProjectName}
	if info.BotContext != nil {
		in.Context = *info.BotContext
	}
	return in
}

// Faces are the persona faces drawn so far (packages/faces); a persona must
// use one. archetypeFaces are the archetypes each was drawn for, and
// FaceLooks how each reads (packages/faces/src/catalog.ts), so a persona's
// name, age and pronouns fit its face.
var (
	Faces          = []int{2, 6, 8, 12}
	archetypeFaces = map[string]int{"non_technical": 2, "impatient": 6, "vague_reference": 8, "adversarial": 12}
	FaceLooks      = map[int]analyze.Look{
		2:  {Gender: "male", AgeMin: 70, AgeMax: 82},
		6:  {Gender: "male", AgeMin: 38, AgeMax: 48},
		8:  {Gender: "male", AgeMin: 40, AgeMax: 50},
		12: {Gender: "neutral", AgeMin: 20, AgeMax: 40},
	}
)

// pickFaces gives each archetype its own face where one is drawn, and the
// least-used face otherwise.
func pickFaces(archetypes []string) []int {
	used := map[int]int{}
	out := make([]int, len(archetypes))
	for i, a := range archetypes {
		if f, ok := archetypeFaces[a]; ok {
			out[i] = f
			used[f]++
		}
	}
	for i := range archetypes {
		if out[i] != 0 {
			continue
		}
		best := Faces[0]
		for _, f := range Faces {
			if used[f] < used[best] {
				best = f
			}
		}
		out[i] = best
		used[best]++
	}
	return out
}

// addPersonas writes profile-based personas when the project has none, and
// returns how many it added. The adversarial persona starts disabled, as in
// the starter set.
func (w *AnalyzeWorker) addPersonas(ctx context.Context, q *store.Queries, model llm.Model, info store.GetAnalysisForWorkRow, res *analyze.Result) (int, error) {
	projectID := info.ProjectAnalysis.ProjectID
	if have, err := q.ListPersonaArchetypes(ctx, projectID); err != nil || len(have) > 0 {
		return 0, err
	}
	// Faces are chosen first, so each persona is written to fit its face.
	archetypes := analyze.PersonaArchetypes(res.Profile)
	faces := pickFaces(archetypes)
	faceOf, looks := map[string]int{}, map[string]analyze.Look{}
	for i, a := range archetypes {
		faceOf[a], looks[a] = faces[i], FaceLooks[faces[i]]
	}
	personas, dropped, usage, err := analyze.Personas(ctx, model, res.Profile, analysisInput(info), looks)
	res.Usage.InputTokens += usage.InputTokens
	res.Usage.OutputTokens += usage.OutputTokens
	for _, d := range dropped {
		slog.WarnContext(ctx, "generated persona dropped", "project_id", projectID.String(), "archetype", d.Archetype, "why", d.Why)
	}
	if err != nil {
		return 0, err
	}

	tx, err := w.Pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(context.WithoutCancel(ctx)) //nolint:errcheck // no-op after commit
	qt := q.WithTx(tx)
	// Someone may have added personas while these were written: leave theirs alone.
	if have, err := qt.ListPersonaArchetypes(ctx, projectID); err != nil || len(have) > 0 {
		return 0, err
	}
	for _, p := range personas {
		row, err := qt.CreatePersona(ctx, store.CreatePersonaParams{
			ProjectID: projectID, Archetype: p.Archetype, Name: p.Name, Enabled: p.Archetype != "adversarial",
		})
		if err != nil {
			return 0, err
		}
		face, _ := json.Marshal(map[string]int{"face": faceOf[p.Archetype]})
		if _, err := qt.CreatePersonaVersion(ctx, store.CreatePersonaVersionParams{
			PersonaID: row.ID, Version: 1, Brief: p.Brief, Expected: p.Expected, Traits: []byte("{}"),
			UnknownTerms: p.UnknownTerms, FaceSpec: face, Source: "generated", CreatedBy: info.ProjectAnalysis.CreatedBy,
		}); err != nil {
			return 0, err
		}
	}
	return len(personas), tx.Commit(ctx)
}

func marshalProbes(ps []analyze.Probe) []byte {
	if ps == nil {
		ps = []analyze.Probe{}
	}
	b, _ := json.Marshal(ps)
	return b
}
