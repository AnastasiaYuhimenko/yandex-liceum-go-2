package main

func Process(nums []int) chan int {
	ch := make(chan int, 10)

	for i := 0; i < len(nums); i++ {
		ch <- i
	}

	close(ch)
	return ch
}
