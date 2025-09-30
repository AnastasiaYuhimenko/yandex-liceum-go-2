package main

import (
	"time"
)

func isPrime(n int) bool {
	if n < 2 {
		return false
	}
	if n == 2 {
		return true
	}
	if n%2 == 0 {
		return false
	}

	for i := 3; i*i <= n; i += 2 {
		if n%i == 0 {
			return false
		}
	}
	return true
}

func GeneratePrimeNumbers(stop chan struct{}, prime_nums chan int, N int) {
	timeout := time.AfterFunc(100*time.Millisecond, func() {
		stop <- struct{}{}
		close(stop)
	})

	go func() {
		defer close(prime_nums)
		defer timeout.Stop()

		if N < 2 {
			return
		}

		select {
		case <-stop:
			return
		case prime_nums <- 2:
		}

		for num := 3; num <= N; num += 2 {
			select {
			case <-stop:
				return
			default:
				if isPrime(num) {
					select {
					case <-stop:
						return
					case prime_nums <- num:
					}
				}
			}
		}
	}()
}
func main() {
	stop := make(chan struct{})
	primeNums := make(chan int)
	N := 100000000000 // Большое число для долгой генерации

	go GeneratePrimeNumbers(stop, primeNums, N)

	count := 0
	for range primeNums {
		count++
	}
}
