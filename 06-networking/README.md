# Module 06: Networking 🌐

> **The pitch:** A production-grade HTTP server in Go is *ten lines*. No frameworks, no config, just the standard library. By the end of this module you'll have built servers, smart clients, middleware, and a gRPC service — the actual plumbing of every cloud system you've ever used.

**⏱️ Total: ~6–8 hours in 15–30 min quests.**

**You need:** Modules 01–03 (structs, interfaces, goroutines — servers ARE concurrency).

---

## 🚀 Quick Win (5 minutes — you're about to run a web server)

```bash
mkdir -p ~/go-quests/06 && cd ~/go-quests/06
go mod init quests/06
cat << 'EOF' > main.go
package main

import (
    "encoding/json"
    "log"
    "net/http"
)

func main() {
    http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(map[string]string{"status": "healthy", "vibes": "immaculate"})
    })
    log.Println("serving on http://localhost:8080/health")
    log.Fatal(http.ListenAndServe(":8080", nil))
}
EOF
go run main.go
```

Now open http://localhost:8080/health in your browser (or `curl` it from another terminal). **That's a real JSON API. You built it in 5 minutes.** Every Kubernetes health probe on Earth hits an endpoint that looks exactly like this. ✅ (Ctrl+C to stop.)

> 🔁 **Back after a break?** Run your last server, curl it, feel powerful, continue from the next unticked box.

---

## 🗺️ Quest Map

| Quest | Time | You get |
|-------|------|---------|
| 1. HTTP server + JSON | ~25 min | A real REST endpoint |
| 2. Graceful shutdown | ~20 min | Servers that die politely (Module 03 context!) |
| 3. Middleware 🌟 | ~25 min | The onion pattern behind every web stack |
| 4. HTTP client done right | ~25 min | Timeouts, retries, no zombie connections |
| 5. TCP from scratch | ~20 min | See what HTTP is made of |
| 6. gRPC | ~40 min | The protocol Kubernetes speaks internally |
| 🏗️ Boss fight | ~90 min | A load-balancing reverse proxy (!) |

---

## Quest 1: HTTP Server + JSON ⏱️ ~25 min

**One sentence:** A handler is just a function that gets a request and writes a response — everything else is arranging handlers.

```go
func usersHandler(w http.ResponseWriter, r *http.Request) {
    switch r.Method {
    case http.MethodGet:
        json.NewEncoder(w).Encode(users)         // struct → JSON, one line
    case http.MethodPost:
        var u User
        if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
            http.Error(w, "bad json", http.StatusBadRequest)
            return
        }
        users = append(users, u)
        w.WriteHeader(http.StatusCreated)
    default:
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
    }
}
```

**👐 Try it now:** Build a mini todo API — `GET /todos` returns a hardcoded slice as JSON, `POST /todos` decodes one and appends. Test with:

```bash
curl localhost:8080/todos
curl -X POST localhost:8080/todos -d '{"text":"learn networking"}'
```

**🎯 Done when:** you POST a todo and see it in the next GET. Congratulations: that's a REST API, the thing job listings keep mentioning.

- [ ] Quest 1 complete

---

## Quest 2: Graceful Shutdown ⏱️ ~20 min

**One sentence:** Real servers finish in-flight requests before dying — this is Module 03's context, now with a job.

```go
server := &http.Server{
    Addr:         ":8080",
    Handler:      mux,
    ReadTimeout:  15 * time.Second,   // ALWAYS set timeouts in production
    WriteTimeout: 15 * time.Second,
}

go func() {
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
    <-sigChan                                    // block until Ctrl+C

    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    log.Println("shutting down gracefully...")
    server.Shutdown(ctx)                          // finish in-flight, then stop
}()

if err := server.ListenAndServe(); err != http.ErrServerClosed {
    log.Fatal(err)
}
```

**👐 Try it now:** Add this to your todo API, plus a `/slow` endpoint that sleeps 5 seconds. Hit `/slow`, press Ctrl+C mid-request, and watch the server *wait for your request to finish* before exiting. That's the good stuff.

