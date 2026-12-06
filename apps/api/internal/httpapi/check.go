package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/rudra016/humbug/apps/api/internal/secrets"
	"github.com/rudra016/humbug/apps/api/internal/store"
	"github.com/rudra016/humbug/packages/core/bot"
)

const (
	maxCheckMessage = 2000
	checkTimeout    = 2 * time.Minute
)

// checkProject runs a short test conversation against the project's bot and
// returns bot.CheckResult. The check ran (whatever it found) → 200; a
// problem with the bot is in the result, not the status code.
func (s *server) checkProject(w http.ResponseWriter, r *http.Request) {
	p, ok := workspacePrincipal(w, r)
	if !ok {
		return
	}
	if !p.CanWrite() {
		writeError(w, http.StatusForbidden, "viewers can't run connection checks")
		return
	}

	var req struct {
		Message string `json:"message"`
	}
	if r.ContentLength != 0 {
		dec := json.NewDecoder(io.LimitReader(r.Body, 16<<10))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&req); err != nil && !errors.Is(err, io.EOF) {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}
	}
	req.Message = strings.TrimSpace(req.Message)
	if utf8.RuneCountInString(req.Message) > maxCheckMessage {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid check", "fields": map[string]string{"message": "too long"}})
		return
	}

	project, err := s.q.GetProjectBySlug(r.Context(), store.GetProjectBySlugParams{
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

	// ${NAME} reads the project's bot secrets; a missing one is named.
	secretEnv, err := secrets.BotEnv(r.Context(), s.q, s.cfg.EncryptionKey, project.ID)
	if err != nil {
		slog.ErrorContext(r.Context(), "load bot secrets", "project", project.Slug, "err", err)
		writeJSON(w, http.StatusOK, checkProblem("The project's bot secrets can't be read right now. Try again, or set them again."))
		return
	}
	var missing []string
	env := func(name string) (string, bool) {
		v, ok := secretEnv(name)
		if !ok {
			missing = append(missing, "${"+name+"}")
		}
		return v, ok
	}
	b, err := bot.New(project.BotConfig, bot.Options{Env: env, DenyPrivateNetworks: !s.cfg.AllowPrivateBotURLs})
	switch {
	case errors.Is(err, bot.ErrCommandAdapter):
		writeJSON(w, http.StatusOK, checkProblem("This bot runs as a local command, so only the humbug CLI on your machine can reach it."))
		return
	case len(missing) > 0:
		slices.Sort(missing)
		writeJSON(w, http.StatusOK, checkProblem("The bot config uses "+strings.Join(slices.Compact(missing), ", ")+
			", which this project has no secret for. Add it under the bot's secrets."))
		return
	case err != nil:
		writeJSON(w, http.StatusOK, checkProblem("The bot config isn't valid: "+strings.TrimPrefix(err.Error(), "bot: ")+"."))
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), checkTimeout)
	defer cancel()
	writeJSON(w, http.StatusOK, bot.Check(ctx, b, req.Message))
}

func checkProblem(problem string) *bot.CheckResult {
	return &bot.CheckResult{OK: false, Problem: problem, Steps: []bot.CheckStep{}}
}
