# Go Interview Questions & Answers

## 1. What happens when a slice is passed to a function?

**Answer:**
Slices are passed by value, BUT the value contains a pointer to the underlying array. This means:
- Modifying elements affects the original array
- The slice header (pointer, len, cap) is copied
- Append that exceeds capacity creates a new backing array (doesn't affect original)

```go
func modify(s []int) {
    s[0] = 99     // Affects original
    s = append(s, 4) // Creates new array, doesn't affect original
}

func main() {
    s := []int{1, 2, 3}
    modify(s)
    fmt.Println(s) // [99, 2, 3]
}
```

## 2. Difference between make and new?

| make | new |
|------|-----|
| Creates slices, maps, channels | Allocates memory for any type |
| Returns initialized (not zero) value | Returns pointer to zeroed memory |
| Can't be used for primitives | Works for all types |
| `make([]int, 3, 5)` | `new(int)` |

```go
// make - creates initialized reference types
s := make([]int, 3)    // len=3, cap=3, slice
m := make(map[string]int) // empty map
ch := make(chan int, 1)  // buffered channel

// new - allocates but doesn't initialize
p := new(int) // *int = 0x0, points to 0
```

## 3. How does the Go scheduler work? (G-M-P model)

**Answer:**
- **G (Goroutine)**: Lightweight user-space thread
- **M (Machine)**: OS thread that executes G
- **P (Processor)**: Context that holds run queue (local + steal)

Flow:
1. P has local run queue of goroutines
2. M executes G from P's queue
3. When queue empty, M steals from other P's (work stealing)
4. Blocking syscall: M blocks, P grabs different M
5. Network poll: G moves to network poller

## 4. What is escape analysis?

**Answer:**
Compiler determines whether a variable can be allocated on stack (fast, no GC) or must escape to heap (slower, GC managed).

```bash
go build -gcflags="-m" main.go
```

Variables escape to heap when:
- Returned from function (even as part of slice/map)
- Passed to interface (interface boxing)
- Local variable too large for stack
- Reference lives beyond function scope

## 5. How is Go's GC different from Java's?

| Go | Java |
|----|------|
| Concurrent mark-sweep | Generational + concurrent mark-sweep |
| Tricolor algorithm | G1, ZGC, Shenandoah |
| STW pauses < 1ms | STW varies by collector |
| No heap tuning needed | Needs tuning (-Xmx, etc.) |
| Compacts during GC | G1 compacts occasionally |

Go GC goals: low latency, automatic, no tuning needed.

## 6. What is the zero value in Go?

- `0` for numeric types
- `""` for strings
- `false` for booleans
- `nil` for pointers, slices, maps, channels, interfaces, functions

**Important:** Slices, maps, channels are nil (not empty!) - need `make()`.

## 7. Can you iterate over a map in sorted order?

**No directly.** Map iteration order is random. To sort:
1. Collect keys to slice
2. Sort the slice
3. Iterate over sorted keys

## 8. What is the difference between == and reflect.DeepEqual?

- `==`: Compares comparable types only, doesn't recurse into structs
- `reflect.DeepEqual`: Compares any types, recursive, handles cycles

## 9. How to detect race conditions?

```bash
go run -race main.go
```

Also: `go test -race ./...`

## 10. How do you profile a Go application?

```bash
# CPU profile
go tool pprof -http=:8080 http://localhost:6060/debug/pprof/profile

# Memory profile  
go tool pprof -http=:8080 http://localhost:6060/debug/pprof/heap

# Trace
go tool trace trace.out
```

Add to code:
```go
import _ "net/http/pprof"

func main() {
    go func() {
        http.ListenAndServe("localhost:6060", nil)
    }()
}
```

## 11. What is a buffered channel vs unbuffered?

| Unbuffered | Buffered |
|------------|----------|
| Synchronous | Asynchronous |
| Send blocks until receive | Send blocks when full |
| `make(chan int)` | `make(chan int, 3)` |

## 12. How does context work?

- `context.Background()`: Root context
- `context.WithCancel()`: Manual cancellation
- `context.WithDeadline()`: Time-based
- `context.WithTimeout()`: Duration-based
- `context.WithValue()`: Request-scoped values

Used for: cancellation, deadlines, passing request data.

## 13. What is the difference between mutex and RWMutex?

- `Mutex`: Only one goroutine can hold lock (for both read/write)
- `RWMutex`: Many readers OR one writer
  - Multiple `RLock()` allowed
  - `Lock()` is exclusive

Use RWMutex when reads >> writes.

## 14. What is the init() function?

- Called automatically before `main()`
- Called once per package (multiple if imported multiple times)
- Cannot be called manually
- No parameters, no return value
- Use for: initialization, database connections, etc.

## 15. What is variable shadowing?

When an inner scope declares same variable name:
```go
x := 10
{
    x := 5  // NEW variable! shadows outer x
    fmt.Println(x) // 5
}
fmt.Println(x) // 10 (outer unchanged!)
```

Common bug with `err`:
```go
err := foo()
{
    err := bar() // New err! 
    // Outer err is NOT modified!
}
```
