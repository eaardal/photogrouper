package grouping_test

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/eaardal/photogrouper/internal/grouping"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const root = "/photos"

// mockDateResolver is a test double for grouping.DateResolver.
type mockDateResolver struct {
	mock.Mock
}

func (m *mockDateResolver) Resolve(path string) (time.Time, error) {
	args := m.Called(path)
	return args.Get(0).(time.Time), args.Error(1)
}

// plannerFixture wires a Planner to doubles the tests can steer. Source and
// destination are the same directory unless a test says otherwise.
type plannerFixture struct {
	dates   *mockDateResolver
	onDisk  map[string]bool
	folders []string
	destDir string
	sut     *grouping.Planner
}

func newPlannerFixture() *plannerFixture {
	f := &plannerFixture{
		dates:   new(mockDateResolver),
		onDisk:  map[string]bool{},
		destDir: root,
	}
	f.sut = grouping.NewPlanner(f.dates, func(path string) bool { return f.onDisk[path] })
	return f
}

// build runs the planner over the given file names.
func (f *plannerFixture) build(names ...string) grouping.Plan {
	return f.sut.Build(grouping.Input{
		SourceDir:       root,
		DestDir:         f.destDir,
		FileNames:       names,
		ExistingFolders: f.folders,
	})
}

// sortingInto points the run at a destination separate from the source.
func (f *plannerFixture) sortingInto(dir string) *plannerFixture {
	f.destDir = dir
	return f
}

// withExistingFolder puts a folder in the destination before the run starts.
func (f *plannerFixture) withExistingFolder(name string) *plannerFixture {
	f.folders = append(f.folders, name)
	return f
}

// resolvesTo makes the resolver answer with taken for the named file.
func (f *plannerFixture) resolvesTo(name string, taken time.Time) *plannerFixture {
	f.dates.On("Resolve", filepath.Join(root, name)).Return(taken, nil)
	return f
}

// failsFor makes the resolver report err for the named file.
func (f *plannerFixture) failsFor(name string, err error) *plannerFixture {
	f.dates.On("Resolve", filepath.Join(root, name)).Return(time.Time{}, err)
	return f
}

// alreadyOnDisk marks a destination path as occupied before the run starts.
func (f *plannerFixture) alreadyOnDisk(relative string) *plannerFixture {
	f.onDisk[filepath.Join(root, relative)] = true
	return f
}

func march21() time.Time {
	return time.Date(2024, time.March, 21, 14, 5, 9, 0, time.Local)
}

func TestBuild_PutsPhotoInFolderNamedForItsDate(t *testing.T) {
	fixture := newPlannerFixture().resolvesTo("IMG_0001.jpg", march21())

	plan := fixture.build("IMG_0001.jpg")

	require.Len(t, plan.Moves, 1)
	assert.Equal(t, filepath.Join(root, "2024.03.21", "IMG_0001.jpg"), plan.Moves[0].DestPath)
}

func TestBuild_PadsSingleDigitDayAndMonth(t *testing.T) {
	fixture := newPlannerFixture().
		resolvesTo("IMG_0001.jpg", time.Date(2009, time.January, 5, 0, 0, 0, 0, time.Local))

	plan := fixture.build("IMG_0001.jpg")

	require.Len(t, plan.Moves, 1)
	assert.Equal(t, filepath.Join(root, "2009.01.05", "IMG_0001.jpg"), plan.Moves[0].DestPath)
}

func TestBuild_KeepsTheOriginalFileName(t *testing.T) {
	fixture := newPlannerFixture().resolvesTo("Holiday Photo.JPG", march21())

	plan := fixture.build("Holiday Photo.JPG")

	require.Len(t, plan.Moves, 1)
	assert.Equal(t, filepath.Base(plan.Moves[0].SourcePath), filepath.Base(plan.Moves[0].DestPath))
}

func TestBuild_GroupsPhotosTakenOnTheSameDayIntoOneFolder(t *testing.T) {
	morning := time.Date(2024, time.March, 21, 8, 0, 0, 0, time.Local)
	evening := time.Date(2024, time.March, 21, 22, 30, 0, 0, time.Local)
	fixture := newPlannerFixture().
		resolvesTo("a.jpg", morning).
		resolvesTo("b.jpg", evening)

	plan := fixture.build("a.jpg", "b.jpg")

	require.Len(t, plan.Moves, 2)
	assert.Equal(t, filepath.Dir(plan.Moves[0].DestPath), filepath.Dir(plan.Moves[1].DestPath))
}

