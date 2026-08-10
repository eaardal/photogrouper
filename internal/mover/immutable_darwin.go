//go:build darwin

package mover

import (
	"fmt"
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

// isImmutable reports whether info describes a file carrying the BSD
// user-immutable flag. Finder calls this "Locked" in its Get Info panel.
func isImmutable(info os.FileInfo) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)

	return ok && stat.Flags&unix.UF_IMMUTABLE != 0
}

// setImmutable adds or removes the user-immutable flag on path, leaving every
// other BSD file flag as it found them.
func setImmutable(path string, immutable bool) error {
	var stat unix.Stat_t
	if err := unix.Lstat(path, &stat); err != nil {
		return fmt.Errorf("read file flags of %s: %w", path, err)
	}

	flags := stat.Flags
	if immutable {
		flags |= unix.UF_IMMUTABLE
	} else {
		flags &^= unix.UF_IMMUTABLE
	}

	if err := unix.Chflags(path, int(flags)); err != nil {
		return fmt.Errorf("set file flags of %s: %w", path, err)
	}

	return nil
}
