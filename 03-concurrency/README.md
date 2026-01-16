# Module 03: Concurrency

## Overview

Concurrency is one of Go's most powerful features. This module covers goroutines, channels, and synchronization primitives that enable you to write efficient, parallel programs. Understanding concurrency is essential for building high-performance infrastructure tools.

**Why this matters for Infrastructure Engineering:**
- Infrastructure tools handle many concurrent operations (network requests, file I/O)
- Kubernetes controllers process multiple resources simultaneously
- Efficient resource utilization requires proper concurrency patterns
- Understanding race conditions prevents critical bugs in distributed systems

---

## Prerequisites

- Completed [01-go-fundamentals](../01-go-fundamentals/) and [02-go-intermediate](../02-go-intermediate/)
- Understanding of functions, interfaces, and error handling

---

## Learning Objectives

By the end of this module, you will be able to:

- [ ] Create and manage goroutines
- [ ] Use channels for communication between goroutines
- [ ] Implement common concurrency patterns
- [ ] Use sync primitives (Mutex, WaitGroup, Once)
- [ ] Handle timeouts and cancellation with context
- [ ] Detect and fix race conditions
- [ ] Apply the worker pool pattern

---

## Key Concepts

### 1. Goroutines

```go
// Starting a goroutine
func main() {
    go sayHello()  // Runs concurrently

    // Anonymous goroutine
    go func() {
        fmt.Println("Hello from goroutine")
    }()

    // With arguments (captured by value)
    for i := 0; i < 5; i++ {
        go func(n int) {
            fmt.Println(n)
        }(i)
    }

    time.Sleep(time.Second)  // Bad practice, use sync primitives
}

func sayHello() {
    fmt.Println("Hello!")
}

// Goroutines are lightweight (~2KB stack, grows as needed)
// You can run thousands without issue
func manyGoroutines() {
    for i := 0; i < 10000; i++ {
        go func(n int) {
            time.Sleep(time.Second)
        }(i)
    }
}
```

### 2. Channels

```go
// Unbuffered channel (synchronous)
ch := make(chan int)

// Buffered channel (async up to capacity)
buffered := make(chan string, 10)

// Sending and receiving
go func() {
    ch <- 42  // Send
}()
value := <-ch  // Receive

// Channel directions in function signatures
func send(ch chan<- int) {  // Send-only
    ch <- 1
}

func receive(ch <-chan int) int {  // Receive-only
    return <-ch
}

// Closing channels
close(ch)

// Checking if channel is closed
value, ok := <-ch
if !ok {
    fmt.Println("Channel closed")
}

// Range over channel (until closed)
go func() {
    for i := 0; i < 5; i++ {
        ch <- i
    }
    close(ch)
}()

for v := range ch {
    fmt.Println(v)
}
```

### 3. Select Statement

```go
// Non-blocking select with default
select {
case msg := <-ch1:
    fmt.Println("Received from ch1:", msg)
case msg := <-ch2:
    fmt.Println("Received from ch2:", msg)
default:
    fmt.Println("No message available")
}

// Timeout pattern
select {
case result := <-ch:
    fmt.Println("Got result:", result)
case <-time.After(5 * time.Second):
    fmt.Println("Timeout!")
}

// Fan-in pattern (merge multiple channels)
func fanIn(ch1, ch2 <-chan string) <-chan string {
    merged := make(chan string)
    go func() {
        defer close(merged)
        for {
            select {
            case v, ok := <-ch1:
                if ok {
                    merged <- v
                }
            case v, ok := <-ch2:
                if ok {
                    merged <- v
                }
            }
        }
    }()
    return merged
}
```

### 4. Sync Primitives

```go
import "sync"

// WaitGroup - wait for goroutines to finish
func withWaitGroup() {
    var wg sync.WaitGroup

    for i := 0; i < 5; i++ {
        wg.Add(1)
        go func(n int) {
            defer wg.Done()
            fmt.Println(n)
        }(i)
    }

    wg.Wait()  // Block until all done
}

// Mutex - protect shared state
type SafeCounter struct {
    mu    sync.Mutex
    count int
}

func (c *SafeCounter) Increment() {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.count++
}

func (c *SafeCounter) Value() int {
    c.mu.Lock()
    defer c.mu.Unlock()
    return c.count
}

// RWMutex - multiple readers, single writer
type SafeMap struct {
    mu   sync.RWMutex
    data map[string]string
}

func (m *SafeMap) Get(key string) string {
    m.mu.RLock()
    defer m.mu.RUnlock()
    return m.data[key]
}

func (m *SafeMap) Set(key, value string) {
    m.mu.Lock()
    defer m.mu.Unlock()
    m.data[key] = value
}

// Once - run exactly once
var once sync.Once

func initialize() {
    once.Do(func() {
        fmt.Println("Initializing... (only once)")
    })
}
```

