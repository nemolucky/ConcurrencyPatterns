package main

import (
	"context"
	"fmt"
)

func Generate(ctx context.Context, b, e int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)

		for i := b; i < e; i++ {
			select {
			case out <- i:
			case <-ctx.Done():
				return
			}
		}
	}()

	return out
}

func run(ctx context.Context, n <-chan int, m <-chan int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)

		for n != nil || m != nil {

			var num int
			var ok bool

			select {
			case num, ok = <-n:
				if !ok {
					n = nil
					continue
				}
				fmt.Printf("n chan: %d\n", num)
			case num, ok = <-m:
				if !ok {
					m = nil
					continue
				}
				fmt.Printf("m chan: %d\n", num)
			case <-ctx.Done():
				return
			}

			select {
			case out <- num * num:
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

	one := Generate(ctx, 1, 10)
	two := Generate(ctx, 11, 20)

	for res := range run(ctx, one, two) {
		fmt.Println(res)
	}

}
