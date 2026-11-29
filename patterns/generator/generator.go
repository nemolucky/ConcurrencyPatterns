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

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for value := range Generate(ctx, 10) {
		fmt.Println(value)
		if value == 2 {
			cancel()
			break
		}
	}
}
