package mover_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/eaardal/photogrouper/internal/grouping"
	"github.com/eaardal/photogrouper/internal/mover"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// recordingMover stands in for the real filesystem mover. It records every move
// it is handed, tracks how many ran at once, and can be told to fail for
// specific destinations.
type recordingMover struct {
	mu          sync.Mutex
	seen        []grouping.Move
	failures    map[string]error
	inFlight    atomic.Int32
	peak        atomic.Int32
	beforeMove  func()
	moveStarted chan struct{}
}

func newRecordingMover() *recordingMover {
	return &recordingMover{failures: map[string]error{}}
}

func (r *recordingMover) Move(m grouping.Move) error {
	current := r.inFlight.Add(1)
	for {
		peak := r.peak.Load()
		if current <= peak || r.peak.CompareAndSwap(peak, current) {
			break
		}
	}
	defer r.inFlight.Add(-1)

	if r.beforeMove != nil {
		r.beforeMove()
	}

	r.mu.Lock()
	r.seen = append(r.seen, m)
	err := r.failures[m.DestPath]
	r.mu.Unlock()

	return err
}

func (r *recordingMover) destinations() []string {
	r.mu.Lock()
	defer r.mu.Unlock()

	paths := make([]string, 0, len(r.seen))
	for _, m := range r.seen {
		paths = append(paths, m.DestPath)
	}
	return paths
}

func movesNamed(count int) []grouping.Move {
	moves := make([]grouping.Move, 0, count)
	for i := range count {
		moves = append(moves, grouping.Move{
			SourcePath: fmt.Sprintf("/photos/IMG_%04d.jpg", i),
			DestPath:   fmt.Sprintf("/photos/2024.03.21/IMG_%04d.jpg", i),
		})
	}
	return moves
}

func TestRun_MovesEveryFile(t *testing.T) {
	spy := newRecordingMover()
	sut := mover.NewRunner(spy, 4)
	moves := movesNamed(50)

	result := sut.Run(context.Background(), moves)

	assert.Equal(t, 50, result.Moved)
	assert.Empty(t, result.Failures)
	assert.Len(t, spy.destinations(), 50)
}

func TestRun_MovesEveryDistinctFileExactlyOnce(t *testing.T) {
	spy := newRecordingMover()
	sut := mover.NewRunner(spy, 8)
	moves := movesNamed(30)

	sut.Run(context.Background(), moves)

	assert.ElementsMatch(t, destinationsOf(moves), spy.destinations())
}

func TestRun_WorksInParallel(t *testing.T) {
	const workers = 4
	spy := newRecordingMover()
	// Hold every worker at the gate until all of them have arrived; if the
	// runner were sequential this would deadlock rather than complete.
	var gate sync.WaitGroup
	gate.Add(workers)
	spy.beforeMove = func() {
		gate.Done()
		gate.Wait()
	}
	sut := mover.NewRunner(spy, workers)

	result := sut.Run(context.Background(), movesNamed(workers))

	assert.Equal(t, workers, result.Moved)
	assert.EqualValues(t, workers, spy.peak.Load())
}

func TestRun_NeverExceedsTheConfiguredWorkerCount(t *testing.T) {
	spy := newRecordingMover()
	sut := mover.NewRunner(spy, 3)

	sut.Run(context.Background(), movesNamed(100))

	assert.LessOrEqual(t, spy.peak.Load(), int32(3))
}

func TestRun_ReportsFailuresWithoutStoppingTheRest(t *testing.T) {
	broken := errors.New("permission denied")
	spy := newRecordingMover()
	spy.failures["/photos/2024.03.21/IMG_0002.jpg"] = broken
	sut := mover.NewRunner(spy, 4)

	result := sut.Run(context.Background(), movesNamed(10))

	assert.Equal(t, 9, result.Moved)
	require.Len(t, result.Failures, 1)
	assert.ErrorIs(t, result.Failures[0].Err, broken)
	assert.Equal(t, "/photos/2024.03.21/IMG_0002.jpg", result.Failures[0].Move.DestPath)
}

func TestRun_ReportsProgressAsEachMoveCompletes(t *testing.T) {
	spy := newRecordingMover()
	var mu sync.Mutex
	var completions []int
	sut := mover.NewRunner(spy, 4, mover.WithProgress(func(completed, total int) {
		mu.Lock()
		defer mu.Unlock()
		assert.Equal(t, 10, total)
		completions = append(completions, completed)
	}))

	sut.Run(context.Background(), movesNamed(10))

	assert.Len(t, completions, 10, "one report per photo")
	assert.ElementsMatch(t, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, completions)
}

func TestRun_ReportsProgressForFailedMovesToo(t *testing.T) {
	spy := newRecordingMover()
	spy.failures["/photos/2024.03.21/IMG_0002.jpg"] = errors.New("permission denied")
	var mu sync.Mutex
	reports := 0
	sut := mover.NewRunner(spy, 2, mover.WithProgress(func(int, int) {
		mu.Lock()
		defer mu.Unlock()
		reports++
	}))

	sut.Run(context.Background(), movesNamed(5))

	assert.Equal(t, 5, reports, "progress tracks work done, not work that succeeded")
}

func TestRun_WorksWithoutAProgressCallback(t *testing.T) {
	spy := newRecordingMover()
	sut := mover.NewRunner(spy, 2)

	result := sut.Run(context.Background(), movesNamed(3))

	assert.Equal(t, 3, result.Moved)
}

func TestRun_HandlesAnEmptyPlan(t *testing.T) {
	spy := newRecordingMover()
	sut := mover.NewRunner(spy, 4)

	result := sut.Run(context.Background(), nil)

	assert.Zero(t, result.Moved)
	assert.Empty(t, result.Failures)
}

func TestRun_StopsHandingOutWorkOnceTheContextIsCancelled(t *testing.T) {
	spy := newRecordingMover()
	ctx, cancel := context.WithCancel(context.Background())
	spy.beforeMove = cancel
	sut := mover.NewRunner(spy, 1)

	result := sut.Run(ctx, movesNamed(500))

	assert.Less(t, result.Moved, 500)
}

func TestNewRunner_FallsBackToASingleWorkerForNonPositiveCounts(t *testing.T) {
	spy := newRecordingMover()
	sut := mover.NewRunner(spy, 0)

	result := sut.Run(context.Background(), movesNamed(5))

	assert.Equal(t, 5, result.Moved)
}

func TestDefaultWorkers_IsAtLeastOne(t *testing.T) {
	assert.GreaterOrEqual(t, mover.DefaultWorkers(), 1)
}

func destinationsOf(moves []grouping.Move) []string {
	paths := make([]string, 0, len(moves))
	for _, m := range moves {
		paths = append(paths, m.DestPath)
	}
	return paths
}
