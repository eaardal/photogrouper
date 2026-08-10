package grouping

import (
	"fmt"
	"path/filepath"
	"strings"
)

// maxNameAttempts bounds the search for a free file name. Reaching it means
// something is badly wrong with the destination folder, and looping forever
// would be worse than reporting it.
const maxNameAttempts = 1000

// ExistsFunc reports whether something already occupies path.
type ExistsFunc func(path string) bool

// nameAllocator hands out destination paths that collide with nothing: neither
// a file already on disk, nor a path an earlier move in the same plan claimed.
// Resolving this while planning is what lets the movers run in parallel without
// coordinating with each other.
type nameAllocator struct {
	exists  ExistsFunc
	claimed map[string]struct{}
}

func newNameAllocator(exists ExistsFunc) *nameAllocator {
	return &nameAllocator{exists: exists, claimed: map[string]struct{}{}}
}

// allocate reserves and returns a free path for name inside dir, appending
// "-1", "-2" and so on before the extension until it finds one.
func (a *nameAllocator) allocate(dir, name string) (string, error) {
	extension := filepath.Ext(name)
	stem := strings.TrimSuffix(name, extension)

	for attempt := range maxNameAttempts {
		candidate := name
		if attempt > 0 {
			candidate = fmt.Sprintf("%s-%d%s", stem, attempt, extension)
		}

		path := filepath.Join(dir, candidate)
		if a.isFree(path) {
			a.claimed[path] = struct{}{}
			return path, nil
		}
	}

	return "", fmt.Errorf("no free name for %s in %s after %d attempts", name, dir, maxNameAttempts)
}

func (a *nameAllocator) isFree(path string) bool {
	if _, taken := a.claimed[path]; taken {
		return false
	}

	return !a.exists(path)
}