**🎯 Done when:** Ctrl+C prints "shutting down gracefully..." and your in-flight request still completes.

- [ ] Quest 2 complete

---

## Quest 3: Middleware 🌟 ⏱️ ~25 min

**One sentence:** Middleware is a function that wraps a handler and returns a handler — an onion where every layer can act before and after the request.

```go
func loggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        next.ServeHTTP(w, r)                              // ← the rest of the onion
        log.Printf("%s %s took %v", r.Method, r.URL.Path, time.Since(start))
    })
}

func authMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.Header.Get("Authorization") == "" {
            http.Error(w, "unauthorized", http.StatusUnauthorized)
            return                                        // never reaches the handler
        }
        next.ServeHTTP(w, r)
    })
}

// Stack them:
handler := loggingMiddleware(authMiddleware(mux))
http.ListenAndServe(":8080", handler)
```

When your API grows real routes, grab [chi](https://github.com/go-chi/chi) — it's the same `http.Handler` pattern with nicer routing (`/todos/{id}`) and prebuilt middleware.

**👐 Try it now:** Add both middlewares to your todo API. Curl with and without an `Authorization: whatever` header. Watch the log line time every request.

**🎯 Done when:** requests without the header bounce with 401 *and never hit your handler*, and every request gets logged with a duration.

- [ ] Quest 3 complete 🌟

---

## Quest 4: The HTTP Client Done Right ⏱️ ~25 min

**One sentence:** `http.Get` with no timeout is a landmine — real clients set timeouts, check status codes, and always close the body.

```go
var client = &http.Client{Timeout: 30 * time.Second}  // ONE client, reused. Never naked http.Get in prod.

func getUser(ctx context.Context, id string) (*User, error) {
    req, err := http.NewRequestWithContext(ctx, "GET",
        "https://api.example.com/users/"+id, nil)
    if err != nil {
        return nil, fmt.Errorf("creating request: %w", err)
    }

    resp, err := client.Do(req)
    if err != nil {
        return nil, fmt.Errorf("executing request: %w", err)
    }
    defer resp.Body.Close()                           // forget this = leak connections

    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("unexpected status %d", resp.StatusCode)
    }

    var user User
    if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
        return nil, fmt.Errorf("decoding: %w", err)
    }
    return &user, nil
}
```

**The ritual:** context → request → do → `defer Close` → check status → decode. Same six steps, every time, forever. Learn it as a rhythm, not a rulebook.

**👐 Try it now:** Write a client for *your own* todo API from Quest 1. Your Go program POSTs a todo to your Go server. You are now both sides of the internet.

**🎯 Done when:** your client program adds a todo and prints the resulting list — and you didn't forget `defer resp.Body.Close()`.

- [ ] Quest 4 complete

---

## Quest 5: TCP From Scratch ⏱️ ~20 min

**One sentence:** Below HTTP it's just TCP — accept connections in a loop, handle each in a goroutine, read and write bytes.

```go
listener, _ := net.Listen("tcp", ":9000")
for {
    conn, err := listener.Accept()
    if err != nil {
        continue
    }
    go func(c net.Conn) {          // one goroutine per connection — Module 03 delivering
        defer c.Close()
        buf := make([]byte, 1024)
        for {
            n, err := c.Read(buf)
            if err != nil {
                return
            }
            c.Write(buf[:n])       // echo it back
        }
    }(conn)
}
```

**👐 Try it now:** Run this echo server, then talk to it with netcat: `nc localhost 9000` — type something, it echoes. Then open a *second* terminal with another `nc` — both work at once, because goroutines.

**🎯 Done when:** you're chatting with your own TCP server from two terminals and quietly thinking "wait, is a chat app just... this plus broadcasting?" (Yes. That's the optional side quest.)

- [ ] Quest 5 complete

---

## Quest 6: gRPC ⏱️ ~40 min (the "new toolchain" quest — snacks recommended)

