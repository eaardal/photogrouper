// Package progress draws a single-line progress indicator for long operations.
package progress

import (
	"fmt"
	"io"
	"os"
	"strings"
)

const (
	// Width is how many cells the bar is drawn with.
	Width = 30
	// FilledCell and EmptyCell are the two halves of the bar.
	FilledCell = "█"
	EmptyCell  = "░"
)

// Bar is a progress indicator that redraws over itself on one line.
//
// A nil *Bar draws nothing and is safe to call, so a caller with nowhere
// sensible to draw — piped output, a captured buffer — can hold one without a
// special case at every call site.
type Bar struct {
	out       io.Writer
	total     int
	completed int
}

// NewBar returns a Bar that draws to out, or nil when there is no work to show.
func NewBar(out io.Writer, total int) *Bar {
	if total <= 0 {
		return nil
	}

	return &Bar{out: out, total: total}
}

// IsTerminal reports whether w is an interactive terminal, and so whether
// redrawing over the same line will look like anything.
func IsTerminal(w io.Writer) bool {
	file, ok := w.(*os.File)
	if !ok {
		return false
	}

	info, err := file.Stat()

	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// Advance records one more completed item and redraws.
func (b *Bar) Advance() {
	if b == nil {
		return
	}

	if b.completed < b.total {
		b.completed++
	}

	b.draw()
}

// Finish ends the line the bar has been drawing on.
func (b *Bar) Finish() {
	if b == nil {
		return
	}

	// Nothing useful remains to be said if the terminal cannot be written to.
	_, _ = fmt.Fprintln(b.out)
}

func (b *Bar) draw() {
	filled := b.completed * Width / b.total
	bar := strings.Repeat(FilledCell, filled) + strings.Repeat(EmptyCell, Width-filled)

	_, _ = fmt.Fprintf(b.out, "\r  [%s]  %d/%d", bar, b.completed, b.total)
}
