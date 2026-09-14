package extsysuser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestAllSysCodesAreUniqueAndNonEmpty 固化 sysCode 集合的约束：
// 每个值都非空且互不重复（重复会让两个子系统的凭证互相覆盖）。
func TestAllSysCodesAreUniqueAndNonEmpty(t *testing.T) {
	seen := make(map[string]struct{})
	for _, code := range AllSysCodes() {
		require.NotEmpty(t, code)
		_, dup := seen[code]
		require.False(t, dup, "sysCode 重复: %q", code)
		seen[code] = struct{}{}
	}
}

// TestAllSysCodesCoversElectrifiedSystems 防漏登记：已知子系统必须都在集合内。
func TestAllSysCodesCoversElectrifiedSystems(t *testing.T) {
	seen := make(map[string]struct{})
	for _, code := range AllSysCodes() {
		seen[code] = struct{}{}
	}
	for _, code := range []string{"jwxt", "dorm", "vpncas", "chaoxing", "drcom", "wise", "electricity"} {
		_, ok := seen[code]
		require.True(t, ok, "%s 未登记在 sysCode 集合内", code)
	}
}
