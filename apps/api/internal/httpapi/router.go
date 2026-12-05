// Package httpapi wires the HTTP routes.
package httpapi

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rudra016/humbug/apps/api/internal/auth"
	"github.com/rudra016/humbug/apps/api/internal/config"
	"github.com/rudra016/humbug/apps/api/internal/store"
)

type server struct {
	pool *pgxpool.Pool
	q    *store.Queries
	cfg  *config.Config
}

func NewRouter(cfg *config.Config, pool *pgxpool.Pool) http.Handler {
	s := &server{pool: pool, q: store.New(pool), cfg: cfg}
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

	r.Route("/v1", func(r chi.Router) {
		r.Use(authn.Require)
		s.v1Routes(r)
	})
	return r
}

// v1Routes registers the authenticated API. Handlers read the caller from
// auth.FromContext, so tests can mount these behind a fake principal.
func (s *server) v1Routes(r chi.Router) {
	r.Get("/me", s.me)
	r.Get("/provider-keys", s.listProviderKeys)
	r.Put("/provider-keys/{provider}", s.putProviderKey)
	r.Delete("/provider-keys/{provider}", s.deleteProviderKey)
	r.Route("/projects", func(r chi.Router) {
		r.Get("/", s.listProjects)
		r.Post("/", s.createProject)
		r.Get("/{slug}", s.getProject)
		r.Post("/{slug}/check", s.checkProject)
		r.Get("/{slug}/personas", s.listPersonas)
		r.Post("/{slug}/personas", s.createPersona)
		r.Post("/{slug}/personas/starter", s.addStarterPersonas)
		r.Patch("/{slug}/personas/{id}", s.updatePersona)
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
