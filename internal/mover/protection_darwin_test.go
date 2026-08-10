//go:build darwin

package mover_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

// protect marks path immutable, the way macOS represents a photo protected in
// camera once it is sitting on a FAT or exFAT card. The flag is cleared again
// during cleanup, otherwise the temporary directory cannot be removed.
func protect(t *testing.T, path string) {
	t.Helper()
	require.NoError(t, unix.Chflags(path, unix.UF_IMMUTABLE))
	unprotectAfter(t, path)
}

func isProtected(t *testing.T, path string) bool {
	t.Helper()
	var stat unix.Stat_t
	require.NoError(t, unix.Lstat(path, &stat))
	return stat.Flags&unix.UF_IMMUTABLE != 0
}

func TestMove_MovesAPhotoThatIsMarkedImmutable(t *testing.T) {
	fixture := newMoverFixture(t)
	protect(t, fixture.source)
	unprotectAfter(t, fixture.dest)

	err := fixture.sut.Move(fixture.move())

	require.NoError(t, err)
	assert.FileExists(t, fixture.dest)
	assert.NoFileExists(t, fixture.source)
}

func TestMove_LeavesTheImmutableFlagInPlaceAfterMoving(t *testing.T) {
	fixture := newMoverFixture(t)
	protect(t, fixture.source)
	unprotectAfter(t, fixture.dest)

	err := fixture.sut.Move(fixture.move())

	require.NoError(t, err)
	assert.True(t, isProtected(t, fixture.dest), "a protected photo must arrive still protected")
}

func TestMove_StillPreservesTheModificationTimeOfAProtectedPhoto(t *testing.T) {
	fixture := newMoverFixture(t)
	protect(t, fixture.source)
	unprotectAfter(t, fixture.dest)

	err := fixture.sut.Move(fixture.move())

	require.NoError(t, err)
	assert.True(t, fixture.modified.Equal(fixture.modTimeOf(fixture.dest)),
		"expected Date Modified %s, got %s", fixture.modified, fixture.modTimeOf(fixture.dest))
}

func TestMove_LeavesAProtectedPhotoProtectedWhenTheMoveIsRefused(t *testing.T) {
	fixture := newMoverFixture(t)
	require.NoError(t, os.WriteFile(fixture.dest, []byte("someone else's photo"), 0o600))
	protect(t, fixture.source)

	err := fixture.sut.Move(fixture.move())

	require.Error(t, err)
	assert.True(t, isProtected(t, fixture.source), "a refused move must not leave the photo unprotected")
}

func TestMove_DoesNotProtectAPhotoThatWasNotProtected(t *testing.T) {
	fixture := newMoverFixture(t)

	err := fixture.sut.Move(fixture.move())

	require.NoError(t, err)
	assert.False(t, isProtected(t, fixture.dest))
}

// unprotectAfter clears the flag from a path that does not exist yet, so the
// temporary directory can still be torn down once the photo has moved there.
func unprotectAfter(t *testing.T, path string) {
	t.Helper()
	t.Cleanup(func() {
		if _, err := os.Lstat(path); err == nil {
			_ = unix.Chflags(path, 0)
		}
	})
}
