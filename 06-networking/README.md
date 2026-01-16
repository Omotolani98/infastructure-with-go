# Module 06: Networking

## Overview

Network programming is fundamental to infrastructure tools. This module covers building HTTP servers and clients, working with TCP/UDP, and using gRPC for high-performance communication. You'll learn the patterns used in production infrastructure systems.

**Why this matters for Infrastructure Engineering:**
- APIs are the interface to infrastructure services
- Service-to-service communication is critical in distributed systems
- Kubernetes uses gRPC extensively
- Understanding networking helps debug complex issues

---

## Prerequisites

- Completed Part 1: Go Foundations
- Basic understanding of HTTP, TCP/IP

---

## Learning Objectives

By the end of this module, you will be able to:

- [ ] Build HTTP servers with proper routing
- [ ] Create HTTP clients with timeouts and retries
- [ ] Work with JSON APIs
- [ ] Implement middleware patterns
- [ ] Use gRPC for service communication
- [ ] Handle TCP/UDP connections
- [ ] Implement WebSocket communication

---

## Key Concepts

### 1. HTTP Server Basics

```go
package main

import (
    "encoding/json"
    "log"
    "net/http"
)

func main() {
    // Basic handler
    http.HandleFunc("/", homeHandler)
    http.HandleFunc("/health", healthHandler)
    http.HandleFunc("/api/users", usersHandler)

    log.Println("Server starting on :8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("Welcome!"))
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
}

func usersHandler(w http.ResponseWriter, r *http.Request) {
    switch r.Method {
    case http.MethodGet:
        getUsers(w, r)
    case http.MethodPost:
        createUser(w, r)
    default:
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
    }
}
```

### 2. Custom Server Configuration

```go
import (
    "context"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"
)

func main() {
    mux := http.NewServeMux()
    mux.HandleFunc("/", homeHandler)

    server := &http.Server{
        Addr:         ":8080",
        Handler:      mux,
        ReadTimeout:  15 * time.Second,
        WriteTimeout: 15 * time.Second,
        IdleTimeout:  60 * time.Second,
    }

    // Graceful shutdown
    go func() {
        sigChan := make(chan os.Signal, 1)
        signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
        <-sigChan

        ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
        defer cancel()

        log.Println("Shutting down server...")
        server.Shutdown(ctx)
    }()

    log.Println("Server starting on :8080")
    if err := server.ListenAndServe(); err != http.ErrServerClosed {
        log.Fatal(err)
    }
}
```

### 3. Routing with Chi

```go
import (
    "net/http"

    "github.com/go-chi/chi/v5"
    "github.com/go-chi/chi/v5/middleware"
)

func main() {
    r := chi.NewRouter()

    // Built-in middleware
    r.Use(middleware.Logger)
    r.Use(middleware.Recoverer)
    r.Use(middleware.RequestID)
    r.Use(middleware.Timeout(60 * time.Second))

    // Routes
    r.Get("/", homeHandler)
    r.Get("/health", healthHandler)

    // Route groups
    r.Route("/api/v1", func(r chi.Router) {
        r.Route("/users", func(r chi.Router) {
            r.Get("/", listUsers)
            r.Post("/", createUser)
            r.Route("/{userID}", func(r chi.Router) {
                r.Get("/", getUser)
                r.Put("/", updateUser)
                r.Delete("/", deleteUser)
            })
        })
    })

    http.ListenAndServe(":8080", r)
}

func getUser(w http.ResponseWriter, r *http.Request) {
    userID := chi.URLParam(r, "userID")
    // ...
}
```

### 4. Middleware

```go
// Custom middleware
func loggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()

        // Wrap response writer to capture status code
        wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

        next.ServeHTTP(wrapped, r)

        log.Printf(
            "%s %s %d %v",
            r.Method,
            r.URL.Path,
            wrapped.statusCode,
            time.Since(start),
        )
    })
}

type responseWriter struct {
    http.ResponseWriter
    statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
    rw.statusCode = code
    rw.ResponseWriter.WriteHeader(code)
}

// Authentication middleware
func authMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        token := r.Header.Get("Authorization")

        if token == "" {
            http.Error(w, "Unauthorized", http.StatusUnauthorized)
            return
        }

        // Validate token and get user
        user, err := validateToken(token)
        if err != nil {
            http.Error(w, "Invalid token", http.StatusUnauthorized)
            return
        }

        // Add user to context
        ctx := context.WithValue(r.Context(), "user", user)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

// Using middleware
r.Route("/api", func(r chi.Router) {
    r.Use(authMiddleware)
    r.Get("/profile", profileHandler)
})
```

### 5. HTTP Client

