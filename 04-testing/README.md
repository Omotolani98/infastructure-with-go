# Module 04: Testing ✅

> **The pitch:** Testing in Go is weirdly satisfying — it's built into the language, there's zero setup, and every green `PASS` is a tiny dopamine pellet. This is also the shortest module in Part 1. You can genuinely finish it in a weekend of short sessions.

**⏱️ Total: ~3–4 hours in 15–25 min quests.**

**You need:** Modules 01–02. (Module 03 only for the last quest, which is optional.)

---

## 🚀 Quick Win (5 minutes — your first green PASS)

```bash
mkdir -p ~/go-quests/04 && cd ~/go-quests/04
go mod init quests/04
cat << 'EOF' > math.go
package main

func Add(a, b int) int { return a + b }
EOF
cat << 'EOF' > math_test.go
package main

import "testing"

func TestAdd(t *testing.T) {
    if got := Add(2, 3); got != 5 {
        t.Errorf("Add(2, 3) = %d; want 5", got)
    }
}
EOF
go test -v
```

```
=== RUN   TestAdd
--- PASS: TestAdd (0.00s)
PASS
```

That's the whole testing framework. A file ending in `_test.go`, a function starting with `Test`, and `go test`. No installs, no config, no YAML. ✅

> 🔁 **Back after a break?** `go test -v ./...` in your quest folder — watching old tests still pass is the warm-up. Then next unticked box.

---

## 🗺️ Quest Map

| Quest | Time | You get |
|-------|------|---------|
| 1. Test basics | ~15 min | PASS/FAIL, `t.Errorf` vs `t.Fatalf` |
| 2. Table-driven tests 🌟 | ~25 min | THE Go testing pattern |
| 3. Fakes | ~25 min | Test code that talks to databases/APIs — without them |
| 4. HTTP testing | ~20 min | Test servers & clients with `httptest` |
| 5. Benchmarks & coverage | ~20 min | Speed numbers + pretty coverage maps |
| 6. Testing concurrent code | ~15 min | `-race` in tests (optional if you skipped Mod 03) |
| 🏗️ Boss fight | ~45 min | Armor-plate your Module 02 boss project |

---

## Quest 1: Test Basics ⏱️ ~15 min

**One sentence:** `t.Errorf` says "this is wrong, keep checking other things"; `t.Fatalf` says "this is so wrong there's no point continuing."

```go
func TestDivide(t *testing.T) {
    result, err := Divide(10, 2)
    if err != nil {
        t.Fatalf("unexpected error: %v", err) // Fatal: can't check result if err
    }
    if result != 5 {
        t.Errorf("Divide(10, 2) = %f; want 5", result) // Error: note it, continue
    }
}

// Don't forget the sad path — it's half the point:
func TestDivideByZero(t *testing.T) {
    if _, err := Divide(10, 0); err == nil {
        t.Error("expected error for division by zero, got none")
    }
}
```

```bash
go test ./...          # run everything
go test -v -run TestDivide   # verbose, just this test
```

**👐 Try it now:** Write `Divide` + both tests above. Then **break `Divide` on purpose** and enjoy how precisely the failure message points at the crime.

**🎯 Done when:** you've seen both a real PASS and a real FAIL.

- [ ] Quest 1 complete

---

## Quest 2: Table-Driven Tests 🌟 ⏱️ ~25 min

**One sentence:** Instead of copy-pasting test functions, you write ONE loop over a slice of cases — this is how the entire Go standard library is tested.

```go
func TestAdd(t *testing.T) {
    tests := []struct {
        name     string
        a, b     int
        expected int
    }{
        {"positives", 2, 3, 5},
        {"negatives", -2, -3, -5},
        {"zeros", 0, 0, 0},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            if got := Add(tt.a, tt.b); got != tt.expected {
                t.Errorf("Add(%d, %d) = %d; want %d", tt.a, tt.b, got, tt.expected)
            }
        })
    }
}
```

The joy of this pattern: **adding a test case = adding one line.** Found a bug? Add the failing case, fix the code, watch it go green. That loop is addictive in the best way.

**👐 Try it now:** Write `IsPalindrome(s string) bool` and a table test with 6+ cases (`"racecar"`, `""`, `"go"`, one with spaces...). At least one case should surprise you.

**🎯 Done when:** `go test -v` shows a named subtest per case, like `TestIsPalindrome/racecar`.

- [ ] Quest 2 complete 🌟

---

## Quest 3: Fakes — testing the untestable ⏱️ ~25 min

**One sentence:** If your code depends on an *interface* (Module 02!), your tests can hand it a fake — no database, no network, no tears.

```go
// Production code depends on the interface, not the real thing:
type UserStore interface {
    GetUser(id string) (*User, error)
    SaveUser(user *User) error
}

// The fake: a map pretending to be a database. 15 lines. No libraries.
type FakeUserStore struct {
    users map[string]*User
}

func (f *FakeUserStore) GetUser(id string) (*User, error) {
    u, ok := f.users[id]
    if !ok {
        return nil, ErrNotFound
    }
    return u, nil
}

func (f *FakeUserStore) SaveUser(u *User) error {
    f.users[u.ID] = u
    return nil
}

// Test the real service against the fake store:
func TestCreateUser(t *testing.T) {
    store := &FakeUserStore{users: map[string]*User{}}
    service := NewUserService(store)

    user, err := service.CreateUser("alice", "alice@example.com")
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if _, err := store.GetUser(user.ID); err != nil {
        t.Errorf("user never made it to the store")
    }
}
```

