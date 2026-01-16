# Module 04: Testing

## Overview

Testing is fundamental to writing reliable Go code. This module covers Go's built-in testing framework, table-driven tests, benchmarks, mocks, and testing best practices. Well-tested code is essential for infrastructure tools where reliability is critical.

**Why this matters for Infrastructure Engineering:**
- Infrastructure tools must be reliable - bugs can cause outages
- Tests enable confident refactoring and changes
- Kubernetes controllers need extensive testing for correctness
- Benchmarks help optimize performance-critical paths

---

## Prerequisites

- Completed [01-go-fundamentals](../01-go-fundamentals/) through [03-concurrency](../03-concurrency/)
- Understanding of structs, interfaces, and basic concurrency

---

## Learning Objectives

By the end of this module, you will be able to:

- [ ] Write unit tests using the testing package
- [ ] Use table-driven tests effectively
- [ ] Create test helpers and utilities
- [ ] Write and run benchmarks
- [ ] Use mocks and fakes for testing
- [ ] Achieve good test coverage
- [ ] Write integration tests
- [ ] Test concurrent code

---

## Key Concepts

### 1. Basic Testing

```go
// math.go
package math

func Add(a, b int) int {
    return a + b
}

func Divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}
```

```go
// math_test.go
package math

import "testing"

func TestAdd(t *testing.T) {
    result := Add(2, 3)
    if result != 5 {
        t.Errorf("Add(2, 3) = %d; want 5", result)
    }
}

func TestDivide(t *testing.T) {
    result, err := Divide(10, 2)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if result != 5 {
        t.Errorf("Divide(10, 2) = %f; want 5", result)
    }
}

func TestDivideByZero(t *testing.T) {
    _, err := Divide(10, 0)
    if err == nil {
        t.Error("expected error for division by zero")
    }
}
```

```bash
# Run tests
go test ./...

# Verbose output
go test -v ./...

# Run specific test
go test -run TestAdd ./...

# With coverage
go test -cover ./...
```

### 2. Table-Driven Tests

```go
func TestAdd(t *testing.T) {
    tests := []struct {
        name     string
        a, b     int
        expected int
    }{
        {"positive numbers", 2, 3, 5},
        {"negative numbers", -2, -3, -5},
        {"mixed numbers", -2, 3, 1},
        {"zeros", 0, 0, 0},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := Add(tt.a, tt.b)
            if result != tt.expected {
                t.Errorf("Add(%d, %d) = %d; want %d",
                    tt.a, tt.b, result, tt.expected)
            }
        })
    }
}

// With error cases
func TestDivide(t *testing.T) {
    tests := []struct {
        name      string
        a, b      float64
        expected  float64
        wantError bool
    }{
        {"normal division", 10, 2, 5, false},
        {"decimal result", 7, 2, 3.5, false},
        {"division by zero", 10, 0, 0, true},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result, err := Divide(tt.a, tt.b)

            if tt.wantError {
                if err == nil {
                    t.Error("expected error but got none")
                }
                return
            }

            if err != nil {
                t.Fatalf("unexpected error: %v", err)
            }

            if result != tt.expected {
                t.Errorf("got %f; want %f", result, tt.expected)
            }
        })
    }
}
```

### 3. Test Helpers

```go
// Test helper function
func assertEqual(t *testing.T, got, want int) {
    t.Helper()  // Marks this as helper (better error reporting)
    if got != want {
        t.Errorf("got %d; want %d", got, want)
    }
}

// Test setup/teardown
func setupTestDB(t *testing.T) (*sql.DB, func()) {
    t.Helper()

    db, err := sql.Open("postgres", "test-connection-string")
    if err != nil {
        t.Fatalf("failed to open db: %v", err)
    }

    // Return cleanup function
    cleanup := func() {
        db.Close()
    }

    return db, cleanup
}

func TestWithDB(t *testing.T) {
    db, cleanup := setupTestDB(t)
    defer cleanup()

    // Use db...
}

// Using t.Cleanup (Go 1.14+)
func setupTestDB(t *testing.T) *sql.DB {
    t.Helper()

    db, err := sql.Open("postgres", "test-connection-string")
    if err != nil {
        t.Fatalf("failed to open db: %v", err)
    }

    t.Cleanup(func() {
        db.Close()
    })

    return db
}

// Temporary directory
func TestWithTempDir(t *testing.T) {
    dir := t.TempDir()  // Auto-cleaned up

    // Write files to dir...
}
```

### 4. Mocks and Fakes

