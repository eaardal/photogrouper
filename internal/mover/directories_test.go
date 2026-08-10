package mover_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/eaardal/photogrouper/internal/grouping"
	"github.com/eaardal/photogrouper/internal/mover"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func moveInto(root, folder, name string) grouping.Move {
	return grouping.Move{
		SourcePath: filepath.Join(root, name),
		DestPath:   filepath.Join(root, folder, name),
	}
}

func TestPrepareDirectories_CreatesEveryDestinationFolder(t *testing.T) {
	root := t.TempDir()
	moves := []grouping.Move{
		moveInto(root, "2024.03.21", "a.jpg"),
		moveInto(root, "2024.03.22", "b.jpg"),
	}

	err := mover.PrepareDirectories(moves)

	require.NoError(t, err)
	assert.DirExists(t, filepath.Join(root, "2024.03.21"))
	assert.DirExists(t, filepath.Join(root, "2024.03.22"))
}

func TestPrepareDirectories_SucceedsWhenAFolderAlreadyExists(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(root, "2024.03.21"), 0o755))

	err := mover.PrepareDirectories([]grouping.Move{moveInto(root, "2024.03.21", "a.jpg")})

	require.NoError(t, err)
}

func TestPrepareDirectories_DoesNothingForAnEmptyPlan(t *testing.T) {
	err := mover.PrepareDirectories(nil)

	require.NoError(t, err)
}

func TestPrepareDirectories_ReturnsErrorWhenAFolderCannotBeCreated(t *testing.T) {
	root := t.TempDir()
	// A regular file where the date folder should go blocks its creation.
	require.NoError(t, os.WriteFile(filepath.Join(root, "2024.03.21"), []byte("x"), 0o600))

	err := mover.PrepareDirectories([]grouping.Move{moveInto(root, "2024.03.21", "a.jpg")})

	require.Error(t, err)
}
