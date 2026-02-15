package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	fmt.Println("=== GOROUTINES ===")
	demoGoroutines()
	
	fmt.Println("\n=== CHANNELS ===")
	demoChannels()
	
	fmt.Println("\n=== WORKER POOL ===")
	workerPoolDemo()
	
	fmt.Println("\n=== WAITGROUP ===")
	waitGroupDemo()
	
	fmt.Println("\n=== MUTEX ===")
	mutexDemo()
	
	fmt.Println("\n=== ONCE ===")
	onceDemo()
	
	fmt.Println("\n=== POOL ===")
	poolDemo()
}

func demoGoroutines() {
	// Goroutine = lightweight thread managed by Go runtime
	// Created with 'go' keyword
	// Very cheap - ~2KB stack initially, grows as needed
	
	go sayHello()
	
	// Main goroutine continues
	for i := 0; i < 3; i++ {
		fmt.Printf("Main: %d\n", i)
		time.Sleep(100 * time.Millisecond)
	}
	time.Sleep(200 * time.Millisecond)
}

func sayHello() {
	time.Sleep(50 * time.Millisecond)
	fmt.Println("Hello from goroutine!")
}

// G-M-P Model:
// G = Goroutine (logical)
// M = Machine (OS thread)
// P = Processor (context for scheduling)
// 
// P has a local run queue
// Work stealing when queue is empty

func demoChannels() {
	// Channels are typed conduits for communication
	
	// Unbuffered channel - synchronous
	unbuffered := make(chan int)
	
	// Buffered channel - asynchronous
	buffered := make(chan string, 3)
	
	// Send and receive
	go func() {
		unbuffered <- 42 // send
	}()
	
	val := <-unbuffered // receive
	fmt.Printf("Received: %d\n", val)
	
	// Buffered
	buffered <- "hello"
	buffered <- "world"
	fmt.Printf("Buffered: %s, %s\n", <-buffered, <-buffered)
	
	// Closing channels
	ch := make(chan int, 5)
	ch <- 1
	ch <- 2
	ch <- 3
	close(ch)
	
	// Receiving from closed channel
	for v := range ch {
		fmt.Printf("Closed channel value: %d\n", v)
	}
	
	// Directional channels
	// chan<- int = send-only
	// <-chan int = receive-only
}

func workerPoolDemo() {
	// Classic worker pool pattern
	jobs := make(chan int, 100)
	results := make(chan int, 100)
	
	// Start workers
	for w := 1; w <= 3; w++ {
		go worker(w, jobs, results)
	}
	
	// Send jobs
	for j := 1; j <= 9; j++ {
		jobs <- j
	}
	close(jobs)
	
	// Collect results
	for r := 1; r <= 9; r++ {
		result := <-results
		fmt.Printf("Result: %d\n", result)
	}
}

func worker(id int, jobs <-chan int, results chan<- int) {
	for job := range jobs {
		fmt.Printf("Worker %d processing job %d\n", id, job)
		time.Sleep(100 * time.Millisecond) // simulate work
		results <- job * 2
	}
}

func waitGroupDemo() {
	var wg sync.WaitGroup
	
	// Add counters
	wg.Add(3)
	
	go func() {
		defer wg.Done()
		time.Sleep(100 * time.Millisecond)
		fmt.Println("Task 1 done")
	}()
	
	go func() {
		defer wg.Done()
		time.Sleep(200 * time.Millisecond)
		fmt.Println("Task 2 done")
	}()
	
	go func() {
		defer wg.Done()
		time.Sleep(150 * time.Millisecond)
		fmt.Println("Task 3 done")
	}()
	
	// Wait for all
	wg.Wait()
	fmt.Println("All tasks completed!")
}

func mutexDemo() {
	// Mutual exclusion for shared resources
	type Counter struct {
		mu    sync.Mutex
		value int
	}
	
	counter := &Counter{}
	var wg sync.WaitGroup
	
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter.mu.Lock()
			counter.value++
			counter.mu.Unlock()
		}()
	}
	
	wg.Wait()
	fmt.Printf("Counter value: %d\n", counter.value)
	
	// RWMutex - multiple readers, exclusive writer
	rwDemo()
}

type RWCounter struct {
	mu      sync.RWMutex
	value   int
	readers int
}

func (c *RWCounter) Increment() {
	c.mu.Lock()
	c.value++
	c.mu.Unlock()
}

func (c *RWCounter) Value() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.value
}

func rwDemo() {
	c := &RWCounter{}
	var wg sync.WaitGroup
	
	// Multiple readers
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				_ = c.Value()
			}
		}()
	}
	
	// Writers
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				c.Increment()
			}
		}()
	}
	
	wg.Wait()
	fmt.Printf("RW Counter: %d\n", c.Value())
}

func onceDemo() {
	// sync.Once - execute only once
	var once sync.Once
	var wg sync.WaitGroup
	
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			once.Do(func() {
				fmt.Println("This runs only once!")
			})
		}()
	}
	
	wg.Wait()
}

func poolDemo() {
	// Object pool - reuse expensive objects
	pool := sync.Pool{
		New: func() interface{} {
			return make([]byte, 1024) // 1KB buffer
		},
	}
	
	// Get from pool
	buf := pool.Get().([]byte)
	_ = len(buf) // use it
	
	// Return to pool
	pool.Put(buf)
	
	// Multiple goroutines
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b := pool.Get().([]byte)
			_ = b[0]
			pool.Put(b)
		}()
	}
	
	wg.Wait()
	fmt.Println("Pool demo done")
}
