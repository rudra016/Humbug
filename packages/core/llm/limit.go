package llm

import (
	"context"
	"sync"
)

// limiters holds one semaphore per key, shared by every model built with
// that key in this process.
var limiters sync.Map // string -> chan struct{}

// Limit caps how many Complete calls run at once across every model limited
// with the same key (say, a workspace and a provider), so a round's parallel
// scoring doesn't trip a provider's per-minute limit. The first n given for a
// key wins. n <= 0 means no limit.
func Limit(m Model, key string, n int) Model {
	if n <= 0 {
		return m
	}
	sem, _ := limiters.LoadOrStore(key, make(chan struct{}, n))
	return &limited{Model: m, sem: sem.(chan struct{})}
}

type limited struct {
	Model
	sem chan struct{}
}

func (l *limited) Complete(ctx context.Context, messages []Message, opts Options) (*Response, error) {
	select {
	case l.sem <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	defer func() { <-l.sem }()
	return l.Model.Complete(ctx, messages, opts)
}
