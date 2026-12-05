package httpapi

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	svix "github.com/svix/svix-webhooks/go"

	"github.com/rudra016/humbug/apps/api/internal/auth"
	"github.com/rudra016/humbug/apps/api/internal/config"
	"github.com/rudra016/humbug/apps/api/internal/db"
	"github.com/rudra016/humbug/apps/api/internal/store"
)

// Needs a migrated database (make db-up migrate). Skips when none is reachable.
func TestClerkWebhookMirrorsIdentity(t *testing.T) {
	ctx := context.Background()
	cfg, err := config.Load()
	if err != nil {
		t.Skip("no config:", err)
	}
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		t.Skip("no database:", err)
	}
	defer pool.Close()

	cfg.ClerkWebhookSecret = "whsec_" + base64.StdEncoding.EncodeToString([]byte("test-secret-test-secret-32bytes!"))
	h, err := NewRouter(cfg, pool)
	if err != nil {
		t.Fatal(err)
	}
	q := store.New(pool)

	suffix := fmt.Sprint(time.Now().UnixNano())
	userID, orgID := "user_test"+suffix, "org_test"+suffix
	t.Cleanup(func() {
		_ = q.DeleteWorkspace(ctx, orgID)
		_ = q.DeleteUser(ctx, userID)
	})

	send := func(eventType, data string) int {
		t.Helper()
		body := []byte(fmt.Sprintf(`{"type":%q,"object":"event","data":%s}`, eventType, data))
		wh, _ := svix.NewWebhook(cfg.ClerkWebhookSecret)
		msgID, ts := "msg_"+suffix+eventType, time.Now()
		sig, err := wh.Sign(msgID, ts, body)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, "/webhooks/clerk", bytes.NewReader(body))
		req.Header.Set("svix-id", msgID)
		req.Header.Set("svix-timestamp", fmt.Sprint(ts.Unix()))
		req.Header.Set("svix-signature", sig)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}

	// Membership first, before the user.created event: placeholder user is made.
	membership := fmt.Sprintf(`{"object":"organization_membership","id":"orgmem_1","role":"org:admin",
		"organization":{"object":"organization","id":%q,"name":"Acme","slug":"acme"},
		"public_user_data":{"user_id":%q,"identifier":"ada@example.com"}}`, orgID, userID)
	if code := send("organizationMembership.created", membership); code != http.StatusNoContent {
		t.Fatalf("membership.created: status %d", code)
	}
	m, err := q.GetMember(ctx, store.GetMemberParams{WorkspaceID: orgID, UserID: userID})
	if err != nil || m.Role != "admin" {
		t.Fatalf("member = %+v, err %v; want role admin", m, err)
	}

	user := fmt.Sprintf(`{"object":"user","id":%q,"first_name":"Ada","last_name":"Lovelace",
		"primary_email_address_id":"idn_1","email_addresses":[{"id":"idn_1","email_address":"ada@example.com"}]}`, userID)
	if code := send("user.created", user); code != http.StatusNoContent {
		t.Fatalf("user.created: status %d", code)
	}
	u, err := q.GetUser(ctx, userID)
	if err != nil || u.Name == nil || *u.Name != "Ada Lovelace" || u.Email == nil || *u.Email != "ada@example.com" {
		t.Fatalf("user = %+v, err %v", u, err)
	}

	if code := send("organization.deleted", fmt.Sprintf(`{"object":"organization","id":%q,"deleted":true}`, orgID)); code != http.StatusNoContent {
		t.Fatalf("organization.deleted: status %d", code)
	}
	if _, err := q.GetMember(ctx, store.GetMemberParams{WorkspaceID: orgID, UserID: userID}); err == nil {
		t.Fatal("membership should be gone after the org is deleted")
	}

	// A bad signature is rejected.
	req := httptest.NewRequest(http.MethodPost, "/webhooks/clerk", bytes.NewReader([]byte(`{}`)))
	req.Header.Set("svix-id", "x")
	req.Header.Set("svix-timestamp", fmt.Sprint(time.Now().Unix()))
	req.Header.Set("svix-signature", "v1,bogus")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("bad signature: status %d, want 401", rec.Code)
	}
}

func TestMapRole(t *testing.T) {
	for in, want := range map[string]string{
		"org:owner": "owner", "org:admin": "admin", "org:member": "member",
		"org:viewer": "viewer", "org:billing": "viewer", "": "viewer",
	} {
		if got := auth.MapRole(in); got != want {
			t.Errorf("MapRole(%q) = %q, want %q", in, got, want)
		}
	}
}
