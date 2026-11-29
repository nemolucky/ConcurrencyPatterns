package main

import (
	"fmt"
	"sync"
)

func sendTask(in chan<- struct{}, n int) {
	for i := 0; i < n; i++ {
		in <- struct{}{}
	}
}

func main() {

	const total = "TOTAL"
	count := make(map[string]int)

	in := make(chan struct{})

	var wg sync.WaitGroup

	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sendTask(in, 500)
		}()
	}

	go func() {
		wg.Wait()
		close(in)
	}()

	for range in {
		count[total]++
	}

	fmt.Println(count[total])

}
