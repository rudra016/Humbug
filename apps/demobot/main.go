// Command demobot serves two bots to test Humbug against locally. /chat is
// Kettle Co's support assistant (below), open to anyone, /chat/stream the
// same assistant streaming its answer (stream.go) and /chat/ws the same
// assistant over a WebSocket (ws.go); /chat/ecommerce is
// BuyBuyBaby, a shop assistant behind a login (buybuybaby.go). Both are
// played by Groq's openai/gpt-oss-20b through
// its OpenAI-compatible API. Kettle Co speaks the http adapter's default request
// ({message, history, session}; history already holds the new message) and
// answers in plain text, so a project needs only {"type":"http","url":...}.
//
//	GROQ_API_KEY=gsk_... go run ./apps/demobot      (or make dev, service "bot")
//
// Env: GROQ_API_KEY (required), DEMOBOT_ADDR (127.0.0.1:9999),
// DEMOBOT_MODEL (openai/gpt-oss-20b); for BuyBuyBaby, DEMOBOT_TOKEN_TTL (5m),
// DEMOBOT_SHOP_CLIENT_ID and DEMOBOT_SHOP_CLIENT_SECRET (dev defaults
// buybuybaby-humbug and bbb-dev-secret). .env is read when present.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"github.com/rudra016/humbug/packages/core/llm"
)

const groqURL = "https://api.groq.com/openai/v1"

// system is the live tests' Kettle Co prompt (apps/api/internal/httpapi/live_round_test.go).
const system = "You are the support chat assistant for Kettle Co, a small appliance store. Customers can pay bills in the Kettle Co app or customer portal (reset access with a verification code sent by text), or by phone at 0800 555 0199, Monday to Friday, 9am to 5pm. Human agents are available by phone only. Keep replies short."

type request struct {
	Message string `json:"message"`
	History []struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	} `json:"history"`
}

func main() {
	loadDotEnv()
	key := strings.TrimSpace(os.Getenv("GROQ_API_KEY"))
	if key == "" {
		slog.Error("GROQ_API_KEY is not set (see .env.example)")
		os.Exit(1)
	}
	addr := envOr("DEMOBOT_ADDR", "127.0.0.1:9999")
	model, err := llm.New(llm.Config{Family: llm.OpenAI, Model: envOr("DEMOBOT_MODEL", "openai/gpt-oss-20b"),
		APIKey: key, BaseURL: groqURL, MaxRetries: 3, Timeout: 30 * time.Second})
	if err != nil {
		slog.Error("model", "err", err)
		os.Exit(1)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /chat", func(w http.ResponseWriter, r *http.Request) {
		var in request
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&in); err != nil {
			http.Error(w, "want JSON {message, history}", http.StatusBadRequest)
			return
		}
		msgs := conversation(in)
		start := time.Now()
		resp, err := model.Complete(r.Context(), msgs, llm.Options{System: system, MaxTokens: 1500})
		if err != nil {
			slog.Error("reply failed", "err", err)
			http.Error(w, "the assistant is unavailable right now", http.StatusBadGateway)
			return
		}
		slog.Info("reply", "turns", len(msgs), "ms", time.Since(start).Milliseconds(), "tokens", resp.Usage.InputTokens+resp.Usage.OutputTokens)
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = io.WriteString(w, strings.TrimSpace(resp.Text))
	})
	kettle := &streamer{baseURL: groqURL, key: key, model: envOr("DEMOBOT_MODEL", "openai/gpt-oss-20b"), client: &http.Client{Timeout: 60 * time.Second}}
	mux.HandleFunc("POST /chat/stream", kettle.handle)
	mux.HandleFunc("GET /chat/ws", (&wsChat{model: model}).handle)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "ok") })
	ttl, err := time.ParseDuration(envOr("DEMOBOT_TOKEN_TTL", "5m"))
	if err != nil || ttl <= 0 {
		slog.Error("DEMOBOT_TOKEN_TTL must be a duration such as 5m")
		os.Exit(1)
	}
	newShop(model, envOr("DEMOBOT_SHOP_CLIENT_ID", defaultShopClient), envOr("DEMOBOT_SHOP_CLIENT_SECRET", defaultShopSecret), ttl).routes(mux)

	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()
	slog.Info("demo bot listening", "addr", "http://"+addr+"/chat", "stream", "http://"+addr+"/chat/stream", "ws", "ws://"+addr+"/chat/ws", "shop", "http://"+addr+"/chat/ecommerce", "token_ttl", ttl.String(), "model", model.Name())
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("serve", "err", err)
		os.Exit(1)
	}
}

// conversation turns the request into model messages; history already holds
// the new message, and without history it is just the message.
func conversation(in request) []llm.Message {
	var msgs []llm.Message
	for _, h := range in.History {
		role := llm.User
		if h.Role == "assistant" {
			role = llm.Assistant
		}
		msgs = append(msgs, llm.Message{Role: role, Content: h.Content})
	}
	if len(msgs) == 0 || msgs[len(msgs)-1].Role != llm.User {
		msgs = append(msgs, llm.Message{Role: llm.User, Content: in.Message})
	}
	return msgs
}

func envOr(k, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return fallback
}

// loadDotEnv loads the nearest .env up the tree; the real environment wins.
func loadDotEnv() {
	dir, err := os.Getwd()
	if err != nil {
		return
	}
	for range 5 {
		if p := filepath.Join(dir, ".env"); fileExists(p) {
			_ = godotenv.Load(p)
			return
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return
		}
		dir = parent
	}
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }
