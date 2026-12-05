// Package auth verifies Clerk session tokens and keeps Clerk's users and
// organizations mirrored in Postgres.
//
// Clerk is the source of truth for people and workspaces. Webhooks keep the
// mirror current; the just-in-time sync here covers the first request (and
// local development, where webhooks usually cannot reach localhost).
package auth

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"github.com/clerk/clerk-sdk-go/v2"
	clerkhttp "github.com/clerk/clerk-sdk-go/v2/http"
	"github.com/clerk/clerk-sdk-go/v2/organization"
	"github.com/clerk/clerk-sdk-go/v2/user"

	"github.com/rudra016/humbug/apps/api/internal/store"
)

// Principal is the signed-in person and their active workspace, if any.
type Principal struct {
	UserID      string
	WorkspaceID string // Clerk org id; empty when no organization is active
	Role        string // owner | admin | member | viewer; empty without a workspace
}

type ctxKey struct{}

func FromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(ctxKey{}).(Principal)
	return p, ok
}

// WithPrincipal stores p on the context. Require uses it after verifying a
// session; tests and future machine-token auth use it directly.
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, ctxKey{}, p)
}

// CanWrite reports whether the role may create or change workspace data.
// Viewers are read-only.
func (p Principal) CanWrite() bool {
	switch p.Role {
	case "owner", "admin", "member":
		return true
	}
	return false
}

type Authenticator struct {
	q       *store.Queries
	enabled bool
	origins []string
}

// New configures Clerk. Without a secret key, protected routes answer 503 so
// the API still boots for work that does not need auth.
func New(secretKey string, origins []string, q *store.Queries) *Authenticator {
	if secretKey != "" {
		clerk.SetKey(secretKey)
	}
	return &Authenticator{q: q, enabled: secretKey != "", origins: origins}
}

// Require verifies the Bearer session token, syncs the identity and puts the
// Principal on the context. Requests without a valid token get 401.
func (a *Authenticator) Require(next http.Handler) http.Handler {
	if !a.enabled {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			writeErr(w, http.StatusServiceUnavailable, "auth is not configured: set CLERK_SECRET_KEY")
		})
	}
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, ok := clerk.SessionClaimsFromContext(r.Context())
		if !ok {
			writeErr(w, http.StatusUnauthorized, "sign in required")
			return
		}
		p := Principal{UserID: claims.Subject}
		if claims.ActiveOrganizationID != "" {
			p.WorkspaceID = claims.ActiveOrganizationID
			p.Role = MapRole(claims.ActiveOrganizationRole)
		}
		if err := a.sync(r.Context(), p); err != nil {
			slog.ErrorContext(r.Context(), "identity sync failed", "user", p.UserID, "err", err)
			writeErr(w, http.StatusBadGateway, "could not load your account from the auth provider")
			return
		}
		next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), p)))
	})
	verify := clerkhttp.WithHeaderAuthorization(
		clerkhttp.AuthorizedPartyMatches(a.origins...),
		clerkhttp.AuthorizationFailureHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			writeErr(w, http.StatusUnauthorized, "invalid or expired session")
		})),
	)
	return verify(inner)
}

// sync mirrors the user and their membership the first time we see them, or
// when the role in the token differs from the stored one.
func (a *Authenticator) sync(ctx context.Context, p Principal) error {
	st, err := a.q.IdentitySynced(ctx, store.IdentitySyncedParams{
		UserID: p.UserID, WorkspaceID: p.WorkspaceID, Role: p.Role,
	})
	if err != nil {
		return err
	}
	if !st.UserOk {
		u, err := user.Get(ctx, p.UserID)
		if err != nil {
			return err
		}
		if err := a.q.UpsertUser(ctx, UserParams(u)); err != nil {
			return err
		}
	}
	if p.WorkspaceID != "" && (st.MemberOk == nil || !*st.MemberOk) {
		org, err := organization.Get(ctx, p.WorkspaceID)
		if err != nil {
			return err
		}
		if err := a.q.UpsertWorkspace(ctx, WorkspaceParams(org)); err != nil {
			return err
		}
		if err := a.q.UpsertMember(ctx, store.UpsertMemberParams{
			WorkspaceID: p.WorkspaceID, UserID: p.UserID, Role: p.Role,
		}); err != nil {
			return err
		}
	}
	return nil
}

// MapRole turns a Clerk organization role key into our role. Clerk ships
// org:admin and org:member; org:owner and org:viewer are custom roles created
// in the Clerk dashboard. Anything unknown gets the least privilege.
func MapRole(clerkRole string) string {
	switch strings.TrimPrefix(clerkRole, "org:") {
	case "owner":
		return "owner"
	case "admin":
		return "admin"
	case "member":
		return "member"
	default:
		return "viewer"
	}
}

func UserParams(u *clerk.User) store.UpsertUserParams {
	p := store.UpsertUserParams{ID: u.ID, ImageUrl: u.ImageURL}
	for _, e := range u.EmailAddresses {
		if u.PrimaryEmailAddressID != nil && e.ID == *u.PrimaryEmailAddressID {
			p.Email = &e.EmailAddress
		}
	}
	if name := strings.TrimSpace(deref(u.FirstName) + " " + deref(u.LastName)); name != "" {
		p.Name = &name
	}
	return p
}

func WorkspaceParams(o *clerk.Organization) store.UpsertWorkspaceParams {
	p := store.UpsertWorkspaceParams{ID: o.ID, Name: o.Name, ImageUrl: o.ImageURL}
	if o.Slug != "" {
		p.Slug = &o.Slug
	}
	return p
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