### 5. Context

```go
import "context"

// Creating contexts
ctx := context.Background()  // Root context
ctx := context.TODO()        // Placeholder

// Context with cancellation
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

// Context with timeout
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

// Context with deadline
deadline := time.Now().Add(10 * time.Second)
ctx, cancel := context.WithDeadline(context.Background(), deadline)
defer cancel()

// Context with value (use sparingly)
type ctxKey string
ctx = context.WithValue(ctx, ctxKey("userID"), "12345")

// Using context in functions
func fetchData(ctx context.Context, url string) ([]byte, error) {
    req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
    if err != nil {
        return nil, err
    }

    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    return io.ReadAll(resp.Body)
}

// Checking for cancellation
func longOperation(ctx context.Context) error {
    for {
        select {
        case <-ctx.Done():
            return ctx.Err()  // context.Canceled or context.DeadlineExceeded
        default:
            // Do work
        }
    }
}
```

### 6. Common Patterns

```go
// Worker Pool Pattern
func workerPool(numWorkers int, jobs <-chan Job, results chan<- Result) {
    var wg sync.WaitGroup

    for i := 0; i < numWorkers; i++ {
        wg.Add(1)
        go func(workerID int) {
            defer wg.Done()
            for job := range jobs {
                result := process(job)
                results <- result
            }
        }(i)
    }

    wg.Wait()
    close(results)
}

// Pipeline Pattern
func pipeline() {
    // Stage 1: Generate
    nums := generate(1, 2, 3, 4, 5)

    // Stage 2: Square
    squared := square(nums)

    // Stage 3: Print
    for n := range squared {
        fmt.Println(n)
    }
}

func generate(nums ...int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for _, n := range nums {
            out <- n
        }
    }()
    return out
}

func square(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for n := range in {
            out <- n * n
        }
    }()
    return out
}

// Semaphore Pattern (limit concurrency)
func limitedConcurrency(items []string, maxConcurrent int) {
    sem := make(chan struct{}, maxConcurrent)
    var wg sync.WaitGroup

    for _, item := range items {
        wg.Add(1)
        go func(item string) {
            defer wg.Done()

            sem <- struct{}{}        // Acquire
            defer func() { <-sem }() // Release

            process(item)
        }(item)
    }

    wg.Wait()
}

// Error Group Pattern (golang.org/x/sync/errgroup)
func withErrGroup(ctx context.Context) error {
    g, ctx := errgroup.WithContext(ctx)

    g.Go(func() error {
        return task1(ctx)
    })

    g.Go(func() error {
        return task2(ctx)
    })

    return g.Wait()  // Returns first error
}
```

### 7. Race Detection

```bash
# Run tests with race detector
go test -race ./...

# Run program with race detector
go run -race main.go
```

```go
// Example race condition
var counter int

func increment() {
    counter++  // RACE: read-modify-write is not atomic
}

// Fix with mutex
var (
    counter int
    mu      sync.Mutex
)

func safeIncrement() {
    mu.Lock()
    counter++
    mu.Unlock()
}

// Fix with atomic operations
import "sync/atomic"

var counter int64

func atomicIncrement() {
    atomic.AddInt64(&counter, 1)
}
```

---

## Hands-on Exercises

### Exercise 1: Basic Goroutines
Create a program that:
1. Launches 5 goroutines that each print their ID
2. Uses a WaitGroup to wait for all to complete
3. Measures total execution time

### Exercise 2: Channel Communication
Build a number generator:
1. One goroutine generates numbers 1-10
2. Another goroutine squares each number
3. Main goroutine prints results
4. Use channels to communicate

### Exercise 3: Worker Pool
Implement a URL fetcher:
1. Accept a list of URLs
2. Create a worker pool of 3 workers
3. Fetch all URLs concurrently
4. Collect and print results

