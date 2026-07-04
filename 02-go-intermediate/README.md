# Module 02: Go Intermediate 🧩

> **The pitch:** This is the module where Go stops being "syntax I'm memorizing" and becomes "a machine I can build things with." Structs + interfaces are literally how Kubernetes models the entire universe — after this you can *read Kubernetes source code* and recognize the patterns.

**⏱️ Total: ~5–7 hours in 15–25 min quests. One quest per sitting is a perfectly good pace.**

**You need:** Module 01 quests 1, 2, 4 (that's it — if you skipped the rest, no problem).

---

## 🚀 Quick Win (5 minutes — do this first)

```bash
mkdir -p ~/go-quests/02 && cd ~/go-quests/02
go mod init quests/02
cat << 'EOF' > main.go
package main

import "fmt"

type Server struct {
    Name string
    Port int
    Up   bool
}

func (s Server) Status() string {
    if s.Up {
        return "🟢 " + s.Name + " is UP"
    }
    return "🔴 " + s.Name + " is DOWN"
}

func main() {
    fleet := []Server{
        {Name: "web-01", Port: 8080, Up: true},
        {Name: "db-01", Port: 5432, Up: false},
    }
    for _, s := range fleet {
        fmt.Println(s.Status())
    }
}
EOF
go run main.go
```

You just defined a type with behavior attached — a struct with a method. That's the core move of this entire module. ✅

> 🔁 **Back after a break?** Re-run this, then jump to your first unticked box. No re-reading.

---

## 🗺️ Quest Map

| Quest | Time | You get |
|-------|------|---------|
| 1. Structs | ~20 min | Model anything (servers, pods, configs) |
| 2. Methods | ~20 min | The value-vs-pointer receiver mystery, solved |
| 3. Interfaces 🌟 | ~25 min | Go's superpower. THE big idea of the language |
| 4. Real error handling | ~25 min | Wrapping, `errors.Is/As`, custom errors |
| 5. Embedding | ~15 min | Composition — how Go "inherits" without inheritance |
| 6. Custom types & enums | ~15 min | `StatusRunning`-style enums with `iota` |
| 7. Project layout | ~10 min | `cmd/`, `internal/`, `pkg/` — just a folder pattern |
| 🏗️ Boss fight | ~60 min | A mini resource manager (baby Kubernetes) |

---

## Quest 1: Structs ⏱️ ~20 min

**One sentence:** A struct is a bundle of named fields — it's how Go models *everything* (a Pod in Kubernetes is just a big struct).

```go
type Server struct {
    Name     string
    IP       string
    Port     int
    IsActive bool
}

s := Server{Name: "web-01", IP: "10.0.0.5", Port: 8080, IsActive: true}
s2 := Server{Name: "db-01"}  // unset fields = zero values (0, "", false)

// Struct tags — metadata used by JSON/YAML libraries. You'll see these EVERYWHERE in infra code:
type Pod struct {
    Name      string `json:"name" yaml:"name"`
    Namespace string `json:"namespace,omitempty"`
}
```

**👐 Try it now:** Define a `Container` struct (name, image, port) and a `Pod` struct that has a `[]Container`. Create a pod with two containers and print it with `fmt.Printf("%+v\n", pod)` — the `%+v` shows field names. Instantly satisfying.

**🎯 Done when:** you can look at that `json:"name"` tag and say "that's just a label a JSON library reads." (It is. No magic.)

- [ ] Quest 1 complete

---

## Quest 2: Methods ⏱️ ~20 min

**One sentence:** A method is a function glued to a type, and the ONLY decision is: value receiver (read-only copy) or pointer receiver (can modify the original).

```go
type Rectangle struct{ Width, Height float64 }

// Value receiver — gets a COPY. Reading? Use this.
func (r Rectangle) Area() float64 {
    return r.Width * r.Height
}

// Pointer receiver — gets the REAL one. Modifying? Must use this.
func (r *Rectangle) Scale(factor float64) {
    r.Width *= factor
    r.Height *= factor
}

rect := Rectangle{Width: 10, Height: 5}
fmt.Println(rect.Area()) // 50
rect.Scale(2)            // Go auto-takes the pointer for you
fmt.Println(rect.Area()) // 200
```

**The whole decision tree:** Does the method modify the struct, or is the struct big? → pointer receiver. Otherwise → either works; pick pointer if any other method already uses one (be consistent).

**👐 Try it now:** Add a `FullName()` method to your `Pod` from Quest 1 that returns `"namespace/name"`. Then add a `Restart()` method with a pointer receiver that increments a `Restarts int` field. Call it 3 times and print.

**🎯 Done when:** you change `Restart()` to a *value* receiver, watch the counter stay at 0, and understand why. (It modified a copy!) Change it back.

- [ ] Quest 2 complete

---

## Quest 3: Interfaces 🌟 ⏱️ ~25 min — THE big one

**One sentence:** An interface says "I need something that can do X" — and any type that has the right methods satisfies it *automatically*, no `implements` keyword, nothing.

```go
// "I accept anything that can Read."
type Reader interface {
    Read(p []byte) (n int, err error)
}

// This type never mentions Reader... but it IS one, because it has the method:
type FileReader struct{ filename string }

func (f *FileReader) Read(p []byte) (n int, err error) {
    // ...
    return len(p), nil
}

// Now this function works with files, networks, buffers, anything Read-able:
func processData(r Reader) error {
    buf := make([]byte, 1024)
    _, err := r.Read(buf)
    return err
}
```

**Why this is the superpower:** in your tests you pass a fake; in production you pass the real thing; the function can't tell the difference. Kubernetes, Docker, and Terraform are interfaces all the way down.

Two smaller tools in the same box:

```go
// any (a.k.a. interface{}) = "literally anything" — use sparingly
func printAnything(v any) { fmt.Printf("%T: %v\n", v, v) }

// Type switch = "okay, what did I actually get?"
switch v := v.(type) {
case string:
    fmt.Println("a string of length", len(v))
case int:
    fmt.Println("an int:", v)
}
```

**👐 Try it now (this is the exercise that makes it click):** Define `type Notifier interface { Notify(msg string) error }`. Implement it twice: `EmailNotifier` and `SlackNotifier` (both just Printf something). Write ONE function `alertEveryone(n []Notifier, msg string)` and pass it both. One function, two behaviors, zero if-statements.

**🎯 Done when:** you get a little chill realizing the function never knew which notifier it had.

- [ ] Quest 3 complete 🌟

---

## Quest 4: Real Error Handling ⏱️ ~25 min

**One sentence:** Production Go errors are like a paper trail — each layer adds context with `%w`, and `errors.Is`/`errors.As` let you dig back through it.

```go
// Add context as errors bubble up — %w means "wrap, keep the original inside":
func readConfig(path string) (Config, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return Config{}, fmt.Errorf("reading config %s: %w", path, err)
    }
    // ...
}
// Error prints as: reading config /etc/app.yaml: open /etc/app.yaml: no such file or directory
// A free stack-trace-lite, built from context. Chef's kiss.

// Ask "is this fundamentally a not-found error?" even through wrapping:
if errors.Is(err, os.ErrNotExist) { ... }

// Sentinel errors — package-level "well-known" errors:
var ErrNotFound = errors.New("resource not found")

// Custom error types when you need structured data in the error:
type ValidationError struct {
    Field, Message string
}
func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation failed on %s: %s", e.Field, e.Message)
}

// And errors.As fishes the typed error out of a wrapped chain:
var vErr *ValidationError
if errors.As(err, &vErr) {
    fmt.Println("bad field:", vErr.Field)
}
```

**👐 Try it now:** Write `getUser(id string)` that returns `ErrNotFound` for unknown ids, and a caller that wraps it (`fmt.Errorf("loading profile: %w", err)`), and a top level that detects it with `errors.Is` and prints "404". Three layers, one paper trail.

**🎯 Done when:** you can say out loud what `%w` does differently from `%v`. (`%w` keeps the original error retrievable; `%v` just stringifies it.)

- [ ] Quest 4 complete

---

## Quest 5: Embedding ⏱️ ~15 min

**One sentence:** Drop a type *inside* a struct with no field name and its fields/methods get promoted — that's Go's whole answer to inheritance.

```go
type Address struct{ Street, City string }

type Person struct {
    Name string
    Address        // embedded — no field name!
}

p := Person{Name: "Alice", Address: Address{City: "Lagos"}}
fmt.Println(p.City)  // "Lagos" — promoted straight through 😎

// Works with behavior too:
type Logger struct{}
func (l *Logger) Log(msg string) { fmt.Println("LOG:", msg) }

type Service struct {
    *Logger        // embed
    name string
}
s := &Service{Logger: &Logger{}, name: "api"}
s.Log("service started")  // Log came along for free
```

**👐 Try it now:** Make a `Metadata` struct (Name, Namespace, Labels) and embed it in both `Pod` and `Deployment`. Congratulations — you've reinvented how Kubernetes actually structures its API types (`metav1.ObjectMeta`).

**🎯 Done when:** your `pod.Name` works without typing `pod.Metadata.Name`.

- [ ] Quest 5 complete

---

## Quest 6: Custom Types & Enums ⏱️ ~15 min

**One sentence:** You can make a new type out of any old type and hang methods on it — which is how Go does enums.

```go
type Status int

const (
    StatusPending Status = iota  // 0, and iota auto-increments...
    StatusRunning                // 1
    StatusCompleted              // 2
    StatusFailed                 // 3
)

func (s Status) String() string {
    return [...]string{"Pending", "Running", "Completed", "Failed"}[s]
}

fmt.Println(StatusRunning)  // prints "Running", not 1 — fmt calls String() for you
```

**👐 Try it now:** Give your `Pod` a `Phase Status` field, set it to `StatusRunning`, and print the pod. Seeing "Running" instead of `1` is weirdly delightful.

**🎯 Done when:** you can explain `iota` in one sentence. ("A counter that resets to 0 in each const block.")

- [ ] Quest 6 complete

---

## Quest 7: Project Layout ⏱️ ~10 min (read-only quest, no coding)

**One sentence:** Go projects follow a folder convention, and you only need to know three names.

```
myproject/
├── go.mod
├── cmd/myapp/main.go   # entry point(s) — tiny main functions
├── internal/           # private code — Go ENFORCES no outside imports
│   └── config/
└── pkg/                # code you're happy for others to import
    └── api/
```

That's it. `cmd/` for mains, `internal/` for "mine", `pkg/` for "shareable". You'll use this layout in Module 05.

- [ ] Quest 7 complete (easiest tick of your life)

---

## 🏗️ Boss Fight: Baby Kubernetes ⏱️ ~60 min (or 3×25 — it saves fine mid-way)

Build a **resource manager** — a tiny in-memory Kubernetes. This is the coolest thing you've built so far, and it's genuinely the same shape as the real one.

**The spec:**
1. A `Resource` interface: `GetName() string`, `GetKind() string`
2. Two types implementing it: `Pod` and `Service` (embed a shared `Metadata` struct — Quest 5!)
3. A `Manager` with `Add(r Resource) error`, `Get(kind, name string) (Resource, error)`, `List(kind string) []Resource`, `Delete(kind, name string) error`
4. `Get` on a missing resource returns a sentinel `ErrNotFound` (Quest 4!)
5. In `main()`: add 3 resources, list them, delete one, try to `Get` the deleted one and handle the error gracefully

**Session split if you need it:** ① types + interface, ② Manager Add/Get, ③ List/Delete + the demo in main.

**🎯 Done when:** your `main()` output shows adds, a list, and a graceful "pod web-01 not found" — no panics.

- [ ] 🏆 Boss down — **commit it:** `git commit -am "Module 02: built baby kubernetes 🍼☸️"`

---

## 🧪 Optional Side Quests (pick one only if you're having fun)

- **Storage interface** (~25 min): `Storage` interface with `Save/Load/Delete`; implement `MemoryStorage` (map). Bonus: `FileStorage` — same interface, real files. Same caller code works with both. Magic.
- **Config loader** (~25 min): load config from env vars with defaults; missing required value → custom error with the field name in it.

---

## 😵 Overwhelmed? The minimum viable module

Quests 1, 2, 3 + boss fight. Interfaces (Quest 3) is the one thing you cannot skip — it's the key to every module after this. Errors (Quest 4) will drill itself into you naturally forever.

---

## 📚 If you want more

- [Go by Example: Structs](https://gobyexample.com/structs) · [Interfaces](https://gobyexample.com/interfaces) · [Errors](https://gobyexample.com/errors)
- [How to use interfaces in Go](https://jordanorelli.com/post/32665860244/how-to-use-interfaces-in-go) — the classic essay
- [Error handling and Go](https://go.dev/blog/error-handling-and-go) — official blog

---

## ➡️ Next up

**[03-concurrency](../03-concurrency/)** — goroutines and channels. The famous one. The reason Go exists. Its Quick Win launches 5 concurrent workers in 10 lines and it *will* make you grin.
