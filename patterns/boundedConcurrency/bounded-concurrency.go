package main

import (
	"fmt"
	"sync"
)

func SquaresBounded(numbers []int) []int {
	result := make([]int, len(numbers))
	slots := make(chan struct{}, 3)

	var wg sync.WaitGroup

	for i, number := range numbers {

		slots <- struct{}{}

		wg.Add(1)
		go func(i, n int) {
			defer wg.Done()
			defer func() { <-slots }()

			result[i] = n * n
		}(i, number)
	}

	wg.Wait()

	return result
}

func main() {
	fmt.Println(SquaresBounded([]int{1, 2, 3, 4, 5}))
}
