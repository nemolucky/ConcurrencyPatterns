package main

import (
	"context"
	"fmt"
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

func Merge(ctx context.Context, left, right <-chan int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)

		for left != nil || right != nil {

			var n int
			var ok bool

			select {
			case n, ok = <-left:
				if !ok {
					left = nil
					continue
				}
			case n, ok = <-right:
				if !ok {
					right = nil
					continue
				}
			case <-ctx.Done():
				return
			}

			select {
			case out <- n:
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

	for n := range Merge(ctx, left, right) {
		fmt.Println(n)
	}
}
