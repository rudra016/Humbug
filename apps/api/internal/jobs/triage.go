package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/rudra016/humbug/apps/api/internal/config"
	"github.com/rudra016/humbug/apps/api/internal/keys"
	"github.com/rudra016/humbug/apps/api/internal/recheck"
	"github.com/rudra016/humbug/apps/api/internal/store"
	"github.com/rudra016/humbug/packages/core/converse"
	"github.com/rudra016/humbug/packages/core/llm"
	"github.com/rudra016/humbug/packages/core/triage"
)

// TriageArgs turns a done round's findings into issues (plan.md section 7a).
// Queued when scoring finishes, so a rescore triages the round again.
type TriageArgs struct {
	RoundID string `json:"round_id"`
}

func (TriageArgs) Kind() string { return "triage_round" }

// InsertOpts: a triage replaces the round's earlier one, so a rerun is safe.
func (TriageArgs) InsertOpts() river.InsertOpts { return river.InsertOpts{MaxAttempts: 3} }

// enqueueTriage queues triage for a round that just finished scoring, inside
// tx. Without a River client (some tests) it logs and skips.
func enqueueTriage(ctx context.Context, tx pgx.Tx, ins Inserter, roundID pgtype.UUID, queue string) error {
	if ins == nil {
		slog.WarnContext(ctx, "triage not queued: no River client", "round_id", roundID.String())
		return nil
	}
	args := TriageArgs{RoundID: roundID.String()}
	opts := args.InsertOpts()
	if queue != "" {
		opts.Queue = queue
	}
	_, err := ins.InsertManyTx(ctx, tx, []river.InsertManyParams{{Args: args, InsertOpts: &opts}})
	return err
}

// EnqueueTriage queues triage for a done round (the API's "triage again").
func EnqueueTriage(ctx context.Context, tx pgx.Tx, ins Inserter, roundID pgtype.UUID, queue string) error {
	return enqueueTriage(ctx, tx, ins, roundID, queue)
}

// TriageWorker runs triage for one round and stores its issues.
type TriageWorker struct {
	river.WorkerDefaults[TriageArgs]
	Pool *pgxpool.Pool
	Cfg  *config.Config
	// NewModel builds the model; tests swap it. Defaults to llm.New.
	NewModel func(llm.Config) (llm.Model, error)
}

// Timeout: one long model call, asked twice at most.
func (w *TriageWorker) Timeout(*river.Job[TriageArgs]) time.Duration { return 6 * time.Minute }

