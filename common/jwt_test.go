package common

import (
	"testing"
	"time"

	"github.com/domye/campus/config"
	"github.com/stretchr/testify/require"
)

func setJWTTestSecret(secret string) {
	config.SetForTesting(config.Config{
		Auth: config.AuthConfig{JWTSecret: secret},
	})
}

func TestGenerateTokenCanBeParsedWithConfiguredSecret(t *testing.T) {
	setJWTTestSecret("unit-test-secret")

	token, err := GenerateToken("42", "alice")
	require.NoError(t, err)
	require.NotEmpty(t, token)

	claims, err := ParseToken(token)
	require.NoError(t, err)
	require.Equal(t, "42", claims.UserID)
	require.Equal(t, "alice", claims.Username)
	require.WithinDuration(t, time.Now().Add(7*24*time.Hour), claims.ExpiresAt.Time, time.Minute)
	require.True(t, claims.NotBefore.Time.Before(time.Now().Add(time.Minute)))
}

func TestParseTokenRejectsInvalidToken(t *testing.T) {
	setJWTTestSecret("unit-test-secret")

	claims, err := ParseToken("not-a-jwt")

	require.Error(t, err)
	require.Nil(t, claims)
}

func TestParseTokenRejectsTokenSignedWithDifferentSecret(t *testing.T) {
	setJWTTestSecret("first-secret")
	token, err := GenerateToken("7", "bob")
	require.NoError(t, err)

	setJWTTestSecret("second-secret")
	claims, err := ParseToken(token)

	require.Error(t, err)
	require.Nil(t, claims)
}
