package hosted

import (
	"context"
	"fmt"
	"io"
	"sync"
)

// Job is one hosted run waiting for its turn.
type Job struct {
	Repo, Commit, Base string
}

// Queue starts hosted runs in the background. Runs for one repository happen
// one at a time in the order they were enqueued; runs for different
// repositories do not wait for each other. It keeps nothing on disk.
type Queue struct {
	// Run does one run; it is normally Service.Run.
	Run func(ctx context.Context, repo, commit, base string) (string, error)
	// Log receives each run's start, outcome and error.
	Log io.Writer

	mu      sync.Mutex
	pending map[string][]Job
}

// Enqueue schedules a run and returns at once. The context bounds the run.
func (q *Queue) Enqueue(ctx context.Context, job Job) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.pending == nil {
		q.pending = map[string][]Job{}
	}
	waiting, busy := q.pending[job.Repo]
	q.pending[job.Repo] = append(waiting, job)
	if !busy {
		go q.work(ctx, job.Repo)
	}
}

// work drains one repository's jobs in order, then ends.
func (q *Queue) work(ctx context.Context, repo string) {
	for {
		q.mu.Lock()
		waiting := q.pending[repo]
		if len(waiting) == 0 {
			delete(q.pending, repo)
			q.mu.Unlock()
			return
		}
		job := waiting[0]
		q.pending[repo] = waiting[1:]
		q.mu.Unlock()
		q.do(ctx, job)
	}
}

func (q *Queue) do(ctx context.Context, job Job) {
	fmt.Fprintf(q.Log, "mack: %s %s: run started\n", job.Repo, job.Commit)
	result, err := q.Run(ctx, job.Repo, job.Commit, job.Base)
	if err != nil {
		fmt.Fprintf(q.Log, "mack: %s %s: run failed: %v\n", job.Repo, job.Commit, err)
		return
	}
	fmt.Fprintf(q.Log, "mack: %s %s: run succeeded: %s\n", job.Repo, job.Commit, result)
}
