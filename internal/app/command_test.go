package app_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/eaardal/photogrouper/internal/app"
	"github.com/eaardal/photogrouper/internal/testfixtures"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// commandFixture runs the real command against a throwaway directory.
type commandFixture struct {
	t      *testing.T
	root   string
	output *bytes.Buffer
}

func newCommandFixture(t *testing.T) *commandFixture {
	t.Helper()
	return &commandFixture{t: t, root: t.TempDir(), output: &bytes.Buffer{}}
}

// withPhoto writes a JPEG whose EXIF says it was taken at the given moment.
func (f *commandFixture) withPhoto(name string, taken time.Time) *commandFixture {
	f.t.Helper()
	f.write(name, testfixtures.JPEGWithDateTime(taken))
	return f
}

// withFile writes an arbitrary non-photo file.
func (f *commandFixture) withFile(name string) *commandFixture {
	f.t.Helper()
	f.write(name, []byte("not a photo"))
	return f
}

// withModifiedFile writes a file and stamps its modification time, standing in
// for a photo that carries no EXIF metadata.
func (f *commandFixture) withModifiedFile(name string, modified time.Time) *commandFixture {
	f.t.Helper()
	path := f.write(name, []byte("no metadata here"))
	require.NoError(f.t, os.Chtimes(path, time.Time{}, modified))
	return f
}

func (f *commandFixture) write(name string, content []byte) string {
	f.t.Helper()
	path := filepath.Join(f.root, name)
	require.NoError(f.t, os.WriteFile(path, content, 0o600))
	return path
}

// run invokes the command against the fixture directory, plus any extra args.
func (f *commandFixture) run(args ...string) error {
	f.t.Helper()

	return f.runRaw(append([]string{"--source", f.root}, args...)...)
}

// runRaw invokes the command with exactly the arguments given.
func (f *commandFixture) runRaw(args ...string) error {
	f.t.Helper()
	command := app.NewCommand()
	command.Writer = f.output
	command.ErrWriter = f.output

	return command.Run(context.Background(), append([]string{"photogrouper"}, args...))
}

func (f *commandFixture) modTimeOf(relative string) time.Time {
	f.t.Helper()
	info, err := os.Stat(filepath.Join(f.root, relative))
	require.NoError(f.t, err)
	return info.ModTime()
}

func takenOn(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 13, 45, 30, 0, time.Local)
}

func TestRun_MovesPhotosIntoFoldersNamedForTheirDate(t *testing.T) {
	fixture := newCommandFixture(t).
		withPhoto("IMG_0001.jpg", takenOn(2024, time.March, 21)).
		withPhoto("IMG_0002.jpg", takenOn(2025, time.January, 5))

	err := fixture.run()

	require.NoError(t, err)
	assert.FileExists(t, filepath.Join(fixture.root, "2024.03.21", "IMG_0001.jpg"))
	assert.FileExists(t, filepath.Join(fixture.root, "2025.01.05", "IMG_0002.jpg"))
	assert.NoFileExists(t, filepath.Join(fixture.root, "IMG_0001.jpg"))
}

func TestRun_PutsPhotosFromTheSameDayInOneFolder(t *testing.T) {
	fixture := newCommandFixture(t).
		withPhoto("morning.jpg", takenOn(2024, time.March, 21)).
		withPhoto("evening.jpg", takenOn(2024, time.March, 21))

	err := fixture.run()

	require.NoError(t, err)
	assert.FileExists(t, filepath.Join(fixture.root, "2024.03.21", "morning.jpg"))
	assert.FileExists(t, filepath.Join(fixture.root, "2024.03.21", "evening.jpg"))
}

func TestRun_PreservesTheDateModifiedOfEveryMovedPhoto(t *testing.T) {
	taken := takenOn(2024, time.March, 21)
	fixture := newCommandFixture(t).withPhoto("IMG_0001.jpg", taken)
	before := fixture.modTimeOf("IMG_0001.jpg")

	err := fixture.run()

	require.NoError(t, err)
	after := fixture.modTimeOf(filepath.Join("2024.03.21", "IMG_0001.jpg"))
	assert.True(t, before.Equal(after), "Date Modified changed from %s to %s", before, after)
}

