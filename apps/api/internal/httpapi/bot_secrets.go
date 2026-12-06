package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/rudra016/humbug/apps/api/internal/secrets"
	"github.com/rudra016/humbug/apps/api/internal/store"
	"github.com/rudra016/humbug/packages/core/bot"
)

// Bot secrets (hb-107): values a project's bot config uses as ${NAME}, such
// as an API key or login credentials. Stored encrypted, write-only: the API
// lists names, never values.

const (
	maxBotSecrets     = 20
	maxBotSecretBytes = 8 << 10
)

var botSecretName = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,63}$`)

type botSecretJSON struct {
	Name      string    `json:"name"`
	UpdatedBy *string   `json:"updated_by"`
	UpdatedAt time.Time `json:"updated_at"`
}

// listBotSecrets is GET /projects/{slug}/bot-secrets: the names set, the
// names the bot config uses, and those it uses that aren't set.
func (s *server) listBotSecrets(w http.ResponseWriter, r *http.Request) {
	project, _, ok := s.loadProject(w, r, false)
	if !ok {
		return
	}
	rows, err := s.q.ListBotSecretNames(r.Context(), project.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list the bot's secrets")
		return
	}
	out := make([]botSecretJSON, 0, len(rows))
	names := make([]string, 0, len(rows))
	for _, row := range rows {
		out = append(out, botSecretJSON{Name: row.Name, UpdatedBy: row.UpdatedBy, UpdatedAt: row.UpdatedAt.Time})
		names = append(names, row.Name)
	}
	used := bot.SecretNames(project.BotConfig)
	if used == nil {
		used = []string{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"secrets": out, "used": used, "missing": missingSecrets(used, names)})
}

// missingSecrets is the used names that aren't set, in used's order.
func missingSecrets(used, set []string) []string {
	missing := []string{}
	for _, n := range used {
		if !slices.Contains(set, n) {
			missing = append(missing, n)
		}
	}
	return missing
}

// missingSecretsProblem is the fields.bot_config message for a project whose
// bot config uses a ${NAME} with no secret set, or "" when nothing is missing.
// Analyses and rounds refuse to start until it's "".
func (s *server) missingSecretsProblem(ctx context.Context, project store.Project) (string, error) {
	used := bot.SecretNames(project.BotConfig)
	if len(used) == 0 {
		return "", nil
	}
	rows, err := s.q.ListBotSecretNames(ctx, project.ID)
	if err != nil {
		return "", err
	}
	names := make([]string, 0, len(rows))
	for _, row := range rows {
		names = append(names, row.Name)
	}
	missing := missingSecrets(used, names)
	if len(missing) == 0 {
		return "", nil
	}
	for i, n := range missing {
		missing[i] = "${" + n + "}"
	}
	return "The bot config uses " + strings.Join(missing, ", ") + ", which this project has no secret for. Add it under the bot's secrets.", nil
}

// signsIn reports whether a bot config needs credentials: a login step, or
// any ${NAME} secret (an API key header, say). Only bots that don't are
// analysed on their own when the project is created; the rest wait for the
// owner to press Analyze once Test connection passes.
func signsIn(cfg json.RawMessage) bool {
	var c struct {
		Auth *struct {
			Login json.RawMessage `json:"login"`
		} `json:"auth"`
	}
	_ = json.Unmarshal(cfg, &c)
	return (c.Auth != nil && len(c.Auth.Login) > 0 && string(c.Auth.Login) != "null") || len(bot.SecretNames(cfg)) > 0
}

// botSecretAdmin loads the project and the {name} for a change: signed-in
// owners and admins only.
func (s *server) botSecretAdmin(w http.ResponseWriter, r *http.Request) (store.Project, string, *string, bool) {
	project, p, ok := s.loadProject(w, r, true)
	if !ok {
		return project, "", nil, false
	}
	if !canManageKeys(p) {
		writeError(w, http.StatusForbidden, "only workspace owners and admins can change the bot's secrets")
		return project, "", nil, false
	}
	name := chi.URLParam(r, "name")
	if !botSecretName.MatchString(name) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid secret", "fields": map[string]string{
			"name": "capital letters, digits and _, starting with a letter, at most 64 characters (e.g. SHOP_CLIENT_SECRET)"}})
		return project, "", nil, false
	}
	var by *string
	if p.UserID != "" {
		by = &p.UserID
	}
	return project, name, by, true
}

// putBotSecret is PUT /projects/{slug}/bot-secrets/{name} {value}.
func (s *server) putBotSecret(w http.ResponseWriter, r *http.Request) {
	project, name, by, ok := s.botSecretAdmin(w, r)
	if !ok {
		return
	}
	var req struct {
		Value string `json:"value"`
	}
	if !decodeBody(w, r, &req, maxBotSecretBytes+1024) {
		return
	}
	switch {
	case strings.TrimSpace(req.Value) == "":
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid secret", "fields": map[string]string{"value": "required"}})
		return
	case len(req.Value) > maxBotSecretBytes:
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid secret", "fields": map[string]string{"value": "at most 8 KB"}})
		return
	}
	names, err := s.q.ListBotSecretNames(r.Context(), project.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not store the secret")
		return
	}
	if len(names) >= maxBotSecrets && !slices.ContainsFunc(names, func(n store.ListBotSecretNamesRow) bool { return n.Name == name }) {
		writeError(w, http.StatusConflict, "a project can have at most 20 bot secrets; delete one first")
		return
	}
	ct, wrapped, err := secrets.Seal(s.cfg.EncryptionKey, []byte(req.Value), secrets.BotSecretAAD(project.ID.String(), name))
	if errors.Is(err, secrets.ErrNoMasterKey) {
		writeError(w, http.StatusServiceUnavailable, "secrets can't be stored: ENCRYPTION_KEY isn't set on the server")
		return
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "seal bot secret", "project", project.Slug, "name", name, "err", err)
		writeError(w, http.StatusInternalServerError, "could not store the secret")
		return
	}
	row, err := s.q.UpsertBotSecret(r.Context(), store.UpsertBotSecretParams{ProjectID: project.ID, Name: name, Ciphertext: ct, WrappedDek: wrapped, UpdatedBy: by})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not store the secret")
		return
	}
	writeJSON(w, http.StatusOK, botSecretJSON{Name: row.Name, UpdatedBy: row.UpdatedBy, UpdatedAt: row.UpdatedAt.Time})
}

// deleteBotSecret is DELETE /projects/{slug}/bot-secrets/{name}.
func (s *server) deleteBotSecret(w http.ResponseWriter, r *http.Request) {
	project, name, _, ok := s.botSecretAdmin(w, r)
	if !ok {
		return
	}
	n, err := s.q.DeleteBotSecret(r.Context(), store.DeleteBotSecretParams{ProjectID: project.ID, Name: name})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not delete the secret")
		return
	}
	if n == 0 {
		writeError(w, http.StatusNotFound, "no secret by that name")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
