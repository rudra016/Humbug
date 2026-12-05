// Package config reads service configuration from the environment.
//
// In development the repo-root .env is loaded first (values already set in the
// real environment win). In production the platform injects the variables.
package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/joho/godotenv"

	"github.com/rudra016/humbug/apps/api/internal/models"
)

type Config struct {
	Addr                string
	WebOrigins          []string
	DatabaseURL         string // pooled: API traffic
	DatabaseURLUnpooled string // direct: workers and migrations (LISTEN/NOTIFY)
	ClerkSecretKey      string
	ClerkWebhookSecret  string
	EncryptionKey       []byte
	// AllowPrivateBotURLs lets bot requests (the connection check, later the
	// workers) reach loopback and private addresses. Local development only.
	AllowPrivateBotURLs bool
	// LLMConcurrency caps model calls in flight per workspace and provider in
	// one worker process, so parallel scoring stays under per-minute limits.
	LLMConcurrency map[string]int
	// PlatformKeys are the platform's own provider keys (provider -> key), for
	// workspaces without their own; empty when none is set.
	PlatformKeys map[string]string
	// PlanTokenCaps is each plan's monthly allowance of tokens on platform
	// keys. A plan that isn't listed gets none.
	PlanTokenCaps map[string]int64
	// Models is the model scheme: which models each plan offers per role.
	// MODELS_FILE replaces the built-in defaults (models.Default).
	Models *models.Scheme
}

// DefaultPlanTokenCaps: a round of 3 personas, 2 repeats, 6 turns uses about
// 100k tokens with scoring; a project analysis about 30k.
var DefaultPlanTokenCaps = map[string]int64{"free": 300_000, "pro": 5_000_000}

// DefaultLLMConcurrency: Gemini's free tier allows only a few requests a minute.
// Groq's free tier allows about 8,000 tokens a minute per model: one call
// at a time keeps its retries from fighting each other.
var DefaultLLMConcurrency = map[string]int{"anthropic": 8, "openai": 8, "gemini": 2, "groq": 1}

// Load reads the environment. It fails only on values that are present but
// malformed, or on what every process needs (a database URL). Features whose
// secrets are missing are disabled at their own call sites with a clear error.
func Load() (*Config, error) {
	envDir := loadDotEnv()

	c := &Config{
		Addr:                env("API_ADDR", ":8080"),
		DatabaseURL:         os.Getenv("DATABASE_URL"),
		DatabaseURLUnpooled: os.Getenv("DATABASE_URL_UNPOOLED"),
		ClerkSecretKey:      os.Getenv("CLERK_SECRET_KEY"),
		ClerkWebhookSecret:  os.Getenv("CLERK_WEBHOOK_SIGNING_SECRET"),
		AllowPrivateBotURLs: os.Getenv("ALLOW_PRIVATE_BOT_URLS") == "true",
	}
	// Railway and similar platforms inject PORT.
	if p := os.Getenv("PORT"); p != "" && os.Getenv("API_ADDR") == "" {
		c.Addr = ":" + p
	}
	for _, o := range strings.Split(env("WEB_ORIGIN", "http://localhost:3000"), ",") {
		if o = strings.TrimSpace(o); o != "" {
			c.WebOrigins = append(c.WebOrigins, o)
		}
	}
	if c.DatabaseURL == "" {
		return nil, errors.New("DATABASE_URL is not set (see .env.example)")
	}
	if c.DatabaseURLUnpooled == "" {
		c.DatabaseURLUnpooled = c.DatabaseURL
	}
	c.LLMConcurrency = map[string]int{}
	for k, v := range DefaultLLMConcurrency {
		c.LLMConcurrency[k] = v
	}
	if spec := os.Getenv("LLM_CONCURRENCY"); spec != "" {
		for _, part := range strings.Split(spec, ",") {
			name, n, ok := strings.Cut(strings.TrimSpace(part), "=")
			v, err := strconv.Atoi(strings.TrimSpace(n))
			if !ok || err != nil || v < 0 {
				return nil, fmt.Errorf("LLM_CONCURRENCY: want provider=n pairs like gemini=2,openai=8, got %q", part)
			}
			c.LLMConcurrency[strings.TrimSpace(name)] = v
		}
	}
	c.PlatformKeys = map[string]string{}
	for provider, name := range map[string]string{"anthropic": "PLATFORM_ANTHROPIC_API_KEY", "openai": "PLATFORM_OPENAI_API_KEY", "gemini": "PLATFORM_GEMINI_API_KEY", "groq": "PLATFORM_GROQ_API_KEY"} {
		if k := strings.TrimSpace(os.Getenv(name)); k != "" {
			c.PlatformKeys[provider] = k
		}
	}
	c.PlanTokenCaps = map[string]int64{}
	for k, v := range DefaultPlanTokenCaps {
		c.PlanTokenCaps[k] = v
	}
	if spec := os.Getenv("PLAN_TOKEN_CAPS"); spec != "" {
		for _, part := range strings.Split(spec, ",") {
			name, n, ok := strings.Cut(strings.TrimSpace(part), "=")
			v, err := strconv.ParseInt(strings.TrimSpace(n), 10, 64)
			if !ok || err != nil || v < 0 {
				return nil, fmt.Errorf("PLAN_TOKEN_CAPS: want plan=tokens pairs like free=300000,pro=5000000, got %q", part)
			}
			c.PlanTokenCaps[strings.TrimSpace(name)] = v
		}
	}
	if k := os.Getenv("ENCRYPTION_KEY"); k != "" {
		key, err := base64.StdEncoding.DecodeString(k)
		if err != nil || len(key) != 32 {
			return nil, fmt.Errorf("ENCRYPTION_KEY must be 32 bytes, base64 encoded (openssl rand -base64 32)")
		}
		c.EncryptionKey = key
	}
	// A relative MODELS_FILE is read from the .env's folder (the repo root).
	modelsFile := strings.TrimSpace(os.Getenv("MODELS_FILE"))
	if modelsFile != "" && !filepath.IsAbs(modelsFile) && envDir != "" {
		modelsFile = filepath.Join(envDir, modelsFile)
	}
	scheme, err := models.Load(modelsFile, c.AllowPrivateBotURLs)
	if err != nil {
		return nil, fmt.Errorf("MODELS_FILE: %w", err)
	}
	c.Models = scheme
	return c, nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// loadDotEnv walks up from the working directory and loads the first .env it
// finds, so `go run ./cmd/api` works from apps/api or from the repo root.
func loadDotEnv() (dir string) {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	for range 5 {
		p := filepath.Join(dir, ".env")
		if _, err := os.Stat(p); err == nil {
			_ = godotenv.Load(p)
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
	return ""
}
