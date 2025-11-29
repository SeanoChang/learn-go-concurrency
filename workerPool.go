package main

import (
	"fmt"
	"sync"
	"time"
)

// // Worker function - processes jobs from channel
// func worker(id int, jobs <-chan int, results chan<- int, wg *sync.WaitGroup) {
//     defer wg.Done()

//     // Keep pulling jobs until channel is closed
//     for job := range jobs {
//         fmt.Printf("Worker %d started job %d\n", id, job)
//         time.Sleep(time.Second) // Simulate work
//         fmt.Printf("Worker %d finished job %d\n", id, job)

//         results <- job * 2 // Send result
//     }

//     fmt.Printf("Worker %d exiting\n", id)
// }

// func main() {
//     const numWorkers = 3
//     const numJobs = 9

//     jobs := make(chan int, numJobs)
//     results := make(chan int, numJobs)

//     var wg sync.WaitGroup

//     // Start workers
//     for w := 1; w <= numWorkers; w++ {
//         wg.Add(1)
//         go worker(w, jobs, results, &wg)
//     }

//     // Send jobs
//     for j := 1; j <= numJobs; j++ {
//         jobs <- j
//     }
//     close(jobs) // No more jobs - workers will exit when done

//     // Wait for all workers to finish
//     wg.Wait()
//     close(results)

//     // Collect results
//     for result := range results {
//         fmt.Printf("Result: %d\n", result)
//     }
// }

// Advanced
type Task struct {
	ID   int
	Data string
}

type Result struct {
	TaskID int
	Output string
	Error  error
}

func worker(id int, tasks <-chan Task, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()

	for task := range tasks {
		fmt.Printf("Worker %d processing task %d\n", id, task.ID)

		// Simulate processing
		time.Sleep(500 * time.Millisecond)

		result := Result{
			TaskID: task.ID,
			Output: fmt.Sprintf("Processed: %s", task.Data),
		}

		results <- result
	}
}

// func main() {
// 	const numWorkers = 5

// 	tasks := make(chan Task, 100)
// 	results := make(chan Result, 100)

// 	var wg sync.WaitGroup

// 	// Start worker pool
// 	for i := 1; i <= numWorkers; i++ {
// 		wg.Add(1)
// 		go worker(i, tasks, results, &wg)
// 	}

// 	// Generate tasks
// 	go func() {
// 		for i := 1; i <= 20; i++ {
// 			tasks <- Task{
// 				ID:   i,
// 				Data: fmt.Sprintf("task_%d", i),
// 			}
// 		}
// 		close(tasks)
// 	}()

// 	// Close results channel after all workers done
// 	go func() {
// 		wg.Wait()
// 		close(results)
// 	}()

// 	// Collect results as they come in
// 	for result := range results {
// 		if result.Error != nil {
// 			fmt.Printf("Task %d failed: %v\n", result.TaskID, result.Error)
// 		} else {
// 			fmt.Printf("Task %d: %s\n", result.TaskID, result.Output)
// 		}
// 	}
// }

func main() {
	const numTaskWorkers = 5
	const numResultWorkers = 3 // Multiple consumers!

	tasks := make(chan Task, 100)
	results := make(chan Result, 100)

	var wgWorkers sync.WaitGroup
	var wgResults sync.WaitGroup

	// 1. Start Task Workers (Producers)
	for i := 1; i <= numTaskWorkers; i++ {
		wgWorkers.Add(1)
		go func(id int) {
			defer wgWorkers.Done()
			for task := range tasks {
				// Fast processing
				results <- Result{TaskID: task.ID, Output: "Done"}
			}
		}(i)
	}

	// 2. Start Result Workers (Consumers)
	// This replaces the single "for result := range results" loop
	for i := 1; i <= numResultWorkers; i++ {
		wgResults.Add(1)
		go func(id int) {
			defer wgResults.Done()
			for result := range results {
				// Simulate SLOW result processing (e.g., Database Write)
				time.Sleep(1 * time.Second)
				fmt.Printf("Result Worker %d saved Task %d\n", id, result.TaskID)
			}
		}(i)
	}

	// 3. Generate Tasks
	go func() {
		for i := 1; i <= 20; i++ {
			tasks <- Task{ID: i}
		}
		close(tasks)
	}()

	// 4. The Pipeline Teardown

	// Step A: Wait for Task Workers to finish producing
	wgWorkers.Wait()

	// Step B: Close results so Result Workers know to stop
	close(results)

	// Step C: Wait for Result Workers to finish consuming
	wgResults.Wait()

	fmt.Println("All processing complete.")
}
