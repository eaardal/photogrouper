package scan_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/eaardal/photogrouper/internal/scan"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// scannerFixture creates a temporary directory that tests populate before
// scanning it.
type scannerFixture struct {
	t    *testing.T
	root string
}

func newScannerFixture(t *testing.T) *scannerFixture {
	t.Helper()
	return &scannerFixture{t: t, root: t.TempDir()}
}

func (f *scannerFixture) withFile(name string) *scannerFixture {
	f.t.Helper()
	require.NoError(f.t, os.WriteFile(filepath.Join(f.root, name), []byte("x"), 0o600))
	return f
}

func (f *scannerFixture) withDir(name string) *scannerFixture {
	f.t.Helper()
	require.NoError(f.t, os.Mkdir(filepath.Join(f.root, name), 0o755))
	return f
}

func TestFiles_ReturnsRegularFileNames(t *testing.T) {
	fixture := newScannerFixture(t).withFile("a.jpg").withFile("b.txt")

	names, err := scan.Files(fixture.root)

	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"a.jpg", "b.txt"}, names)
}

func TestFiles_SkipsDirectories(t *testing.T) {
	fixture := newScannerFixture(t).withFile("a.jpg").withDir("2024.03.21")

	names, err := scan.Files(fixture.root)

	require.NoError(t, err)
	assert.Equal(t, []string{"a.jpg"}, names)
}

func TestFiles_DoesNotDescendIntoSubdirectories(t *testing.T) {
	fixture := newScannerFixture(t).withDir("nested")
	require.NoError(t, os.WriteFile(filepath.Join(fixture.root, "nested", "deep.jpg"), []byte("x"), 0o600))

	names, err := scan.Files(fixture.root)

	require.NoError(t, err)
	assert.Empty(t, names)
}

func TestFiles_SkipsHiddenFiles(t *testing.T) {
	fixture := newScannerFixture(t).
		withFile("a.jpg").
		withFile(".DS_Store").
		withFile("._a.jpg")

	names, err := scan.Files(fixture.root)

	require.NoError(t, err)
	assert.Equal(t, []string{"a.jpg"}, names)
}

func TestFiles_ReturnsEmptySliceForEmptyDirectory(t *testing.T) {
	fixture := newScannerFixture(t)

	names, err := scan.Files(fixture.root)

	require.NoError(t, err)
	assert.Empty(t, names)
}

func TestDirectories_ReturnsSubdirectoryNames(t *testing.T) {
	fixture := newScannerFixture(t).withDir("2024.03.21").withDir("2025.01.05 Bergen")

	names, err := scan.Directories(fixture.root)

	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"2024.03.21", "2025.01.05 Bergen"}, names)
}

func TestDirectories_SkipsRegularFiles(t *testing.T) {
	fixture := newScannerFixture(t).withDir("2024.03.21").withFile("a.jpg")

	names, err := scan.Directories(fixture.root)

	require.NoError(t, err)
	assert.Equal(t, []string{"2024.03.21"}, names)
}

func TestDirectories_SkipsHiddenDirectories(t *testing.T) {
	fixture := newScannerFixture(t).withDir("2024.03.21").withDir(".Trashes")

	names, err := scan.Directories(fixture.root)

	require.NoError(t, err)
	assert.Equal(t, []string{"2024.03.21"}, names)
}

func TestDirectories_TreatsAMissingDirectoryAsEmpty(t *testing.T) {
	names, err := scan.Directories(filepath.Join(t.TempDir(), "not-created-yet"))

	require.NoError(t, err)
	assert.Empty(t, names)
}

func TestDirectories_ReturnsErrorWhenThePathIsAFile(t *testing.T) {
	fixture := newScannerFixture(t).withFile("notes.txt")

	_, err := scan.Directories(filepath.Join(fixture.root, "notes.txt"))

	require.Error(t, err)
}

func TestFiles_ReturnsErrorWhenDirectoryDoesNotExist(t *testing.T) {
	names, err := scan.Files(filepath.Join(t.TempDir(), "missing"))

	require.Error(t, err)
	assert.Nil(t, names)
}
