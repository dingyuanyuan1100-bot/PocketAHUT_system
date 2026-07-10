package syscredential

import (
	"context"
)

func Get(ctx context.Context, userID, sysCode string) (*SysCredential, error) {
	return Default.Get(ctx, userID, sysCode)
}

func All(ctx context.Context, userID string) (SysCredentials, error) {
	return Default.All(ctx, userID)
}

func Set(ctx context.Context, userID, sysCode, token string) error {
	return Default.Set(ctx, userID, sysCode, token)
}

func Delete(ctx context.Context, userID, sysCode string) error {
	return Default.Delete(ctx, userID, sysCode)
}

func GetElectricityCredential(ctx context.Context) (map[string]string, error) {
	return Default.GetElectricityCredential(ctx)
}

func SetElectricityCredential(ctx context.Context, cookies map[string]string) error {
	return Default.SetElectricityCredential(ctx, cookies)
}
