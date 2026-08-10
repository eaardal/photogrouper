// Package grouping decides where each photo belongs before anything is moved.
package grouping

import "time"

// Move is the relocation of one photo into its date folder.
type Move struct {
	// SourcePath is where the photo lives now.
	SourcePath string
	// DestPath is where it should end up, date folder included.
	DestPath string
	// TakenAt is the capture time the destination folder was named after.
	TakenAt time.Time
}

// Skip is a file the run will leave alone, and the reason why.
type Skip struct {
	SourcePath string
	Reason     error
}

// Plan is the complete, already-decided set of actions for one run. Building it
// touches nothing on disk, which is what makes a dry run a faithful preview of
// the real thing.
type Plan struct {
	Moves []Move
	Skips []Skip
}
