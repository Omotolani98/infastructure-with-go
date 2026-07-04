# Module 03: Concurrency 🔥

> **The pitch:** This is THE Go module. Concurrency is why Go exists and why Docker and Kubernetes are written in it. In other languages this topic is a nightmare; in Go it's `go doThing()` and you're running things in parallel. Today you get superpowers.

**⏱️ Total: ~6–8 hours in 15–25 min quests. This module is the hardest in Part 1 — so the quests are extra small. Slow is fine. Confused-then-suddenly-getting-it is the normal experience.**

**You need:** Modules 01–02 (mainly functions, structs, interfaces).

---

## 🚀 Quick Win (5 minutes — this one's actually fun)

```bash
mkdir -p ~/go-quests/03 && cd ~/go-quests/03
go mod init quests/03
cat << 'EOF' > main.go
package main

import (
    "fmt"
    "sync"
    "time"
)

func main() {
    var wg sync.WaitGroup
    start := time.Now()

    for i := 1; i <= 5; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            time.Sleep(1 * time.Second) // pretend this is a slow API call
            fmt.Printf("worker %d done!\n", id)
        }(i)
    }

    wg.Wait()
    fmt.Printf("5 one-second jobs finished in %v 🤯\n", time.Since(start))
}
EOF
go run main.go
```

**Five 1-second jobs. Total time: ~1 second.** That's concurrency, and you just did it. The rest of this module is learning to control the chaos you just unleashed. ✅

