package mover

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/eaardal/photogrouper/internal/grouping"
)

// dateFolderPermissions matches what the Finder gives a folder you create.
const dateFolderPermissions = 0o755

// PrepareDirectories creates every date folder the moves refer to.
//
// This runs to completion before any file is moved. Creating folders up front
// keeps the parallel phase to pure per-file work, so the workers never race to
// create the same folder or repeat the same syscall dozens of times.
func PrepareDirectories(moves []grouping.Move) error {
	created := make(map[string]struct{}, len(moves))

	for _, move := range moves {
		folder := filepath.Dir(move.DestPath)
		if _, done := created[folder]; done {
			continue
		}

		if err := os.MkdirAll(folder, dateFolderPermissions); err != nil {
			return fmt.Errorf("create folder %s: %w", folder, err)
		}
		created[folder] = struct{}{}
	}

	return nil
}
