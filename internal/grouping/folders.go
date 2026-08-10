package grouping

import (
	"path/filepath"
	"sort"
	"time"
)

// Folder is the set of moves landing in one date folder.
type Folder struct {
	// Name is the folder name, in yyyy.mm.dd form.
	Name string
	// Date is the day the folder represents, used for ordering.
	Date time.Time
	// Moves are the photos going into it, in plan order.
	Moves []Move
}

// Folders groups the plan's moves by destination folder, oldest day first.
//
// Ordering is by date rather than by name. With yyyy.mm.dd names the two agree,
// but tying the order to the dates keeps it correct on its own terms rather
// than by coincidence of how the folders happen to be spelled.
func (p Plan) Folders() []Folder {
	byName := map[string]*Folder{}
	order := make([]*Folder, 0)

	for _, move := range p.Moves {
		name := filepath.Base(filepath.Dir(move.DestPath))
		folder, seen := byName[name]
		if !seen {
			folder = &Folder{Name: name, Date: startOfDay(move.TakenAt)}
			byName[name] = folder
			order = append(order, folder)
		}
		folder.Moves = append(folder.Moves, move)
	}

	sort.SliceStable(order, func(i, j int) bool { return order[i].Date.Before(order[j].Date) })

	folders := make([]Folder, 0, len(order))
	for _, folder := range order {
		folders = append(folders, *folder)
	}

	return folders
}

func startOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}