```go
import (
    "context"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "time"
)

// Create a reusable client
var httpClient = &http.Client{
    Timeout: 30 * time.Second,
    Transport: &http.Transport{
        MaxIdleConns:        100,
        MaxIdleConnsPerHost: 10,
        IdleConnTimeout:     90 * time.Second,
    },
}

// Simple GET request
func getUser(ctx context.Context, id string) (*User, error) {
    url := fmt.Sprintf("https://api.example.com/users/%s", id)

    req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
    if err != nil {
        return nil, fmt.Errorf("creating request: %w", err)
    }

    req.Header.Set("Accept", "application/json")

    resp, err := httpClient.Do(req)
    if err != nil {
        return nil, fmt.Errorf("executing request: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        body, _ := io.ReadAll(resp.Body)
        return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, body)
    }

    var user User
    if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
        return nil, fmt.Errorf("decoding response: %w", err)
    }

    return &user, nil
}

// POST with JSON body
func createUser(ctx context.Context, user *User) error {
    body, err := json.Marshal(user)
    if err != nil {
        return fmt.Errorf("marshaling user: %w", err)
    }

    req, err := http.NewRequestWithContext(ctx, "POST",
        "https://api.example.com/users", bytes.NewReader(body))
    if err != nil {
        return fmt.Errorf("creating request: %w", err)
    }

    req.Header.Set("Content-Type", "application/json")

    resp, err := httpClient.Do(req)
    if err != nil {
        return fmt.Errorf("executing request: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusCreated {
        return fmt.Errorf("unexpected status: %d", resp.StatusCode)
    }

    return nil
}
```

### 6. Retry Logic

```go
type RetryConfig struct {
    MaxRetries  int
    BaseDelay   time.Duration
    MaxDelay    time.Duration
    Multiplier  float64
}

func doWithRetry(ctx context.Context, cfg RetryConfig, fn func() error) error {
    var lastErr error
    delay := cfg.BaseDelay

    for attempt := 0; attempt <= cfg.MaxRetries; attempt++ {
        if err := fn(); err != nil {
            lastErr = err

            // Check if retryable
            if !isRetryable(err) {
                return err
            }

            // Wait before retry
            select {
            case <-ctx.Done():
                return ctx.Err()
            case <-time.After(delay):
            }

            // Exponential backoff
            delay = time.Duration(float64(delay) * cfg.Multiplier)
            if delay > cfg.MaxDelay {
                delay = cfg.MaxDelay
            }

            continue
        }

        return nil
    }

    return fmt.Errorf("max retries exceeded: %w", lastErr)
}

func isRetryable(err error) bool {
    // Network errors, 5xx responses, etc.
    return true
}
```

### 7. gRPC

```protobuf
// user.proto
syntax = "proto3";

package user;

option go_package = "github.com/example/api/user";

service UserService {
    rpc GetUser(GetUserRequest) returns (User);
    rpc ListUsers(ListUsersRequest) returns (ListUsersResponse);
    rpc CreateUser(CreateUserRequest) returns (User);
}

message User {
    string id = 1;
    string name = 2;
    string email = 3;
}

message GetUserRequest {
    string id = 1;
}

message ListUsersRequest {
    int32 page_size = 1;
    string page_token = 2;
}

message ListUsersResponse {
    repeated User users = 1;
    string next_page_token = 2;
}

message CreateUserRequest {
    string name = 1;
    string email = 2;
}
```

```go
// gRPC Server
package main

import (
    "context"
    "log"
    "net"

    "google.golang.org/grpc"
    pb "github.com/example/api/user"
)

type userServer struct {
    pb.UnimplementedUserServiceServer
}

func (s *userServer) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
    // Implementation
    return &pb.User{
        Id:    req.Id,
        Name:  "John Doe",
        Email: "john@example.com",
    }, nil
}

func main() {
    lis, err := net.Listen("tcp", ":50051")
    if err != nil {
        log.Fatalf("failed to listen: %v", err)
    }

    s := grpc.NewServer()
    pb.RegisterUserServiceServer(s, &userServer{})

    log.Println("gRPC server starting on :50051")
    if err := s.Serve(lis); err != nil {
        log.Fatalf("failed to serve: %v", err)
    }
}

// gRPC Client
func main() {
    conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
    if err != nil {
        log.Fatalf("failed to connect: %v", err)
    }
    defer conn.Close()

    client := pb.NewUserServiceClient(conn)

    ctx, cancel := context.WithTimeout(context.Background(), time.Second)
    defer cancel()

    user, err := client.GetUser(ctx, &pb.GetUserRequest{Id: "123"})
    if err != nil {
        log.Fatalf("GetUser failed: %v", err)
    }

    log.Printf("User: %v", user)
}
```

### 8. TCP Server/Client

