//go:build live

// A real round against a WebSocket bot (hb-119): Kettle Co's /chat/ws from
// apps/demobot, with no stream config (its done frame ends each turn).
//
//	HUMBUG_LIVE_OPENAI_KEY=sk-... go test -tags live -run TestLiveWebSocketRound -v ./internal/httpapi/
//
// HUMBUG_LIVE_KETTLE_URL overrides http://127.0.0.1:9999.
package httpapi

import (
	"context"
	"crypto/rand"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/rudra016/humbug/apps/api/internal/auth"
	"github.com/rudra016/humbug/apps/api/internal/jobs"
)

func TestLiveWebSocketRound(t *testing.T) {
	key := os.Getenv("HUMBUG_LIVE_OPENAI_KEY")
	if key == "" {
		t.Skip("set HUMBUG_LIVE_OPENAI_KEY")
	}
	base := os.Getenv("HUMBUG_LIVE_KETTLE_URL")
	if base == "" {
		base = "http://127.0.0.1:9999"
	}
	const queue = "humbug_live_ws"
	e := newProjectsEnv(t)
	e.s.jobQueue = queue
	master := make([]byte, 32)
	_, _ = rand.Read(master)
	e.withMasterKey(master)
	e.allowPrivate(true)
	t.Cleanup(func() { _, _ = e.s.pool.Exec(context.Background(), "DELETE FROM river_job WHERE queue = $1", queue) })

	admin := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "admin"}
	if code, body := e.do(admin, "PUT", "/provider-keys/openai", map[string]any{"key": key}); code != http.StatusOK {
		t.Fatalf("put key: %d %v", code, body)
	}
	slug := e.createProject(admin, "Kettle Co over WebSocket", map[string]any{"type": "websocket", "url": "ws" + strings.TrimPrefix(base, "http") + "/chat/ws"})
	project := "/projects/" + slug

	_, check := e.do(admin, "POST", project+"/check", map[string]any{"message": "How do I pay my bill?"})
	steps, _ := check["steps"].([]any)
	if check["ok"] != true || len(steps) != 2 { // the greeting, then the turn

		t.Fatalf("check = %v", check)
	}
	say := steps[1].(map[string]any)
	t.Logf("check: %v events, first word %v ms of %v ms: %.120s", say["events"], say["first_word_ms"], say["latency_ms"], say["reply"])
	if say["first_word_ms"] == nil || say["events"].(float64) < 3 || strings.Contains(say["reply"].(string), `"type"`) {
		t.Errorf("check step = %v", say)
	}

	if code, body := e.do(admin, "POST", project+"/personas/starter", nil); code != http.StatusCreated {
		t.Fatalf("starter: %d %v", code, body)
	}
	code, round := e.do(admin, "POST", project+"/rounds", map[string]any{
		"caller": map[string]any{"family": "openai", "model": liveModel}, "repeats": 1, "max_turns": 6,
	})
	if code != http.StatusCreated {
		t.Fatalf("round: %d %v", code, round)
	}
	roundID := round["id"].(string)

	client, err := river.NewClient(riverpgxv5.New(e.s.pool), &river.Config{
		Queues: map[string]river.QueueConfig{queue: {MaxWorkers: 1}}, Workers: jobs.Workers(e.s.pool, e.s.cfg),
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	if err := client.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer client.Stop(context.Background()) //nolint:errcheck

	var detail map[string]any
	for {
		_, detail = e.do(admin, "GET", project+"/rounds/"+roundID, nil)
		if s := detail["status"]; s == "done" || s == "failed" {
			break
		}
		if ctx.Err() != nil {
			t.Fatalf("round didn't finish: %v", detail)
		}
		time.Sleep(2 * time.Second)
	}
	t.Logf("round: %v, counts %v", detail["status"], detail["counts"])
	for _, item := range detail["runs"].([]any) {
		run := item.(map[string]any)
		_, view := e.do(admin, "GET", project+"/runs/"+run["id"].(string), nil)
		v := view["run"].(map[string]any)
		name := v["persona"].(map[string]any)["name"]
		t.Logf("--- %s: %v, %v turns, error %v", name, v["status"], run["turns"], v["error"])
		for _, turn := range v["transcript"].([]any) {
			tt := turn.(map[string]any)
			text := tt["text"].(string)
			if tt["role"] == "bot" && (tt["first_word_ms"] == nil || strings.Contains(text, `"type"`)) {
				t.Errorf("%s: bot turn %v", name, tt)
			}
			t.Logf("  %-7v %6v/%-6v %.120s", tt["role"], tt["first_word_ms"], tt["latency_ms"], text)
		}
		if v["status"] != "done" || run["turns"].(float64) < 2 {
			t.Errorf("%s: %v with %v turns", name, v["status"], run["turns"])
		}
	}
	if detail["status"] != "done" {
		t.Errorf("round status %v", detail["status"])
	}
}
