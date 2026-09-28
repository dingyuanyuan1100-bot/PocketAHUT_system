package credential

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestAllSysCodesAreUniqueAndNonEmpty 固化 sysCode 集合的约束：
// 每个值都非空且互不重复（重复会让两个子系统的凭证互相覆盖）。
func TestAllSysCodesAreUniqueAndNonEmpty(t *testing.T) {
	seen := make(map[string]struct{})
	for _, code := range allSysCodes {
		require.NotEmpty(t, code)
		_, dup := seen[code]
		require.False(t, dup, "sysCode 重复: %q", code)
		seen[code] = struct{}{}
	}
}

// TestAllSysCodesCoversElectrifiedSystems 防漏登记：已知子系统必须都在集合内。
func TestAllSysCodesCoversElectrifiedSystems(t *testing.T) {
	seen := make(map[string]struct{})
	for _, code := range allSysCodes {
		seen[code] = struct{}{}
	}
	for _, code := range []string{JwxtSysCode, DormSysCode, VpnCasSysCode, ChaoxingSysCode, DrComSysCode, WiseSysCode, ElectricitySysCode} {
		_, ok := seen[code]
		require.True(t, ok, "%s 未登记在 sysCode 集合内", code)
	}
}

// TestNotBoundMsgCoversReachableSysCodes 固化「凭证缺失」文案的覆盖范围：
// 能走到 Require/BoundSystem 的子系统必须有专属文案，
// 否则会退化成泛化提示（用户不知道该绑哪个系统）。
func TestNotBoundMsgCoversReachableSysCodes(t *testing.T) {
	for _, code := range []string{VpnCasSysCode, JwxtSysCode, ChaoxingSysCode, DormSysCode} {
		require.Contains(t, notBoundMsg, code, "%s 缺少未绑定文案", code)
	}
}

// TestNotBoundMsgDiffersPerSysCode 文案必须按子系统区分，防止又退化成同一句。
func TestNotBoundMsgDiffersPerSysCode(t *testing.T) {
	seen := make(map[string]string)
	for code, msg := range notBoundMsg {
		if prev, dup := seen[msg]; dup {
			t.Fatalf("%s 与 %s 文案重复: %q", code, prev, msg)
		}
		seen[msg] = code
	}
}
