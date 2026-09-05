package crypto

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEncryptDecryptSecretRoundTrip(t *testing.T) {
	key := DeriveKey("synthetic-test-key")
	ciphertext, err := EncryptSecret("secret-value", key)
	require.NoError(t, err)
	require.NotEqual(t, "secret-value", ciphertext)

	plaintext, err := DecryptSecret(ciphertext, key)
	require.NoError(t, err)
	require.Equal(t, "secret-value", plaintext)
}

func TestDecryptSecretRejectsMalformedInput(t *testing.T) {
	key := DeriveKey("synthetic-test-key")
	plaintext, err := DecryptSecret("not-valid-base64%%%", key)
	require.Error(t, err)
	require.Empty(t, plaintext, "invalid ciphertext must never be reinterpreted as plaintext")
}

func TestDecryptSecretRejectsTampering(t *testing.T) {
	key := DeriveKey("synthetic-test-key")
	ciphertext, err := EncryptSecret("secret-value", key)
	require.NoError(t, err)

	last := ciphertext[len(ciphertext)-1]
	replacement := byte('A')
	if last == replacement {
		replacement = 'B'
	}
	tampered := ciphertext[:len(ciphertext)-1] + string(replacement)

	plaintext, err := DecryptSecret(tampered, key)
	require.Error(t, err)
	require.Empty(t, plaintext, "authentication failure must never fall back to attacker-controlled plaintext")
}
