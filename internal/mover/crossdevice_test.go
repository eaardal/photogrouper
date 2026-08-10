package mover

// The cross-device path cannot be reached through the public API without a
// second filesystem to move between, so it is exercised directly here. The
// copy itself does not care whether the two paths are really on one volume.

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// crossDeviceFixture stands a source file next to an already-claimed
// destination, which is the state relocate leaves behind before falling back.
type crossDeviceFixture struct {
	source string
	dest   string
}

func newCrossDeviceFixture(t *testing.T, content string) crossDeviceFixture {
	t.Helper()
	root := t.TempDir()
	f := crossDeviceFixture{
		source: filepath.Join(root, "IMG_0001.jpg"),
		dest:   filepath.Join(root, "IMG_0001-moved.jpg"),
	}

	require.NoError(t, os.WriteFile(f.source, []byte(content), 0o600))
	require.NoError(t, os.WriteFile(f.dest, nil, placeholderPermissions))

	return f
}

func TestCrossDeviceMove_CopiesTheContentsToTheDestination(t *testing.T) {
	fixture := newCrossDeviceFixture(t, "photo bytes")

	err := crossDeviceMove(fixture.source, fixture.dest)

	require.NoError(t, err)
	content, readErr := os.ReadFile(fixture.dest)
	require.NoError(t, readErr)
	assert.Equal(t, "photo bytes", string(content))
}

func TestCrossDeviceMove_RemovesTheSource(t *testing.T) {
	fixture := newCrossDeviceFixture(t, "photo bytes")

	err := crossDeviceMove(fixture.source, fixture.dest)

	require.NoError(t, err)
	assert.NoFileExists(t, fixture.source)
}

func TestCrossDeviceMove_CarriesThePermissionsOver(t *testing.T) {
	fixture := newCrossDeviceFixture(t, "photo bytes")
	require.NoError(t, os.Chmod(fixture.source, 0o640))

	err := crossDeviceMove(fixture.source, fixture.dest)

	require.NoError(t, err)
	info, statErr := os.Stat(fixture.dest)
	require.NoError(t, statErr)
	assert.Equal(t, os.FileMode(0o640), info.Mode().Perm())
}

func TestCrossDeviceMove_HandlesAnEmptyFile(t *testing.T) {
	fixture := newCrossDeviceFixture(t, "")

	err := crossDeviceMove(fixture.source, fixture.dest)

	require.NoError(t, err)
	assert.FileExists(t, fixture.dest)
	assert.NoFileExists(t, fixture.source)
}

func TestCrossDeviceMove_LeavesTheSourceAloneWhenTheCopyFails(t *testing.T) {
	fixture := newCrossDeviceFixture(t, "photo bytes")
	require.NoError(t, os.Remove(fixture.dest))

	err := crossDeviceMove(fixture.source, fixture.dest)

	require.Error(t, err)
	assert.FileExists(t, fixture.source, "the photo must survive a copy that did not complete")
}

func TestCrossDeviceMove_ReturnsErrorWhenTheSourceIsMissing(t *testing.T) {
	fixture := newCrossDeviceFixture(t, "photo bytes")
	require.NoError(t, os.Remove(fixture.source))

	err := crossDeviceMove(fixture.source, fixture.dest)

	require.Error(t, err)
}
