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

func Square(ctx context.Context, in <-chan int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)

		for n := range in {
			select {
			case out <- n * n:
			case <-ctx.Done():
				return
			}
		}
	}()

	return out
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	numbers := Generate(ctx, 10)

	left := Square(ctx, numbers)
	right := Square(ctx, numbers)

	var wg sync.WaitGroup
	for id, results := range []<-chan int{left, right} {
		wg.Add(1)

		go func(id int, results <-chan int) {
			defer wg.Done()
			for n := range results {
				fmt.Printf("worker %d: %d\n", id+1, n)
			}
		}(id, results)
	}

	wg.Wait()
}
