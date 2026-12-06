// Package secrets encrypts user secrets (provider keys) at rest with envelope
// encryption: each secret gets its own random data key (AES-256-GCM), and the
// data key is wrapped with the master key from ENCRYPTION_KEY. Rotating the
// master key later means re-wrapping data keys, not re-encrypting secrets.
package secrets

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rudra016/humbug/apps/api/internal/store"
)

// ErrNoMasterKey means ENCRYPTION_KEY isn't configured.
var ErrNoMasterKey = errors.New("secrets: ENCRYPTION_KEY is not set")

// ErrDecrypt means a secret couldn't be opened: wrong master key, tampered
// data, or data moved to another row (the AAD no longer matches).
var ErrDecrypt = errors.New("secrets: could not decrypt")

// Seal encrypts plaintext. aad binds the result to where it's stored (for
// example workspace and provider), so it can't be copied to another row.
func Seal(master, plaintext, aad []byte) (ciphertext, wrappedDEK []byte, err error) {
	if len(master) != 32 {
		return nil, nil, ErrNoMasterKey
	}
	dek := make([]byte, 32)
	if _, err := rand.Read(dek); err != nil {
		return nil, nil, err
	}
	if ciphertext, err = seal(dek, plaintext, aad); err != nil {
		return nil, nil, err
	}
	if wrappedDEK, err = seal(master, dek, append([]byte("dek:"), aad...)); err != nil {
		return nil, nil, err
	}
	return ciphertext, wrappedDEK, nil
}

// Open reverses Seal.
func Open(master, ciphertext, wrappedDEK, aad []byte) ([]byte, error) {
	if len(master) != 32 {
		return nil, ErrNoMasterKey
	}
	dek, err := open(master, wrappedDEK, append([]byte("dek:"), aad...))
	if err != nil {
		return nil, ErrDecrypt
	}
	plaintext, err := open(dek, ciphertext, aad)
	if err != nil {
		return nil, ErrDecrypt
	}
	return plaintext, nil
}

// ProviderKeyAAD is the associated data for a workspace's provider key.
func ProviderKeyAAD(workspaceID, provider string) []byte {
	return []byte("provider_key:" + workspaceID + ":" + provider)
}

// LoadProviderKey returns a workspace's decrypted key for provider. It returns
// pgx.ErrNoRows (wrapped) when the workspace has none.
func LoadProviderKey(ctx context.Context, q *store.Queries, master []byte, workspaceID, provider string) (string, error) {
	row, err := q.GetProviderKey(ctx, store.GetProviderKeyParams{WorkspaceID: workspaceID, Provider: provider})
	if err != nil {
		return "", fmt.Errorf("load %s key: %w", provider, err)
	}
	key, err := Open(master, row.Ciphertext, row.WrappedDek, ProviderKeyAAD(workspaceID, provider))
	if err != nil {
		return "", fmt.Errorf("open %s key: %w", provider, err)
	}
	return string(key), nil
}

// BotSecretAAD is the associated data for a project's bot secret.
func BotSecretAAD(projectID, name string) []byte {
	return []byte("bot_secret:" + projectID + ":" + name)
}

// BotEnv decrypts a project's bot secrets for bot.Options.Env: ${NAME} in
// the bot config resolves to the secret of that name, and nothing else (never
// the server's own environment).
func BotEnv(ctx context.Context, q *store.Queries, master []byte, projectID pgtype.UUID) (func(string) (string, bool), error) {
	rows, err := q.ListBotSecrets(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("load bot secrets: %w", err)
	}
	vals := make(map[string]string, len(rows))
	for _, row := range rows {
		v, err := Open(master, row.Ciphertext, row.WrappedDek, BotSecretAAD(projectID.String(), row.Name))
		if err != nil {
			return nil, fmt.Errorf("open bot secret %s: %w", row.Name, err)
		}
		vals[row.Name] = string(v)
	}
	return func(name string) (string, bool) { v, ok := vals[name]; return v, ok }, nil
}

func seal(key, plaintext, aad []byte) ([]byte, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, plaintext, aad), nil
}

func open(key, data, aad []byte) ([]byte, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	if len(data) < gcm.NonceSize() {
		return nil, ErrDecrypt
	}
	return gcm.Open(nil, data[:gcm.NonceSize()], data[gcm.NonceSize():], aad)
}

func newGCM(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}