### Exercise 4: Timeout Handling
Create a function that:
1. Simulates a slow operation
2. Accepts a context with timeout
3. Returns early if context is cancelled
4. Returns an appropriate error

### Exercise 5: Race Condition Fix
Given this buggy code, fix the race condition:
```go
var balance int

func deposit(amount int) { balance += amount }
func withdraw(amount int) { balance -= amount }
```

---

## Mini-Projects

### Project 1: Concurrent Web Scraper
Build a web scraper that fetches multiple pages concurrently.

**Requirements:**
- Accept a list of URLs
- Limit concurrent requests (semaphore pattern)
- Handle timeouts with context
- Collect all results or errors
- Graceful shutdown on interrupt

### Project 2: Pub/Sub System
Create an in-memory publish/subscribe system.

**Requirements:**
- Topics can have multiple subscribers
- Publishers can send messages to topics
- Subscribers receive messages via channels
- Support unsubscribe
- Handle slow subscribers (don't block)

### Project 3: Rate Limiter
Implement a token bucket rate limiter.

**Requirements:**
- Configurable rate (requests per second)
- Configurable burst size
- Thread-safe
- Context-aware (support cancellation)
- Return whether request was allowed

### Project 4: Parallel File Processor
Build a tool that processes files in parallel.

**Requirements:**
- Walk a directory tree
- Process files concurrently (configurable workers)
- Report progress
- Handle errors gracefully
- Support cancellation

---

## Resources

### Official Documentation
- [Go Concurrency Patterns](https://go.dev/blog/pipelines)
- [Advanced Go Concurrency Patterns](https://go.dev/blog/advanced-go-concurrency-patterns)
- [Share Memory By Communicating](https://go.dev/blog/codelab-share)

### Tutorials
- [Go by Example - Goroutines](https://gobyexample.com/goroutines)
- [Go by Example - Channels](https://gobyexample.com/channels)
- [Go by Example - Worker Pools](https://gobyexample.com/worker-pools)

### Books
- "Concurrency in Go" by Katherine Cox-Buday - **Highly Recommended**
- "The Go Programming Language" - Chapter 8 & 9

### Videos
- [GopherCon 2017: Kavya Joshi - Understanding Channels](https://www.youtube.com/watch?v=KBZlN0izeiY)
- [Google I/O 2012 - Go Concurrency Patterns](https://www.youtube.com/watch?v=f6kdp27TYZs)
- [GopherCon 2018: Bryan Mills - Rethinking Classical Concurrency Patterns](https://www.youtube.com/watch?v=5zXAHh5tJqQ)

### Tools
- [golang.org/x/sync/errgroup](https://pkg.go.dev/golang.org/x/sync/errgroup) - Error group
- [golang.org/x/sync/semaphore](https://pkg.go.dev/golang.org/x/sync/semaphore) - Weighted semaphore

---

## Checklist

### Goroutines
- [ ] Create goroutines with `go` keyword
- [ ] Pass arguments to goroutines correctly
- [ ] Understand goroutine lifecycle
- [ ] Know goroutine memory cost

### Channels
- [ ] Create buffered and unbuffered channels
- [ ] Send and receive values
- [ ] Close channels properly
- [ ] Range over channels
- [ ] Use directional channels in functions

### Select
- [ ] Use select with multiple channels
- [ ] Implement timeouts
- [ ] Use default case for non-blocking
- [ ] Handle channel closing in select

### Sync Package
- [ ] WaitGroup for coordination
- [ ] Mutex for mutual exclusion
- [ ] RWMutex for read-heavy workloads
- [ ] Once for one-time initialization
- [ ] Cond for condition variables

### Context
- [ ] Create contexts (Background, TODO)
- [ ] WithCancel for manual cancellation
- [ ] WithTimeout and WithDeadline
- [ ] WithValue (when appropriate)
- [ ] Check ctx.Done() in long operations
- [ ] Propagate context through call stack

### Patterns
- [ ] Worker pool
- [ ] Fan-in / Fan-out
- [ ] Pipeline
- [ ] Semaphore (bounded concurrency)
- [ ] Error group

### Race Detection
- [ ] Run tests with -race flag
- [ ] Identify common race conditions
- [ ] Fix races with proper synchronization
- [ ] Use atomic operations when appropriate

---

## Next Steps

Once you've completed this module, move on to:

**[04-testing](../04-testing/)** - Unit testing, benchmarks, and writing testable code.
