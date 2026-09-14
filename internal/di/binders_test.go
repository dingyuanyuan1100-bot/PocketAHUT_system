package di

import (
	"testing"

	"github.com/domye/campus/storage/redis/extsysuser"
	"github.com/stretchr/testify/require"
)

// TestBuildBindersKeysAreCredentialSysCodes 绑定注册表的 key 必须属于凭证命名空间的 sysCode。
// 回归：此前 binders 用 constants.*SysCode，而绑定/凭证解析用 extsysuser.*SysCode——
// 两套常量一旦失配，用户会「绑定成功但解析不到（未绑定）」且无编译期保护。
func TestBuildBindersKeysAreCredentialSysCodes(t *testing.T) {
	binders := buildBinders(nil, nil, nil, nil)
	require.NotEmpty(t, binders)

	known := make(map[string]struct{})
	for _, code := range extsysuser.AllSysCodes() {
		known[code] = struct{}{}
	}
	for key := range binders {
		_, ok := known[key]
		require.True(t, ok, "binder key %q 不在凭证 sysCode 集合内", key)
	}
}
