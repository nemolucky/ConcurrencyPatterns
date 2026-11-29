package internal

import (
	"context"
	"fmt"

	"github.com/nemolucky/ConcurrencyPatterns/wordCountInFolder/domain"
	"golang.org/x/sync/errgroup"
)

func JobsWorkerPool(ctx context.Context, group *errgroup.Group, num int, jobs <-chan domain.Component) (<-chan *domain.Entry, <-chan error) {
	out := make(chan *domain.Entry)
	done := make(chan error, 1)

	for i := 0; i < num; i++ {

		group.Go(
			func() error {
				for job := range jobs {
					count, err := job.CountWord(ctx)
					if err != nil {
						return fmt.Errorf("failed CountWord: %w", err)
					}

					entry := domain.NewEntry(job.GetPath(), count)

					select {
					case out <- entry:
					case <-ctx.Done():
						return ctx.Err()
					}
				}
				return nil
			})
	}

	go func() {
		err := group.Wait()
		close(out)
		done <- err
	}()

	return out, done
}
