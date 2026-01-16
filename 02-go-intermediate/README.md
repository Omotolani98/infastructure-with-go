# Module 02: Go Intermediate

## Overview

This module covers intermediate Go concepts that are essential for writing production-quality code. You'll learn about structs, interfaces, error handling, and package organization - the building blocks of well-designed Go applications.

**Why this matters for Infrastructure Engineering:**
- Structs model configuration, resources, and state
- Interfaces enable flexible, testable, and extensible code
- Proper error handling is critical for reliable infrastructure tools
- Good package design keeps codebases maintainable at scale

---

## Prerequisites

- Completed [01-go-fundamentals](../01-go-fundamentals/)
- Comfortable with variables, functions, and basic control flow

---

## Learning Objectives

By the end of this module, you will be able to:

- [ ] Define and use structs effectively
- [ ] Write and implement interfaces
- [ ] Handle errors idiomatically in Go
- [ ] Use embedding for composition
- [ ] Understand method receivers (value vs pointer)
- [ ] Create custom types and type aliases
- [ ] Organize code into well-structured packages

---

## Key Concepts

### 1. Structs

```go
// Basic struct definition
type Server struct {
    Name     string
    IP       string
    Port     int
    IsActive bool
}

// Creating struct instances
server1 := Server{
    Name:     "web-01",
    IP:       "192.168.1.10",
    Port:     8080,
    IsActive: true,
}

// Partial initialization (other fields get zero values)
server2 := Server{Name: "db-01"}

// Anonymous struct (useful for one-off uses)
config := struct {
    Debug   bool
    Timeout int
}{
    Debug:   true,
    Timeout: 30,
}

// Struct tags (for JSON, YAML, DB mapping)
type Pod struct {
    Name      string `json:"name" yaml:"name"`
    Namespace string `json:"namespace,omitempty"`
    Replicas  int    `json:"replicas" default:"1"`
}
```

### 2. Methods

```go
type Rectangle struct {
    Width  float64
    Height float64
}

// Value receiver (doesn't modify original)
func (r Rectangle) Area() float64 {
    return r.Width * r.Height
}

// Pointer receiver (can modify original)
func (r *Rectangle) Scale(factor float64) {
    r.Width *= factor
    r.Height *= factor
}

// Usage
rect := Rectangle{Width: 10, Height: 5}
fmt.Println(rect.Area())  // 50
rect.Scale(2)
fmt.Println(rect.Area())  // 200

// When to use pointer receivers:
// 1. Method needs to modify the receiver
// 2. Struct is large (avoid copying)
// 3. Consistency (if one method uses pointer, all should)
```

### 3. Interfaces

```go
// Interface definition
type Reader interface {
    Read(p []byte) (n int, err error)
}

type Writer interface {
    Write(p []byte) (n int, err error)
}

// Interface composition
type ReadWriter interface {
    Reader
    Writer
}

// Implementing an interface (implicit!)
type FileReader struct {
    filename string
}

func (f *FileReader) Read(p []byte) (n int, err error) {
    // implementation
    return len(p), nil
}

// Using interfaces for flexibility
func processData(r Reader) error {
    buf := make([]byte, 1024)
    _, err := r.Read(buf)
    return err
}

// Empty interface (any type)
func printAnything(v interface{}) {
    fmt.Printf("Type: %T, Value: %v\n", v, v)
}

// Type alias for empty interface (Go 1.18+)
func printAny(v any) {
    fmt.Printf("Type: %T, Value: %v\n", v, v)
}

// Type assertions
func describe(i interface{}) {
    switch v := i.(type) {
    case string:
        fmt.Printf("String of length %d\n", len(v))
    case int:
        fmt.Printf("Integer: %d\n", v)
    default:
        fmt.Printf("Unknown type: %T\n", v)
    }
}
```

### 4. Error Handling

