package mover

import (
	"context"
	"runtime"
	"sync"

	"github.com/eaardal/photogrouper/internal/grouping"
)

// workersPerCPU oversubscribes the CPU count deliberately. Moving a file is a
// short filesystem metadata operation rather than computation, so workers spend
// most of their time waiting on the kernel and more of them than cores keeps
// the queue full.
const workersPerCPU = 4

// SingleMover moves one photo.
type SingleMover interface {
	Move(m grouping.Move) error
}

// Failure is one move that did not happen, and why.
type Failure struct {
	Move grouping.Move
	Err  error
}

// Result summarises what a run actually did.
type Result struct {
	Moved    int
	Failures []Failure
}

// ProgressFunc is told how many of the total moves have been attempted. It is
// called once per photo, from whichever worker finished it, and never
// concurrently with itself.
type ProgressFunc func(completed, total int)

// Runner executes the moves in a plan concurrently.
type Runner struct {
	mover      SingleMover
	workers    int
	onProgress ProgressFunc
}

// RunnerOption configures a Runner.
type RunnerOption func(*Runner)

// WithProgress reports each completed move as it happens, so a long run can
// show that it is still making headway.
func WithProgress(fn ProgressFunc) RunnerOption {
	return func(r *Runner) { r.onProgress = fn }
}

// DefaultWorkers returns the parallelism the CLI uses when nothing overrides it.
func DefaultWorkers() int {
	return runtime.NumCPU() * workersPerCPU
}

// NewRunner returns a Runner that moves up to workers photos at a time. A
// non-positive count is treated as one.
func NewRunner(m SingleMover, workers int, opts ...RunnerOption) *Runner {
	if workers < 1 {
		workers = 1
	}

	runner := &Runner{mover: m, workers: workers}
	for _, apply := range opts {
		apply(runner)
	}

	return runner
}

// Run moves every photo in moves, continuing past individual failures so one
// bad file cannot strand the rest. It returns once every worker has stopped.
//
// Cancelling ctx stops new work being handed out; moves already in flight are
// left to finish, because abandoning a file midway is worse than moving it.
func (r *Runner) Run(ctx context.Context, moves []grouping.Move) Result {
	jobs := make(chan grouping.Move)
	result := Result{}
	var mu sync.Mutex
	var workers sync.WaitGroup

	for range r.workers {
		workers.Go(func() { r.work(jobs, &mu, &result, len(moves)) })
	}

	feed(ctx, jobs, moves)
	workers.Wait()

	return result
}

// work drains the job channel until it closes, recording each outcome.
//
// Progress is reported under the same lock that guards the result, so the
// callback sees a strictly increasing count and never runs concurrently with
// itself — which is what lets it draw to a terminal safely.
func (r *Runner) work(jobs <-chan grouping.Move, mu *sync.Mutex, result *Result, total int) {
	for move := range jobs {
		err := r.mover.Move(move)

		mu.Lock()
		if err != nil {
			result.Failures = append(result.Failures, Failure{Move: move, Err: err})
		} else {
			result.Moved++
		}
		if r.onProgress != nil {
			r.onProgress(result.Moved+len(result.Failures), total)
		}
		mu.Unlock()
	}
}

// feed hands moves to the workers and always closes the channel, so the workers
// finish whether the plan ran out or the context was cancelled.
func feed(ctx context.Context, jobs chan<- grouping.Move, moves []grouping.Move) {
	defer close(jobs)

	for _, move := range moves {
		select {
		case jobs <- move:
		case <-ctx.Done():
			return
		}
	}
}
