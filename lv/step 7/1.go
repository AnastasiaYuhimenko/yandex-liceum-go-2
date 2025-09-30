package main

import (
	"errors"
	"time"
)

func TimeoutFibonacci(n int, timeout time.Duration) (int, error) {
	done := make(chan struct{})
	var result int

	go func() {
		defer close(done)

		if n == 1 {
			result = 0
			return
		}
		if n == 2 {
			result = 1
			return
		}

		prev1, prev2 := 0, 1
		for i := 3; i <= n; i++ {
			current := prev1 + prev2
			prev1, prev2 = prev2, current
		}
		result = prev2
	}()

	select {
	case <-done:
		return result, nil
	case <-time.After(timeout):
		return 0, errors.New("timeout")
	}
}
