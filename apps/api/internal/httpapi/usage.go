package httpapi

import (
	"net/http"
	"sort"

	"github.com/rudra016/humbug/apps/api/internal/keys"
)

type usageRowJSON struct {
	Provider     string `json:"provider"`
	KeySource    string `json:"key_source"`
	Calls        int64  `json:"calls"`
	InputTokens  int64  `json:"input_tokens"`
	OutputTokens int64  `json:"output_tokens"`
}

// getUsage is the workspace's plan, its platform-key allowance this month,
// where each provider's key would come from, and this month's model usage.
func (s *server) getUsage(w http.ResponseWriter, r *http.Request) {
	p, ok := workspacePrincipal(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	sources, _, err := keys.Sources(ctx, s.q, s.cfg, p.WorkspaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read usage")
		return
	}
	al, err := keys.GetAllowance(ctx, s.q, s.cfg, p.WorkspaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read usage")
		return
	}
	rows, err := s.q.UsageThisMonth(ctx, p.WorkspaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read usage")
		return
	}
	usage := make([]usageRowJSON, 0, len(rows))
	for _, row := range rows {
		usage = append(usage, usageRowJSON{Provider: row.Provider, KeySource: row.KeySource, Calls: row.Calls, InputTokens: row.InputTokens, OutputTokens: row.OutputTokens})
	}
	platform := []string{}
	for provider := range s.cfg.PlatformKeys {
		platform = append(platform, provider)
	}
	sort.Strings(platform)
	src := map[string]*string{}
	for _, f := range providers {
		if v, ok := sources[f]; ok {
			str := string(v)
			src[f] = &str
		} else {
			src[f] = nil
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"plan": al.Plan, "allowance": map[string]int64{"cap": al.Cap, "used": al.Used},
		"platform_providers": platform, "sources": src, "usage": usage,
	})
}