```go
// Interface to mock
type UserStore interface {
    GetUser(id string) (*User, error)
    SaveUser(user *User) error
}

// Fake implementation for testing
type FakeUserStore struct {
    users map[string]*User
}

func NewFakeUserStore() *FakeUserStore {
    return &FakeUserStore{
        users: make(map[string]*User),
    }
}

func (f *FakeUserStore) GetUser(id string) (*User, error) {
    user, ok := f.users[id]
    if !ok {
        return nil, ErrNotFound
    }
    return user, nil
}

func (f *FakeUserStore) SaveUser(user *User) error {
    f.users[user.ID] = user
    return nil
}

// Using the fake in tests
func TestCreateUser(t *testing.T) {
    store := NewFakeUserStore()
    service := NewUserService(store)

    user, err := service.CreateUser("alice", "alice@example.com")
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    // Verify user was stored
    stored, err := store.GetUser(user.ID)
    if err != nil {
        t.Fatalf("user not found in store: %v", err)
    }

    if stored.Email != "alice@example.com" {
        t.Errorf("email mismatch")
    }
}

// Mock with verification
type MockUserStore struct {
    GetUserFunc  func(id string) (*User, error)
    SaveUserFunc func(user *User) error

    GetUserCalls []string
    SaveUserCalls []*User
}

func (m *MockUserStore) GetUser(id string) (*User, error) {
    m.GetUserCalls = append(m.GetUserCalls, id)
    return m.GetUserFunc(id)
}

func (m *MockUserStore) SaveUser(user *User) error {
    m.SaveUserCalls = append(m.SaveUserCalls, user)
    return m.SaveUserFunc(user)
}

func TestCreateUserCallsStore(t *testing.T) {
    mock := &MockUserStore{
        SaveUserFunc: func(user *User) error {
            return nil
        },
    }

    service := NewUserService(mock)
    service.CreateUser("bob", "bob@example.com")

    if len(mock.SaveUserCalls) != 1 {
        t.Errorf("expected 1 SaveUser call, got %d", len(mock.SaveUserCalls))
    }
}
```

### 5. Benchmarks

```go
func BenchmarkAdd(b *testing.B) {
    for i := 0; i < b.N; i++ {
        Add(1, 2)
    }
}

// With setup
func BenchmarkProcess(b *testing.B) {
    data := generateTestData(1000)  // Setup

    b.ResetTimer()  // Don't count setup time

    for i := 0; i < b.N; i++ {
        Process(data)
    }
}

// Benchmark with different inputs
func BenchmarkSort(b *testing.B) {
    sizes := []int{10, 100, 1000, 10000}

    for _, size := range sizes {
        b.Run(fmt.Sprintf("size-%d", size), func(b *testing.B) {
            data := generateRandomSlice(size)
            b.ResetTimer()

            for i := 0; i < b.N; i++ {
                sorted := make([]int, len(data))
                copy(sorted, data)
                sort.Ints(sorted)
            }
        })
    }
}

// Memory benchmarks
func BenchmarkAllocation(b *testing.B) {
    b.ReportAllocs()

    for i := 0; i < b.N; i++ {
        _ = make([]byte, 1024)
    }
}
```

```bash
# Run benchmarks
go test -bench=. ./...

# With memory stats
go test -bench=. -benchmem ./...

# Specific benchmark
go test -bench=BenchmarkAdd ./...

# Compare benchmarks (using benchstat)
go test -bench=. -count=10 ./... > old.txt
# make changes
go test -bench=. -count=10 ./... > new.txt
benchstat old.txt new.txt
```

### 6. Test Coverage

```bash
# Generate coverage report
go test -coverprofile=coverage.out ./...

# View in browser
go tool cover -html=coverage.out

# Coverage by function
go tool cover -func=coverage.out

# Coverage percentage only
go test -cover ./...
```

```go
// Testing unexported functions via exported ones
// Keep tests in same package to access unexported items

// For black-box testing (recommended), use _test package
package mypackage_test

import (
    "testing"
    "mypackage"
)

func TestPublicAPI(t *testing.T) {
    // Only tests exported API
}
```

### 7. Testing HTTP

```go
import (
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestHandler(t *testing.T) {
    // Create request
    req := httptest.NewRequest("GET", "/users/123", nil)

    // Create response recorder
    rr := httptest.NewRecorder()

    // Call handler
    handler := http.HandlerFunc(GetUserHandler)
    handler.ServeHTTP(rr, req)

    // Check status code
    if rr.Code != http.StatusOK {
        t.Errorf("got status %d; want %d", rr.Code, http.StatusOK)
    }

    // Check body
    expected := `{"id":"123","name":"test"}`
    if rr.Body.String() != expected {
        t.Errorf("got body %s; want %s", rr.Body.String(), expected)
    }
}

// Testing HTTP client code
func TestAPIClient(t *testing.T) {
    // Create test server
    server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
        w.Write([]byte(`{"status":"ok"}`))
    }))
    defer server.Close()

    // Use test server URL
    client := NewAPIClient(server.URL)
    result, err := client.GetStatus()

    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    if result.Status != "ok" {
        t.Errorf("got status %s; want ok", result.Status)
    }
}
```

### 8. Testing Concurrent Code

```go
func TestConcurrentAccess(t *testing.T) {
    counter := NewSafeCounter()

    var wg sync.WaitGroup
    for i := 0; i < 100; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            counter.Increment()
        }()
    }

    wg.Wait()

    if counter.Value() != 100 {
        t.Errorf("got %d; want 100", counter.Value())
    }
}

// Test with race detector
// go test -race ./...

// Testing channels
func TestWorker(t *testing.T) {
    jobs := make(chan int, 3)
    results := make(chan int, 3)

    go worker(jobs, results)

    // Send jobs
    jobs <- 1
    jobs <- 2
    jobs <- 3
    close(jobs)

    // Collect results with timeout
    timeout := time.After(time.Second)
    var got []int

    for i := 0; i < 3; i++ {
        select {
        case r := <-results:
            got = append(got, r)
        case <-timeout:
            t.Fatal("timeout waiting for results")
        }
    }

    // Verify results...
}
```

