package photodate_test

import (
	"errors"
	"os"
	"testing"
	"time"

	"github.com/eaardal/photogrouper/internal/photodate"
	"github.com/eaardal/photogrouper/internal/testfixtures"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// mockSource is a test double for photodate.Source.
type mockSource struct {
	mock.Mock
}

func (m *mockSource) DateTaken(path string) (time.Time, error) {
	args := m.Called(path)
	return args.Get(0).(time.Time), args.Error(1)
}

func (m *mockSource) stub(taken time.Time, err error) *mockSource {
	m.On("DateTaken", mock.Anything).Return(taken, err)
	return m
}

const photoPath = "/photos/IMG_0001.jpg"

func TestResolver_ReturnsDateFromFirstSource(t *testing.T) {
	taken := time.Date(2024, time.March, 21, 14, 0, 0, 0, time.Local)
	primary := new(mockSource).stub(taken, nil)
	fallback := new(mockSource).stub(time.Time{}, nil)
	sut := photodate.NewResolver(primary, fallback)

	got, err := sut.Resolve(photoPath)

	require.NoError(t, err)
	assert.Equal(t, taken, got)
	fallback.AssertNotCalled(t, "DateTaken", mock.Anything)
}

func TestResolver_FallsBackToNextSourceWhenFirstFails(t *testing.T) {
	modified := time.Date(2021, time.May, 2, 9, 0, 0, 0, time.Local)
	primary := new(mockSource).stub(time.Time{}, errors.New("no exif metadata"))
	fallback := new(mockSource).stub(modified, nil)
	sut := photodate.NewResolver(primary, fallback)

	got, err := sut.Resolve(photoPath)

	require.NoError(t, err)
	assert.Equal(t, modified, got)
}

func TestResolver_FallsBackWhenSourceReturnsZeroTime(t *testing.T) {
	modified := time.Date(2021, time.May, 2, 9, 0, 0, 0, time.Local)
	primary := new(mockSource).stub(time.Time{}, nil)
	fallback := new(mockSource).stub(modified, nil)
	sut := photodate.NewResolver(primary, fallback)

	got, err := sut.Resolve(photoPath)

	require.NoError(t, err)
	assert.Equal(t, modified, got)
}

func TestResolver_ReturnsJoinedErrorWhenEverySourceFails(t *testing.T) {
	firstErr := errors.New("no exif metadata")
	secondErr := errors.New("file vanished")
	sut := photodate.NewResolver(
		new(mockSource).stub(time.Time{}, firstErr),
		new(mockSource).stub(time.Time{}, secondErr),
	)

	_, err := sut.Resolve(photoPath)

	require.Error(t, err)
	assert.ErrorIs(t, err, firstErr)
	assert.ErrorIs(t, err, secondErr)
}

func TestResolver_ReturnsErrorWhenNoSourcesConfigured(t *testing.T) {
	sut := photodate.NewResolver()

	_, err := sut.Resolve(photoPath)

	require.Error(t, err)
}

func TestNewDefaultResolver_PrefersExifOverModificationTime(t *testing.T) {
	taken := time.Date(2018, time.August, 9, 16, 45, 0, 0, time.Local)
	path := writeFile(t, "photo.jpg", testfixtures.JPEGWithDateTime(taken))
	require.NoError(t, os.Chtimes(path, time.Time{}, time.Date(2026, time.February, 1, 0, 0, 0, 0, time.Local)))

	got, err := photodate.NewDefaultResolver().Resolve(path)

	require.NoError(t, err)
	assert.True(t, taken.Equal(got), "expected the EXIF date %s, got %s", taken, got)
}

func TestNewDefaultResolver_UsesModificationTimeWhenExifIsAbsent(t *testing.T) {
	modified := time.Date(2020, time.November, 30, 7, 15, 0, 0, time.Local)
	path := writeFile(t, "screenshot.png", []byte("not really a png"))
	require.NoError(t, os.Chtimes(path, time.Time{}, modified))

	got, err := photodate.NewDefaultResolver().Resolve(path)

	require.NoError(t, err)
	assert.True(t, modified.Equal(got), "expected the modification time %s, got %s", modified, got)
}
