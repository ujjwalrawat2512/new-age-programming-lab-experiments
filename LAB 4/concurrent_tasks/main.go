package main

import (
	"fmt"
	"sync"
	"time"
)

type task struct {
	name string
	work func() int
}

type taskResult struct {
	name  string
	value int
}

func fibonacci(n int) int {
	previous, current := 0, 1
	for i := 0; i < n; i++ {
		previous, current = current, previous+current
	}
	return previous
}

func runTask(job task, results chan<- taskResult, waitGroup *sync.WaitGroup) {
	defer waitGroup.Done()

	fmt.Printf("[%s] started\n", job.name)
	// Briefly simulate work so concurrent starts are visible before completion.
	time.Sleep(20 * time.Millisecond)
	value := job.work()
	fmt.Printf("[%s] completed\n", job.name)

	results <- taskResult{name: job.name, value: value}
}

func main() {
	tasks := []task{
		{name: "Square(7)", work: func() int { return 7 * 7 }},
		{name: "Cube(4)", work: func() int { return 4 * 4 * 4 }},
		{name: "Fibonacci(10)", work: func() int { return fibonacci(10) }},
	}
	results := make(chan taskResult, len(tasks))

	var waitGroup sync.WaitGroup
	for _, job := range tasks {
		waitGroup.Add(1)
		go runTask(job, results, &waitGroup)
	}

	go func() {
		waitGroup.Wait()
		close(results)
	}()

	for result := range results {
		fmt.Printf("Result: %s = %d\n", result.name, result.value)
	}
}
