// Package scan lists the files a run should consider.
package scan

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

// Files returns the names of the regular, visible files directly inside dir.
//
// The listing is deliberately shallow. Sorted photos end up in date folders
// underneath dir, so descending into subdirectories would pick them up again on
// every subsequent run.
//
// Hidden files are left out entirely rather than reported as unsortable. On
// exFAT and other volumes without native extended attributes, macOS keeps a
// "._" sidecar next to every single file, and it relocates each one itself when
// the file it belongs to is renamed. They are the operating system's
// bookkeeping, not the user's photos, and listing hundreds of them would bury
// the files that genuinely could not be sorted.
func Files(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read directory %s: %w", dir, err)
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		names = append(names, entry.Name())
	}

	return names, nil
}

// Directories returns the names of the visible subdirectories directly inside
// dir, which is how a run discovers the date folders it already has.
//
// A directory that does not exist yet is not an error, it simply holds nothing:
// a destination is allowed to be created by the run that first sorts into it.
func Directories(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read directory %s: %w", dir, err)
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		names = append(names, entry.Name())
	}

	return names, nil
}
