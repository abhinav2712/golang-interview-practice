package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	fmt.Println("=== SELECT STATEMENT ===")
	selectDemo()
	
	fmt.Println("\n=== NON-BLOCKING ===")
	nonBlockingDemo()
	
	fmt.Println("\n=== TIMEOUTS ===")
	timeoutDemo()
	
	fmt.Println("\n=== CONTEXT ===")
	contextDemo()
	
	fmt.Println("\n=== FAN-IN PATTERN ===")
	fanInDemo()
	
	fmt.Println("\n=== FAN-OUT PATTERN ===")
	fanOutDemo()
	
	fmt.Println("\n=== PIPELINE PATTERN ===")
	pipelineDemo()
}

func selectDemo() {
	// Select lets you wait on multiple channel operations
	
	ch1 := make(chan string)
	ch2 := make(chan string)
	
	go func() {
		time.Sleep(100 * time.Millisecond)
		ch1 <- "from ch1"
	}()
	
	go func() {
		time.Sleep(200 * time.Millisecond)
		ch2 <- "from ch2"
	}()
	
	// Wait for first channel
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-ch1:
			fmt.Println("Received:", msg1)
		case msg2 := <-ch2:
			fmt.Println("Received:", msg2)
		}
	}
}

func nonBlockingDemo() {
	// Non-blocking channel operations with default case
	
	ch := make(chan int, 1)
	
	// Non-blocking send
	select {
	case ch <- 42:
		fmt.Println("Sent 42")
	default:
		fmt.Println("Channel full, no send")
	}
	
	// Non-blocking receive
	select {
	case v := <-ch:
		fmt.Printf("Received: %d\n", v)
	default:
		fmt.Println("Channel empty, no receive")
	}
	
	// Check if channel is closed
	ch2 := make(chan int)
	close(ch2)
	
	select {
	case v, ok := <-ch2:
		if ok {
			fmt.Printf("Value: %d\n", v)
		} else {
			fmt.Println("Channel closed")
		}
	default:
		fmt.Println("Channel not ready")
	}
}

func timeoutDemo() {
	// Timeout pattern using select + time.After
	
	ch := make(chan string)
	
	go func() {
		time.Sleep(500 * time.Millisecond)
		ch <- "result"
	}()
	
	select {
	case result := <-ch:
		fmt.Println("Got result:", result)
	case <-time.After(200 * time.Millisecond):
		fmt.Println("Timeout!")
	}
	
	// Context with deadline
	timeoutWithContext()
}

func timeoutWithContext() {
	// Better approach: use context with deadline
	
	ctx, cancel := context.WithTimeout(
		context.Background(),
		200*time.Millisecond,
	)
	defer cancel()
	
	ch := make(chan string)
	
	go func() {
		time.Sleep(500 * time.Millisecond)
		ch <- "result"
	}()
	
	select {
	case result := <-ch:
		fmt.Println("Got result:", result)
	case <-ctx.Done():
		fmt.Println("Context timeout:", ctx.Err())
	}
}

func contextDemo() {
	// Context for cancellation, deadlines, and values
	
	// Background context (root)
	ctx := context.Background()
	
	// With cancellation
	ctx, cancel := context.WithCancel(ctx)
	
	// With deadline
	ctx2, cancel2 := context.WithDeadline(
		ctx,
		time.Now().Add(1*time.Second),
	)
	defer cancel2()
	
	// With value
	ctx3 := context.WithValue(ctx2, "userID", "12345")
	
	// Use context in goroutine
	go func(ctx context.Context) {
		select {
		case <-ctx.Done():
			fmt.Println("Cancelled:", ctx.Err())
		case <-time.After(500 * time.Millisecond):
			fmt.Println("User ID:", ctx.Value("userID"))
		}
	}(ctx3)
	
	time.Sleep(100 * time.Millisecond)
	cancel() // Cancel early
	time.Sleep(100 * time.Millisecond)
}

func fanInDemo() {
	// Fan-in: multiple inputs -> single output
	
	ch1 := make(chan int)
	ch2 := make(chan int)
	ch3 := make(chan int)
	
	out := fanIn(ch1, ch2, ch3)
	
	// Send to inputs
	go func() {
		ch1 <- 1
		ch1 <- 2
		close(ch1)
	}()
	
	go func() {
		ch2 <- 3
		ch2 <- 4
		close(ch2)
	}()
	
	go func() {
		ch3 <- 5
		ch3 <- 6
		close(ch3)
	}()
	
	// Receive from output
	for v := range out {
		fmt.Printf("Fan-in received: %d\n", v)
	}
}

func fanIn(channels ...<-chan int) <-chan int {
	var wg sync.WaitGroup
	out := make(chan int)
	
	wg.Add(len(channels))
	
	for _, ch := range channels {
		go func(c <-chan int) {
			defer wg.Done()
			for n := range c {
				out <- n
			}
		}(ch)
	}
	
	go func() {
		wg.Wait()
		close(out)
	}()
	
	return out
}

import "sync"
// (moved import to top)

func fanOutDemo() {
	// Fan-out: single input -> multiple outputs
	// Distribute work to multiple workers
	
	input := make(chan int, 100)
	
	// Start 3 workers
	results := make(chan int, 100)
	for w := 1; w <= 3; w++ {
		go worker(w, input, results)
	}
	
	// Send work
	for i := 1; i <= 9; i++ {
		input <- i
	}
	close(input)
	
	// Collect results
	for r := 1; r <= 9; r++ {
		result := <-results
		fmt.Printf("Result: %d\n", result)
	}
}

func worker(id int, input <-chan int, results chan<- int) {
	for n := range input {
		fmt.Printf("Worker %d processing %d\n", id, n)
		results <- n * 2
	}
}

func pipelineDemo() {
	// Pipeline: chain of stages connected by channels
	
	// Stage 1: Generate numbers
	nums := generate(2, 3, 4, 5, 6)
	
	// Stage 2: Square
	squared := square(nums)
	
	// Stage 3: Filter even
	filtered := filterEven(squared)
	
	// Stage 4: Print
	for n := range filtered {
		fmt.Printf("Pipeline result: %d\n", n)
	}
}

func generate(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		for _, n := range nums {
			out <- n
		}
		close(out)
	}()
	return out
}

func square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		for n := range in {
			out <- n * n
		}
		close(out)
	}()
	return out
}

func filterEven(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		for n := range in {
			if n%2 == 0 {
				out <- n
			}
		}
		close(out)
	}()
	return out
}
