package photodate_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/eaardal/photogrouper/internal/photodate"
	"github.com/eaardal/photogrouper/internal/testfixtures"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// writeFile drops content into a fresh temporary directory and returns its path.
func writeFile(t *testing.T, name string, content []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, content, 0o600))
	return path
}

func TestExifSource_ReturnsCaptureTimeFromMetadata(t *testing.T) {
	taken := time.Date(2024, time.March, 21, 14, 5, 9, 0, time.Local)
	path := writeFile(t, "photo.jpg", testfixtures.JPEGWithDateTime(taken))

	got, err := photodate.ExifSource{}.DateTaken(path)

	require.NoError(t, err)
	assert.True(t, taken.Equal(got), "expected %s, got %s", taken, got)
}

func TestExifSource_IgnoresFileModificationTime(t *testing.T) {
	taken := time.Date(2019, time.December, 24, 8, 30, 0, 0, time.Local)
	path := writeFile(t, "photo.jpg", testfixtures.JPEGWithDateTime(taken))
	require.NoError(t, os.Chtimes(path, time.Time{}, time.Date(2026, time.January, 2, 0, 0, 0, 0, time.Local)))

	got, err := photodate.ExifSource{}.DateTaken(path)

	require.NoError(t, err)
	assert.Equal(t, 2019, got.Year())
}

func TestExifSource_ReturnsErrorWhenFileHasNoExif(t *testing.T) {
	path := writeFile(t, "photo.jpg", testfixtures.JPEGWithoutExif())

	_, err := photodate.ExifSource{}.DateTaken(path)

	require.Error(t, err)
}

func TestExifSource_ReturnsErrorWhenFileIsNotAnImage(t *testing.T) {
	path := writeFile(t, "notes.txt", []byte("just some text"))

	_, err := photodate.ExifSource{}.DateTaken(path)

	require.Error(t, err)
}

func TestExifSource_ReturnsErrorWhenFileIsMissing(t *testing.T) {
	_, err := photodate.ExifSource{}.DateTaken(filepath.Join(t.TempDir(), "gone.jpg"))

	require.Error(t, err)
}
