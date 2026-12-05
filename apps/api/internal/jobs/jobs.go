// Package jobs defines the River job kinds and their workers.
package jobs

import (
	"context"
	"errors"
	"log/slog"

	"github.com/riverqueue/river"
)

// ConverseArgs runs one conversation: one persona against the bot, one repeat.
type ConverseArgs struct {
	RunID string `json:"run_id"`
}

func (ConverseArgs) Kind() string { return "converse" }

type ConverseWorker struct {
	river.WorkerDefaults[ConverseArgs]
}

func (w *ConverseWorker) Work(ctx context.Context, job *river.Job[ConverseArgs]) error {
	slog.InfoContext(ctx, "converse job received", "run_id", job.Args.RunID)
	// Week 2: load the run, play the persona with the caller model, talk to the
	// bot through its adapter, store the transcript and tool trace.
	return river.JobCancel(errors.New("converse is not implemented yet"))
}

// Workers registers every worker. The hosted worker and the local runner use it.
func Workers() *river.Workers {
	w := river.NewWorkers()
	river.AddWorker(w, &ConverseWorker{})
	return w
}
