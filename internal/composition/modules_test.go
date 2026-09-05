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

// moduleOwnerPaths derives capability ownership from the concrete Go module
// type. This deliberately avoids a second handwritten metadata registry: the
// production composition itself remains the source of truth.
func moduleOwnerPaths(modules []di.Module) ([]string, error) {
	owners := make([]string, 0, len(modules))
	seen := make(map[string]struct{}, len(modules))
	for _, module := range modules {
		t := reflect.TypeOf(module)
		if t == nil {
			return nil, fmt.Errorf("production composition contains nil module")
		}
		for t.Kind() == reflect.Pointer {
			t = t.Elem()
		}
		pkgPath := t.PkgPath()
		idx := strings.Index(pkgPath, "/internal/")
		if idx < 0 {
			return nil, fmt.Errorf("module %s is not owned by an internal package", t.String())
		}
		owner := pkgPath[idx+1:]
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
