package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/rudra016/humbug/apps/api/internal/auth"
	"github.com/rudra016/humbug/apps/api/internal/store"
	"github.com/rudra016/humbug/packages/core/bot"
)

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
		s.analyzeAfterCreate(r, row, &p.UserID)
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

// normalizeBotConfig validates a bot config with the same parser the workers
// and runner use (packages/core/bot) and returns it re-encoded as compact JSON.
// ${NAME} secrets stay as written: they are resolved when the bot is called.
// Plain secrets (API keys, auth headers) must not be stored here.
func normalizeBotConfig(raw json.RawMessage) ([]byte, error) {
	var cfg map[string]any
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, errors.New("must be a JSON object")
	}
	typ, _ := cfg["type"].(string)
	if typ == "" {
		typ, _ = cfg["adapter"].(string)
	}
	if typ == "command" {
		// Runner-only: the hosted side never runs it, so only check it's there.
		if !hasCommand(cfg["command"]) {
			return nil, errors.New("command is required")
		}
		return json.Marshal(cfg)
	}
	anySecret := func(string) (string, bool) { return "secret", true }
	if _, err := bot.New(raw, bot.Options{Env: anySecret}); err != nil {
		return nil, errors.New(strings.TrimPrefix(err.Error(), "bot: "))
	}
	if where := botPlainSecret(cfg); where != "" {
		return nil, fmt.Errorf("%s looks like a secret written out in full; save it as a bot secret and write ${NAME} instead", where)
	}
	return json.Marshal(cfg)
}

// secretKey matches header and body field names that carry credentials.
var secretKey = regexp.MustCompile(`(?i)(authorization|api[-_]?key|token|secret|password|passwd|cookie|credential)`)

// botPlainSecret checks the parts of a bot config that are sent: headers and
// the request bodies of start, say, end and auth.login.
func botPlainSecret(cfg map[string]any) string {
	parts := map[string]any{"headers": cfg["headers"]}
	steps := map[string]any{"start": cfg["start"], "say": cfg["say"], "end": cfg["end"]}
	if a, ok := cfg["auth"].(map[string]any); ok {
		steps["auth.login"] = a["login"]
	}
	for name, step := range steps {
		if m, ok := step.(map[string]any); ok {
			parts[name+".headers"], parts[name+".body"] = m["headers"], m["body"]
		}
	}
	for _, name := range slices.Sorted(maps.Keys(parts)) {
		if found := plainSecret(parts[name], name); found != "" {
			return found
		}
	}
	return ""
}

// plainSecret finds a credential-like field (a header, or a key in a request
// body) whose value is written out instead of coming from ${NAME} or
// {{token}}, and returns its path; "" when there is none.
func plainSecret(v any, path string) string {
	switch t := v.(type) {
	case map[string]any:
		for _, k := range slices.Sorted(maps.Keys(t)) {
			p := k
			if path != "" {
				p = path + "." + k
			}
			if str, ok := t[k].(string); ok && secretKey.MatchString(k) && !strings.Contains(str, "${") && !strings.Contains(str, "{{") && strings.TrimSpace(str) != "" {
				return p
			}
			if found := plainSecret(t[k], p); found != "" {
				return found
			}
		}
	case []any:
		for i, x := range t {
			if found := plainSecret(x, fmt.Sprintf("%s[%d]", path, i)); found != "" {
				return found
			}
		}
	}
	return ""
}

// hasCommand accepts "node bot.js" or ["node", "bot.js"].
func hasCommand(v any) bool {
	switch c := v.(type) {
	case string:
		return strings.TrimSpace(c) != ""
	case []any:
		if len(c) == 0 {
			return false
		}
		first, _ := c[0].(string)
		return strings.TrimSpace(first) != ""
	}
	return false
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

type updateProjectRequest struct {
	Name       *string         `json:"name"`
	BotConfig  json.RawMessage `json:"bot_config"`
	BotContext *string         `json:"bot_context"`
}

// updateProject changes a project's name, bot config or context. The slug
// stays, so links keep working.
func (s *server) updateProject(w http.ResponseWriter, r *http.Request) {
	project, _, ok := s.loadProject(w, r, true)
	if !ok {
		return
	}
	var req updateProjectRequest
	dec := json.NewDecoder(io.LimitReader(r.Body, maxBotConfig+maxBotContext+4096))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	// Reuse create's rules on whatever was sent, filling in the rest.
	check := createProjectRequest{Name: project.Name, BotConfig: json.RawMessage(project.BotConfig), BotContext: req.BotContext}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		req.Name, check.Name = &name, name
	}
	if req.BotConfig != nil {
		check.BotConfig = req.BotConfig
	}
	fields := validateCreateProject(check)
	params := store.UpdateProjectParams{ID: project.ID, Name: req.Name, SetContext: req.BotContext != nil, BotContext: req.BotContext}
	if req.BotConfig != nil && fields["bot_config"] == "" {
		cfg, err := normalizeBotConfig(req.BotConfig)
		if err != nil {
			fields["bot_config"] = err.Error()
		}
		params.BotConfig = cfg
	}
	if len(fields) > 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid project", "fields": fields})
		return
	}
	row, err := s.q.UpdateProject(r.Context(), params)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not update project")
		return
	}
	writeJSON(w, http.StatusOK, toProjectJSON(row))
}

// deleteProject removes a project and everything under it. Queued jobs for
// its runs find them gone and cancel themselves.
func (s *server) deleteProject(w http.ResponseWriter, r *http.Request) {
	project, p, ok := s.loadProject(w, r, true)
	if !ok {
		return
	}
	if !canManageKeys(p) {
		writeError(w, http.StatusForbidden, "only workspace owners and admins can delete projects")
		return
	}
	n, err := s.q.DeleteProject(r.Context(), project.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not delete project")
		return
	}
	if n == 0 {
		writeError(w, http.StatusConflict, "a round is still in progress: cancel it first")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
