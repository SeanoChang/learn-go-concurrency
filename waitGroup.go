package main

import (
	"fmt"
	"sync"
	"time"
)

// func sayHello(name string) {
// 	time.Sleep(100 * time.Millisecond)
// 	fmt.Println("Hello " + name)
// }

// func main() {
// 	go sayHello("World")
// 	go sayHello("World")
// 	go sayHello("World")
// }

// never get to run goroutines

// WaitGroup: Counting Semaphore
// A WaitGroup is a counter that blocks until it reaches zero.

func worker(id int, wg *sync.WaitGroup) {
	// Must use pass WaitGroup as pointer
	defer wg.Done()

	fmt.Printf("Worker %d starting\n", id)
	time.Sleep(time.Duration(id*100) * time.Millisecond)
	fmt.Printf("Worker %d done\n", id)
}

func main() {
	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go worker(i, &wg)
	}

	// for i := 0; i < 5; i++ {
	// 	wg.Add(1)
	// 	go func(id int) {
	// 		defer wg.Done()
	// 		fmt.Println(id)
	// 	}(i)
	// }

	wg.Wait() // Block until counter reach 0
	fmt.Println("All workers done")
}