```go
import (
    "errors"
    "fmt"
)

// Basic error creation
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}

// Formatted errors
func openFile(name string) (*File, error) {
    if name == "" {
        return nil, fmt.Errorf("invalid filename: %q", name)
    }
    // ...
}

// Error wrapping (Go 1.13+)
func readConfig(path string) (Config, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return Config{}, fmt.Errorf("reading config %s: %w", path, err)
    }
    // ...
}

// Checking wrapped errors
if errors.Is(err, os.ErrNotExist) {
    fmt.Println("File does not exist")
}

// Custom error types
type ValidationError struct {
    Field   string
    Message string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation failed on %s: %s", e.Field, e.Message)
}

// Type assertion for custom errors
var validErr *ValidationError
if errors.As(err, &validErr) {
    fmt.Printf("Validation error on field: %s\n", validErr.Field)
}

// Sentinel errors
var (
    ErrNotFound     = errors.New("resource not found")
    ErrUnauthorized = errors.New("unauthorized access")
    ErrTimeout      = errors.New("operation timed out")
)
```

### 5. Embedding & Composition

```go
// Struct embedding (composition over inheritance)
type Address struct {
    Street  string
    City    string
    Country string
}

type Person struct {
    Name string
    Age  int
    Address  // Embedded struct
}

func main() {
    p := Person{
        Name: "Alice",
        Age:  30,
        Address: Address{
            Street:  "123 Main St",
            City:    "Seattle",
            Country: "USA",
        },
    }

    // Access embedded fields directly
    fmt.Println(p.City)  // "Seattle"
    fmt.Println(p.Address.City)  // Also "Seattle"
}

// Interface embedding
type ReadCloser interface {
    Reader
    Closer
}

// Embedding for method promotion
type Logger struct{}

func (l *Logger) Log(msg string) {
    fmt.Println("LOG:", msg)
}

type Service struct {
    *Logger  // Embed Logger
    name string
}

func main() {
    s := &Service{Logger: &Logger{}, name: "api"}
    s.Log("Service started")  // Method promoted from Logger
}
```

### 6. Custom Types

```go
// Type alias (same type, different name)
type NodeID = string

// Type definition (new type)
type UserID string

func (u UserID) Validate() bool {
    return len(u) > 0
}

// Type definitions for enums
type Status int

const (
    StatusPending Status = iota
    StatusRunning
    StatusCompleted
    StatusFailed
)

func (s Status) String() string {
    switch s {
    case StatusPending:
        return "Pending"
    case StatusRunning:
        return "Running"
    case StatusCompleted:
        return "Completed"
    case StatusFailed:
        return "Failed"
    default:
        return "Unknown"
    }
}

// Function types
type Handler func(req Request) Response

type Middleware func(Handler) Handler

func LoggingMiddleware(next Handler) Handler {
    return func(req Request) Response {
        log.Printf("Request: %v", req)
        return next(req)
    }
}
```

### 7. Package Organization

```
myproject/
├── go.mod
├── go.sum
├── main.go
├── cmd/
│   └── myapp/
│       └── main.go
├── internal/           # Private packages
│   ├── config/
│   │   └── config.go
│   └── database/
│       └── db.go
├── pkg/                # Public packages
│   └── api/
│       ├── client.go
│       └── types.go
└── test/
    └── integration/
```

```go
// internal/config/config.go
package config

type Config struct {
    DatabaseURL string
    Port        int
}

func Load() (*Config, error) {
    // Load from env, files, etc.
}

// main.go
package main

import (
    "myproject/internal/config"
    "myproject/pkg/api"
)
```

---

## Hands-on Exercises

### Exercise 1: Struct Design
Design structs for a Kubernetes-like system:
1. Create a `Pod` struct with name, namespace, labels, and containers
2. Create a `Container` struct with name, image, ports, and resources
3. Add methods to get the full pod name (namespace/name)

### Exercise 2: Interface Implementation
Create a `Storage` interface with `Save`, `Load`, and `Delete` methods:
1. Implement a `MemoryStorage` (map-based)
2. Implement a `FileStorage` (file-based)
3. Write a function that works with any `Storage`

