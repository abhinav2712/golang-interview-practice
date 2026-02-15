package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	fmt.Println("=== THREAD-SAFE COUNTER ===")
	atomicCounter()
	
	fmt.Println("\n=== RACE CONDITION EXAMPLE ===")
	raceConditionDemo()
	
	fmt.Println("\n=== DEADLOCK AVOIDANCE ===")
	deadlockDemo()
	
	fmt.Println("\n=== CHANNEL EDGE CASES ===")
	channelEdgeCases()
	
	fmt.Println("\n=== WAITING FOR MULTIPLE GOROUTINES ===")
	waitMultiple()
}

func atomicCounter() {
	// Using atomic package for simple counters (faster than mutex)
	var counter int64
	
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			atomic.AddInt64(&counter, 1)
		}()
	}
	
	wg.Wait()
	
	// Read atomically
	fmt.Printf("Atomic counter: %d\n", atomic.LoadInt64(&counter))
	
	// Swap
	old := atomic.SwapInt64(&counter, 0)
	fmt.Printf("Swapped value: %d, New value: %d\n", old, atomic.LoadInt64(&counter))
	
	// Compare and swap
	atomic.StoreInt64(&counter, 10)
	success := atomic.CompareAndSwapInt64(&counter, 10, 20)
	fmt.Printf("CAS success: %v, Value: %d\n", success, atomic.LoadInt64(&counter))
}

func raceConditionDemo() {
	// This demonstrates a race condition - run with: go run -race main.go
	
	counter := 0
	var wg sync.WaitGroup
	
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// Read-modify-write is NOT atomic
			counter++ // RACE CONDITION!
		}()
	}
	
	wg.Wait()
	fmt.Printf("Counter (race): %d (should be 100)\n", counter)
	
	// Fixed version with mutex
	fixedCounter := 0
	var mu sync.Mutex
	
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			fixedCounter++
			mu.Unlock()
		}()
	}
	
	wg.Wait()
	fmt.Printf("Counter (fixed): %d\n", fixedCounter)
}

func deadlockDemo() {
	// DEADLOCK: Two mutexes locked in different order
	// Run with: go run -race main.go to detect
	
	a, b := 0, 0
	mu1, mu2 := sync.Mutex{}, sync.Mutex{}
	
	// Goroutine 1: lock a then b
	go func() {
		mu1.Lock()
		a = 1
		mu2.Lock()
		b = 1
		mu2.Unlock()
		mu1.Unlock()
	}()
	
	// Goroutine 2: lock b then a (opposite order!)
	go func() {
		mu2.Lock()
		b = 2
		mu1.Lock()
		a = 2
		mu1.Unlock()
		mu2.Unlock()
	}()
	
	// This creates potential deadlock!
	// FIX: Always acquire locks in same order
	
	// Correct version
	correctDemo()
}

func correctDemo() {
	type SafeCounter struct {
		mu sync.Mutex
		v  map[string]int
	}
	
	counter := SafeCounter{v: make(map[string]int)}
	
	var wg sync.WaitGroup
	wg.Add(2)
	
	// Both goroutines access same key - needs lock
	go func() {
		defer wg.Done()
		counter.mu.Lock()
		counter.v["key"]++
		counter.mu.Unlock()
	}()
	
	go func() {
		defer wg.Done()
		counter.mu.Lock()
		counter.v["key"]++
		counter.mu.Unlock()
	}()
	
	wg.Wait()
	fmt.Printf("Correct counter: %d\n", counter.v["key"])
}

func channelEdgeCases() {
	// 1. Sending to closed channel - PANIC
	ch := make(chan int, 1)
	ch <- 1
	close(ch)
	
	// This would panic:
	// ch <- 2 // panic: send on closed channel
	
	// 2. Receiving from closed channel - returns zero value
	val, ok := <-ch
	fmt.Printf("Receive from closed: val=%d, ok=%v\n", val, ok)
	
	// 3. Never close channel you don't own
	// Only sender should close
	
	// 4. Nil channel - blocks forever
	var nilCh chan int
	select {
	case <-nilCh: // This case is never selected
	case ch <- 1: // This can proceed
		fmt.Println("Sent to buffered channel")
	}
	
	// 5. Select with default for non-blocking
	nonBlocking()
}

func nonBlocking() {
	ch := make(chan string, 1)
	
	// Non-blocking send
	select {
	case ch <- "hello":
		fmt.Println("Sent successfully")
	default:
		fmt.Println("Channel full, skipped")
	}
	
	// Non-blocking receive
	select {
	case msg := <-ch:
		fmt.Println("Received:", msg)
	default:
		fmt.Println("Channel empty, skipped")
	}
	
	// Check if channel is closed
	close(ch)
	select {
	case msg, ok := <-ch:
		if ok {
			fmt.Println("Got message:", msg)
		} else {
			fmt.Println("Channel closed!")
		}
	default:
		fmt.Println("Nothing to receive")
	}
}

func waitMultiple() {
	// Different ways to wait for multiple goroutines
	
	// 1. WaitGroup
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			fmt.Printf("Goroutine %d done\n", n)
		}(i)
	}
	wg.Wait()
	fmt.Println("All done!")
	
	// 2. Channel as signal
	done := make(chan struct{}, 3)
	for i := 0; i < 3; i++ {
		go func(n int) {
			fmt.Printf("Channel signal %d\n", n)
			done <- struct{}{}
		}(i)
	}
	
	for i := 0; i < 3; i++ {
		<-done
	}
	fmt.Println("All channel signals received!")
	
	// 3. Context with errgroup (more advanced)
}