**One sentence:** gRPC is functions-over-the-network: you define the API in a `.proto` file, a generator writes all the boring code, and calling the server feels like calling a local function.

```protobuf
// user.proto — the contract, the single source of truth:
syntax = "proto3";
package user;
option go_package = "quests/06/userpb";

service UserService {
    rpc GetUser(GetUserRequest) returns (User);
}

message User {
    string id = 1;
    string name = 2;
}

message GetUserRequest { string id = 1; }
```

```go
// Server: implement the generated interface —
type userServer struct{ pb.UnimplementedUserServiceServer }

func (s *userServer) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
    return &pb.User{Id: req.Id, Name: "Ada"}, nil
}

// Client: calls it like a local function. This is the whole appeal:
user, err := client.GetUser(ctx, &pb.GetUserRequest{Id: "123"})
```

Setup is the real quest here (install `protoc` + the Go plugins per the [official quickstart](https://grpc.io/docs/languages/go/quickstart/)) — budget half your time for it and don't feel bad; everyone loses a round to protoc.

**👐 Try it now:** Follow the quickstart, then modify it: rename the service to `UserService`, add your `GetUser` method, regenerate, run server + client.

**🎯 Done when:** your client prints a User that traveled over gRPC. You now speak the same protocol Kubernetes components use to talk to each other.

- [ ] Quest 6 complete

---

## 🏗️ Boss Fight: Reverse Proxy with Load Balancing ⏱️ ~90 min

Build a mini-nginx. This sounds terrifying and is actually ~80 lines — which is exactly why it's the boss fight: maximum "I built WHAT?" per line of code.

**The spec:**
1. Start 3 copies of a trivial backend server (ports 9001–9003), each responding with `"hello from :900X"`
2. The proxy listens on :8080 and forwards each request to the next backend, round-robin (hint: `httputil.NewSingleHostReverseProxy` does the forwarding for you — your job is picking the target)
3. A goroutine health-checks backends every 5 seconds (Quest 4 client!) and skips dead ones
4. Log every request: path, chosen backend, duration (Quest 3 middleware!)
5. Kill one backend while curling in a loop — traffic should route around the corpse

**Session split:** ① proxy that forwards to ONE backend, ② round-robin over three, ③ health checks + the kill test.

**🎯 Done when:** `while true; do curl -s localhost:8080; sleep 0.3; done` shows rotating backends, and killing one causes zero failed requests. That demo is legitimately portfolio material.

- [ ] 🏆 Boss down — **commit:** `git commit -am "Module 06: built a load balancer, casually 🌐"`

---

## 🧪 Optional Side Quests

- **TCP chat room** (~45 min): Quest 5 + a broadcast channel = multi-user chat. Ridiculously fun over two terminals.
- **Retry with backoff** (~30 min): wrap your Quest 4 client in retries — 3 attempts, doubling delay, context-aware. Direct infra job skill.
- **gRPC key-value store** (~45 min): `Get/Set/Delete` service — combine Quest 6 with a mutex-guarded map (Module 03).

---

## 😵 Overwhelmed? The minimum viable module

Quests 1, 3, 4. That's servers, middleware, clients — the 90% of networking you'll do daily. Skip TCP and gRPC for now; Module 10 will nudge you back to gRPC when Kubernetes makes it relevant.

---

## 📚 If you want more

- [Go by Example: HTTP Servers](https://gobyexample.com/http-servers) · [HTTP Clients](https://gobyexample.com/http-client)
- [chi router](https://github.com/go-chi/chi) — when your routes outgrow the standard library
- 📖 "Network Programming with Go" — Adam Woodbeck, for when you fall in love with this stuff

---

## ➡️ Next up

**[07-file-system-os](../07-file-system-os/)** — files, processes, signals: terminal-hacker energy. Or jump to **[08-databases](../08-databases/)** or even **[09-docker-containers](../09-docker-containers/)** if containers are calling — you now know enough.
