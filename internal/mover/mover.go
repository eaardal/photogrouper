// Package mover carries out a plan against the filesystem.
package mover

import (
	"errors"
	"fmt"
	"os"
	"syscall"
	"time"

	"github.com/eaardal/photogrouper/internal/grouping"
)

// placeholderPermissions applies only to the momentary placeholder file. The
// photo that replaces it keeps its own permissions.
const placeholderPermissions = 0o644

// FileMover relocates one photo, keeping the timestamp Finder shows in its
// "Date Modified" column intact.
type FileMover struct{}

// Move relocates the photo described by m.
//
// The modification time is read before the move and written back after. A
// rename does not disturb it, so this is belt and braces: it guarantees the
// timestamp survives whatever the underlying filesystem does.
//
// A photo protected in-camera arrives marked immutable, which the kernel will
// not let anything rename, so the flag comes off for the move and goes back on
// afterwards — onto the destination if the move worked, back onto the original
// if it did not.
func (FileMover) Move(m grouping.Move) error {
	info, err := os.Stat(m.SourcePath)
	if err != nil {
		return fmt.Errorf("stat %s: %w", m.SourcePath, err)
	}

	guard, err := liftProtection(m.SourcePath, info)
	if err != nil {
		return err
	}

	if err := relocate(m.SourcePath, m.DestPath); err != nil {
		return errors.Join(err, guard.restore(m.SourcePath))
	}

	// Restoring the timestamp has to happen before the flag goes back on: an
	// immutable file will not accept a new modification time either.
	return errors.Join(restoreModTime(m.DestPath, info.ModTime()), guard.restore(m.DestPath))
}

// restoreModTime writes the photo's original modification time back onto it.
func restoreModTime(path string, modified time.Time) error {
	// A zero access time tells Chtimes to leave that timestamp alone.
	if err := os.Chtimes(path, time.Time{}, modified); err != nil {
		return fmt.Errorf("restore modification time on %s: %w", path, err)
	}

	return nil
}

// relocate moves source onto dest without ever destroying a file already there.
//
// The destination name is claimed first with an exclusive create, which fails
// outright if anything already occupies it; renaming over our own placeholder
// is then safe. A plain rename would silently overwrite, and hard-linking then
// unlinking — which also refuses to clobber — is not an option, because exFAT
// and FAT32 support no hard links at all and that is what most camera cards and
// portable drives are formatted as.
//
// If the process is killed between the two steps an empty placeholder is left
// behind. That is visible and harmless, unlike a destroyed photo.
func relocate(source, dest string) error {
	placeholder, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, placeholderPermissions)
	if err != nil {
		return fmt.Errorf("claim %s: %w", dest, err)
	}

	if err := placeholder.Close(); err != nil {
		return fmt.Errorf("close %s: %w", dest, err)
	}

	err = os.Rename(source, dest)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, syscall.EXDEV):
		// Source and destination are on different filesystems, so the photo has
		// to be copied across rather than relinked.
		if err := crossDeviceMove(source, dest); err != nil {
			return withPlaceholderRemoved(dest, err)
		}

		return nil
	default:
		return fmt.Errorf("move %s to %s: %w", source, dest, withPlaceholderRemoved(dest, err))
	}
}

// withPlaceholderRemoved clears the reserved name after a failed move, so a
// later run does not mistake the empty placeholder for a real photo and shuffle
// this one aside to make room for it.
func withPlaceholderRemoved(dest string, cause error) error {
	if err := os.Remove(dest); err != nil {
		return fmt.Errorf("%w (the empty placeholder at %s could not be removed either: %w)", cause, dest, err)
	}

	return cause
}
