package grouping

import (
	"sort"
	"strings"
	"time"
)

// folderIndex maps a day onto the folder in the destination that already
// represents it.
//
// A folder counts as that day's folder when the first word of its name is a
// date in the canonical layout, whatever follows it. That is what lets a folder
// renamed to "2024.03.21 Bergen trip" keep receiving photos from that day
// instead of a bare "2024.03.21" appearing beside it on the next run.
type folderIndex struct {
	byDate map[string]string
}

// newFolderIndex reads the destination's existing folder names.
//
// Where two folders claim the same day, the first by name wins, so the choice
// does not depend on the order the filesystem happened to list them in.
func newFolderIndex(existing []string) *folderIndex {
	names := append([]string(nil), existing...)
	sort.Strings(names)

	index := &folderIndex{byDate: make(map[string]string, len(names))}
	for _, name := range names {
		key, ok := dateWord(name)
		if !ok {
			continue
		}
		if _, taken := index.byDate[key]; !taken {
			index.byDate[key] = name
		}
	}

	return index
}

// folderFor returns the folder the given day's photos belong in: the existing
// one if there is a match, otherwise a new folder named for the date alone.
func (f *folderIndex) folderFor(taken time.Time) string {
	canonical := taken.Format(DateFolderLayout)
	if existing, ok := f.byDate[canonical]; ok {
		return existing
	}

	return canonical
}

// dateWord returns the leading word of a folder name when that word is a date
// in the canonical layout.
//
// The match is deliberately strict: the parsed date has to render back to
// exactly the same text, so "2024.3.7" and "2024.13.45" are not dates, and the
// word has to end at a space, so "2024.03.21.raw" is not one either.
func dateWord(folderName string) (string, bool) {
	word, _, _ := strings.Cut(folderName, " ")

	parsed, err := time.Parse(DateFolderLayout, word)
	if err != nil || parsed.Format(DateFolderLayout) != word {
		return "", false
	}

	return word, true
}