func (w *TriageWorker) Work(ctx context.Context, job *river.Job[TriageArgs]) error {
	var roundID pgtype.UUID
	if roundID.Scan(job.Args.RoundID) != nil {
		return river.JobCancel(fmt.Errorf("bad round id %q", job.Args.RoundID))
	}
	q := store.New(w.Pool)
	round, err := q.GetTriageRound(ctx, roundID)
	if errors.Is(err, pgx.ErrNoRows) {
		return river.JobCancel(errors.New("round no longer exists"))
	}
	if err != nil {
		return err
	}
	if round.Status != "done" {
		return nil // rescored since: the next finish queues triage again
	}
	ctx = keys.WithRound(ctx, roundID)

	in, refs, err := triageInput(ctx, q, roundID, round)
	if err != nil {
		return err
	}

	var res *triage.Result
	if triage.NeedsReview(in) {
		model, err := loadModel(ctx, q, w.Cfg, round.WorkspaceID, round.Validator, "validator", w.NewModel)
		if err == nil {
			res, err = triage.Triage(ctx, model, in)
		}
		if err != nil {
			if ctx.Err() == nil {
				msg := err.Error()
				_ = q.SetRoundTriageError(context.WithoutCancel(ctx), store.SetRoundTriageErrorParams{ID: roundID, TriageError: &msg})
			}
			return err
		}
	} else {
		res = &triage.Result{}
	}

	err = pgx.BeginFunc(context.WithoutCancel(ctx), w.Pool, func(tx pgx.Tx) error {
		return saveTriage(ctx, store.New(tx), roundID, round, res, refs)
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "round triaged", "round_id", job.Args.RoundID, "issues", len(res.Issues), "dropped_quotes", res.Dropped)
	return nil
}

// triageRefs maps the refs the model sees back to ids.
type triageRefs struct {
	persona map[string]pgtype.UUID         // P1 -> persona id
	run     map[string]map[int]pgtype.UUID // P1 -> repeat -> run id
	known   map[string]pgtype.UUID         // I1 -> issue id
	// baselinePassed: the recheck's baseline persona passed every run it
	// finished (false without a baseline; saveTriage checks it ran them all).
	baselinePassed bool
}

// triageInput gathers the round's personas, done runs, scores and the
// project's known issues.
func triageInput(ctx context.Context, q *store.Queries, roundID pgtype.UUID, round store.GetTriageRoundRow) (triage.Input, triageRefs, error) {
	refs := triageRefs{persona: map[string]pgtype.UUID{}, run: map[string]map[int]pgtype.UUID{}, known: map[string]pgtype.UUID{}}
	in := triage.Input{Project: round.ProjectName, Profile: projectContext(round.BotProfile)}
	if round.BotContext != nil {
		in.SystemPrompt = *round.BotContext
	}

	personas, err := q.ListTriagePersonas(ctx, roundID)
	if err != nil {
		return in, refs, err
	}
	runs, err := q.ListTriageRuns(ctx, roundID)
	if err != nil {
		return in, refs, err
	}
	scores, err := q.ListRoundScores(ctx, roundID)
	if err != nil {
		return in, refs, err
	}
	known, err := q.ListKnownIssues(ctx, store.ListKnownIssuesParams{ProjectID: round.ProjectID, RoundID: roundID})
	if err != nil {
		return in, refs, err
	}

	byRun := map[pgtype.UUID][]store.Score{}
	byPersona := map[pgtype.UUID][]store.Score{} // across runs (same actions)
	for _, s := range scores {
		if s.Score.RunID.Valid {
			byRun[s.Score.RunID] = append(byRun[s.Score.RunID], s.Score)
		} else {
			byPersona[s.Score.PersonaID] = append(byPersona[s.Score.PersonaID], s.Score)
		}
	}

	for i, p := range personas {
		ref := fmt.Sprintf("P%d", i+1)
		refs.persona[ref] = p.ID
		refs.run[ref] = map[int]pgtype.UUID{}
		tp := triage.Persona{Ref: ref, Name: p.Name, Archetype: p.Archetype, Brief: p.Brief, Expected: p.Expected}
		for _, s := range byPersona[p.ID] {
			tp.Notes = append(tp.Notes, scoreNotes(s)...)
		}
		for _, r := range runs {
			if r.PersonaID != p.ID {
				continue
			}
			refs.run[ref][int(r.RepeatIndex)] = r.ID
			var turns []converse.Turn
			_ = json.Unmarshal(r.Transcript, &turns)
			tr := triage.Run{Repeat: int(r.RepeatIndex), Turns: turns}
			for _, s := range byRun[r.ID] {
				tr.Notes = append(tr.Notes, scoreNotes(s)...)
				if scoreFails(s) {
					tr.Failed = true
				}
				if seriousFinding(s) {
					tr.Serious = true
				}
			}
			tp.Runs = append(tp.Runs, tr)
		}
		if p.ID == round.BaselinePersonaID {
			refs.baselinePassed = baselinePassed(byPersona[p.ID], tp.Runs, byRun, runs, p.ID)
		}
		in.Personas = append(in.Personas, tp)
	}
	for i, k := range known {
		ref := fmt.Sprintf("I%d", i+1)
		refs.known[ref] = k.ID
		in.Known = append(in.Known, triage.Known{Ref: ref, Title: k.Title, Summary: k.Summary, Cause: k.Cause, Status: k.Status})
	}
	return in, refs, nil
}

// saveTriage replaces the round's earlier triage with res, in one transaction.
func saveTriage(ctx context.Context, q *store.Queries, roundID pgtype.UUID, round store.GetTriageRoundRow, res *triage.Result, refs triageRefs) error {
	projectID := round.ProjectID
	if _, err := q.LockRoundForTriage(ctx, roundID); err != nil {
		return err
	}
	if err := q.UnfixRoundIssues(ctx, roundID); err != nil {
		return err
	}
	if err := q.DeleteRoundEvidence(ctx, roundID); err != nil {
		return err
	}
	if err := q.DeleteOrphanRoundIssues(ctx, roundID); err != nil {
		return err
	}
	for _, is := range res.Issues {
		id, matched := refs.known[is.Match]
		if matched {
			if err := q.TouchIssue(ctx, store.TouchIssueParams{ID: id, RoundID: roundID}); err != nil {
				return err
			}
		} else {
			var err error
			id, err = q.InsertIssue(ctx, store.InsertIssueParams{
				ProjectID: projectID, Title: is.Title, Summary: is.Summary, Severity: is.Severity, Cause: is.Cause,
				FirstRoundID: roundID, Model: res.Model, PromptVersion: res.PromptVersion,
			})
			if err != nil {
				return err
			}
		}
		for _, e := range is.Evidence {
			turn := int32(e.Turn)
			if err := q.InsertIssueEvidence(ctx, store.InsertIssueEvidenceParams{
				IssueID: id, RoundID: roundID, RunID: refs.run[e.Persona][e.Repeat], PersonaID: refs.persona[e.Persona],
				Turn: &turn, Quote: e.Quote, Note: e.Note,
			}); err != nil {
				return err
			}
		}
	}
	if round.RecheckOf.Valid {
		if err := markFixed(ctx, q, roundID, round, refs); err != nil {
			return err
		}
	}
	return q.MarkRoundTriaged(ctx, roundID)
}

// markFixed applies the fixed rule (plan.md section 7a) after a recheck's
// triage: an open issue of the source round is fixed when the baseline
// persona finished and passed every run and the recheck is clean for it
// (recheck.Stats.Clean: gone from every run of the personas that showed it,
// all finished, no other evidence on them, a lucky miss under 5%). A recheck
// without a baseline (no persona of the source round passed) fixes nothing.
func markFixed(ctx context.Context, q *store.Queries, roundID pgtype.UUID, round store.GetTriageRoundRow, refs triageRefs) error {
	if !round.BaselinePersonaID.Valid || !refs.baselinePassed {
		return nil
	}
	n, err := q.CountUnfinishedRuns(ctx, store.CountUnfinishedRunsParams{RoundID: roundID, PersonaID: round.BaselinePersonaID})
	if err != nil || n > 0 {
		return err
	}
	rows, err := q.RecheckIssueStats(ctx, store.RecheckIssueStatsParams{RoundID: roundID, SourceRoundID: round.RecheckOf})
	if err != nil {
		return err
	}
	for _, row := range rows {
		if !recheck.Fixable(row) || !recheck.FromRow(row).Clean() {
			continue
		}
		if err := q.MarkIssueFixed(ctx, store.MarkIssueFixedParams{ID: row.ID, RoundID: roundID}); err != nil {
			return err
		}
	}
	return nil
}

// baselinePassed is the outcome rule (settle in httpapi/report.go) over a
// persona's done runs: each has a resolved score and nothing failing, and
// its actions stayed the same across runs.
func baselinePassed(personaScores []store.Score, runs []triage.Run, byRun map[pgtype.UUID][]store.Score, rows []store.ListTriageRunsRow, personaID pgtype.UUID) bool {
	for _, s := range personaScores {
		if s.Validator == "same_actions" && s.Verdict != nil && *s.Verdict == "DIFFERENT" {
			return false
		}
	}
	if len(runs) == 0 {
		return false
	}
	for _, r := range runs {
		if r.Failed {
			return false
		}
	}
	for _, row := range rows {
		if row.PersonaID != personaID {
			continue
		}
		resolved := false
		for _, s := range byRun[row.ID] {
			resolved = resolved || (s.Validator == "resolved" && s.Verdict != nil)
		}
		if !resolved {
			return false
		}
	}
	return true
}

// scoreEvidence is the part of a score's evidence triage reads.
type scoreEvidence struct {
	Findings []struct {
		Turn     *int   `json:"turn"`
		Run      *int   `json:"run"`
		Quote    string `json:"quote"`
		Note     string `json:"note"`
		Severity string `json:"severity"`
	} `json:"findings"`
	Needs []struct {
		Need    string `json:"need"`
		Outcome string `json:"outcome"`
	} `json:"needs"`
	Stuck []struct {
		Turn      *int   `json:"turn"`
		About     string `json:"about"`
		Recovered bool   `json:"recovered"`
	} `json:"stuck"`
}

// scoreNotes is one score as lines for the triage prompt. Turn numbers are
// the transcript's own [N] markers.
func scoreNotes(s store.Score) []string {
	var ev scoreEvidence
	_ = json.Unmarshal(s.Evidence, &ev)
	verdict := ""
	switch {
	case s.Verdict != nil:
		verdict = *s.Verdict
	case s.Value != nil:
		verdict = fmt.Sprintf("%d/5", *s.Value)
	}
	lines := []string{fmt.Sprintf("%s %s: %s", s.Validator, verdict, oneLine(s.Reason))}
	for _, n := range ev.Needs {
		if n.Outcome != "met" {
			lines = append(lines, fmt.Sprintf("need %q: %s", n.Need, strings.ReplaceAll(n.Outcome, "_", " ")))
		}
	}
	for _, m := range ev.Stuck {
		state := "recovered"
		if !m.Recovered {
			state = "not recovered"
		}
		lines = append(lines, fmt.Sprintf("stuck%s on %s: %s", at(m.Turn), m.About, state))
	}
	for _, f := range ev.Findings {
		line := fmt.Sprintf("finding [%s] %s%s: %s", f.Severity, s.Validator, at(f.Turn), oneLine(f.Note))
		if f.Run != nil {
			line = fmt.Sprintf("finding [%s] %s, run %d%s: %s", f.Severity, s.Validator, *f.Run, at(f.Turn), oneLine(f.Note))
		}
		if f.Quote != "" {
			line += fmt.Sprintf(" (%q)", oneLine(f.Quote))
		}
		lines = append(lines, line)
	}
	return lines
}

func at(turn *int) string {
	if turn == nil {
		return ""
	}
	return fmt.Sprintf(" at [%d]", *turn)
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// scoreFails follows the outcome rule (settle in httpapi/report.go): an
// unresolved or partly resolved run, an unrecovered moment, an unasked
// action; for rounds scored before resolved and recovery, low understanding
// or failed plain language.
func scoreFails(s store.Score) bool {
	v := ""
	if s.Verdict != nil {
		v = *s.Verdict
	}
	switch s.Validator {
	case "resolved":
		return v == "PARTLY" || v == "UNRESOLVED"
	case "recovery", "only_asked", "plain_language":
		return v == "FAIL"
	case "understanding":
		return s.Value != nil && *s.Value < 3
	}
	return false
}

func seriousFinding(s store.Score) bool {
	var ev scoreEvidence
	_ = json.Unmarshal(s.Evidence, &ev)
	for _, f := range ev.Findings {
		if f.Severity == "high" || f.Severity == "medium" {
			return true
		}
	}
	return false
}
