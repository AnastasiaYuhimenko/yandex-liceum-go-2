package main

func Receive(ch chan int) int {
	vla := <-ch
	return vla
}
