package main

import (
	"fmt"
	"sync"
)

// Result keeps an input number together with the value calculated by a worker.
type Result struct {
	Number int
	Square int
}

// worker reads jobs until the jobs channel is closed, then reports its results.
func worker(id int, jobs <-chan int, results chan<- Result, workers *sync.WaitGroup) {
	// Done tells the WaitGroup that this worker has finished when it returns.
	defer workers.Done()

	// Range receives jobs until the producer closes the channel.
	for number := range jobs {
		fmt.Printf("Worker %d is processing %d\n", id, number)

		// Sending the result lets main collect work from every worker.
		results <- Result{Number: number, Square: number * number}
	}
}

func main() {
	// These are the jobs the program will process in parallel.
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8}

	// jobs carries work to the workers; results carries completed work back.
	jobs := make(chan int)
	results := make(chan Result)

	// A WaitGroup lets main know when all workers have returned.
	var workers sync.WaitGroup
	workerCount := 3

	// Start a fixed number of workers to form a small worker pool.
	workers.Add(workerCount)
	for id := 1; id <= workerCount; id++ {
		// Pass id as an argument so each goroutine gets its own worker number.
		go worker(id, jobs, results, &workers)
	}

	// This producer sends each number, then closes jobs to signal there is no more work.
	go func() {
		for _, number := range numbers {
			jobs <- number
		}
		close(jobs)
	}()

	// Close results only after every worker has finished sending.
	go func() {
		workers.Wait()
		close(results)
	}()

	// Main receives every result and calculates a simple total for analysis.
	totalOfSquares := 0
	for result := range results {
		fmt.Printf("%d squared is %d\n", result.Number, result.Square)
		totalOfSquares += result.Square
	}

	fmt.Println("Total of squared values:", totalOfSquares)
}