```go
// TCP Server
func tcpServer() {
    listener, err := net.Listen("tcp", ":9000")
    if err != nil {
        log.Fatal(err)
    }
    defer listener.Close()

    log.Println("TCP server listening on :9000")

    for {
        conn, err := listener.Accept()
        if err != nil {
            log.Printf("Accept error: %v", err)
            continue
        }

        go handleConnection(conn)
    }
}

func handleConnection(conn net.Conn) {
    defer conn.Close()

    // Set deadline
    conn.SetDeadline(time.Now().Add(30 * time.Second))

    buffer := make([]byte, 1024)
    for {
        n, err := conn.Read(buffer)
        if err != nil {
            if err != io.EOF {
                log.Printf("Read error: %v", err)
            }
            return
        }

        // Echo back
        conn.Write(buffer[:n])
    }
}

// TCP Client
func tcpClient() {
    conn, err := net.DialTimeout("tcp", "localhost:9000", 5*time.Second)
    if err != nil {
        log.Fatal(err)
    }
    defer conn.Close()

    // Send data
    conn.Write([]byte("Hello, Server!"))

    // Read response
    buffer := make([]byte, 1024)
    n, err := conn.Read(buffer)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Received: %s\n", buffer[:n])
}
```

---

## Hands-on Exercises

### Exercise 1: REST API
Build a REST API for a todo application:
1. GET /todos - list all todos
2. POST /todos - create todo
3. GET /todos/{id} - get single todo
4. PUT /todos/{id} - update todo
5. DELETE /todos/{id} - delete todo

### Exercise 2: HTTP Client
Create an HTTP client library for a weather API:
1. Support multiple endpoints
2. Handle rate limiting
3. Implement caching
4. Add retry logic

### Exercise 3: Middleware Chain
Implement a middleware chain that:
1. Logs requests
2. Adds request IDs
3. Handles CORS
4. Implements rate limiting

### Exercise 4: gRPC Service
Create a gRPC service for a key-value store:
1. Get(key) -> value
2. Set(key, value)
3. Delete(key)
4. List() -> all keys

### Exercise 5: WebSocket Chat
Build a simple chat server:
1. Handle WebSocket connections
2. Broadcast messages to all clients
3. Track connected users
4. Handle disconnections

---

## Mini-Projects

### Project 1: API Gateway
Build a simple API gateway.

**Requirements:**
- Route requests to backend services
- Add authentication
- Rate limiting per client
- Request/response logging
- Health checks for backends

### Project 2: Reverse Proxy
Create a reverse proxy with load balancing.

**Requirements:**
- Round-robin load balancing
- Health checks
- Connection pooling
- Metrics collection
- Graceful shutdown

### Project 3: Webhook Handler
Build a webhook processing system.

**Requirements:**
- Receive webhooks from multiple sources
- Signature verification
- Async processing with queues
- Retry failed deliveries
- Logging and monitoring

### Project 4: Service Mesh Sidecar
Create a basic service mesh sidecar proxy.

**Requirements:**
- Intercept HTTP traffic
- Add tracing headers
- Collect metrics
- Circuit breaker
- Retry logic

---

## Resources

### Official Documentation
- [net/http Package](https://pkg.go.dev/net/http)
- [gRPC Go](https://grpc.io/docs/languages/go/)
- [Protocol Buffers](https://developers.google.com/protocol-buffers)

### Libraries
- [chi](https://github.com/go-chi/chi) - Lightweight router
- [gin](https://github.com/gin-gonic/gin) - Web framework
- [gorilla/mux](https://github.com/gorilla/mux) - Router
- [gorilla/websocket](https://github.com/gorilla/websocket) - WebSocket

### Tutorials
- [Writing Web Applications](https://go.dev/doc/articles/wiki/)
- [Go gRPC Tutorial](https://grpc.io/docs/languages/go/basics/)
- [Building Microservices with Go](https://www.youtube.com/playlist?list=PLmD8u-IFdreyh6EUfevBcbiuCKzFk0EW_)

### Books
- "Network Programming with Go" - Adam Woodbeck
- "Cloud Native Go" - Matthew Titmus

---

## Checklist

### HTTP Server
- [ ] Create handlers
- [ ] Configure server timeouts
- [ ] Implement graceful shutdown
- [ ] Use a router (chi, mux)
- [ ] Handle errors properly

### HTTP Client
- [ ] Configure client timeouts
- [ ] Reuse connections
- [ ] Handle response body
- [ ] Check status codes
- [ ] Implement retry logic

### Middleware
- [ ] Logging middleware
- [ ] Authentication middleware
- [ ] Rate limiting
- [ ] CORS handling
- [ ] Recovery from panics

### JSON APIs
- [ ] Parse JSON requests
- [ ] Return JSON responses
- [ ] Handle validation errors
- [ ] Use proper status codes
- [ ] Document with OpenAPI

### gRPC
- [ ] Define protobuf messages
- [ ] Implement server
- [ ] Create client
- [ ] Handle errors
- [ ] Use streaming

### TCP/UDP
- [ ] Create TCP server
- [ ] Create TCP client
- [ ] Handle connections concurrently
- [ ] Implement timeouts
- [ ] Handle partial reads

---

## Next Steps

Once you've completed this module, move on to:

**[07-file-system-os](../07-file-system-os/)** - File I/O, process management, and OS interactions.
