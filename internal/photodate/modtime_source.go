package photodate

import (
	"fmt"
	"os"
	"time"
)

// ModTimeSource reads the file's modification time — the value macOS Finder
// shows in its "Date Modified" column. For files a camera wrote and nothing
// has touched since, this matches the moment the photo was taken, which makes
// it a sound fallback for formats that carry no EXIF metadata.
type ModTimeSource struct{}

// DateTaken returns the modification time of the file at path.
func (ModTimeSource) DateTaken(path string) (time.Time, error) {
	info, err := os.Stat(path)
	if err != nil {
		return time.Time{}, fmt.Errorf("stat %s: %w", path, err)
	}

	return info.ModTime(), nil
}
