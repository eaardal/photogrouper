package mover

import (
	"fmt"
	"io"
	"os"
)

// crossDeviceMove copies source onto the already-claimed dest and then removes
// source.
//
// It is the fallback for a destination on a different filesystem, where rename
// cannot work at all. That is the ordinary case once --dest is in play: a
// camera card and a photo library are rarely the same volume.
func crossDeviceMove(source, dest string) error {
	if err := copyContents(source, dest); err != nil {
		return err
	}

	if err := os.Remove(source); err != nil {
		return fmt.Errorf("remove %s after copying it to %s: %w", source, dest, err)
	}

	return nil
}

// copyContents writes source over the destination placeholder, which already
// exists and has already been claimed exclusively.
func copyContents(source, dest string) error {
	in, err := os.Open(source)
	if err != nil {
		return fmt.Errorf("open %s: %w", source, err)
	}
	defer func() { _ = in.Close() }() // Read-only handle: a close error says nothing useful.

	info, err := in.Stat()
	if err != nil {
		return fmt.Errorf("stat %s: %w", source, err)
	}

	if err := writeInto(dest, in); err != nil {
		return err
	}

	// O_TRUNC on an existing file ignores the mode argument, so the source's
	// permissions have to be applied separately.
	if err := os.Chmod(dest, info.Mode().Perm()); err != nil {
		return fmt.Errorf("set permissions on %s: %w", dest, err)
	}

	return nil
}

// writeInto streams content into the file at dest, which must already exist.
func writeInto(dest string, content io.Reader) error {
	out, err := os.OpenFile(dest, os.O_WRONLY|os.O_TRUNC, placeholderPermissions)
	if err != nil {
		return fmt.Errorf("open %s for writing: %w", dest, err)
	}

	if _, err := io.Copy(out, content); err != nil {
		_ = out.Close()
		return fmt.Errorf("write %s: %w", dest, err)
	}

	// A write error can surface only at close, and the source is about to be
	// deleted on the strength of this copy, so it must not be swallowed.
	if err := out.Close(); err != nil {
		return fmt.Errorf("finish writing %s: %w", dest, err)
	}

	return nil
}
