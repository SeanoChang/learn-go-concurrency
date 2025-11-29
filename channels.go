package main

import (
	"fmt"
	"sync"
)

// func main() {
// 	ch := make(chan string)

// 	go func() {
// 		ch <- "Hello from goroutine" // Blocks until main receives
// 	}()

// 	msg := <-ch // Blocks until goroutine sends
// 	fmt.Println(msg)
// 	// ch <- "Hello from main" // no one to receive
// }

// What happens:

// Main creates channel and spawns goroutine
// Goroutine tries to send - blocks (no receiver yet)
// Main tries to receive - blocks until send happens
// Both ready → data transfers → both continue

// Synchronization: Unbuffered channels provide rendezvous - sender and receiver must meet.

// func main() {
// 	ch := make(chan int, 2) // Buffer size 2

// 	ch <- 1 // Doesn't block (buffer has space)
// 	ch <- 2 // Doesn't block (buffer has space)
// 	// ch <- 3 // Would block! Buffer full

// 	fmt.Println(<-ch) // 1
// 	fmt.Println(<-ch) // 2
// 	// fmt.Println(<-ch) // 3
// }

// Producer Consumer

// func producer(ch chan int, wg *sync.WaitGroup) {
// 	defer wg.Done()

// 	for i := 1; i <= 5; i++ {
// 		fmt.Printf("Sending: %d\n", i)
// 		ch <- i
// 	}
// }

// func consumer(ch chan int, wg *sync.WaitGroup) {
// 	defer wg.Done()

// 	for i := 1; i <= 5; i++ {
// 		value := <-ch
// 		fmt.Printf("Received: %d\n", value)
// 	}
// }

// func main() {
// 	ch := make(chan int)

// 	var wg sync.WaitGroup

// 	wg.Add(2)
// 	go producer(ch, &wg)
// 	go consumer(ch, &wg)

// 	wg.Wait()
// }

func producer(ch chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	defer close(ch) // Important! Close when done

	for i := 1; i <= 5; i++ {
		ch <- i
	}
}

func consumer(ch <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()

	// Loops until channel is closed
	for value := range ch {
		fmt.Printf("Received %d\n", value)
	}
	fmt.Println("Channel closed, consumer exiting")
}

func main() {
	ch := make(chan int)
	var wg sync.WaitGroup

	wg.Add(2)
	go producer(ch, &wg)
	go consumer(ch, &wg)

	wg.Wait()
}
