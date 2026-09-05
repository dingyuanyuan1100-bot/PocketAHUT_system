package jwt

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"
)

const testSecret = "test-secret-key-0123456789" // gitleaks:allow -- synthetic unit-test signing key

// TestGenerateAndParseToken 验证正常签发与解析闭环。
func TestGenerateAndParseToken(t *testing.T) {
	token, err := GenerateToken("42", "alice", testSecret)
	require.NoError(t, err)
	require.NotEmpty(t, token)

	claims, err := ParseToken(token, testSecret)
	require.NoError(t, err)
	require.Equal(t, "42", claims.UserID)
	require.Equal(t, "alice", claims.Username)
}

// TestParseTokenWrongSecret 验证错误密钥被拒绝。
func TestParseTokenWrongSecret(t *testing.T) {
	token, err := GenerateToken("42", "alice", testSecret)
	require.NoError(t, err)

	_, err = ParseToken(token, "wrong-secret")
	require.Error(t, err)
}

// TestParseTokenExpired 验证过期 token 被拒绝。
func TestParseTokenExpired(t *testing.T) {
	token, err := GenerateTokenWithDuration("42", "alice", -time.Minute, testSecret)
	require.NoError(t, err)

	_, err = ParseToken(token, testSecret)
	require.Error(t, err)
}

// TestParseTokenRejectsAlgConfusion 验证算法白名单：
func TestParseTokenRejectsAlgConfusion(t *testing.T) {
	now := time.Now()
	claims := Claims{
		UserID:   "42",
		Username: "alice",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}

	t.Run("HS384", func(t *testing.T) {
		token := jwt.NewWithClaims(jwt.SigningMethodHS384, claims)
		signed, err := token.SignedString([]byte(testSecret))
		require.NoError(t, err)

		_, err = ParseToken(signed, testSecret)
		require.Error(t, err)
	})

	t.Run("none", func(t *testing.T) {
		token := jwt.NewWithClaims(jwt.SigningMethodNone, claims)
		signed, err := token.SignedString(jwt.UnsafeAllowNoneSignatureType)
		require.NoError(t, err)

		_, err = ParseToken(signed, testSecret)
		require.Error(t, err)
	})
}

// TestGenerateRefreshToken 验证刷新令牌为高熵随机串。
func TestGenerateRefreshToken(t *testing.T) {
	a, err := GenerateRefreshToken()
	require.NoError(t, err)
	b, err := GenerateRefreshToken()
	require.NoError(t, err)
	require.NotEmpty(t, a)
	require.NotEqual(t, a, b)
	require.Equal(t, 43, len(a)) // 32 字节 base64.RawURLEncoding
}

// TestHashRefreshToken 验证刷新令牌哈希确定性。
func TestHashRefreshToken(t *testing.T) {
	h1 := HashRefreshToken("refresh-token-value")
	h2 := HashRefreshToken("refresh-token-value")
	require.Equal(t, h1, h2)
	require.NotEqual(t, h1, HashRefreshToken("other"))
	require.Equal(t, 64, len(h1)) // SHA-256 hex
}
