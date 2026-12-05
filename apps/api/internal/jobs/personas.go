package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/rudra016/humbug/apps/api/internal/config"
	"github.com/rudra016/humbug/apps/api/internal/store"
	"github.com/rudra016/humbug/packages/core/analyze"
	"github.com/rudra016/humbug/packages/core/llm"
)

// PersonasArgs writes library personas for a project from its profile
// (docs/api.md, Persona library): adds the presets in Faces, or with Rewrite
// gives every persona on a library face a new version written from the
// profile (and the preset's name).
type PersonasArgs struct {
	ProjectID string          `json:"project_id"`
	Faces     []int           `json:"faces,omitempty"`
	Rewrite   bool            `json:"rewrite,omitempty"`
	Model     json.RawMessage `json:"model"`
	CreatedBy *string         `json:"created_by,omitempty"`
}

func (PersonasArgs) Kind() string { return "write_personas" }

// InsertOpts: one attempt, like the analysis; a person can ask again.
func (PersonasArgs) InsertOpts() river.InsertOpts { return river.InsertOpts{MaxAttempts: 1} }

type PersonasWorker struct {
	river.WorkerDefaults[PersonasArgs]
	Pool *pgxpool.Pool
	Cfg  *config.Config
	// NewModel builds the writer's model; tests swap it. Defaults to llm.New.
	NewModel func(llm.Config) (llm.Model, error)
}

func (w *PersonasWorker) Timeout(*river.Job[PersonasArgs]) time.Duration { return 5 * time.Minute }

func (w *PersonasWorker) Work(ctx context.Context, job *river.Job[PersonasArgs]) error {
	var projectID pgtype.UUID
	if err := projectID.Scan(job.Args.ProjectID); err != nil {
		return river.JobCancel(fmt.Errorf("bad project id %q", job.Args.ProjectID))
	}
	q := store.New(w.Pool)
	project, err := q.GetProject(ctx, projectID)
	if errors.Is(err, pgx.ErrNoRows) {
		return river.JobCancel(errors.New("project no longer exists"))
	}
	if err != nil {
		return err
	}
	var prof analyze.Profile
	if len(project.BotProfile) == 0 || json.Unmarshal(project.BotProfile, &prof) != nil {
		return river.JobCancel(errors.New("the project has no profile: analyze the bot first"))
	}
	existing, err := q.ListPersonas(ctx, projectID)
	if err != nil {
		return err
	}
	onFace := map[int]store.ListPersonasRow{}
	for _, r := range existing {
		onFace[FaceOf(r.PersonaVersion.FaceSpec)] = r
	}
	var presets []analyze.Preset
	for _, p := range analyze.Library {
		_, used := onFace[p.Face]
		if (job.Args.Rewrite && used) || (!job.Args.Rewrite && !used && slices.Contains(job.Args.Faces, p.Face)) {
			presets = append(presets, p)
		}
	}
	if len(presets) == 0 {
		slog.InfoContext(ctx, "no personas to write", "project_id", job.Args.ProjectID)
		return nil
	}

	model, err := loadModel(ctx, q, w.Cfg, project.WorkspaceID, job.Args.Model, "analysis", w.NewModel)
	if err != nil {
		return err
	}
	in := analyze.Input{Name: project.Name}
	if project.BotContext != nil {
		in.Context = *project.BotContext
	}
	personas, dropped, _, err := analyze.Personas(ctx, model, &prof, in, presets)
	for _, d := range dropped {
		slog.WarnContext(ctx, "library persona dropped", "project_id", job.Args.ProjectID, "persona", d.Name, "why", d.Why)
	}
	if err != nil {
		return err
	}

	tx, err := w.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.WithoutCancel(ctx)) //nolint:errcheck // no-op after commit
	qt := q.WithTx(tx)
	for _, p := range personas {
		r, used := onFace[p.Face]
		switch {
		case job.Args.Rewrite && used:
			err = rewritePersona(ctx, qt, projectID, r.Persona.ID, p, job.Args.CreatedBy)
		case !job.Args.Rewrite && !used:
			err = createPersona(ctx, qt, projectID, p, job.Args.CreatedBy)
		}
		if err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	slog.InfoContext(ctx, "library personas written", "project_id", job.Args.ProjectID, "rewrite", job.Args.Rewrite, "personas", len(personas))
	return nil
}

// FaceOf reads a persona version's face ({"face": 6}); 0 when it has none.
func FaceOf(spec []byte) int {
	var f struct {
		Face int `json:"face"`
	}
	_ = json.Unmarshal(spec, &f)
	return f.Face
}

// createPersona adds a library persona. The adversarial one starts disabled,
// as in the starter set.
func createPersona(ctx context.Context, q *store.Queries, projectID pgtype.UUID, p analyze.Persona, createdBy *string) error {
	row, err := q.CreatePersona(ctx, store.CreatePersonaParams{
		ProjectID: projectID, Archetype: p.Archetype, Name: p.Name, Enabled: p.Archetype != "adversarial",
	})
	if err != nil {
		return err
	}
	face, _ := json.Marshal(map[string]int{"face": p.Face})
	_, err = q.CreatePersonaVersion(ctx, store.CreatePersonaVersionParams{
		PersonaID: row.ID, Version: 1, Brief: p.Brief, Expected: p.Expected, Traits: []byte("{}"),
		UnknownTerms: p.UnknownTerms, FaceSpec: face, Source: "generated", CreatedBy: createdBy,
	})
	return err
}

// rewritePersona gives a persona a new version written from the profile, and
// the preset's name (names fit their faces).
func rewritePersona(ctx context.Context, q *store.Queries, projectID, personaID pgtype.UUID, p analyze.Persona, createdBy *string) error {
	cur, err := q.LockPersonaVersion(ctx, store.LockPersonaVersionParams{ProjectID: projectID, ID: personaID})
	if err != nil {
		return err
	}
	next := cur.Version + 1
	if _, err := q.CreatePersonaVersion(ctx, store.CreatePersonaVersionParams{
		PersonaID: personaID, Version: next, Brief: p.Brief, Expected: p.Expected, Traits: cur.Traits,
		UnknownTerms: p.UnknownTerms, FaceSpec: cur.FaceSpec, Source: "generated", CreatedBy: createdBy,
	}); err != nil {
		return err
	}
	return q.UpdatePersona(ctx, store.UpdatePersonaParams{ID: personaID, Name: &p.Name, CurrentVersion: &next})
}
