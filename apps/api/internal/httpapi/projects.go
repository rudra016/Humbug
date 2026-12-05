package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/rudra016/humbug/apps/api/internal/auth"
	"github.com/rudra016/humbug/apps/api/internal/store"
)

// Bot adapter types a project can use (plan.md section 4, "Bot adapters").
// The agent adapter is configured through the SDK, not here.
var adapterTypes = map[string]bool{"http": true, "chat_completions": true, "command": true}

const (
	maxProjectName  = 80
	maxSlugLen      = 48
	maxBotConfig    = 16 << 10
	maxBotContext   = 200 << 10
	maxSlugAttempts = 20
)

type projectJSON struct {
	ID         string          `json:"id"`
	Name       string          `json:"name"`
	Slug       string          `json:"slug"`
	BotConfig  json.RawMessage `json:"bot_config"`
	BotContext *string         `json:"bot_context"`
	BotProfile json.RawMessage `json:"bot_profile"`
	CreatedBy  *string         `json:"created_by"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}

func toProjectJSON(p store.Project) projectJSON {
	out := projectJSON{
		ID:         p.ID.String(),
		Name:       p.Name,
		Slug:       p.Slug,
		BotConfig:  json.RawMessage(p.BotConfig),
		BotContext: p.BotContext,
		BotProfile: json.RawMessage("null"),
		CreatedBy:  p.CreatedBy,
		CreatedAt:  p.CreatedAt.Time,
		UpdatedAt:  p.UpdatedAt.Time,
	}
	if len(p.BotProfile) > 0 {
		out.BotProfile = json.RawMessage(p.BotProfile)
	}
	return out
}

// workspacePrincipal returns the caller, or writes 409 when no workspace is
// active: every project belongs to one.
func workspacePrincipal(w http.ResponseWriter, r *http.Request) (auth.Principal, bool) {
	p, _ := auth.FromContext(r.Context())
	if p.WorkspaceID == "" {
		writeError(w, http.StatusConflict, "no active workspace: create or select one first")
		return p, false
	}
	return p, true
}

func (s *server) listProjects(w http.ResponseWriter, r *http.Request) {
	p, ok := workspacePrincipal(w, r)
	if !ok {
		return
	}
	rows, err := s.q.ListProjects(r.Context(), p.WorkspaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list projects")
		return
	}
	out := make([]projectJSON, 0, len(rows))
	for _, row := range rows {
		out = append(out, toProjectJSON(row))
	}
	writeJSON(w, http.StatusOK, map[string]any{"projects": out})
}

func (s *server) getProject(w http.ResponseWriter, r *http.Request) {
	p, ok := workspacePrincipal(w, r)
	if !ok {
		return
	}
	row, err := s.q.GetProjectBySlug(r.Context(), store.GetProjectBySlugParams{
		WorkspaceID: p.WorkspaceID, Slug: chi.URLParam(r, "slug"),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "project not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load project")
		return
	}
	writeJSON(w, http.StatusOK, toProjectJSON(row))
}

type createProjectRequest struct {
	Name       string          `json:"name"`
	BotConfig  json.RawMessage `json:"bot_config"`
	BotContext *string         `json:"bot_context"`
}

func (s *server) createProject(w http.ResponseWriter, r *http.Request) {
	p, ok := workspacePrincipal(w, r)
	if !ok {
		return
	}
	if !p.CanWrite() {
		writeError(w, http.StatusForbidden, "viewers can't create projects")
		return
	}

	var req createProjectRequest
	dec := json.NewDecoder(io.LimitReader(r.Body, maxBotConfig+maxBotContext+4096))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if fields := validateCreateProject(req); len(fields) > 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid project", "fields": fields})
		return
	}
	cfg, err := normalizeBotConfig(req.BotConfig)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid project", "fields": map[string]string{"bot_config": err.Error()}})
		return
	}

	base := slugify(req.Name)
	for i := 1; i <= maxSlugAttempts; i++ {
		slug := base
		if i > 1 {
			suffix := fmt.Sprintf("-%d", i)
			slug = strings.TrimRight(truncate(base, maxSlugLen-len(suffix)), "-") + suffix
		}
		row, err := s.q.CreateProject(r.Context(), store.CreateProjectParams{
			WorkspaceID: p.WorkspaceID,
			Name:        req.Name,
			Slug:        slug,
			BotConfig:   cfg,
			BotContext:  req.BotContext,
			CreatedBy:   &p.UserID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			continue // slug taken in this workspace; try the next suffix
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not create project")
			return
		}
		writeJSON(w, http.StatusCreated, toProjectJSON(row))
		return
	}
	writeError(w, http.StatusConflict, "too many projects with this name; pick a different name")
}

// validateCreateProject returns field errors, keyed by JSON field name.
func validateCreateProject(req createProjectRequest) map[string]string {
	fields := map[string]string{}
	switch n := utf8.RuneCountInString(req.Name); {
	case n == 0:
		fields["name"] = "required"
	case n > maxProjectName:
		fields["name"] = fmt.Sprintf("at most %d characters", maxProjectName)
	}
	if len(req.BotConfig) == 0 || string(req.BotConfig) == "null" {
		fields["bot_config"] = "required"
	} else if len(req.BotConfig) > maxBotConfig {
		fields["bot_config"] = "too large"
	}
	if req.BotContext != nil && len(*req.BotContext) > maxBotContext {
		fields["bot_context"] = "too large"
	}
	return fields
}

// normalizeBotConfig checks the adapter-specific required fields and returns
// the config re-encoded as compact JSON. Secrets (API keys, auth headers) must
// not be stored here; they get their own encrypted storage later.
func normalizeBotConfig(raw json.RawMessage) ([]byte, error) {
	var cfg map[string]any
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, errors.New("must be a JSON object")
	}
	typ, _ := cfg["type"].(string)
	if !adapterTypes[typ] {
		return nil, errors.New(`type must be "http", "chat_completions" or "command"`)
	}
	switch typ {
	case "http", "chat_completions":
		u, _ := cfg["url"].(string)
		parsed, err := url.Parse(u)
		if u == "" || err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return nil, errors.New("url must be an absolute http or https URL")
		}
	case "command":
		if c, _ := cfg["command"].(string); strings.TrimSpace(c) == "" {
			return nil, errors.New("command is required")
		}
	}
	return json.Marshal(cfg)
}

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

// slugify makes a URL-safe slug: "Support Bot (EU)" → "support-bot-eu".
func slugify(name string) string {
	s := nonSlug.ReplaceAllString(strings.ToLower(name), "-")
	s = strings.Trim(truncate(strings.Trim(s, "-"), maxSlugLen), "-")
	if s == "" {
		return "project"
	}
	return s
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
