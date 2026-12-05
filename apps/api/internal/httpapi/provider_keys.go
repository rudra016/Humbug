package httpapi

import (
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/rudra016/humbug/apps/api/internal/auth"
	"github.com/rudra016/humbug/apps/api/internal/secrets"
	"github.com/rudra016/humbug/apps/api/internal/store"
)

var providers = []string{"anthropic", "openai", "gemini"}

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
		writeError(w, http.StatusNotFound, "unknown provider: use anthropic, openai or gemini")
		return p, "", false
	}
	return p, provider, true
}