### Exercise 3: Error Handling
Build a configuration loader with proper error handling:
1. Create custom error types for different failure modes
2. Use error wrapping to preserve context
3. Implement error checking with `errors.Is` and `errors.As`

### Exercise 4: Type System
Create a task management type system:
1. Define a `TaskStatus` type with constants
2. Implement the `Stringer` interface
3. Add a `Validate()` method

### Exercise 5: Package Design
Refactor a monolithic file into packages:
1. Separate concerns (config, models, handlers)
2. Define clear public APIs
3. Use internal packages for implementation details

---

## Mini-Projects

### Project 1: Configuration Library
Build a configuration library that can load from multiple sources.

**Requirements:**
- Define a `Source` interface for configuration sources
- Implement: `EnvSource`, `FileSource`, `DefaultSource`
- Support merging configurations with priority
- Handle missing required values with clear errors

### Project 2: Simple ORM
Create a basic object-relational mapper.

**Requirements:**
- Define structs with tags for column mapping
- Implement `Create`, `Read`, `Update`, `Delete` operations
- Use interfaces for database abstraction
- Handle errors properly

### Project 3: Resource Manager
Build a resource manager similar to Kubernetes.

**Requirements:**
- Define a `Resource` interface
- Implement `Pod`, `Service`, and `Deployment` types
- Create a `Manager` that can store and retrieve resources
- Support listing resources by label selector

---

## Resources

### Official Documentation
- [Effective Go - Embedding](https://go.dev/doc/effective_go#embedding)
- [Error handling and Go](https://go.dev/blog/error-handling-and-go)
- [Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors)

### Tutorials
- [Go by Example - Structs](https://gobyexample.com/structs)
- [Go by Example - Interfaces](https://gobyexample.com/interfaces)
- [Go by Example - Errors](https://gobyexample.com/errors)

### Articles
- [How to use interfaces in Go](https://jordanorelli.com/post/32665860244/how-to-use-interfaces-in-go)
- [Standard Package Layout](https://www.gobeyond.dev/standard-package-layout/)
- [Practical Go: Real world advice for writing maintainable Go programs](https://dave.cheney.net/practical-go/presentations/gophercon-singapore-2019.html)

### Videos
- [GopherCon 2016: Francesc Campoy - Understanding nil](https://www.youtube.com/watch?v=ynoY2xz-F8s)
- [GopherCon 2019: Dave Cheney - Two Go Programs](https://www.youtube.com/watch?v=LHe1Cb_Ud_M)

---

## Checklist

### Structs
- [ ] Define structs with fields
- [ ] Use struct literals
- [ ] Understand zero values for structs
- [ ] Use struct tags
- [ ] Create anonymous structs

### Methods
- [ ] Define methods on types
- [ ] Understand value vs pointer receivers
- [ ] Know when to use each receiver type
- [ ] Method sets and interfaces

### Interfaces
- [ ] Define interfaces
- [ ] Implement interfaces implicitly
- [ ] Use interface composition
- [ ] Type assertions and type switches
- [ ] Empty interface / any

### Error Handling
- [ ] Create errors with errors.New
- [ ] Format errors with fmt.Errorf
- [ ] Wrap errors with %w
- [ ] Check errors with errors.Is
- [ ] Extract errors with errors.As
- [ ] Create custom error types
- [ ] Use sentinel errors

### Embedding
- [ ] Embed structs in structs
- [ ] Embed interfaces in interfaces
- [ ] Understand method promotion
- [ ] Override embedded methods

### Custom Types
- [ ] Create type definitions
- [ ] Create type aliases
- [ ] Add methods to custom types
- [ ] Use iota for enums

### Package Design
- [ ] Organize code into packages
- [ ] Understand internal packages
- [ ] Export appropriately
- [ ] Write good package documentation

---

## Next Steps

Once you've completed this module, move on to:

**[03-concurrency](../03-concurrency/)** - Goroutines, channels, and concurrent programming patterns.
