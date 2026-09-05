package composition

import (
	"path/filepath"
	"runtime"
	"sort"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProductionCompositionCoversEveryDIModule(t *testing.T) {
	metadata, err := Metadata()
	require.NoError(t, err)

	_, file, _, ok := runtime.Caller(0)
	require.True(t, ok)
	repoRoot := filepath.Clean(filepath.Join(filepath.Dir(file), "../.."))
	diFiles, err := filepath.Glob(filepath.Join(repoRoot, "internal", "*", "di.go"))
	require.NoError(t, err)

	declared := make([]string, 0, len(metadata))
	for _, m := range metadata {
		declared = append(declared, m.OwnerPath)
		require.FileExists(t, filepath.Join(repoRoot, filepath.FromSlash(m.OwnerPath), "di.go"))
	}
	sort.Strings(declared)

	discovered := make([]string, 0, len(diFiles))
	for _, path := range diFiles {
		discovered = append(discovered, filepath.ToSlash(filepath.Dir(path))[len(filepath.ToSlash(repoRoot))+1:])
	}
	sort.Strings(discovered)

	require.Equal(t, discovered, declared, "every internal/*/di.go module must be explicitly present in production composition")
	require.Len(t, declared, 17)
}
