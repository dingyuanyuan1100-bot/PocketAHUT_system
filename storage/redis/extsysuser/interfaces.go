package extsysuser

import "context"

// SysCredentialRepoInterface 外部系统凭证缓存仓库接口
type SysCredentialRepoInterface interface {
	Get(ctx context.Context, userID, sysCode string) (*SysCredential, error)
	All(ctx context.Context, userID string) (SysCredentials, error)
	Set(ctx context.Context, userID, sysCode, token string) error
	Delete(ctx context.Context, userID, sysCode string) error
}
