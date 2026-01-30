package main

import (
	"fmt"
	"time"
)

func squareWorker(id int, jobs <-chan int, results chan<- int) {
	for n := range jobs {
		fmt.Println("worker", id, "processing", n)
		time.Sleep(200 * time.Millisecond) // simulate work
		results <- n * n
	}
}

func main() {
	jobs := make(chan int, 5)
	results := make(chan int, 5)

	// start 3 workers
	for w := 1; w <= 3; w++ {
		go squareWorker(w, jobs, results)
	}

	// send 5 jobs then close the jobs channel
	for j := 1; j <= 5; j++ {
		jobs <- j
	}
	close(jobs)

	// collect 5 results
	for a := 1; a <= 5; a++ {
		res := <-results
		fmt.Println("result:", res)
	}
}
