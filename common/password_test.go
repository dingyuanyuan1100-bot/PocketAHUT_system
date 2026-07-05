package common

import (
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHashPasswordAndCheckPassword(t *testing.T) {
	hash, err := HashPassword("correct-password")
	require.NoError(t, err)
	require.NotEqual(t, "correct-password", hash)

	require.True(t, CheckPassword("correct-password", hash))
	require.False(t, CheckPassword("wrong-password", hash))
}

func TestMD5HashReturnsKnownDigest(t *testing.T) {
	require.Equal(t, "5d41402abc4b2a76b9719d911017c592", MD5Hash("hello"))
}

func TestEncryptSecretRoundTrip(t *testing.T) {
	key := DeriveKey("unit-test-passphrase")

	encrypted, err := EncryptSecret("plain-secret", key)
	require.NoError(t, err)
	require.NotEqual(t, "plain-secret", encrypted)

	decrypted, err := DecryptSecret(encrypted, key)
	require.NoError(t, err)
	require.Equal(t, "plain-secret", decrypted)
}

func TestEncryptSecretRejectsInvalidKeyLength(t *testing.T) {
	encrypted, err := EncryptSecret("plain-secret", []byte("short"))

	require.Error(t, err)
	require.Empty(t, encrypted)
}

func TestDecryptSecretKeepsPlaintextCompatibleValues(t *testing.T) {
	key := DeriveKey("unit-test-passphrase")

	plain, err := DecryptSecret("legacy-plain-secret", key)
	require.NoError(t, err)
	require.Equal(t, "legacy-plain-secret", plain)

	shortCiphertext := base64.StdEncoding.EncodeToString([]byte("short"))
	plain, err = DecryptSecret(shortCiphertext, key)
	require.NoError(t, err)
	require.Equal(t, shortCiphertext, plain)
}

func TestDeriveKeyAndBase64Encode(t *testing.T) {
	key := DeriveKey("same-passphrase")
	require.Len(t, key, 32)
	require.Equal(t, key, DeriveKey("same-passphrase"))

	require.Equal(t, "aGVsbG8=", Base64Encode("hello"))
}
