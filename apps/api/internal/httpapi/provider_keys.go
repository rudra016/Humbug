package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/rudra016/humbug/apps/api/internal/auth"
	"github.com/rudra016/humbug/apps/api/internal/secrets"
	"github.com/rudra016/humbug/apps/api/internal/store"
	"github.com/rudra016/humbug/packages/core/llm"
)

var providers = []string{"anthropic", "openai", "gemini", "groq"}

type providerKeyJSON struct {
	Provider  string    `json:"provider"`
	Last4     string    `json:"last4"`
	CreatedAt time.Time `json:"created_at"`
}

func canManageKeys(p auth.Principal) bool { return p.Role == "owner" || p.Role == "admin" }

func (s *server) listProviderKeys(w http.ResponseWriter, r *http.Request) {
	p, ok := workspacePrincipal(w, r)
	if !ok {
		return
	}
	rows, err := s.q.ListProviderKeys(r.Context(), p.WorkspaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list keys")
		return
	}
	out := make([]providerKeyJSON, 0, len(rows))
	for _, row := range rows {
		out = append(out, providerKeyJSON{Provider: row.Provider, Last4: row.Last4, CreatedAt: row.CreatedAt.Time})
	}
	writeJSON(w, http.StatusOK, map[string]any{"keys": out})
}

func (s *server) putProviderKey(w http.ResponseWriter, r *http.Request) {
	p, provider, ok := s.keyRequest(w, r)
	if !ok {
		return
	}
	if len(s.cfg.EncryptionKey) != 32 {
		writeError(w, http.StatusServiceUnavailable, "the server can't store keys: ENCRYPTION_KEY is not set")
		return
	}
	var req struct {
		Key string `json:"key"`
	}
	if !decodeBody(w, r, &req, 4<<10) {
		return
	}
	key := strings.TrimSpace(req.Key)
	if len(key) < 8 || len(key) > 512 || strings.ContainsAny(key, " \t\r\n") {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid key", "fields": map[string]string{"key": "paste the whole key, without spaces"}})
		return
	}
	ct, wrapped, err := secrets.Seal(s.cfg.EncryptionKey, []byte(key), secrets.ProviderKeyAAD(p.WorkspaceID, provider))
	if err != nil {
		slog.ErrorContext(r.Context(), "seal provider key", "provider", provider, "err", err)
		writeError(w, http.StatusInternalServerError, "could not store key")
		return
	}
	row, err := s.q.UpsertProviderKey(r.Context(), store.UpsertProviderKeyParams{
		WorkspaceID: p.WorkspaceID, Provider: provider, Ciphertext: ct, WrappedDek: wrapped,
		Last4: key[len(key)-4:], CreatedBy: &p.UserID,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not store key")
		return
	}
	writeJSON(w, http.StatusOK, providerKeyJSON{Provider: row.Provider, Last4: row.Last4, CreatedAt: row.CreatedAt.Time})
}

func (s *server) deleteProviderKey(w http.ResponseWriter, r *http.Request) {
	p, provider, ok := s.keyRequest(w, r)
	if !ok {
		return
	}
	n, err := s.q.DeleteProviderKey(r.Context(), store.DeleteProviderKeyParams{WorkspaceID: p.WorkspaceID, Provider: provider})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not delete key")
		return
	}
	if n == 0 {
		writeError(w, http.StatusNotFound, "no "+provider+" key in this workspace")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// keyRequest checks workspace, role and {provider} for key changes.
func (s *server) keyRequest(w http.ResponseWriter, r *http.Request) (auth.Principal, string, bool) {
	p, ok := workspacePrincipal(w, r)
	if !ok {
		return p, "", false
	}
	if !canManageKeys(p) {
		writeError(w, http.StatusForbidden, "only workspace owners and admins can change provider keys")
		return p, "", false
	}
	provider := chi.URLParam(r, "provider")
	if !slices.Contains(providers, provider) {
		writeError(w, http.StatusNotFound, "unknown provider: use one of "+strings.Join(providers, ", "))
		return p, "", false
	}
	return p, provider, true
}

var providerNames = map[string]string{"anthropic": "Anthropic", "openai": "OpenAI", "gemini": "Google", "groq": "Groq"}

// checkProviderKey makes one cheap call with the workspace's stored key (a
// model list) and says whether it works. Answers 200 either way: ok says.
func (s *server) checkProviderKey(w http.ResponseWriter, r *http.Request) {
	p, provider, ok := s.keyRequest(w, r)
	if !ok {
		return
	}
	key, err := secrets.LoadProviderKey(r.Context(), s.q, s.cfg.EncryptionKey, p.WorkspaceID, provider)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "this workspace has no "+provider+" key")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read the key")
		return
	}
	list := s.listModels
	if list == nil {
		list = llm.ListModels
	}
	models, err := list(r.Context(), llm.Family(provider), key, "")
	name := providerNames[provider]
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "models": models})
	case errors.Is(err, llm.ErrKeyRejected):
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": name + " rejected this key. Check it was copied in full, or create a new one."})
	case errors.Is(err, llm.ErrQuota):
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": name + " accepted the key but it is out of quota or rate limited right now."})
	default:
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": "Could not reach " + name + " to check the key. Try again in a minute."})
	}
}
