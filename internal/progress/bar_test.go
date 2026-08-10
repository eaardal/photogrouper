package progress_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/eaardal/photogrouper/internal/progress"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewBar_ReturnsNothingToDrawForAnEmptyTotal(t *testing.T) {
	assert.Nil(t, progress.NewBar(&bytes.Buffer{}, 0))
}

func TestBar_ShowsHowManyOfTheTotalAreDone(t *testing.T) {
	out := &bytes.Buffer{}
	sut := progress.NewBar(out, 10)
	require.NotNil(t, sut)

	sut.Advance()
	sut.Advance()
	sut.Advance()

	assert.Contains(t, out.String(), "3/10")
}

func TestBar_RedrawsOverItselfRatherThanScrolling(t *testing.T) {
	out := &bytes.Buffer{}
	sut := progress.NewBar(out, 4)

	sut.Advance()
	sut.Advance()

	assert.Equal(t, 2, strings.Count(out.String(), "\r"), "each redraw returns to the start of the line")
	assert.NotContains(t, out.String(), "\n", "the bar stays on one line until it finishes")
}

func TestBar_FillsInProportionToProgress(t *testing.T) {
	out := &bytes.Buffer{}
	sut := progress.NewBar(out, 2)

	sut.Advance()

	rendered := lastFrame(out.String())
	filled := strings.Count(rendered, progress.FilledCell)
	empty := strings.Count(rendered, progress.EmptyCell)
	assert.Equal(t, filled, empty, "half done should draw a half-filled bar")
}

func TestBar_IsCompletelyFullOnTheFinalAdvance(t *testing.T) {
	out := &bytes.Buffer{}
	sut := progress.NewBar(out, 3)

	sut.Advance()
	sut.Advance()
	sut.Advance()

	rendered := lastFrame(out.String())
	assert.NotContains(t, rendered, progress.EmptyCell)
	assert.Contains(t, rendered, "3/3")
}

func TestBar_DoesNotOverfillWhenAdvancedPastTheTotal(t *testing.T) {
	out := &bytes.Buffer{}
	sut := progress.NewBar(out, 2)

	sut.Advance()
	sut.Advance()
	sut.Advance()

	rendered := lastFrame(out.String())
	assert.Contains(t, rendered, "2/2")
	assert.Equal(t, progress.Width, strings.Count(rendered, progress.FilledCell))
}

func TestBar_FinishEndsTheLine(t *testing.T) {
	out := &bytes.Buffer{}
	sut := progress.NewBar(out, 2)

	sut.Advance()
	sut.Finish()

	assert.True(t, strings.HasSuffix(out.String(), "\n"))
}

func TestBar_NilBarDrawsNothingAndDoesNotPanic(t *testing.T) {
	var sut *progress.Bar

	assert.NotPanics(t, func() {
		sut.Advance()
		sut.Finish()
	})
}

func TestIsTerminal_IsFalseForAPlainWriter(t *testing.T) {
	assert.False(t, progress.IsTerminal(&bytes.Buffer{}))
}

// lastFrame returns the most recently drawn bar, since each redraw is appended
// to the buffer rather than overwriting it.
func lastFrame(rendered string) string {
	frames := strings.Split(rendered, "\r")
	return frames[len(frames)-1]
}
