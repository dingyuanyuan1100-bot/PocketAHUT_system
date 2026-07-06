package common

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSysCredentialKeyUsesStablePrefix(t *testing.T) {
	require.Equal(t, SysCredentialKeyPrefix+"user-42", sysCredentialKey("user-42"))
}

func TestAllSysCredentialsReturnsEmptyMapWhenRedisDisabled(t *testing.T) {
	disableRedisForCommonTest(t)

	creds, err := allSysCredentials(context.Background(), "user-42")

	require.NoError(t, err)
	require.Empty(t, creds)
	require.NotNil(t, creds)
}

func TestSysCredentialOperationsReturnErrorWhenRedisDisabled(t *testing.T) {
	disableRedisForCommonTest(t)
	ctx := context.Background()

	cred, err := GetSysCredential(ctx, "user-42", "jwxt")
	require.Nil(t, cred)
	require.Error(t, err)

	require.Error(t, SetSysCredential(ctx, "user-42", "jwxt", "token"))
	require.Error(t, DeleteSysCredential(ctx, "user-42", "jwxt"))
}

func TestElectricityCredentialOperationsReturnErrorWhenRedisDisabled(t *testing.T) {
	disableRedisForCommonTest(t)
	ctx := context.Background()

	cookies, err := GetElectricityCredential(ctx)
	require.Nil(t, cookies)
	require.Error(t, err)

	require.Error(t, SetElectricityCredential(ctx, map[string]string{"SESSION": "abc"}))
}
