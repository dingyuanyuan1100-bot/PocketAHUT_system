package composition

import (
	"fmt"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/domye/campus/internal/di"
	"github.com/stretchr/testify/require"
)

// moduleOwnerPath 返回模块实现所属的 internal 包路径（如 "internal/dorm"）。
func moduleOwnerPath(module di.Module) (string, error) {
	t := reflect.TypeOf(module)
	if t == nil {
		return "", fmt.Errorf("production composition contains nil module")
	}
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	pkgPath := t.PkgPath()
	idx := strings.Index(pkgPath, "/internal/")
	if idx < 0 {
		return "", fmt.Errorf("module %s is not owned by an internal package", t.String())
	}
	return pkgPath[idx+1:], nil
}

// moduleOwnerPaths derives capability ownership from the concrete Go module
// type. This deliberately avoids a second handwritten metadata registry: the
// production composition itself remains the source of truth.
func moduleOwnerPaths(modules []di.Module) ([]string, error) {
	owners := make([]string, 0, len(modules))
	seen := make(map[string]struct{}, len(modules))
	for _, module := range modules {
		owner, err := moduleOwnerPath(module)
		if err != nil {
			return nil, err
		}
		if _, exists := seen[owner]; exists {
			return nil, fmt.Errorf("duplicate production module owner %q", owner)
		}
		seen[owner] = struct{}{}
		owners = append(owners, owner)
	}
	sort.Strings(owners)
	return owners, nil
}

func discoveredDIModulePaths(t *testing.T) []string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	require.True(t, ok)
	repoRoot := filepath.Clean(filepath.Join(filepath.Dir(file), "../.."))
	diFiles, err := filepath.Glob(filepath.Join(repoRoot, "internal", "*", "di.go"))
	require.NoError(t, err)

	paths := make([]string, 0, len(diFiles))
	for _, file := range diFiles {
		rel, err := filepath.Rel(repoRoot, filepath.Dir(file))
		require.NoError(t, err)
		paths = append(paths, filepath.ToSlash(rel))
	}
	sort.Strings(paths)
	return paths
}

func TestProductionCompositionCoversEveryDIModule(t *testing.T) {
	declared, err := moduleOwnerPaths(Modules())
	require.NoError(t, err)
	require.Equal(t, discoveredDIModulePaths(t), declared,
		"every internal/*/di.go capability must be explicitly present in production composition")
}

func TestProductionCompositionRejectsDuplicateOwners(t *testing.T) {
	modules := Modules()
	require.NotEmpty(t, modules)
	_, err := moduleOwnerPaths(append(modules, modules[0]))
	require.ErrorContains(t, err, "duplicate production module owner")
}

// TestProductionCompositionOrdersProvidersBeforeConsumers 模块在自己的 Register 中
// 填充 di.Context 的跨模块能力槽位（及绑定注册表），消费方随后读取；顺序错了会在
// 启动期报「跨模块能力未装配」。这里把依赖关系写成可执行断言。
func TestProductionCompositionOrdersProvidersBeforeConsumers(t *testing.T) {
	order := make(map[string]int)
	for i, module := range Modules() {
		owner, err := moduleOwnerPath(module)
		require.NoError(t, err)
		order[owner] = i
	}

	// consumer ← provider（消费方读取的能力由提供方填充）。
	deps := []struct{ consumer, provider, capability string }{
		{"internal/user", "internal/vpncas", "绑定注册表"},
		{"internal/user", "internal/dorm", "绑定注册表"},
		{"internal/user", "internal/jwxt", "绑定注册表"},
		{"internal/user", "internal/chaoxing", "绑定注册表"},
		{"internal/schedule", "internal/jwxt", "JwxtSvc"},
		{"internal/schedule", "internal/electricity", "ElectricitySvc"},
		{"internal/electricity", "internal/vpncas", "CasClient"},
		{"internal/jwxt", "internal/vpncas", "VpnCasSvc"},
		{"internal/news", "internal/vpncas", "VpnCasSvc"},
		{"internal/wise", "internal/vpncas", "CasClient"},
	}
	for _, d := range deps {
		provider, ok := order[d.provider]
		require.True(t, ok, "提供方 %s 未在 Modules() 中登记", d.provider)
		consumer, ok := order[d.consumer]
		require.True(t, ok, "消费方 %s 未在 Modules() 中登记", d.consumer)
		require.Less(t, provider, consumer,
			"%s 提供 %s 供 %s 消费，必须排在前面", d.provider, d.capability, d.consumer)
	}
}
