package httpapi

import (
	"net/http"

	"github.com/rudra016/humbug/apps/api/internal/keys"
	"github.com/rudra016/humbug/apps/api/internal/models"
)

type offeredModelJSON struct {
	Family  string `json:"family"`
	Model   string `json:"model"`
	Key     bool   `json:"key"`     // the workspace can run it now (its own key or the platform's)
	Default bool   `json:"default"` // what a round or analysis uses when none is chosen
	Local   bool   `json:"local,omitempty"`
}

// getModels is the model scheme as it applies to the caller's workspace:
// its plan's models per role, best first, which can run now, and the
// defaults. The web's model pickers read this instead of naming models.
func (s *server) getModels(w http.ResponseWriter, r *http.Request) {
	p, ok := workspacePrincipal(w, r)
	if !ok {
		return
	}
	sources, allowance, err := keys.Sources(r.Context(), s.q, s.cfg, p.WorkspaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read models")
		return
	}
	scheme := s.cfg.Models
	can := hasKey(sources)
	defaults := map[models.Role]models.Model{}
	if m, ok := scheme.Pick(allowance.Plan, models.Caller, can, nil); ok {
		defaults[models.Caller] = m
		if v, ok := scheme.Pick(allowance.Plan, models.Validator, can, func(v models.Model) bool { return scheme.Apart(m, v) == nil }); ok {
			defaults[models.Validator] = v
		}
	}
	if m, ok := scheme.Pick(allowance.Plan, models.Analysis, can, nil); ok {
		defaults[models.Analysis] = m
	}
	out := map[string]any{"plan": scheme.PlanName(allowance.Plan), "separation": scheme.Separation}
	for _, role := range models.Roles {
		list := []offeredModelJSON{}
		for _, m := range scheme.Offered(allowance.Plan, role) {
			list = append(list, offeredModelJSON{Family: m.Family, Model: m.Model, Key: can(m.Family), Default: defaults[role] == m, Local: m.Local})
		}
		out[string(role)] = list
	}
	writeJSON(w, http.StatusOK, out)
}
