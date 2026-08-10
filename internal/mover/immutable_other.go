//go:build !darwin

package mover

import "os"

// Only the BSD family has per-file immutable flags of the kind macOS maps the
// FAT read-only attribute onto, so elsewhere there is nothing to lift.

func isImmutable(os.FileInfo) bool { return false }

func setImmutable(string, bool) error { return nil }