> 🔁 **Back after a break?** Re-run this, notice the workers finish in random order (that's the concurrency!), then find your first unticked box.

---

## 🗺️ Quest Map

| Quest | Time | You get |
|-------|------|---------|
| 1. Goroutines | ~15 min | Launch concurrent work with one keyword |
| 2. Channels | ~25 min | Goroutines talking to each other |
| 3. `select` | ~20 min | Listen to many channels + timeouts |
| 4. WaitGroup & Mutex | ~20 min | Wait for work; protect shared stuff |
| 5. Context | ~25 min | The "everyone stop working" button |
| 6. Worker pool 🌟 | ~25 min | THE infra pattern — used everywhere |
| 7. Race detector | ~15 min | Find bugs with one flag |
| 🏗️ Boss fight | ~60–90 min | Concurrent website health checker |

---

## Quest 1: Goroutines ⏱️ ~15 min

**One sentence:** Put `go` in front of any function call and it runs concurrently — goroutines are so cheap (~2KB) you can launch *thousands*.

```go
go sayHello()           // runs concurrently, main keeps going

go func() {             // anonymous — most common form
    fmt.Println("hi from a goroutine")
}()

// Pass loop variables as arguments:
for i := 0; i < 5; i++ {
    go func(n int) {
        fmt.Println(n)
    }(i)
}
```

⚠️ **The classic gotcha:** `main()` doesn't wait for goroutines. If main exits, everyone dies instantly, mid-sentence.

**👐 Try it now:** Write a program with `go fmt.Println("you'll never see me")` and nothing else in main. Run it. Nothing prints! Add `time.Sleep(time.Second)` at the end of main. Now it prints. You've just *felt* the gotcha (and no, Sleep isn't the real fix — that's Quest 4).

**🎯 Done when:** you can explain why nothing printed the first time.

- [ ] Quest 1 complete

---

## Quest 2: Channels ⏱️ ~25 min

**One sentence:** Channels are typed pipes goroutines use to pass data — "don't share memory; send messages."

```go
ch := make(chan int)         // unbuffered: send BLOCKS until someone receives
buf := make(chan string, 10) // buffered: doesn't block until 10 items pile up

go func() { ch <- 42 }()     // send (arrow into channel)
value := <-ch                // receive (arrow out of channel)

// The producer closes; the consumer ranges until closed:
go func() {
    for i := 0; i < 5; i++ {
        ch <- i
    }
    close(ch)                // "no more coming!"
}()
for v := range ch {          // loops until channel closed
    fmt.Println(v)
}
```

Mental model: an unbuffered channel is a **handshake** (both sides must show up); a buffered channel is a **mailbox** (drop it and go, until the box is full).

**👐 Try it now:** Goroutine A sends numbers 1–10 into a channel and closes it. Main ranges over the channel, printing squares. ~15 lines. This "generator" shape appears in all Go code.

**🎯 Done when:** your squares print AND you can say which line would deadlock if you removed the `go` keyword. (Send on an unbuffered channel with nobody receiving = both sides waiting forever.)

- [ ] Quest 2 complete

---

## Quest 3: `select` ⏱️ ~20 min

**One sentence:** `select` is a `switch` for channels — whichever channel is ready first, wins.

```go
select {
case msg := <-ch1:
    fmt.Println("ch1 spoke first:", msg)
case msg := <-ch2:
    fmt.Println("ch2 spoke first:", msg)
}

// THE timeout pattern — memorize this shape, you'll use it forever:
select {
case result := <-ch:
    fmt.Println("got:", result)
case <-time.After(5 * time.Second):
    fmt.Println("too slow, moving on ⏰")
}
```

**👐 Try it now:** Make a goroutine that sleeps a random 0–3 seconds then sends "done". Use `select` with a 2-second `time.After`. Run it 5 times — sometimes it finishes, sometimes it times out. You've built your first race (the fun kind).

**🎯 Done when:** you've seen both outcomes fire.

- [ ] Quest 3 complete

---

## Quest 4: WaitGroup & Mutex ⏱️ ~20 min

**One sentence:** `WaitGroup` = "wait until all N workers finish"; `Mutex` = "one goroutine touches this data at a time."

```go
// WaitGroup — the proper fix for the Quest 1 gotcha:
var wg sync.WaitGroup
for i := 0; i < 5; i++ {
    wg.Add(1)               // +1 before launching
    go func(n int) {
        defer wg.Done()     // -1 when finished
        fmt.Println(n)
    }(i)
}
wg.Wait()                   // block until counter hits 0

// Mutex — when goroutines share data:
type SafeCounter struct {
    mu    sync.Mutex
    count int
}

func (c *SafeCounter) Increment() {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.count++
}
```

**👐 Try it now:** 1000 goroutines each increment a plain `int` counter, then print it. It'll probably be less than 1000 (!!). Wrap it in a mutex → exactly 1000. You just witnessed and fixed a real race condition.

**🎯 Done when:** you got a wrong number, then a right one, and know why.

- [ ] Quest 4 complete

---

## Quest 5: Context — the "everyone stop" button ⏱️ ~25 min

**One sentence:** A `context.Context` is a cancellation signal you pass down through function calls, so timeouts and Ctrl+C can stop *everything* cleanly — every serious Go function takes one as its first argument.

```go
// Give the whole operation 5 seconds, total:
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

// Workers check the "should I stop?" channel:
func longOperation(ctx context.Context) error {
    for {
        select {
        case <-ctx.Done():
            return ctx.Err() // context.DeadlineExceeded or context.Canceled
        default:
            // do a slice of work
        }
    }
}

// HTTP requests respect context natively:
req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
```

**👐 Try it now:** Write `longOperation` that prints "working..." every 500ms. Call it with a 2-second timeout context. Watch it work 4 times then stop itself with `context deadline exceeded`. That's graceful shutdown — a genuinely professional skill.

**🎯 Done when:** your worker stops itself without you killing the program.

- [ ] Quest 5 complete

---

## Quest 6: The Worker Pool 🌟 ⏱️ ~25 min

**One sentence:** N workers pull jobs from one channel and push results to another — this single pattern powers CI systems, web crawlers, and Kubernetes controllers.

```go
jobs := make(chan int, 100)
results := make(chan int, 100)

// 3 workers, all eating from the same jobs channel:
var wg sync.WaitGroup
for w := 1; w <= 3; w++ {
    wg.Add(1)
    go func(id int) {
        defer wg.Done()
        for job := range jobs {           // each worker grabs the next available job
            results <- job * 2
        }
    }(w)
}

for j := 1; j <= 9; j++ { jobs <- j }     // feed the pool
close(jobs)                                // "that's all the work"
wg.Wait()
close(results)

for r := range results { fmt.Println(r) }
```

**👐 Try it now:** Type this out (don't paste — this one's worth having in your fingers). Add a print inside the worker showing which worker took which job. Watch the jobs get distributed unevenly. That's load balancing, emerging for free.

**🎯 Done when:** you can trace where `close(jobs)` matters. (It's what makes the workers' `range` loops end.)

- [ ] Quest 6 complete 🌟

---

## Quest 7: The Race Detector ⏱️ ~15 min

**One sentence:** Add `-race` to any run/test command and Go will *catch concurrency bugs for you* — it's a cheat code most languages don't have.

```bash
go run -race main.go
go test -race ./...
```

**👐 Try it now:** Take your buggy (pre-mutex) counter from Quest 4 and run it with `-race`. Enjoy the giant WARNING with exact line numbers of the crime scene. Now run the fixed version — silence.

**🎯 Done when:** you've made the race detector yell at you once on purpose. From now on, always test with `-race`.

- [ ] Quest 7 complete

---

## 🏗️ Boss Fight: Website Health Checker ⏱️ ~60–90 min (fine to split across days)

Build a concurrent uptime checker — a real tool you can actually use.

**The spec:**
1. Hardcode ~10 URLs (mix real ones with a fake like `https://this-is-not-real-12345.com`)
2. A worker pool (3 workers) fetches them with `http.Get` (Quest 6)
3. Each check has a 5-second timeout via context (Quests 3+5)
4. Results (URL, status code or error, response time) come back on a results channel (Quest 2)
5. Main prints a little report: `🟢 https://go.dev 200 (183ms)` / `🔴 https://fake.com — timeout`
6. Run it with `-race` (Quest 7). Clean = victory.

**Session split:** ① fetch one URL with timeout, ② wrap in worker pool, ③ pretty report + `-race` pass.

**🎯 Done when:** mixed 🟢/🔴 report prints, program exits cleanly, `-race` says nothing.

- [ ] 🏆 Boss down — **commit:** `git commit -am "Module 03: concurrency achieved, sanity intact 🔥"`

---

## 🧪 Optional Side Quests

- **Pipeline** (~20 min): `generate → square → print`, each stage a goroutine connected by channels.
- **Pub/Sub** (~40 min): topics, multiple subscribers each with their own channel, unsubscribe support.
- **Rate limiter** (~40 min): token bucket, thread-safe, context-aware. (Preview: `time.Ticker` is your friend.)

---

## 😵 Overwhelmed? Totally normal — this is THE hard module

Minimum viable path: Quests 1, 2, 4, 6 + boss fight. Skip select/context for now — the boss fight can use a plain `http.Get` without timeouts, and Module 06 will re-teach context when you actually need it.

Also allowed: do one quest per day for a week. That's a *great* pace for this module.

---

## 📚 If you want more

- [Go by Example: Goroutines](https://gobyexample.com/goroutines) · [Channels](https://gobyexample.com/channels) · [Worker Pools](https://gobyexample.com/worker-pools)
- 🎥 [Understanding Channels — Kavya Joshi](https://www.youtube.com/watch?v=KBZlN0izeiY) — best 30 min you'll spend on this topic
- 📖 "Concurrency in Go" by Katherine Cox-Buday — when you want depth later

---

## ➡️ Next up

**[04-testing](../04-testing/)** — short, satisfying module. Or if you're itching to build something visible, it's officially fine to jump to **[05-cli-tools](../05-cli-tools/)** and circle back to testing after.
