//go:build live

// A real round, end to end: handlers, River, the converse and score workers,
// a real caller model (OpenAI), a real bot and a real validator (Anthropic,
// the default for an OpenAI caller). Costs well under a dollar; never runs in
// make check.
//
//	HUMBUG_LIVE_OPENAI_KEY=sk-... HUMBUG_LIVE_ANTHROPIC_KEY=sk-ant-... \
//	  go test -tags live -run TestLiveRound -v ./internal/httpapi/
//
// HUMBUG_LIVE_JUDGE=groq with HUMBUG_LIVE_GROQ_KEY judges on Groq instead
// (its default validator, Qwen) and needs no Anthropic key.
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
	judge, judgeEnv := "anthropic", "HUMBUG_LIVE_ANTHROPIC_KEY"
	if os.Getenv("HUMBUG_LIVE_JUDGE") == "groq" {
		judge, judgeEnv = "groq", "HUMBUG_LIVE_GROQ_KEY"
	}
	key, judgeKey := os.Getenv("HUMBUG_LIVE_OPENAI_KEY"), os.Getenv(judgeEnv)
	if key == "" || judgeKey == "" {
		t.Skip("set HUMBUG_LIVE_OPENAI_KEY and " + judgeEnv)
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
	for provider, k := range map[string]string{"openai": key, judge: judgeKey} {
		if code, body := e.do(admin, "PUT", "/provider-keys/"+provider, map[string]any{"key": k}); code != http.StatusOK {
			t.Fatalf("put %s key: %d %v", provider, code, body)
		}
	}
	slug := e.createProject(admin, "Kettle Co support", map[string]any{"type": "http", "url": bot.URL, "response": map[string]any{"reply": "reply"}})
	if code, body := e.do(admin, "POST", "/projects/"+slug+"/personas/starter", nil); code != http.StatusCreated {
		t.Fatalf("starter: %d %v", code, body)
	}
	code, round := e.do(admin, "POST", "/projects/"+slug+"/rounds", map[string]any{
		"caller": map[string]any{"family": "openai", "model": liveModel}, "repeats": 2, "max_turns": 6,
	})
	if code != http.StatusCreated {
		t.Fatalf("round: %d %v", code, round)
	}
	roundID := round["id"].(string)

	workers := river.NewWorkers()
	river.AddWorker(workers, &jobs.ConverseWorker{Pool: e.s.pool, Cfg: e.s.cfg})
	river.AddWorker(workers, &jobs.ScoreWorker{Pool: e.s.pool, Cfg: e.s.cfg})
	river.AddWorker(workers, &jobs.AnalyzeWorker{Pool: e.s.pool, Cfg: e.s.cfg}) // creating the project queued one
	client, err := river.NewClient(riverpgxv5.New(e.s.pool), &river.Config{
		Queues: map[string]river.QueueConfig{queue: {MaxWorkers: 6}}, Workers: workers,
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

	_, report := e.do(admin, "GET", "/projects/"+slug+"/rounds/"+roundID+"/report", nil)
	t.Logf("=== report: validator %v", report["round"].(map[string]any)["validator"])
	t.Logf("%-8s %-15s %-13s %-10s %-9s %-12s", "persona", "resolved", "understanding", "only asked", "recovery", "same actions")
	for _, item := range report["personas"].([]any) {
		p := item.(map[string]any)
		name := p["persona"].(map[string]any)["name"]
		t.Logf("%-8v %-15v %-13v %-10v %-9v %-12v", name, p["resolved"], p["understanding"], p["only_asked"], p["recovery"], p["same_actions"])
		for _, is := range p["issues"].([]any) {
			i := is.(map[string]any)
			t.Logf("    [%v] r%v turn %v %v: %v", i["severity"], i["repeat_index"], i["turn"], i["validator"], i["note"])
		}
		if p["scored"] != true || p["understanding"] == nil || p["only_asked"] == nil || p["same_actions"] == nil || p["resolved"] == nil || p["recovery"] == nil {
			t.Errorf("%v isn't fully scored: %v", name, p)
		}
	}
	if errs := report["errors"].([]any); len(errs) > 0 {
		t.Errorf("validator errors: %v", errs)
	}
	fmt.Println()
}
