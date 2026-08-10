package app

import (
	"fmt"
	"io"
	"path/filepath"

	"github.com/eaardal/photogrouper/internal/grouping"
	"github.com/eaardal/photogrouper/internal/mover"
	"github.com/eaardal/photogrouper/internal/progress"
)

// reporter renders what a run is about to do, and what it did.
//
// Everything here is a result the user asked for, so it goes to the command's
// own writer — normally stdout. Unexpected failures that abort the run are the
// logger's business instead.
type reporter struct {
	out io.Writer
}

func newReporter(out io.Writer) *reporter {
	return &reporter{out: out}
}

func (r *reporter) line(format string, args ...any) {
	// A CLI that cannot write its own report has nothing useful left to say,
	// and the exit status still carries the outcome.
	_, _ = fmt.Fprintf(r.out, format+"\n", args...)
}

// plan describes the work ahead. When detailed is set, every photo is listed
// individually rather than just counted, which is what makes a dry run useful.
func (r *reporter) plan(dirs directorySet, p grouping.Plan, detailed bool) {
	r.line("Scanned %s: %s, %s.", dirs.source, count(len(p.Moves), "photo"), count(len(p.Skips), "other file"))

	if !dirs.sortsInPlace() {
		r.line("Sorting into %s.", dirs.dest)
	}

	for _, folder := range p.Folders() {
		r.line("")
		r.line("  %s  (%s)", folder.Name, count(len(folder.Moves), "photo"))
		if !detailed {
			continue
		}
		for _, move := range folder.Moves {
			r.line("      %s", filepath.Base(move.SourcePath))
		}
	}

	r.skips(p.Skips)
}

func (r *reporter) skips(skips []grouping.Skip) {
	if len(skips) == 0 {
		return
	}

	r.line("")
	r.line("  Left in place:")
	for _, skip := range skips {
		r.line("      %s — %s", filepath.Base(skip.SourcePath), skip.Reason)
	}
}

// startProgress opens a progress bar for the moving phase, so a large batch
// visibly makes headway instead of looking hung.
//
// It returns nil — which the Bar handles — when the report is not going to a
// terminal, because a line that redraws over itself only makes sense there and
// would otherwise fill a captured or redirected log with control characters.
func (r *reporter) startProgress(total int) *progress.Bar {
	if !progress.IsTerminal(r.out) {
		return nil
	}

	r.line("")

	return progress.NewBar(r.out, total)
}

// dryRun closes off a preview without having touched anything.
func (r *reporter) dryRun() {
	r.line("")
	r.line("Dry run: nothing was moved. Re-run without --dry-run to apply.")
}

// result closes off a real run.
func (r *reporter) result(res mover.Result) {
	r.line("")
	r.line("Moved %s.", count(res.Moved, "photo"))

	if len(res.Failures) == 0 {
		return
	}

	r.line("")
	r.line("  Failed to move %s:", count(len(res.Failures), "photo"))
	for _, failure := range res.Failures {
		r.line("      %s — %s", filepath.Base(failure.Move.SourcePath), failure.Err)
	}
}

// count renders "1 photo" and "3 photos" without leaving a stray plural.
func count(n int, noun string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, noun)
	}

	return fmt.Sprintf("%d %ss", n, noun)
}
