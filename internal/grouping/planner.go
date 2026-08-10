package grouping

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/eaardal/photogrouper/internal/media"
)

// DateFolderLayout renders a capture time as yyyy.mm.dd, the folder naming this
// tool sorts into. Year first and every field zero-padded means the names sort
// into date order on their own, so Finder, ls and anything else ordering by
// name agrees with the calendar.
const DateFolderLayout = "2006.01.02"

// ErrNotAPhoto marks a file skipped because it is not an image.
var ErrNotAPhoto = errors.New("not a photo file")

// DateResolver reports when a photo was taken.
type DateResolver interface {
	Resolve(path string) (time.Time, error)
}

// Planner turns a directory listing into a Plan.
type Planner struct {
	dates  DateResolver
	exists ExistsFunc
}

// NewPlanner returns a Planner that dates photos with dates and treats paths
// as occupied according to exists.
func NewPlanner(dates DateResolver, exists ExistsFunc) *Planner {
	return &Planner{dates: dates, exists: exists}
}

// FileExists is the ExistsFunc for a real filesystem. It uses Lstat so that a
// dangling symlink still counts as occupying its path.
func FileExists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// Build decides what to do with each file in the input. Files it cannot place
// are recorded as skips rather than failing the run, so one unreadable photo
// cannot hold up the rest.
func (p *Planner) Build(in Input) Plan {
	allocator := newNameAllocator(p.exists)
	folders := newFolderIndex(in.ExistingFolders)
	plan := Plan{}

	for _, name := range in.FileNames {
		move, err := p.planMove(in, name, allocator, folders)
		if err != nil {
			plan.Skips = append(plan.Skips, Skip{SourcePath: filepath.Join(in.SourceDir, name), Reason: err})
			continue
		}
		plan.Moves = append(plan.Moves, move)
	}

	return plan
}

// planMove works out the single move for one file, or returns the reason the
// file has to be skipped.
func (p *Planner) planMove(in Input, name string, allocator *nameAllocator, folders *folderIndex) (Move, error) {
	if !media.IsPhoto(name) {
		return Move{}, ErrNotAPhoto
	}

	source := filepath.Join(in.SourceDir, name)

	taken, err := p.dates.Resolve(source)
	if err != nil {
		return Move{}, fmt.Errorf("could not determine when the photo was taken: %w", err)
	}

	destination, err := allocator.allocate(filepath.Join(in.DestDir, folders.folderFor(taken)), name)
	if err != nil {
		return Move{}, err
	}

	return Move{SourcePath: source, DestPath: destination, TakenAt: taken}, nil
}
