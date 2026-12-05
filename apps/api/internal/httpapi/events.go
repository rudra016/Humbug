package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rudra016/humbug/apps/api/internal/store"
	"github.com/rudra016/humbug/packages/core/converse"
)

const (
	ssePing      = 15 * time.Second
	sseMaxStream = time.Hour
)

func roundFinished(status string) bool {
	return status == "done" || status == "failed" || status == "cancelled"
}

// roundEvents streams a round's progress as server-sent events (docs/api.md,
// Live round progress). It polls the database: the API's pooled connection
// can't LISTEN, and a second a tick is plenty for conversations.
func (s *server) roundEvents(w http.ResponseWriter, r *http.Request) {
	project, _, ok := s.loadProject(w, r, false)
	if !ok {
		return
	}
	round, ok := s.roundOr404(w, r, project.ID)
	if !ok {
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming not supported")
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	h.Set("Connection", "keep-alive")
	h.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	send := func(event string, v any) bool {
		data, _ := json.Marshal(v)
		if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, data); err != nil {
			return false
		}
		flusher.Flush()
		return true
	}

	// Snapshot: the round, then every run as it stands.
	send("round", round)
	sums, err := s.runSummaries(r, round.ID)
	if err != nil {
		return
	}
	seen := make(map[string]runSummaryJSON, len(sums))
	for _, sum := range sums {
		seen[sum.ID] = sum
		send("run", sum)
	}
	if roundFinished(round.Status) {
		send("end", round)
		return
	}

	interval := s.ssePoll
	if interval == 0 {
		interval = time.Second
	}
	tick := time.NewTicker(interval)
	defer tick.Stop()
	ping := time.NewTicker(ssePing)
	defer ping.Stop()
	deadline := time.After(sseMaxStream)

	for {
		select {
		case <-r.Context().Done():
			return
		case <-deadline:
			return
		case <-ping.C:
			if _, err := fmt.Fprint(w, ": ping\n\n"); err != nil {
				return
			}
			flusher.Flush()
		case <-tick.C:
			cur, ok := s.pollRound(w, r, project.ID, round, seen, send)
			if !ok {
				return
			}
			round = cur
			if roundFinished(round.Status) {
				send("end", round)
				return
			}
		}
	}
}

// pollRound sends what changed since the last tick: new turns, run status
// changes, then the round. It returns the round as it now stands.
func (s *server) pollRound(w http.ResponseWriter, r *http.Request, projectID pgtype.UUID, prev roundJSON,
	seen map[string]runSummaryJSON, send func(string, any) bool) (roundJSON, bool) {
	var roundID pgtype.UUID
	_ = roundID.Scan(prev.ID)
	row, err := s.q.GetRound(r.Context(), store.GetRoundParams{ProjectID: projectID, ID: roundID})
	if err != nil {
		return prev, false
	}
	cur := roundFromGet(row)
	sums, err := s.runSummaries(r, prev.ID)
	if err != nil {
		return prev, false
	}
	for _, sum := range sums {
		old := seen[sum.ID]
		if sum.Turns < old.Turns {
			old.Turns = 0 // retried: the transcript started over
		}
		if sum.Turns > old.Turns {
			var runID pgtype.UUID
			_ = runID.Scan(sum.ID)
			full, err := s.q.GetRunInProject(r.Context(), store.GetRunInProjectParams{ProjectID: projectID, ID: runID})
			if err != nil {
				return prev, false
			}
			var turns []converse.Turn
			_ = json.Unmarshal(full.Run.Transcript, &turns)
			for i := int(old.Turns); i < len(turns); i++ {
				if !send("turn", map[string]any{"run_id": sum.ID, "index": i, "turn": turns[i]}) {
					return prev, false
				}
			}
			sum.Turns = int32(len(turns))
		}
		if !reflect.DeepEqual(sum, seen[sum.ID]) {
			if !send("run", sum) {
				return prev, false
			}
			seen[sum.ID] = sum
		}
	}
	if cur.Status != prev.Status || cur.Counts != prev.Counts {
		if !send("round", cur) {
			return prev, false
		}
	}
	return cur, true
}
