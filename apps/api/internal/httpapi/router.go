// Package httpapi wires the HTTP routes.
package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/rudra016/humbug/apps/api/internal/auth"
	"github.com/rudra016/humbug/apps/api/internal/config"
	"github.com/rudra016/humbug/apps/api/internal/store"
	"github.com/rudra016/humbug/packages/core/llm"
)

type server struct {
	pool *pgxpool.Pool
	q    *store.Queries
	cfg  *config.Config
	jobs *river.Client[pgx.Tx] // insert-only: the worker process runs the jobs
	// jobQueue overrides the River queue (tests use their own, so a running
	// dev worker doesn't pick their jobs up). Empty means the default queue.
	jobQueue string
	// ssePoll is how often round event streams poll; 0 means once a second.
	ssePoll time.Duration
	// listModels checks a provider key; tests swap it. nil means llm.ListModels.
	listModels func(ctx context.Context, f llm.Family, key, baseURL string) ([]string, error)
}

func NewRouter(cfg *config.Config, pool *pgxpool.Pool) (http.Handler, error) {
	jobsClient, err := river.NewClient(riverpgxv5.New(pool), &river.Config{Logger: slog.Default()})
	if err != nil {
		return nil, fmt.Errorf("river client: %w", err)
	}
	s := &server{pool: pool, q: store.New(pool), cfg: cfg, jobs: jobsClient}
	authn := auth.New(cfg.ClerkSecretKey, cfg.WebOrigins, s.q)

	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, requestLogger, middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: cfg.WebOrigins,
		AllowedMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Authorization", "Content-Type"},
		MaxAge:         300,
	}))

	r.Get("/healthz", s.health)
	r.Post("/webhooks/clerk", s.clerkWebhook)
	s.publicRoutes(r)

	r.Route("/v1", func(r chi.Router) {
		r.Use(authn.Require)
		s.v1Routes(r)
	})
	// The MCP server for coding agents, with a project API token.
	r.With(authn.Require).Handle("/mcp", s.mcpHandler())
	return r, nil
}

// publicRoutes needs no sign-in: shared round reports, for anyone with the
// link (hb-134).
func (s *server) publicRoutes(r chi.Router) {
	r.Get("/public/reports/{token}", s.getPublicReport)
	r.Get("/public/reports/{token}/runs/{id}", s.getPublicRun)
}

// v1Routes registers the authenticated API. Handlers read the caller from
// auth.FromContext, so tests can mount these behind a fake principal.
func (s *server) v1Routes(r chi.Router) {
	r.Use(agentGate)
	r.Get("/me", s.me)
	r.Get("/provider-keys", s.listProviderKeys)
	r.Get("/usage", s.getUsage)
	r.Get("/models", s.getModels)
	r.Get("/persona-library", s.getPersonaLibrary)
	r.Put("/provider-keys/{provider}", s.putProviderKey)
	r.Delete("/provider-keys/{provider}", s.deleteProviderKey)
	r.Post("/provider-keys/{provider}/check", s.checkProviderKey)
	r.Route("/projects", func(r chi.Router) {
		r.Get("/", s.listProjects)
		r.Post("/", s.createProject)
		r.Get("/{slug}", s.getProject)
		r.Patch("/{slug}", s.updateProject)
		r.Delete("/{slug}", s.deleteProject)
		r.Post("/{slug}/check", s.checkProject)
		r.Post("/{slug}/analyze", s.startAnalysis)
		r.Get("/{slug}/analysis", s.getAnalysis)
		r.Get("/{slug}/personas", s.listPersonas)
		r.Post("/{slug}/personas", s.createPersona)
		r.Post("/{slug}/personas/starter", s.addStarterPersonas)
		r.Post("/{slug}/personas/library", s.addLibraryPersonas)
		r.Post("/{slug}/personas/rewrite", s.rewriteLibraryPersonas)
		r.Patch("/{slug}/personas/{id}", s.updatePersona)
		r.Get("/{slug}/rounds", s.listRounds)
		r.Post("/{slug}/rounds", s.createRound)
		r.Get("/{slug}/rounds/{id}", s.getRound)
		r.Post("/{slug}/rounds/{id}/cancel", s.cancelRound)
		r.Get("/{slug}/rounds/{id}/events", s.roundEvents)
		r.Get("/{slug}/rounds/{id}/report", s.getReport)
		r.Post("/{slug}/rounds/{id}/share", s.shareRound)
		r.Delete("/{slug}/rounds/{id}/share", s.unshareRound)
		r.Post("/{slug}/rounds/{id}/rescore", s.rescoreRound)
		r.Post("/{slug}/rounds/{id}/recheck", s.recheckRound)
		r.Get("/{slug}/rounds/{id}/compare", s.compareRounds)
		r.Get("/{slug}/runs/{id}", s.getRun)
		r.Post("/{slug}/runs/{id}/retry", s.retryRun)
		r.Get("/{slug}/rounds/{id}/issues", s.listRoundIssues)
		r.Post("/{slug}/rounds/{id}/triage", s.triageRound)
		r.Get("/{slug}/brief", s.getBrief)
		r.Get("/{slug}/issues", s.listIssues)
		r.Get("/{slug}/issues/{issue}", s.getIssue)
		r.Post("/{slug}/issues/{issue}/dismiss", s.dismissIssue)
		r.Post("/{slug}/issues/{issue}/reopen", s.reopenIssue)
		r.Get("/{slug}/bot-secrets", s.listBotSecrets)
		r.Put("/{slug}/bot-secrets/{name}", s.putBotSecret)
		r.Delete("/{slug}/bot-secrets/{name}", s.deleteBotSecret)
		r.Get("/{slug}/tokens", s.listTokens)
		r.Post("/{slug}/tokens", s.createToken)
		r.Delete("/{slug}/tokens/{token}", s.revokeToken)
		r.Get("/{slug}/agent-cap", s.getAgentCap)
		r.Put("/{slug}/agent-cap", s.setAgentCap)
	})
}

func (s *server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.pool.Ping(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "degraded", "db": "unreachable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		slog.Info("http",
			"method", r.Method, "path", r.URL.Path, "status", ww.Status(),
			"dur_ms", time.Since(start).Milliseconds(), "req_id", middleware.GetReqID(r.Context()))
	})
}