func TestBuild_SeparatesPhotosTakenOnDifferentDays(t *testing.T) {
	fixture := newPlannerFixture().
		resolvesTo("a.jpg", march21()).
		resolvesTo("b.jpg", march21().AddDate(0, 0, 1))

	plan := fixture.build("a.jpg", "b.jpg")

	require.Len(t, plan.Moves, 2)
	assert.NotEqual(t, filepath.Dir(plan.Moves[0].DestPath), filepath.Dir(plan.Moves[1].DestPath))
}

func TestBuild_RecordsTheCaptureTimeOnTheMove(t *testing.T) {
	fixture := newPlannerFixture().resolvesTo("IMG_0001.jpg", march21())

	plan := fixture.build("IMG_0001.jpg")

	require.Len(t, plan.Moves, 1)
	assert.Equal(t, march21(), plan.Moves[0].TakenAt)
}

func TestBuild_SkipsFilesThatAreNotPhotos(t *testing.T) {
	fixture := newPlannerFixture()

	plan := fixture.build("notes.txt")

	assert.Empty(t, plan.Moves)
	require.Len(t, plan.Skips, 1)
	assert.ErrorIs(t, plan.Skips[0].Reason, grouping.ErrNotAPhoto)
}

func TestBuild_DoesNotAskForTheDateOfANonPhoto(t *testing.T) {
	fixture := newPlannerFixture()

	fixture.build("notes.txt")

	fixture.dates.AssertNotCalled(t, "Resolve", mock.Anything)
}

func TestBuild_SkipsPhotosWhoseDateCannotBeDetermined(t *testing.T) {
	unreadable := errors.New("file is unreadable")
	fixture := newPlannerFixture().failsFor("broken.jpg", unreadable)

	plan := fixture.build("broken.jpg")

	assert.Empty(t, plan.Moves)
	require.Len(t, plan.Skips, 1)
	assert.ErrorIs(t, plan.Skips[0].Reason, unreadable)
	assert.Equal(t, filepath.Join(root, "broken.jpg"), plan.Skips[0].SourcePath)
}

func TestBuild_KeepsPlanningAfterASkip(t *testing.T) {
	fixture := newPlannerFixture().
		failsFor("broken.jpg", errors.New("unreadable")).
		resolvesTo("good.jpg", march21())

	plan := fixture.build("broken.jpg", "good.jpg", "notes.txt")

	assert.Len(t, plan.Moves, 1)
	assert.Len(t, plan.Skips, 2)
}

func TestBuild_GivesDistinctNamesToTwoPhotosLandingOnTheSamePath(t *testing.T) {
	// Two different source files can share a base name only if they came from
	// different directories, but the allocator must be safe regardless.
	fixture := newPlannerFixture().resolvesTo("IMG_0001.jpg", march21())

	plan := fixture.build("IMG_0001.jpg", "IMG_0001.jpg")

	require.Len(t, plan.Moves, 2)
	assert.NotEqual(t, plan.Moves[0].DestPath, plan.Moves[1].DestPath)
	assert.Equal(t, filepath.Join(root, "2024.03.21", "IMG_0001-1.jpg"), plan.Moves[1].DestPath)
}

func TestBuild_AvoidsAFileThatAlreadyExistsAtTheDestination(t *testing.T) {
	fixture := newPlannerFixture().
		resolvesTo("IMG_0001.jpg", march21()).
		alreadyOnDisk(filepath.Join("2024.03.21", "IMG_0001.jpg"))

	plan := fixture.build("IMG_0001.jpg")

	require.Len(t, plan.Moves, 1)
	assert.Equal(t, filepath.Join(root, "2024.03.21", "IMG_0001-1.jpg"), plan.Moves[0].DestPath)
}

func TestBuild_SuffixesGoBeforeTheExtension(t *testing.T) {
	fixture := newPlannerFixture().
		resolvesTo("scan.tiff", march21()).
		alreadyOnDisk(filepath.Join("2024.03.21", "scan.tiff")).
		alreadyOnDisk(filepath.Join("2024.03.21", "scan-1.tiff"))

	plan := fixture.build("scan.tiff")

	require.Len(t, plan.Moves, 1)
	assert.Equal(t, filepath.Join(root, "2024.03.21", "scan-2.tiff"), plan.Moves[0].DestPath)
}

