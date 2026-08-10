package mover_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/eaardal/photogrouper/internal/grouping"
	"github.com/eaardal/photogrouper/internal/mover"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// moverFixture lays out a source file and a destination folder in a temporary
// directory so tests can exercise a single move end to end.
type moverFixture struct {
	t        *testing.T
	root     string
	source   string
	dest     string
	modified time.Time
	sut      mover.FileMover
}

func newMoverFixture(t *testing.T) *moverFixture {
	t.Helper()
	root := t.TempDir()
	f := &moverFixture{
		t:        t,
		root:     root,
		source:   filepath.Join(root, "IMG_0001.jpg"),
		dest:     filepath.Join(root, "2024.03.21", "IMG_0001.jpg"),
		modified: time.Date(2024, time.March, 21, 14, 5, 9, 0, time.Local),
	}

	require.NoError(t, os.WriteFile(f.source, []byte("photo bytes"), 0o600))
	require.NoError(t, os.Chtimes(f.source, time.Time{}, f.modified))
	require.NoError(t, os.MkdirAll(filepath.Dir(f.dest), 0o755))

	return f
}

func (f *moverFixture) move() grouping.Move {
	return grouping.Move{SourcePath: f.source, DestPath: f.dest, TakenAt: f.modified}
}

func (f *moverFixture) modTimeOf(path string) time.Time {
	f.t.Helper()
	info, err := os.Stat(path)
	require.NoError(f.t, err)
	return info.ModTime()
}

func TestMove_PlacesTheFileAtItsDestination(t *testing.T) {
	fixture := newMoverFixture(t)

	err := fixture.sut.Move(fixture.move())

	require.NoError(t, err)
	assert.FileExists(t, fixture.dest)
}

func TestMove_RemovesTheFileFromItsOriginalLocation(t *testing.T) {
	fixture := newMoverFixture(t)

	err := fixture.sut.Move(fixture.move())

	require.NoError(t, err)
	assert.NoFileExists(t, fixture.source)
}

func TestMove_PreservesTheModificationTime(t *testing.T) {
	fixture := newMoverFixture(t)

	err := fixture.sut.Move(fixture.move())

	require.NoError(t, err)
	assert.True(t, fixture.modified.Equal(fixture.modTimeOf(fixture.dest)),
		"expected Date Modified %s, got %s", fixture.modified, fixture.modTimeOf(fixture.dest))
}

func TestMove_PreservesTheFileContents(t *testing.T) {
	fixture := newMoverFixture(t)

	err := fixture.sut.Move(fixture.move())

	require.NoError(t, err)
	content, readErr := os.ReadFile(fixture.dest)
	require.NoError(t, readErr)
	assert.Equal(t, "photo bytes", string(content))
}

func TestMove_RefusesToOverwriteAnExistingFile(t *testing.T) {
	fixture := newMoverFixture(t)
	require.NoError(t, os.WriteFile(fixture.dest, []byte("someone else's photo"), 0o600))

	err := fixture.sut.Move(fixture.move())

	require.Error(t, err)
	content, readErr := os.ReadFile(fixture.dest)
	require.NoError(t, readErr)
	assert.Equal(t, "someone else's photo", string(content), "the existing file must survive untouched")
	assert.FileExists(t, fixture.source, "the source must be left in place when the move is refused")
}

func TestMove_LeavesNothingAtTheDestinationWhenTheMoveFails(t *testing.T) {
	fixture := newMoverFixture(t)
	// A directory cannot be renamed onto a non-directory, so this fails at the
	// point where the destination name has already been reserved.
	require.NoError(t, os.Remove(fixture.source))
	require.NoError(t, os.Mkdir(fixture.source, 0o755))

	err := fixture.sut.Move(fixture.move())

	require.Error(t, err)
	assert.NoFileExists(t, fixture.dest, "a failed move must not leave a stray file at the destination")
}

func TestMove_ReturnsErrorWhenTheSourceIsMissing(t *testing.T) {
	fixture := newMoverFixture(t)
	require.NoError(t, os.Remove(fixture.source))

	err := fixture.sut.Move(fixture.move())

	require.Error(t, err)
}

func TestMove_ReturnsErrorWhenTheDestinationFolderIsMissing(t *testing.T) {
	fixture := newMoverFixture(t)
	require.NoError(t, os.Remove(filepath.Dir(fixture.dest)))

	err := fixture.sut.Move(fixture.move())

	require.Error(t, err)
}
