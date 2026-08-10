package photodate_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/eaardal/photogrouper/internal/photodate"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestModTimeSource_ReturnsFileModificationTime(t *testing.T) {
	modified := time.Date(2023, time.July, 4, 11, 22, 33, 0, time.Local)
	path := writeFile(t, "anything.png", []byte("x"))
	require.NoError(t, os.Chtimes(path, time.Time{}, modified))

	got, err := photodate.ModTimeSource{}.DateTaken(path)

	require.NoError(t, err)
	assert.True(t, modified.Equal(got), "expected %s, got %s", modified, got)
}

func TestModTimeSource_ReturnsErrorWhenFileIsMissing(t *testing.T) {
	_, err := photodate.ModTimeSource{}.DateTaken(filepath.Join(t.TempDir(), "gone.png"))

	require.Error(t, err)
}