func TestBuild_PutsDateFoldersInTheDestinationNotTheSource(t *testing.T) {
	fixture := newPlannerFixture().sortingInto("/library").resolvesTo("IMG_0001.jpg", march21())

	plan := fixture.build("IMG_0001.jpg")

	require.Len(t, plan.Moves, 1)
	assert.Equal(t, filepath.Join(root, "IMG_0001.jpg"), plan.Moves[0].SourcePath)
	assert.Equal(t, filepath.Join("/library", "2024.03.21", "IMG_0001.jpg"), plan.Moves[0].DestPath)
}

func TestBuild_ReusesAnExistingFolderWhoseNameStartsWithTheDate(t *testing.T) {
	fixture := newPlannerFixture().
		withExistingFolder("2024.03.21 Bergen trip").
		resolvesTo("IMG_0001.jpg", march21())

	plan := fixture.build("IMG_0001.jpg")

	require.Len(t, plan.Moves, 1)
	assert.Equal(t, filepath.Join(root, "2024.03.21 Bergen trip", "IMG_0001.jpg"), plan.Moves[0].DestPath)
}

func TestBuild_ReusesAnExistingFolderNamedExactlyTheDate(t *testing.T) {
	fixture := newPlannerFixture().
		withExistingFolder("2024.03.21").
		resolvesTo("IMG_0001.jpg", march21())

	plan := fixture.build("IMG_0001.jpg")

	require.Len(t, plan.Moves, 1)
	assert.Equal(t, filepath.Join(root, "2024.03.21", "IMG_0001.jpg"), plan.Moves[0].DestPath)
}

func TestBuild_IgnoresAnExistingFolderWhoseDatePartIsNotADate(t *testing.T) {
	fixture := newPlannerFixture().
		withExistingFolder("Bergen 2024.03.21").
		withExistingFolder("2024.03 trip").
		withExistingFolder("2024.13.45 impossible").
		resolvesTo("IMG_0001.jpg", march21())

	plan := fixture.build("IMG_0001.jpg")

	require.Len(t, plan.Moves, 1)
	assert.Equal(t, filepath.Join(root, "2024.03.21", "IMG_0001.jpg"), plan.Moves[0].DestPath)
}

func TestBuild_IgnoresAnExistingFolderThatIsOnlyPrefixedByTheDate(t *testing.T) {
	// The date has to be a whole word, not the start of a longer one.
	fixture := newPlannerFixture().
		withExistingFolder("2024.03.21.raw").
		resolvesTo("IMG_0001.jpg", march21())

	plan := fixture.build("IMG_0001.jpg")

	require.Len(t, plan.Moves, 1)
	assert.Equal(t, filepath.Join(root, "2024.03.21", "IMG_0001.jpg"), plan.Moves[0].DestPath)
}

func TestBuild_IgnoresAnExistingFolderForADifferentDay(t *testing.T) {
	fixture := newPlannerFixture().
		withExistingFolder("2024.03.22 the day after").
		resolvesTo("IMG_0001.jpg", march21())

	plan := fixture.build("IMG_0001.jpg")

	require.Len(t, plan.Moves, 1)
	assert.Equal(t, filepath.Join(root, "2024.03.21", "IMG_0001.jpg"), plan.Moves[0].DestPath)
}

func TestBuild_SendsEveryPhotoFromADayIntoTheSameExistingFolder(t *testing.T) {
	fixture := newPlannerFixture().
		withExistingFolder("2024.03.21 Bergen trip").
		resolvesTo("a.jpg", march21()).
		resolvesTo("b.jpg", march21())

	plan := fixture.build("a.jpg", "b.jpg")

	require.Len(t, plan.Moves, 2)
	assert.Equal(t, filepath.Dir(plan.Moves[0].DestPath), filepath.Dir(plan.Moves[1].DestPath))
}

func TestBuild_PicksTheFirstFolderWhenSeveralClaimTheSameDay(t *testing.T) {
	fixture := newPlannerFixture().
		withExistingFolder("2024.03.21 second").
		withExistingFolder("2024.03.21 first").
		resolvesTo("IMG_0001.jpg", march21())

	plan := fixture.build("IMG_0001.jpg")

	require.Len(t, plan.Moves, 1)
	assert.Equal(t, filepath.Join(root, "2024.03.21 first", "IMG_0001.jpg"), plan.Moves[0].DestPath,
		"the choice must not depend on the order the filesystem listed the folders")
}

func TestBuild_ReturnsAnEmptyPlanForAnEmptyDirectory(t *testing.T) {
	fixture := newPlannerFixture()

	plan := fixture.build()

	assert.Empty(t, plan.Moves)
	assert.Empty(t, plan.Skips)
}
