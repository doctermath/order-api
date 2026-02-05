package main

import (
	"fmt"
	"time"
)

func addWorker(jobs <-chan int, res chan<- int) {
	for n := range jobs {
		time.Sleep(200 * time.Millisecond)
		fmt.Println("Hewloo wtf is going on")
		fmt.Println(n)
		res <- n + n
	}
}

func main() {
	data := make(chan int, 5)
	res := make(chan int, 5)

	go addWorker(data, res)

	data <- 1

	time.Sleep(2 * time.Second)
	close(data)

	moz := <-res
	moq := <-res
	fmt.Println(moz)
	fmt.Println(moq)
}
