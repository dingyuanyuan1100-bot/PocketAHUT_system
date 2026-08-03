package ext_sys_user

import "context"

// TokenRepo 将 SysCredentialRepo 适配为字符串 token 凭证仓储。
type TokenRepo struct {
	Inner SysCredentialRepoInterface
}

func (t TokenRepo) Get(ctx context.Context, key, sysCode string) (string, bool, error) {
	cred, err := t.Inner.Get(ctx, key, sysCode)
	if err != nil {
		return "", false, err
	}
	if cred == nil || cred.Token == "" {
		return "", false, nil
	}
	return cred.Token, true, nil
}

func (t TokenRepo) Set(ctx context.Context, key, sysCode, token string) error {
	return t.Inner.Set(ctx, key, sysCode, token)
}
