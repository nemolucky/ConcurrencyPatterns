package main

import (
	"context"
	"fmt"
	"time"
)

func load(ctx context.Context) (string, error) {
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()

	select {
	case <-timer.C:
		return "data loaded", nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func main() {

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	result, err := load(ctx)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(result)

}
