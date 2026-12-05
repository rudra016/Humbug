package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/clerk/clerk-sdk-go/v2"
	svix "github.com/svix/svix-webhooks/go"

	"github.com/rudra016/humbug/apps/api/internal/auth"
	"github.com/rudra016/humbug/apps/api/internal/store"
)

type clerkEvent struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

// clerkWebhook mirrors Clerk users, organizations and memberships into
// Postgres. Clerk signs webhooks with Svix; unsigned requests are rejected.
func (s *server) clerkWebhook(w http.ResponseWriter, r *http.Request) {
	if s.cfg.ClerkWebhookSecret == "" {
		writeError(w, http.StatusServiceUnavailable, "webhooks are not configured: set CLERK_WEBHOOK_SIGNING_SECRET")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, "could not read body")
		return
	}
	wh, err := svix.NewWebhook(s.cfg.ClerkWebhookSecret)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "bad webhook secret")
		return
	}
	if err := wh.Verify(body, r.Header); err != nil {
		writeError(w, http.StatusUnauthorized, "invalid signature")
		return
	}

	var ev clerkEvent
	if err := json.Unmarshal(body, &ev); err != nil {
		writeError(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if err := s.applyClerkEvent(r, ev); err != nil {
		slog.ErrorContext(r.Context(), "clerk webhook failed", "type", ev.Type, "err", err)
		// Non-2xx makes Clerk retry with backoff.
		writeError(w, http.StatusInternalServerError, "could not apply event")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) applyClerkEvent(r *http.Request, ev clerkEvent) error {
	ctx := r.Context()
	switch ev.Type {
	case "user.created", "user.updated":
		var u clerk.User
		if err := json.Unmarshal(ev.Data, &u); err != nil {
			return err
		}
		return s.q.UpsertUser(ctx, auth.UserParams(&u))

	case "user.deleted":
		var d clerk.DeletedResource
		if err := json.Unmarshal(ev.Data, &d); err != nil {
			return err
		}
		return s.q.DeleteUser(ctx, d.ID)

	case "organization.created", "organization.updated":
		var o clerk.Organization
		if err := json.Unmarshal(ev.Data, &o); err != nil {
			return err
		}
		return s.q.UpsertWorkspace(ctx, auth.WorkspaceParams(&o))

	case "organization.deleted":
		var d clerk.DeletedResource
		if err := json.Unmarshal(ev.Data, &d); err != nil {
			return err
		}
		return s.q.DeleteWorkspace(ctx, d.ID)

	case "organizationMembership.created", "organizationMembership.updated":
		var m clerk.OrganizationMembership
		if err := json.Unmarshal(ev.Data, &m); err != nil {
			return err
		}
		if m.Organization == nil || m.PublicUserData == nil {
			return nil
		}
		// Events can arrive out of order: make sure both sides exist first.
		if err := s.q.UpsertWorkspace(ctx, auth.WorkspaceParams(m.Organization)); err != nil {
			return err
		}
		pu := m.PublicUserData
		ensure := store.EnsureUserParams{ID: pu.UserID, ImageUrl: pu.ImageURL}
		if strings.Contains(pu.Identifier, "@") {
			ensure.Email = &pu.Identifier
		}
		if err := s.q.EnsureUser(ctx, ensure); err != nil {
			return err
		}
		return s.q.UpsertMember(ctx, store.UpsertMemberParams{
			WorkspaceID: m.Organization.ID, UserID: pu.UserID, Role: auth.MapRole(m.Role),
		})

	case "organizationMembership.deleted":
		var m clerk.OrganizationMembership
		if err := json.Unmarshal(ev.Data, &m); err != nil {
			return err
		}
		if m.Organization == nil || m.PublicUserData == nil {
			return nil
		}
		return s.q.DeleteMember(ctx, store.DeleteMemberParams{
			WorkspaceID: m.Organization.ID, UserID: m.PublicUserData.UserID,
		})
	}
	return nil // other event types are ignored
}
