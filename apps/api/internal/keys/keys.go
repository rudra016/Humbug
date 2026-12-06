// Package keys decides which provider key pays for a model call (plan.md 5a):
// the workspace's own key, else the platform's key while the workspace's plan
// allowance lasts. Every call is recorded in llm_usage, whichever key paid.
package keys

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rudra016/humbug/apps/api/internal/config"
	"github.com/rudra016/humbug/apps/api/internal/secrets"
	"github.com/rudra016/humbug/apps/api/internal/store"
	"github.com/rudra016/humbug/packages/core/llm"
)

type Source string

const (
	Workspace Source = "workspace"
	Platform  Source = "platform"
)

var (
	// ErrNoKey: neither the workspace nor the platform has a key for the provider.
	ErrNoKey = errors.New("no provider key")
	// ErrCapReached: only the platform has a key, and this month's allowance is used.
	ErrCapReached = errors.New("plan allowance used")
)

// Allowance is a workspace's plan and its platform-key tokens this month.
type Allowance struct {
	Plan string `json:"plan"`
	Cap  int64  `json:"cap"`
	Used int64  `json:"used"`
}

func (a Allowance) Left() bool { return a.Used < a.Cap }

func GetAllowance(ctx context.Context, q *store.Queries, cfg *config.Config, workspaceID string) (Allowance, error) {
	plan, err := q.GetWorkspacePlan(ctx, workspaceID)
	if err != nil {
		return Allowance{}, err
	}
	used, err := q.PlatformTokensThisMonth(ctx, workspaceID)
	if err != nil {
		return Allowance{}, err
	}
	return Allowance{Plan: plan, Cap: cfg.PlanTokenCaps[plan], Used: used}, nil
}

// Sources says where each provider's key would come from now. A provider
// that isn't in the map can't be used; Problem says why.
func Sources(ctx context.Context, q *store.Queries, cfg *config.Config, workspaceID string) (map[string]Source, Allowance, error) {
	rows, err := q.ListProviderKeys(ctx, workspaceID)
	if err != nil {
		return nil, Allowance{}, err
	}
	out := map[string]Source{}
	for _, r := range rows {
		out[r.Provider] = Workspace
	}
	// The allowance carries the plan, which the model scheme needs too.
	al, err := GetAllowance(ctx, q, cfg, workspaceID)
	if err != nil {
		return nil, Allowance{}, err
	}
	for provider := range cfg.PlatformKeys {
		if out[provider] == "" && al.Left() {
			out[provider] = Platform
		}
	}
	return out, al, nil
}

// Problem is the plain message for a provider Sources left out.
func Problem(cfg *config.Config, provider string, al Allowance) string {
	if cfg.PlatformKeys[provider] != "" && !al.Left() {
		return fmt.Sprintf("this workspace has used its %s plan's allowance for the month: add your own %s key in settings", al.Plan, provider)
	}
	return "this workspace has no " + provider + " key: add one in settings"
}

// Key is a usable key and where it came from.
type Key struct {
	Provider string
	Value    string
	Source   Source
}

// Resolve picks the key for provider: the workspace's, else the platform's
// while the plan allows. Errors wrap ErrNoKey or ErrCapReached with a message
// a person can act on.
func Resolve(ctx context.Context, q *store.Queries, cfg *config.Config, workspaceID, provider string) (Key, error) {
	v, err := secrets.LoadProviderKey(ctx, q, cfg.EncryptionKey, workspaceID, provider)
	if err == nil {
		return Key{Provider: provider, Value: v, Source: Workspace}, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Key{}, fmt.Errorf("could not read the %s key: %w", provider, err)
	}
	platform := cfg.PlatformKeys[provider]
	if platform == "" {
		return Key{}, fmt.Errorf("%w: this workspace has no %s key; add it in settings and retry", ErrNoKey, provider)
	}
	al, err := GetAllowance(ctx, q, cfg, workspaceID)
	if err != nil {
		return Key{}, err
	}
	if !al.Left() {
		return Key{}, capError(provider, al)
	}
	return Key{Provider: provider, Value: platform, Source: Platform}, nil
}

func capError(provider string, al Allowance) error {
	return fmt.Errorf("%w: this workspace has used its %s plan's allowance for the month (%d of %d tokens); add your own %s key in settings",
		ErrCapReached, al.Plan, al.Used, al.Cap, provider)
}

type roundKey struct{}

// WithRound marks ctx as work for a round: the calls metered under it are
// recorded against that round, so its cost can be counted.
func WithRound(ctx context.Context, roundID pgtype.UUID) context.Context {
	return context.WithValue(ctx, roundKey{}, roundID)
}

func roundOf(ctx context.Context) pgtype.UUID {
	id, _ := ctx.Value(roundKey{}).(pgtype.UUID)
	return id
}

// Meter records every call m makes, and stops calls on a platform key once
// the workspace's allowance is used. A call that starts under the cap may
// end a little over it.
func Meter(m llm.Model, q *store.Queries, cfg *config.Config, workspaceID, role string, key Key) llm.Model {
	return &metered{Model: m, q: q, cfg: cfg, ws: workspaceID, role: role, key: key}
}

type metered struct {
	llm.Model
	q    *store.Queries
	cfg  *config.Config
	ws   string
	role string
	key  Key
}

func (m *metered) Complete(ctx context.Context, msgs []llm.Message, opts llm.Options) (*llm.Response, error) {
	if m.key.Source == Platform {
		al, err := GetAllowance(ctx, m.q, m.cfg, m.ws)
		if err != nil {
			return nil, err
		}
		if !al.Left() {
			return nil, capError(m.key.Provider, al)
		}
	}
	resp, err := m.Model.Complete(ctx, msgs, opts)
	if err != nil {
		return resp, err
	}
	if rerr := m.q.InsertLLMUsage(context.WithoutCancel(ctx), store.InsertLLMUsageParams{
		WorkspaceID: m.ws, Provider: m.key.Provider, Model: m.Model.Name(), Role: m.role, KeySource: string(m.key.Source),
		InputTokens: int32(resp.Usage.InputTokens), OutputTokens: int32(resp.Usage.OutputTokens), RoundID: roundOf(ctx),
	}); rerr != nil {
		return nil, fmt.Errorf("could not record usage: %w", rerr)
	}
	return resp, nil
}
