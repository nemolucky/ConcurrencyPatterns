package internal

import (
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"testing"
	"time"

	"github.com/nemolucky/ConcurrencyPatterns/wordCountInFolder/domain"
	"golang.org/x/sync/errgroup"
)

func TestPipelineReportsWalkError(t *testing.T) {
	deadline, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	group, ctx := errgroup.WithContext(deadline)
	jobs := Generate(ctx, group, filepath.Join(t.TempDir(), "missing"))
	results, done := JobsWorkerPool(ctx, group, 2, jobs)

	assertEmptyResults(t, deadline, results)
	select {
	case err := <-done:
		if !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("pipeline error = %v, want fs.ErrNotExist", err)
		}
	case <-deadline.Done():
		t.Fatalf("pipeline did not report the walk error: %v", deadline.Err())
	}
}

func TestPipelineCancelsRunningWorker(t *testing.T) {
	deadline, stop := context.WithTimeout(t.Context(), 5*time.Second)
	defer stop()
	parent, cancel := context.WithCancel(deadline)
	defer cancel()

	group, ctx := errgroup.WithContext(parent)
	job := &blockingJob{started: make(chan struct{})}
	jobs := make(chan domain.Component, 1)
	jobs <- job
	close(jobs)
	results, done := JobsWorkerPool(ctx, group, 1, jobs)

	select {
	case <-job.started:
		cancel()
	case <-deadline.Done():
		t.Fatal("worker did not start")
	}

	assertEmptyResults(t, deadline, results)
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("pipeline error = %v, want context.Canceled", err)
		}
	case <-deadline.Done():
		t.Fatal("worker did not report cancellation")
	}
}

func assertEmptyResults(t *testing.T, deadline context.Context, results <-chan *domain.Entry) {
	t.Helper()
	select {
	case entry, ok := <-results:
		if ok {
			t.Fatalf("unexpected result: %#v", entry)
		}
	case <-deadline.Done():
		t.Fatal("results channel did not close")
	}
}

type blockingJob struct {
	started chan struct{}
}

func (*blockingJob) GetPath() string { return "blocking.txt" }

func (*blockingJob) IsFolder() bool { return false }

func (job *blockingJob) CountWord(ctx context.Context) (int, error) {
	close(job.started)
	<-ctx.Done()
	return 0, ctx.Err()
}
