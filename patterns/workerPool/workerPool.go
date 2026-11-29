package main

import (
	"context"
	"fmt"
	"sync"
)

func Generate(ctx context.Context, n int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)

		for i := 0; i < n; i++ {
			select {
			case out <- i:
			case <-ctx.Done():
				return
			}
		}
	}()

	return out
}

func SquareWorkerPool(ctx context.Context, jobs <-chan int, n int) <-chan int {
	results := make(chan int)

	var wg sync.WaitGroup

	for i := 0; i < n; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for n := range jobs {
				select {
				case results <- n * n:
				case <-ctx.Done():
					return
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	return results
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	numbers := Generate(ctx, 10)

	for n := range SquareWorkerPool(ctx, numbers, 3) {
		fmt.Println(n)
	}
}
