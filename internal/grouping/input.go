package grouping

// Input is everything a Planner needs to decide one run. Gathering it is the
// caller's job, which keeps planning itself free of any filesystem access.
type Input struct {
	// SourceDir is the directory FileNames were listed from.
	SourceDir string
	// DestDir is where date folders live. It is often the same as SourceDir,
	// which sorts a directory in place.
	DestDir string
	// FileNames are the candidate files directly inside SourceDir.
	FileNames []string
	// ExistingFolders are the subdirectory names already in DestDir, so photos
	// can join a folder that is already there rather than starting a new one.
	ExistingFolders []string
}
