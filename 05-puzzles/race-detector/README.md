# Race Detector Demo

## How to Detect Races

Run your program with the race detector:

```bash
go run -race main.go
go test -race ./...
go build -race .
```

## Example Race Condition

```go
package main

import "fmt"

func main() {
    counter := 0
    
    var wg sync.WaitGroup
    for i := 0; i < 1000; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            counter++ // RACE CONDITION!
        }()
    }
    
    wg.Wait()
    fmt.Println(counter) // Likely not 1000
}
```

**Output with -race:**
```
WARNING: DATA RACE
Read at 0x00c00001a0a8 by goroutine 8:
  main.main.func1()
      /tmp/main.go:11 +0x44

Previous write at 0x00c00001a0a8 by goroutine 7:
  main.main.func1()
      /tmp/main.go:11 +0x44

Found 1 data race(s)
```

## Common Race Patterns

### 1. Read-Modify-Write
```go
// BAD
counter++

// GOOD
mu.Lock()
counter++
mu.Unlock()

// GOOD (atomic)
atomic.AddInt64(&counter, 1)
```

### 2. Slice Append in Parallel
```go
// BAD
go func() { s = append(s, 1) }()
go func() { s = append(s, 2) }()

// GOOD
mu.Lock()
s = append(s, 1)
mu.Unlock()
```

### 3. Map Access
```go
// BAD - concurrent map read/write
go func() { m["key"] = "value" }()
go func() { _ = m["key"] }()

// GOOD
go func() {
    mu.Lock()
    m["key"] = "value"
    mu.Unlock()
}()
```

## Race-Free Patterns

### Using Mutex
```go
type Counter struct {
    mu    sync.Mutex
    value int
}

func (c *Counter) Inc() {
    c.mu.Lock()
    c.value++
    c.mu.Unlock()
}

func (c *Counter) Value() int {
    c.mu.Lock()
    defer c.mu.Unlock()
    return c.value
}
```

### Using Atomic
```go
var counter int64

func Inc() {
    atomic.AddInt64(&counter, 1)
}

func Value() int64 {
    return atomic.LoadInt64(&counter)
}
```

### Using Channel
```go
ch := make(chan int, 1)

go func() {
    ch <- 1
}()

go func() {
    <-ch
}()
```

## Performance Note

The race detector adds significant overhead (5-10x slower). Only use in testing, not production.
