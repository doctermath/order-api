package main

import (
	"fmt"
	"time"
)

func worker(id int) {
	fmt.Println("worker", id, "starting")
	time.Sleep(500 * time.Millisecond)
	fmt.Println("worker", id, "done")
}

func main() {
	for i := 1; i <= 10; i++ {
		go worker(i)
	}

	time.Sleep(1 * time.Second)
	fmt.Println("main done")
}