---

## Hands-on Exercises

### Exercise 1: Table-Driven Tests
Write table-driven tests for a string utility package:
1. `Reverse(s string) string`
2. `IsPalindrome(s string) bool`
3. `WordCount(s string) int`

### Exercise 2: Test Helpers
Create test helpers for:
1. Comparing slices
2. Setting up temporary files
3. Creating test configurations

### Exercise 3: Mocking
Given an interface for a payment processor:
```go
type PaymentProcessor interface {
    Charge(amount int, cardToken string) (string, error)
    Refund(transactionID string) error
}
```
1. Create a mock implementation
2. Write tests for an order service that uses it

### Exercise 4: Benchmarks
Write benchmarks to compare:
1. String concatenation: `+` vs `strings.Builder`
2. Map access: with and without pre-allocation
3. JSON marshaling: `encoding/json` vs manual formatting

### Exercise 5: HTTP Testing
Write tests for a REST API with:
1. GET /users - list users
2. POST /users - create user
3. GET /users/:id - get user
4. Error handling for invalid requests

---

## Mini-Projects

### Project 1: Test Coverage Challenge
Take an existing small project and:

**Requirements:**
- Achieve 80%+ test coverage
- Use table-driven tests throughout
- Add benchmarks for performance-critical functions
- Document test patterns used

### Project 2: Mock Generator
Build a simple mock generator tool.

**Requirements:**
- Parse Go interfaces
- Generate mock implementations
- Include call tracking
- Support configurable return values

### Project 3: Test Reporter
Create a custom test result reporter.

**Requirements:**
- Parse `go test -json` output
- Generate HTML report with coverage
- Show slowest tests
- Highlight failing tests

### Project 4: Load Tester
Build a simple HTTP load testing tool.

**Requirements:**
- Configurable concurrency
- Request rate limiting
- Report percentiles (p50, p95, p99)
- Test with various scenarios

---

## Resources

### Official Documentation
- [Testing Package](https://pkg.go.dev/testing)
- [Table Driven Tests](https://github.com/golang/go/wiki/TableDrivenTests)
- [HTTP Testing](https://pkg.go.dev/net/http/httptest)

### Tutorials
- [Learn Go with Tests](https://quii.gitbook.io/learn-go-with-tests/) - **Highly Recommended**
- [Go Testing By Example](https://go.dev/blog/examples)
- [Writing Table Driven Tests](https://dave.cheney.net/2019/05/07/prefer-table-driven-tests)

### Tools
- [testify](https://github.com/stretchr/testify) - Assertions and mocks
- [gomock](https://github.com/golang/mock) - Mocking framework
- [go-cmp](https://github.com/google/go-cmp) - Deep equality comparison
- [gofakeit](https://github.com/brianvoe/gofakeit) - Fake data generator

### Videos
- [GopherCon 2017: Mitchell Hashimoto - Advanced Testing](https://www.youtube.com/watch?v=8hQG7QlcLBk)
- [GopherCon 2019: Dave Cheney - Absolute Unit Testing](https://www.youtube.com/watch?v=UKe5sX1dZ0k)

---

## Checklist

### Basic Testing
- [ ] Write test files (*_test.go)
- [ ] Name tests properly (TestXxx)
- [ ] Use t.Error vs t.Fatal appropriately
- [ ] Run tests with go test

### Table-Driven Tests
- [ ] Structure test cases properly
- [ ] Use t.Run for subtests
- [ ] Include edge cases
- [ ] Name test cases descriptively

### Test Helpers
- [ ] Use t.Helper()
- [ ] Create setup/teardown functions
- [ ] Use t.Cleanup()
- [ ] Use t.TempDir()

### Mocking
- [ ] Design testable interfaces
- [ ] Create fake implementations
- [ ] Create mock with call tracking
- [ ] Verify mock interactions

### Benchmarks
- [ ] Write benchmark functions
- [ ] Use b.ResetTimer()
- [ ] Use b.ReportAllocs()
- [ ] Compare benchmarks with benchstat

### Coverage
- [ ] Generate coverage reports
- [ ] View coverage in browser
- [ ] Understand coverage limitations
- [ ] Target meaningful coverage

### HTTP Testing
- [ ] Use httptest.NewRequest
- [ ] Use httptest.NewRecorder
- [ ] Use httptest.NewServer
- [ ] Test error responses

### Concurrent Testing
- [ ] Test with race detector
- [ ] Use proper synchronization
- [ ] Handle timeouts
- [ ] Test channel behavior

---

## Next Steps

Congratulations on completing Part 1: Go Foundations! Move on to:

**[05-cli-tools](../05-cli-tools/)** - Building production-ready command-line tools with Cobra and Viper.
