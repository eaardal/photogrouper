package mover

import (
	"fmt"
	"os"
)

// protection remembers whether a photo was marked immutable, so the flag can be
// lifted for the move and put back afterwards.
//
// Cameras set the FAT read-only attribute on images you protect in-camera, and
// macOS surfaces that as the user-immutable flag once the card is mounted. The
// kernel then refuses to rename the file at all. Lifting the flag and restoring
// it leaves the photo exactly as protected as it was, only in its date folder.
type protection struct {
	wasImmutable bool
}

// liftProtection clears the immutable flag if path carries one, returning what
// needs putting back.
func liftProtection(path string, info os.FileInfo) (protection, error) {
	if !isImmutable(info) {
		return protection{}, nil
	}

	if err := setImmutable(path, false); err != nil {
		return protection{}, fmt.Errorf("unprotect %s: %w", path, err)
	}

	return protection{wasImmutable: true}, nil
}

// restore puts the flag back on path, which is the destination after a
// successful move and the original after a failed one. Either way the photo
// ends up as protected as it started.
func (p protection) restore(path string) error {
	if !p.wasImmutable {
		return nil
	}

	if err := setImmutable(path, true); err != nil {
		return fmt.Errorf("re-protect %s: %w", path, err)
	}

	return nil
}
