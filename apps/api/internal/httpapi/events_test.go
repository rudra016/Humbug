package httpapi

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/rudra016/humbug/apps/api/internal/auth"
)

type sse struct {
	event string
	data  map[string]any
}

func parseSSE(t *testing.T, body string) []sse {
	t.Helper()
	var out []sse
	var cur sse
	sc := bufio.NewScanner(strings.NewReader(body))
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "event: "):
			cur.event = strings.TrimPrefix(line, "event: ")
		case strings.HasPrefix(line, "data: "):
			if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &cur.data); err != nil {
				t.Fatalf("bad data line %q: %v", line, err)
			}
		case line == "" && cur.event != "":
			out = append(out, cur)
			cur = sse{}
		}
	}
	return out
}

func TestRoundEventsStream(t *testing.T) {
	e, admin, slug := roundsEnv(t)
	e.s.ssePoll = 10 * time.Millisecond
	base := "/projects/" + slug

	_, round := e.do(admin, "POST", base+"/rounds", map[string]any{"caller": map[string]any{"family": "openai"}, "repeats": 1})
	roundID := round["id"].(string)
	_, detail := e.do(admin, "GET", base+"/rounds/"+roundID, nil)
	runs := detail["runs"].([]any)
	runA := runs[0].(map[string]any)["id"].(string)

	// Move the round along in the database while the stream watches.
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		if _, err := e.s.pool.Exec(ctx, sql, args...); err != nil {
			t.Error(err)
		}
	}
	turns := func(n int) string {
		var ts []string
		for i := range n {
			role := "persona"
			if i%2 == 1 {
				role = "bot"
			}
			ts = append(ts, fmt.Sprintf(`{"role":%q,"text":"line %d","at":"2026-12-05T10:00:0%dZ"}`, role, i, i))
		}
		return "[" + strings.Join(ts, ",") + "]"
	}
	go func() {
		step := func() { time.Sleep(60 * time.Millisecond) }
		step()
		exec(`UPDATE rounds SET status = 'running', started_at = now() WHERE id = $1`, roundID)
		exec(`UPDATE runs SET status = 'running', started_at = now(), transcript = $2 WHERE id = $1`, runA, turns(1))
		step()
		exec(`UPDATE runs SET transcript = $2 WHERE id = $1`, runA, turns(3))
		step()
		exec(`UPDATE runs SET status = 'done', finished_at = now() WHERE round_id = $1`, roundID)
		exec(`UPDATE rounds SET status = 'done', finished_at = now() WHERE id = $1`, roundID)
	}()

	events := e.stream(t, admin, base+"/rounds/"+roundID+"/events")
	if len(events) < 1+len(runs)+1 {
		t.Fatalf("only %d events", len(events))
	}
	if events[0].event != "round" || events[0].data["status"] != "pending" {
		t.Errorf("first event = %+v", events[0])
	}
	for i := 1; i <= len(runs); i++ {
		if events[i].event != "run" {
			t.Errorf("snapshot event %d = %s, want run", i, events[i].event)
		}
	}
	last := events[len(events)-1]
	if last.event != "end" || last.data["status"] != "done" {
		t.Errorf("last event = %+v", last)
	}

	var indices []int
	doneAt, lastTurnAt := -1, -1
	for i, ev := range events {
		switch {
		case ev.event == "turn" && ev.data["run_id"] == runA:
			indices = append(indices, int(ev.data["index"].(float64)))
			lastTurnAt = i
			if ev.data["turn"].(map[string]any)["text"] != fmt.Sprintf("line %d", len(indices)-1) {
				t.Errorf("turn %d = %v", len(indices)-1, ev.data["turn"])
			}
		case ev.event == "run" && ev.data["id"] == runA && ev.data["status"] == "done":
			doneAt = i
			if ev.data["turns"] != float64(3) {
				t.Errorf("done run event turns = %v", ev.data["turns"])
			}
		}
	}
	if fmt.Sprint(indices) != "[0 1 2]" {
		t.Errorf("turn indices = %v, want [0 1 2]", indices)
	}
	if doneAt < lastTurnAt {
		t.Errorf("run done event (%d) came before its last turn (%d)", doneAt, lastTurnAt)
	}

	// A finished round streams the snapshot and ends at once.
	again := e.stream(t, admin, base+"/rounds/"+roundID+"/events")
	if len(again) != 1+len(runs)+1 || again[len(again)-1].event != "end" {
		t.Errorf("finished round stream = %d events", len(again))
	}
}

// stream reads an SSE endpoint to the end (the round finishing) through the
// real router, so the recorder's Flush is used.
func (e *projectsEnv) stream(t *testing.T, p auth.Principal, path string) []sse {
	t.Helper()
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			next.ServeHTTP(w, req.WithContext(auth.WithPrincipal(req.Context(), p)))
		})
	})
	e.s.v1Routes(r)
	rec := httptest.NewRecorder()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	r.ServeHTTP(rec, httptest.NewRequest("GET", path, nil).WithContext(ctx))
	if ctx.Err() != nil {
		t.Fatal("stream didn't end when the round finished")
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/event-stream" {
		t.Errorf("content type %q", ct)
	}
	return parseSSE(t, rec.Body.String())
}