func TestRun_UsesTheModificationTimeWhenAPhotoHasNoExif(t *testing.T) {
	modified := takenOn(2022, time.June, 9)
	fixture := newCommandFixture(t).withModifiedFile("screenshot.png", modified)

	err := fixture.run()

	require.NoError(t, err)
	assert.FileExists(t, filepath.Join(fixture.root, "2022.06.09", "screenshot.png"))
}

func TestRun_LeavesNonPhotoFilesWhereTheyAre(t *testing.T) {
	fixture := newCommandFixture(t).
		withPhoto("IMG_0001.jpg", takenOn(2024, time.March, 21)).
		withFile("notes.txt")

	err := fixture.run()

	require.NoError(t, err)
	assert.FileExists(t, filepath.Join(fixture.root, "notes.txt"))
	assert.Contains(t, fixture.output.String(), "notes.txt")
}

func TestRun_IsIdempotentAcrossRepeatedRuns(t *testing.T) {
	fixture := newCommandFixture(t).withPhoto("IMG_0001.jpg", takenOn(2024, time.March, 21))

	require.NoError(t, fixture.run())
	require.NoError(t, fixture.run())

	entries, err := os.ReadDir(filepath.Join(fixture.root, "2024.03.21"))
	require.NoError(t, err)
	assert.Len(t, entries, 1, "a second run must not duplicate an already sorted photo")
}

func TestRun_NeverOverwritesAPhotoAlreadyInTheDateFolder(t *testing.T) {
	fixture := newCommandFixture(t).withPhoto("IMG_0001.jpg", takenOn(2024, time.March, 21))
	require.NoError(t, os.Mkdir(filepath.Join(fixture.root, "2024.03.21"), 0o755))
	existing := filepath.Join(fixture.root, "2024.03.21", "IMG_0001.jpg")
	require.NoError(t, os.WriteFile(existing, []byte("a different photo"), 0o600))

	err := fixture.run()

	require.NoError(t, err)
	content, readErr := os.ReadFile(existing)
	require.NoError(t, readErr)
	assert.Equal(t, "a different photo", string(content))
	assert.FileExists(t, filepath.Join(fixture.root, "2024.03.21", "IMG_0001-1.jpg"))
}

func TestRun_WithDryRunMovesNothing(t *testing.T) {
	fixture := newCommandFixture(t).withPhoto("IMG_0001.jpg", takenOn(2024, time.March, 21))

	err := fixture.run("--dry-run")

	require.NoError(t, err)
	assert.FileExists(t, filepath.Join(fixture.root, "IMG_0001.jpg"))
	assert.NoDirExists(t, filepath.Join(fixture.root, "2024.03.21"))
}

func TestRun_WithDryRunShowsWhereEachPhotoWouldGo(t *testing.T) {
	fixture := newCommandFixture(t).withPhoto("IMG_0001.jpg", takenOn(2024, time.March, 21))

	err := fixture.run("--dry-run")

	require.NoError(t, err)
	assert.Contains(t, fixture.output.String(), "2024.03.21")
	assert.Contains(t, fixture.output.String(), "IMG_0001.jpg")
}

func TestRun_AcceptsTheShortDryRunFlag(t *testing.T) {
	fixture := newCommandFixture(t).withPhoto("IMG_0001.jpg", takenOn(2024, time.March, 21))

	err := fixture.run("-n")

	require.NoError(t, err)
	assert.FileExists(t, filepath.Join(fixture.root, "IMG_0001.jpg"))
}

func TestRun_ReportsHowManyPhotosItMoved(t *testing.T) {
	fixture := newCommandFixture(t).
		withPhoto("a.jpg", takenOn(2024, time.March, 21)).
		withPhoto("b.jpg", takenOn(2024, time.March, 21))

	err := fixture.run()

	require.NoError(t, err)
	assert.Contains(t, fixture.output.String(), "2")
}

func TestRun_SucceedsOnAnEmptyDirectory(t *testing.T) {
	fixture := newCommandFixture(t)

	err := fixture.run()

	require.NoError(t, err)
}

