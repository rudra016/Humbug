//go:build live

// A real round, end to end: handlers, River, the converse worker, a real
// caller model and a real bot. Costs a few cents; never runs in make check.
//
//	HUMBUG_LIVE_OPENAI_KEY=sk-... go test -tags live -run TestLiveRound -v ./internal/httpapi/
package httpapi

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/rudra016/humbug/apps/api/internal/auth"
	"github.com/rudra016/humbug/apps/api/internal/jobs"
)

const liveModel = "gpt-4.1-mini"

// demoBot is a small support bot: Kettle Co's chat assistant, played by an
// OpenAI model. It speaks the http adapter's default body ({message, history}).
func demoBot(t *testing.T, key string) *httptest.Server {
	const system = "You are the support chat assistant for Kettle Co, a small appliance store. Customers can pay bills in the Kettle Co app or customer portal (reset access with a verification code sent by text), or by phone at 0800 555 0199, Monday to Friday, 9am to 5pm. Human agents are available by phone only. Keep replies short."
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			History []map[string]string `json:"history"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		msgs := []map[string]string{{"role": "system", "content": system}}
		msgs = append(msgs, in.History...)
		body, _ := json.Marshal(map[string]any{"model": liveModel, "max_completion_tokens": 300, "messages": msgs})
		req, _ := http.NewRequestWithContext(r.Context(), "POST", "https://api.openai.com/v1/chat/completions", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		defer resp.Body.Close()
		var out struct {
			Choices []struct {
				Message struct{ Content string } `json:"message"`
			} `json:"choices"`
		}
		raw, _ := io.ReadAll(resp.Body)
		if json.Unmarshal(raw, &out) != nil || len(out.Choices) == 0 {
			http.Error(w, string(raw), 502)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"reply": out.Choices[0].Message.Content})
	}))
}

func TestLiveRound(t *testing.T) {
	key := os.Getenv("HUMBUG_LIVE_OPENAI_KEY")
	if key == "" {
		t.Skip("set HUMBUG_LIVE_OPENAI_KEY")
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
	if code, body := e.do(admin, "PUT", "/provider-keys/openai", map[string]any{"key": key}); code != http.StatusOK {
		t.Fatalf("put key: %d %v", code, body)
	}
	slug := e.createProject(admin, "Kettle Co support", map[string]any{"type": "http", "url": bot.URL, "response": map[string]any{"reply": "reply"}})
	if code, body := e.do(admin, "POST", "/projects/"+slug+"/personas/starter", nil); code != http.StatusCreated {
		t.Fatalf("starter: %d %v", code, body)
	}
	code, round := e.do(admin, "POST", "/projects/"+slug+"/rounds", map[string]any{
		"caller": map[string]any{"family": "openai", "model": liveModel}, "repeats": 1, "max_turns": 6,
	})
	if code != http.StatusCreated {
		t.Fatalf("round: %d %v", code, round)
	}
	roundID := round["id"].(string)

	workers := river.NewWorkers()
	river.AddWorker(workers, &jobs.ConverseWorker{Pool: e.s.pool, Cfg: e.s.cfg})
	client, err := river.NewClient(riverpgxv5.New(e.s.pool), &river.Config{
		Queues: map[string]river.QueueConfig{queue: {MaxWorkers: 3}}, Workers: workers,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	if err := client.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer client.Stop(context.Background()) //nolint:errcheck

	var detail map[string]any
	for {
		_, detail = e.do(admin, "GET", "/projects/"+slug+"/rounds/"+roundID, nil)
		if s := detail["status"]; s == "done" || s == "failed" {
			break
		}
		if ctx.Err() != nil {
			t.Fatalf("round didn't finish: %v", detail)
		}
		time.Sleep(time.Second)
	}

	t.Logf("round %s: %v, counts %v", detail["label"], detail["status"], detail["counts"])
	for _, item := range detail["runs"].([]any) {
		run := item.(map[string]any)
		_, view := e.do(admin, "GET", "/projects/"+slug+"/runs/"+run["id"].(string), nil)
		v := view["run"].(map[string]any)
		name := v["persona"].(map[string]any)["name"]
		t.Logf("--- %s: %v, %v turns, %v/%v caller tokens, error %v", name, v["status"], run["turns"], v["input_tokens"], v["output_tokens"], v["error"])
		for _, turn := range v["transcript"].([]any) {
			tt := turn.(map[string]any)
			who := tt["role"]
			if who == "persona" {
				who = name
			}
			t.Logf("  %-7v %v", who, tt["text"])
		}
		if v["status"] != "done" || run["turns"].(float64) < 2 {
			t.Errorf("%s: %v with %v turns", name, v["status"], run["turns"])
		}
	}
	if detail["status"] != "done" {
		t.Errorf("round status %v", detail["status"])
	}
	fmt.Println()
}