This is *why* Quest 3 of Module 02 mattered. Interface in production code → fake in tests → fast, reliable tests forever.

**👐 Try it now:** Write a `Notifier` interface, a `FakeNotifier` that records messages into a slice, and test that your `alertOnFailure()` function actually sends the right message.

**🎯 Done when:** your test asserts on `fake.sentMessages` and passes.

- [ ] Quest 3 complete

---

## Quest 4: HTTP Testing ⏱️ ~20 min

**One sentence:** `httptest` gives you fake servers and fake requests, so you can test HTTP code with zero real network.

```go
// Testing a CLIENT: spin up a real-but-local server in one line
func TestAPIClient(t *testing.T) {
    server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte(`{"status":"ok"}`))
    }))
    defer server.Close()

    client := NewAPIClient(server.URL) // point client at the fake
    result, _ := client.GetStatus()
    if result.Status != "ok" {
        t.Errorf("got %s; want ok", result.Status)
    }
}

// Testing a HANDLER: fake request in, recorded response out
func TestHandler(t *testing.T) {
    req := httptest.NewRequest("GET", "/users/123", nil)
    rr := httptest.NewRecorder()

    http.HandlerFunc(GetUserHandler).ServeHTTP(rr, req)

    if rr.Code != http.StatusOK {
        t.Errorf("got status %d; want 200", rr.Code)
    }
}
```

**👐 Try it now:** Remember your Module 03 health checker? Write a test for its fetch function using `httptest.NewServer` — one server that returns 200, one that returns 500. No internet needed.

**🎯 Done when:** your tests pass in airplane mode. (Genuinely try it if you want — it's a fun flex.)

- [ ] Quest 4 complete

---

## Quest 5: Benchmarks & Coverage ⏱️ ~20 min

**One sentence:** Benchmarks give you speed numbers, coverage gives you a colored map of what your tests actually touch — both are one command away.

```go
func BenchmarkAdd(b *testing.B) {
    for i := 0; i < b.N; i++ {  // Go picks N for you, don't worry about it
        Add(1, 2)
    }
}
```

```bash
go test -bench=. -benchmem     # speed + memory allocations
go test -coverprofile=c.out && go tool cover -html=c.out   # THE fun one
```

That last command opens your code in a browser with **green = tested, red = untested**. It's basically a video-game minimap of your test suite.

**👐 Try it now:** Benchmark string concatenation with `+` in a loop vs `strings.Builder` on 1000 pieces. The difference will be comically large. Then run the coverage map on your quest folder and gawk at the red bits.

**🎯 Done when:** you've seen the HTML coverage map and one shocking benchmark number.

- [ ] Quest 5 complete

---

## Quest 6: Testing Concurrent Code ⏱️ ~15 min (skip if you skipped Module 03)

**One sentence:** Same tests, plus `-race`, plus timeouts so a deadlock fails the test instead of hanging it.

```go
func TestConcurrentAccess(t *testing.T) {
    counter := NewSafeCounter()
    var wg sync.WaitGroup
    for i := 0; i < 100; i++ {
        wg.Add(1)
        go func() { defer wg.Done(); counter.Increment() }()
    }
    wg.Wait()
    if counter.Value() != 100 {
        t.Errorf("got %d; want 100", counter.Value())
    }
}
```

```bash
go test -race ./...   # from now on, this is just how you run tests
```

**🎯 Done when:** your SafeCounter from Module 03 passes this test under `-race`.

- [ ] Quest 6 complete

---

## 🏗️ Boss Fight: Armor-Plate Baby Kubernetes ⏱️ ~45 min

Go back to your Module 02 resource manager and give it a real test suite. Testing *your own* code hits different — you'll find at least one actual bug. (Everyone does. It's a rite of passage.)

**The spec:**
1. Table-driven tests for `Add` / `Get` / `Delete` (happy paths + "not found" + "duplicate add")
2. Use `errors.Is(err, ErrNotFound)` in your assertions
3. A test helper `newTestManager(t *testing.T)` that pre-loads test resources (use `t.Helper()`)
4. Run the coverage map. Get the core files mostly green — **don't chase 100%, that's a trap**. 70–80% and every error path tested beats 100% any day.

**🎯 Done when:** `go test -cover` runs green on your Module 02 project and found-and-fixed at least one surprise.

- [ ] 🏆 Boss down — **commit:** `git commit -am "Module 04: my code has armor now 🛡️"`

---

## 🧪 Optional Side Quests

- **Benchmark duel** (~20 min): map access with vs without pre-allocated size; JSON marshal vs manual `fmt.Sprintf`.
- **REST API test suite** (~40 min): a tiny users API (GET/POST) tested entirely with `httptest`. Great prep for Module 06.

---

## 😵 Overwhelmed? The minimum viable module

Quests 1 + 2 and call it done. Table-driven tests are 80% of real-world Go testing. Fakes and httptest will re-appear naturally in Modules 05–06 when you actually need them.

---

## 📚 If you want more

- [Learn Go with Tests](https://quii.gitbook.io/learn-go-with-tests/) — free book, tiny chapters, ideal for 15-min sessions
- [Prefer table driven tests — Dave Cheney](https://dave.cheney.net/2019/05/07/prefer-table-driven-tests)
- [testify](https://github.com/stretchr/testify) — the assertion library you'll meet in most real codebases

---

## ➡️ Next up

🎉 **That's Part 1 done. You can write real Go.** Next is the fun zone:

**[05-cli-tools](../05-cli-tools/)** — build your own `kubectl`-style CLI with subcommands and flags. The most immediately-gratifying module in the whole curriculum.