func TestRun_ReturnsErrorWhenNoSourceIsGiven(t *testing.T) {
	err := newCommandFixture(t).runRaw()

	require.Error(t, err)
}

func TestRun_ReturnsErrorWhenTheSourceDoesNotExist(t *testing.T) {
	err := newCommandFixture(t).runRaw("--source", filepath.Join(t.TempDir(), "missing"))

	require.Error(t, err)
}

func TestRun_ReturnsErrorWhenTheSourceIsAFileRatherThanADirectory(t *testing.T) {
	fixture := newCommandFixture(t).withFile("notes.txt")

	err := fixture.runRaw("--source", filepath.Join(fixture.root, "notes.txt"))

	require.Error(t, err)
}

func TestRun_ReturnsErrorWhenTheDestinationIsAFileRatherThanADirectory(t *testing.T) {
	fixture := newCommandFixture(t).withFile("notes.txt")

	err := fixture.run("--dest", filepath.Join(fixture.root, "notes.txt"))

	require.Error(t, err)
}

func TestRun_RejectsAPositionalDirectoryWithAnActionableMessage(t *testing.T) {
	fixture := newCommandFixture(t)

	err := fixture.runRaw(fixture.root)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "--source")
}

func TestRun_SortsIntoASeparateDestination(t *testing.T) {
	fixture := newCommandFixture(t).withPhoto("IMG_0001.jpg", takenOn(2024, time.March, 21))
	library := t.TempDir()

	err := fixture.run("--dest", library)

	require.NoError(t, err)
	assert.FileExists(t, filepath.Join(library, "2024.03.21", "IMG_0001.jpg"))
	assert.NoFileExists(t, filepath.Join(fixture.root, "IMG_0001.jpg"))
	assert.NoDirExists(t, filepath.Join(fixture.root, "2024.03.21"))
}

func TestRun_PreservesDateModifiedWhenSortingIntoASeparateDestination(t *testing.T) {
	fixture := newCommandFixture(t).withPhoto("IMG_0001.jpg", takenOn(2024, time.March, 21))
	library := t.TempDir()
	before := fixture.modTimeOf("IMG_0001.jpg")

	err := fixture.run("--dest", library)

	require.NoError(t, err)
	info, statErr := os.Stat(filepath.Join(library, "2024.03.21", "IMG_0001.jpg"))
	require.NoError(t, statErr)
	assert.True(t, before.Equal(info.ModTime()), "Date Modified changed from %s to %s", before, info.ModTime())
}

func TestRun_CreatesADestinationThatDoesNotExistYet(t *testing.T) {
	fixture := newCommandFixture(t).withPhoto("IMG_0001.jpg", takenOn(2024, time.March, 21))
	library := filepath.Join(t.TempDir(), "Library")

	err := fixture.run("--dest", library)

	require.NoError(t, err)
	assert.FileExists(t, filepath.Join(library, "2024.03.21", "IMG_0001.jpg"))
}

func TestRun_AddsToAFolderRenamedWithADescription(t *testing.T) {
	fixture := newCommandFixture(t).withPhoto("IMG_0001.jpg", takenOn(2024, time.March, 21))
	named := filepath.Join(fixture.root, "2024.03.21 Bergen trip")
	require.NoError(t, os.Mkdir(named, 0o755))

	err := fixture.run()

	require.NoError(t, err)
	assert.FileExists(t, filepath.Join(named, "IMG_0001.jpg"))
	assert.NoDirExists(t, filepath.Join(fixture.root, "2024.03.21"))
}

func TestRun_ShowsTheRenamedFolderInADryRun(t *testing.T) {
	fixture := newCommandFixture(t).withPhoto("IMG_0001.jpg", takenOn(2024, time.March, 21))
	require.NoError(t, os.Mkdir(filepath.Join(fixture.root, "2024.03.21 Bergen trip"), 0o755))

	err := fixture.run("--dry-run")

	require.NoError(t, err)
	assert.Contains(t, fixture.output.String(), "2024.03.21 Bergen trip")
}
