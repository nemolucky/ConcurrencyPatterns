package main

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"golang.org/x/sync/errgroup"
)

func resOrErr(ctx context.Context, in chan<- string) error {

	n := rand.Intn(5)
	timer := time.NewTimer(time.Duration(n))

	var err error

	select {
	case <-timer.C:
		if n < 4 {
			in <- "result"
			fmt.Println("selected result")
		} else {
			err = fmt.Errorf("error")
		}
	case <-ctx.Done():
		return ctx.Err()
	}

	return err
}

func groupErr(ctx context.Context) (<-chan string, error) {
	const tasks = 7
	results := make(chan string, tasks)
	defer close(results)

	group, ctx := errgroup.WithContext(ctx)
	for i := 0; i < tasks; i++ {
		group.Go(func() error {
			return resOrErr(ctx, results)
		})
	}

	return results, group.Wait()
}

func main() {
	ctx := context.WithoutCancel(context.Background())
	res, err := groupErr(ctx)
	if err != nil {
		fmt.Println(err)
		return
	}
	for n := range res {
		fmt.Println(n)
	}
}
