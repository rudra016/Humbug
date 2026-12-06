//go:build live

// A real round against an auth-backed bot (hb-107): BuyBuyBaby from
// apps/demobot, behind a login, with its client secret stored as a project
// bot secret. Start the demo bot with short tokens so runs cross an expiry:
//
//	DEMOBOT_TOKEN_TTL=20s make dev-restart s=bot
//	HUMBUG_LIVE_OPENAI_KEY=sk-... go test -tags live -run TestLiveAuthRound -v ./internal/httpapi/
//
// HUMBUG_LIVE_SHOP_URL overrides http://127.0.0.1:9999. The config has no
// expires_in, so an expired token shows up as a 401 and the conversation
// logs in again; count "shop login" lines in .logs/bot.log to see it. One
// job at a time keeps the demo bot under Groq's free tokens-per-minute.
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

func TestLiveAuthRound(t *testing.T) {
	key := os.Getenv("HUMBUG_LIVE_OPENAI_KEY")
	if key == "" {
		t.Skip("set HUMBUG_LIVE_OPENAI_KEY")
	}
	shop := os.Getenv("HUMBUG_LIVE_SHOP_URL")
	if shop == "" {
		shop = "http://127.0.0.1:9999"
	}
	const queue = "humbug_live_auth"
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
	slug := e.createProject(admin, "BuyBuyBaby", map[string]any{
		"type": "http", "url": shop + "/chat/ecommerce",
		"headers":  map[string]any{"Authorization": "Bearer {{token}}"},
		"response": map[string]any{"reply": "reply", "ends": map[string]any{"handoff": "handed off"}},
		"auth": map[string]any{
			"login": map[string]any{"url": shop + "/auth/login", "body": map[string]any{"client_id": "buybuybaby-humbug", "client_secret": "${SHOP_CLIENT_SECRET}"}},
			"token": "access_token",
		},
	})
	base := "/projects/" + slug
	if code, body := e.do(admin, "PUT", base+"/bot-secrets/SHOP_CLIENT_SECRET", map[string]any{"value": "bbb-dev-secret"}); code != http.StatusOK {
		t.Fatalf("put secret: %d %v", code, body)
	}
	_, check := e.do(admin, "POST", base+"/check", map[string]any{"message": "Where is my bassinet?"})
	t.Logf("check: ok %v, problem %v", check["ok"], check["problem"])
	if check["ok"] != true {
		t.Fatalf("check = %v", check)
	}
	if code, body := e.do(admin, "POST", base+"/personas/starter", nil); code != http.StatusCreated {
		t.Fatalf("starter: %d %v", code, body)
	}
	code, round := e.do(admin, "POST", base+"/rounds", map[string]any{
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
		_, detail = e.do(admin, "GET", base+"/rounds/"+roundID, nil)
		if s := detail["status"]; s == "done" || s == "failed" {
			break
		}
		if ctx.Err() != nil {
			rows, _ := e.s.pool.Query(context.Background(), `SELECT kind, state, attempt, coalesce(errors::text, '') FROM river_job WHERE queue = $1 ORDER BY id`, queue)
			for rows.Next() {
				var kind, state, errs string
				var attempt int
				_ = rows.Scan(&kind, &state, &attempt, &errs)
				t.Logf("job %s: %s, attempt %d %.300s", kind, state, attempt, errs)
			}
			rows.Close()
			t.Fatalf("round didn't finish: %v", detail)
		}
		time.Sleep(2 * time.Second)
	}
	t.Logf("round: %v, counts %v", detail["status"], detail["counts"])
	for _, item := range detail["runs"].([]any) {
		run := item.(map[string]any)
		_, view := e.do(admin, "GET", base+"/runs/"+run["id"].(string), nil)
		v := view["run"].(map[string]any)
		name := v["persona"].(map[string]any)["name"]
		t.Logf("--- %s: %v, %v turns, error %v", name, v["status"], run["turns"], v["error"])
		for _, turn := range v["transcript"].([]any) {
			tt := turn.(map[string]any)
			text := tt["text"].(string)
			if strings.Contains(text, "bbb-dev-secret") || strings.Contains(text, "bbb_") {
				t.Errorf("%s: a secret or token reached the transcript: %q", name, text)
			}
			t.Logf("  %-7v %.140s", tt["role"], text)
		}
		if v["status"] != "done" || run["turns"].(float64) < 2 {
			t.Errorf("%s: %v with %v turns", name, v["status"], run["turns"])
		}
	}
	if detail["status"] != "done" {
		t.Errorf("round status %v", detail["status"])
	}
}
