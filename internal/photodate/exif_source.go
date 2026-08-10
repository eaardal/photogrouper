package photodate

import (
	"fmt"
	"os"
	"time"

	"github.com/rwcarlsen/goexif/exif"
)

// ExifSource reads the capture time a camera embedded in the photo itself.
// This is the most trustworthy answer available: it survives copying, editing
// and syncing, all of which can rewrite the file's timestamps.
type ExifSource struct{}

// DateTaken returns the EXIF DateTimeOriginal of the photo at path, falling
// back to the EXIF DateTime tag when the original is absent. It returns an
// error for files that carry no readable EXIF metadata.
func (ExifSource) DateTaken(path string) (time.Time, error) {
	file, err := os.Open(path)
	if err != nil {
		return time.Time{}, fmt.Errorf("open %s: %w", path, err)
	}
	defer func() { _ = file.Close() }() // Read-only handle: nothing to flush, so a close error carries no information.

	metadata, err := exif.Decode(file)
	if err != nil {
		return time.Time{}, fmt.Errorf("decode exif metadata in %s: %w", path, err)
	}

	taken, err := metadata.DateTime()
	if err != nil {
		return time.Time{}, fmt.Errorf("read exif capture time in %s: %w", path, err)
	}

	return taken, nil
}
