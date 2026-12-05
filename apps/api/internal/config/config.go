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
	"strings"

	"github.com/joho/godotenv"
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
}

// Load reads the environment. It fails only on values that are present but
// malformed, or on what every process needs (a database URL). Features whose
// secrets are missing are disabled at their own call sites with a clear error.
func Load() (*Config, error) {
	loadDotEnv()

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
	if k := os.Getenv("ENCRYPTION_KEY"); k != "" {
		key, err := base64.StdEncoding.DecodeString(k)
		if err != nil || len(key) != 32 {
			return nil, fmt.Errorf("ENCRYPTION_KEY must be 32 bytes, base64 encoded (openssl rand -base64 32)")
		}
		c.EncryptionKey = key
	}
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
func loadDotEnv() {
	dir, err := os.Getwd()
	if err != nil {
		return
	}
	for range 5 {
		p := filepath.Join(dir, ".env")
		if _, err := os.Stat(p); err == nil {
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
