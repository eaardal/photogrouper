// Package photodate works out when a photo was taken.
package photodate

import "time"

// Source reports the moment a single photo was captured.
//
// Implementations answer from one piece of evidence each — embedded metadata,
// the filesystem, and so on — and report an error when their evidence is
// missing or unreadable so a Resolver can try the next one.
type Source interface {
	DateTaken(path string) (time.Time, error)
}
