package auth

import (
	"errors"
	"fmt"
	"net/http"
	"testing"
)

func TestSyncFailure(t *testing.T) {
	clerkDown := fmt.Errorf("sync: %w", providerError{errors.New("dial tcp: timeout")})
	if code, msg := syncFailure(clerkDown); code != http.StatusBadGateway || msg != "could not load your account from the auth provider" {
		t.Errorf("clerk error: %d %q", code, msg)
	}
	noTable := errors.New(`ERROR: relation "users" does not exist (SQLSTATE 42P01)`)
	if code, msg := syncFailure(noTable); code != http.StatusServiceUnavailable || msg == "could not load your account from the auth provider" {
		t.Errorf("database error: %d %q", code, msg)
	}
}
