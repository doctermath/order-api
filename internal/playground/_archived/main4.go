package main

import "fmt"

func main() {
	ch := make(chan int)

	go func() {
		ch <- 42 // send
	}()

	value := <-ch // receive
	fmt.Println("got:", value)
}
