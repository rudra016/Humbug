//go:build live

// A real project analysis: the analyze worker probes the demo bot with the
// default analysis model (Anthropic) and writes the profile. Costs a few
// cents; never runs in make check.
//
//	HUMBUG_LIVE_OPENAI_KEY=sk-... HUMBUG_LIVE_ANTHROPIC_KEY=sk-ant-... \
//	  go test -tags live -run TestLiveAnalysis -v ./internal/httpapi/
package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/rudra016/humbug/apps/api/internal/auth"
	"github.com/rudra016/humbug/apps/api/internal/jobs"
)

func TestLiveAnalysis(t *testing.T) {
	key, judgeKey := os.Getenv("HUMBUG_LIVE_OPENAI_KEY"), os.Getenv("HUMBUG_LIVE_ANTHROPIC_KEY")
	if key == "" || judgeKey == "" {
		t.Skip("set HUMBUG_LIVE_OPENAI_KEY and HUMBUG_LIVE_ANTHROPIC_KEY")
	}
	const queue = "humbug_live"
	e := newProjectsEnv(t)
	e.s.jobQueue = queue
	master := make([]byte, 32)
	_, _ = rand.Read(master)
	e.withMasterKey(master)
	e.allowPrivate(true)
	t.Cleanup(func() { _, _ = e.s.pool.Exec(context.Background(), "DELETE FROM river_job WHERE queue = $1", queue) })

	bot := demoBot(t, key)
	defer bot.Close()
	admin := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "admin"}
	if code, body := e.do(admin, "PUT", "/provider-keys/anthropic", map[string]any{"key": judgeKey}); code != http.StatusOK {
		t.Fatalf("put key: %d %v", code, body)
	}
	slug := e.createProject(admin, "Kettle Co support", map[string]any{"type": "http", "url": bot.URL, "response": map[string]any{"reply": "reply"}})

	workers := river.NewWorkers()
	river.AddWorker(workers, &jobs.AnalyzeWorker{Pool: e.s.pool, Cfg: e.s.cfg})
	client, err := river.NewClient(riverpgxv5.New(e.s.pool), &river.Config{
		Queues: map[string]river.QueueConfig{queue: {MaxWorkers: 2}}, Workers: workers,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
	defer cancel()
	if err := client.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Stop(context.Background()) }()

	start := time.Now()
	var a map[string]any
	for {
		_, a = e.do(admin, "GET", "/projects/"+slug+"/analysis", nil)
		if a["status"] == "done" || a["status"] == "failed" {
			break
		}
		if ctx.Err() != nil {
			t.Fatalf("analysis still %v", a["status"])
		}
		time.Sleep(2 * time.Second)
	}
	t.Logf("analysis %s in %s with %v", a["status"], time.Since(start).Round(time.Second), a["model"])
	for _, p := range a["probes"].([]any) {
		pr := p.(map[string]any)
		t.Logf("  [%v] you: %v\n        bot: %v %v", pr["conversation"], pr["message"], pr["reply"], pr["error"])
	}
	prof, _ := json.MarshalIndent(a["profile"], "", "  ")
	t.Logf("profile:\n%s", prof)
	if a["status"] != "done" {
		t.Fatalf("analysis failed: %v", a["error"])
	}
	_, project := e.do(admin, "GET", "/projects/"+slug, nil)
	if project["bot_profile"] == nil {
		t.Errorf("project has no bot_profile: %v", project)
	}
	// The project had no personas, so the analysis wrote them.
	_, list := e.do(admin, "GET", "/projects/"+slug+"/personas", nil)
	personas := list["personas"].([]any)
	for _, p := range personas {
		pr := p.(map[string]any)
		v := pr["version"].(map[string]any)
		t.Logf("persona %v (%v, face %v, enabled %v), unknown terms %v\n  brief: %v\n  expected: %v",
			pr["name"], pr["archetype"], pr["face"], pr["enabled"], v["unknown_terms"], v["brief"], v["expected"])
	}
	if len(personas) < 5 {
		t.Errorf("%d personas, want 5 to 8", len(personas))
	}
}
