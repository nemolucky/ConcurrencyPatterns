package main

import (
	"fmt"
	"sync"
)

const TOTAL = "TOTAL"

func add(m map[string]int, mu *sync.RWMutex, n int) {
	for i := 0; i < n; i++ {
		mu.Lock()
		m[TOTAL]++
		mu.Unlock()
	}
}

func main() {
	m := make(map[string]int)
	var mutex sync.RWMutex

	var wg sync.WaitGroup

	wg.Add(2)
	go func() {
		defer wg.Done()
		add(m, &mutex, 10000)
	}()
	go func() {
		defer wg.Done()
		add(m, &mutex, 10000)
	}()
	wg.Wait()

	fmt.Println(m[TOTAL])
}
