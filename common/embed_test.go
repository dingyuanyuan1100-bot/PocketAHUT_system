package common

import (
	"embed"
	"errors"
	"io"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

//go:embed embed.go
var testEmbedFS embed.FS

func TestEmbedFolderOpensFilesInsideTargetFolder(t *testing.T) {
	fsys := EmbedFolder(testEmbedFS, ".")

	require.True(t, fsys.Exists("", "/embed.go"))
	require.False(t, fsys.Exists("", "/missing.txt"))
	require.False(t, fsys.Exists("", "/"))

	file, err := fsys.Open("/embed.go")
	require.NoError(t, err)
	defer file.Close()

	body, err := io.ReadAll(file)
	require.NoError(t, err)
	require.Contains(t, string(body), "type embedFileSystem struct")
}

func TestEmbedFileSystemRejectsRootOpen(t *testing.T) {
	fsys := EmbedFolder(testEmbedFS, ".")

	file, err := fsys.Open("/")

	require.Nil(t, file)
	require.True(t, errors.Is(err, os.ErrNotExist))
}

func TestEmbedFolderPanicsWhenTargetPathIsInvalid(t *testing.T) {
	require.Panics(t, func() {
		EmbedFolder(testEmbedFS, "../common")
	})
}
