package photodate

import (
	"errors"
	"fmt"
	"time"
)

// errNoSources reports a Resolver that was built without anything to ask.
var errNoSources = errors.New("no date sources configured")

// Resolver asks each of its sources in turn and takes the first usable answer.
// Ordering encodes preference: put the most trustworthy evidence first.
type Resolver struct {
	sources []Source
}

// NewResolver returns a Resolver that consults sources in the order given.
func NewResolver(sources ...Source) *Resolver {
	return &Resolver{sources: sources}
}

// NewDefaultResolver returns the Resolver the CLI uses: the camera's own EXIF
// capture time where it exists, and the file's modification time otherwise.
func NewDefaultResolver() *Resolver {
	return NewResolver(ExifSource{}, ModTimeSource{})
}

// Resolve returns the capture time of the photo at path.
//
// A source that reports no error but a zero time is treated as having failed;
// a zero time would otherwise sort the photo into a folder dated in year 1.
// When every source fails, the returned error wraps all of their reasons.
func (r *Resolver) Resolve(path string) (time.Time, error) {
	if len(r.sources) == 0 {
		return time.Time{}, errNoSources
	}

	failures := make([]error, 0, len(r.sources))
	for _, source := range r.sources {
		taken, err := source.DateTaken(path)
		switch {
		case err != nil:
			failures = append(failures, err)
		case taken.IsZero():
			failures = append(failures, fmt.Errorf("%T reported no date for %s", source, path))
		default:
			return taken, nil
		}
	}

	return time.Time{}, errors.Join(failures...)
}
