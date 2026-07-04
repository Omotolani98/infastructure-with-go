# Module 01: Go Fundamentals 🐹

> **The pitch:** By the end of this module you'll write real Go programs — the same building blocks used in Docker and Kubernetes source code. It's easier than you think; Go was *designed* to be small.

**⏱️ Total: ~4–6 hours, chopped into 15–25 min quests. You never need more than 25 minutes at a time.**

---

## 🚀 Quick Win (5 minutes — do this before anything else)

```bash
mkdir -p ~/go-quests/01 && cd ~/go-quests/01
go mod init quests/01
cat << 'EOF' > main.go
package main

import "fmt"

func main() {
    skills := []string{"Docker", "Kubernetes", "Terraform"}
    for i, s := range skills {
        fmt.Printf("Day %d: I will understand how %s works under the hood\n", i+1, s)
    }
}
EOF
go run main.go
```

You just used a slice, a loop, and formatted printing — three of the seven things this whole module teaches. **You're already 40% less scared of Go than 5 minutes ago.** ✅

> 🔁 **Coming back after a break?** Re-run the Quick Win as a warm-up, then jump to your first unticked box below. Do NOT re-read the whole page.

---

## 🗺️ Quest Map

| Quest | Time | You get |
|-------|------|---------|
| 1. Variables & types | ~20 min | Can declare anything |
| 2. Functions | ~20 min | The `(result, error)` pattern — Go's signature move |
| 3. Control flow | ~15 min | if / for / switch (there's only one loop!) |
| 4. Slices & maps | ~25 min | The two collections you'll use daily |
| 5. Pointers | ~20 min | The `&` and `*` mystery, solved |
| 6. Packages | ~15 min | Organize code like a real project |
| 🏗️ Boss fight | ~45 min | Build a contact book |

---

## Quest 1: Variables & Types ⏱️ ~20 min

**The idea in one sentence:** Go makes you say what type things are, and in exchange the compiler catches your bugs before they run.

```go
// The verbose way
var name string = "gopher"
var age int = 10

// The way everyone actually writes it (inside functions):
count := 42          // Go figures out it's an int
message := "hello"   // string

// Constants
const MaxConnections = 100
const (
    StatusOK    = 200
    StatusError = 500
)
```

Types you'll actually use 95% of the time: `int`, `float64`, `string`, `bool`, `byte`. Ignore the rest (`int8`, `complex128`...) until something forces you to care.

**👐 Try it right now:** In your `main.go`, declare a `name`, an `age`, and a `caffeinated bool`, and print them with `fmt.Printf("%s is %d and caffeinated=%v\n", ...)`. Run it.

**🎯 Done when:** you can explain to a rubber duck why `x := 5` only works inside a function. (Answer: `:=` is shorthand that's only legal in function bodies.)

- [ ] Quest 1 complete

---

## Quest 2: Functions & the Famous Error Pattern ⏱️ ~20 min

**The idea in one sentence:** Go functions can return multiple values, and the whole language revolves around returning `(result, error)`.

```go
// Multiple return values — THE Go pattern. You'll write this 10,000 times:
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil   // nil error = "everything is fine"
}

// And you'll consume it like this:
result, err := divide(10, 2)
if err != nil {
    log.Fatal(err)   // handle the sad path FIRST, then continue
}
fmt.Println(result)

// Variadic (any number of args):
func sum(nums ...int) int {
    total := 0
    for _, n := range nums {
        total += n
    }
    return total
}
```

**👐 Try it right now:** Write `divide` yourself, call it with `b = 0`, and watch your error print. Congratulations — you just wrote more robust code than most Python scripts.

**🎯 Done when:** `if err != nil` feels less like noise and more like a seatbelt.

- [ ] Quest 2 complete

---

## Quest 3: Control Flow ⏱️ ~15 min

**The idea in one sentence:** Go has `if`, `switch`, and exactly ONE loop keyword — `for` does everything.

```go
// for is while, is forever, is foreach:
for i := 0; i < 10; i++ {}        // classic
for count < 100 {}                 // "while" loop
for {}                             // infinite (break to escape)
for i, v := range mySlice {}       // foreach with index+value

// if can run a statement first — you'll see this EVERYWHERE:
if err := doSomething(); err != nil {
    return err
}

// switch doesn't fall through (no break needed!):
switch day {
case "Friday":
    fmt.Println("almost there")
default:
    fmt.Println("grind continues")
}
```

**👐 Try it right now:** FizzBuzz. 1–100, multiples of 3 → "Fizz", 5 → "Buzz", both → "FizzBuzz". Timebox: 10 minutes. It's a rite of passage, not a test.

**🎯 Done when:** FizzBuzz runs. Any solution counts. Ugly counts.

- [ ] Quest 3 complete

---

## Quest 4: Slices & Maps ⏱️ ~25 min

**The idea in one sentence:** Slices are growable lists, maps are dictionaries — these two carry 90% of all Go data.

```go
// Slices
slice := []int{1, 2, 3}
slice = append(slice, 4)      // grow (append RETURNS the new slice — assign it!)
part := slice[1:3]            // [2, 3]
fmt.Println(len(slice))       // 4

// Maps
ages := map[string]int{"alice": 30}
ages["bob"] = 25              // add/update
delete(ages, "alice")         // remove
age, ok := ages["carol"]      // ok=false → not there. The "comma ok" idiom.
```

⚠️ **The one gotcha that bites everyone:** `append` may return a *new* slice. Always write `slice = append(slice, x)`, never just `append(slice, x)`.

**👐 Try it right now:** Build a word counter — split a sentence with `strings.Fields(text)`, count words into a `map[string]int`, print the map. ~10 lines total.

**🎯 Done when:** your word counter prints `map[go:2 is:1 fun:1]` or similar.

- [ ] Quest 4 complete

---

## Quest 5: Pointers (less scary than the internet says) ⏱️ ~20 min

**The idea in one sentence:** `&x` means "the address of x", `*p` means "the thing at that address" — that's the entire topic.

```go
x := 10
p := &x          // p points to x
*p = 20          // change x through the pointer
fmt.Println(x)   // 20 😲

// Why care? So functions can modify the caller's value:
func increment(val *int) {
    *val++
}
count := 5
increment(&count)
fmt.Println(count) // 6
```

When to use pointers: ① a function needs to *modify* its argument, ② a struct is big and copying it is wasteful. That's basically it at this stage.

**👐 Try it right now:** Write `increment`, call it, print the result. Then remove the `*`s and `&`s and watch it silently do nothing — now you *feel* the difference.

**🎯 Done when:** the broken (pointer-free) version's behavior doesn't surprise you.

- [ ] Quest 5 complete

---

## Quest 6: Packages ⏱️ ~15 min

**The idea in one sentence:** Uppercase = public, lowercase = private, and that's Go's entire visibility system.

```go
// mypackage/helper.go
package mypackage

func PublicFunction() {}   // exported (capital P) — other packages can call it
func privateFunction() {}  // unexported — internal only

// Importing:
import (
    "fmt"                        // standard library
    "github.com/spf13/cobra"     // external (go get fetches it)
    _ "github.com/lib/pq"        // blank import: runs its setup, that's all
)
```

**👐 Try it right now:** Make a `greetings/` folder next to `main.go` with a `Hello(name string) string` function, import it as `quests/01/greetings`, and call it from `main`.

**🎯 Done when:** your two-package program compiles and runs.

- [ ] Quest 6 complete

---

## 🏗️ Boss Fight: The Contact Book ⏱️ ~45 min (or 2×25)

Build an in-memory contact book. This uses **every quest above** — that's the point.

**The spec (keep it this small):**
- A contact = name, email, phone (hint: start with `map[string]Contact`... or three slices, whatever works)
- Add a contact, search by name, list all, delete one
- Hardcode a few test calls in `main()` — no user input needed, that's a later module

**Stuck fast? Good — that's the mechanism.** 15 minutes of being stuck teaches more than an hour of reading. But if you're stuck *and frustrated*, look up exactly one thing on [Go by Example](https://gobyexample.com/) and keep moving.

**🎯 Done when:** you can add 3 contacts, delete 1, and list the remaining 2. Print statements as proof. Ship it, don't polish it.

- [ ] 🏆 Boss fight complete — **commit it:** `git add -A && git commit -m "Module 01 boss down 🎉"`

---

## 🧪 Optional Side Quests (pick ANY ONE if you want extra reps — skip freely)

- **Calculator** (~20 min): two numbers + operator in, `(result, error)` out. Division by zero returns an error, not a crash.
- **Number cruncher** (~20 min): hardcoded slice of numbers → print sum, min, max, average.
- **Temperature converter** (~25 min): Celsius ↔ Fahrenheit ↔ Kelvin with functions for each direction.

---

## 😵 Overwhelmed? The minimum viable module

Do Quests 1, 2, 4 + the boss fight. Skip 3, 5, 6 — they'll get reinforced constantly in Module 02 anyway. Then move on **without guilt**.

---

## 📚 If you want more (bookmark, don't binge)

- [A Tour of Go](https://go.dev/tour/) — interactive, perfect for 10-min sessions
- [Go by Example](https://gobyexample.com/) — your "how do I do X" lookup site
- "Head First Go" by Jay McGavren — the most ADHD-friendly Go book that exists

---

## ➡️ Next up

**[02-go-intermediate](../02-go-intermediate/)** — structs and interfaces, i.e. where Go stops being "a syntax" and starts being *fun*. Its Quick Win takes 5 minutes. Go do just that much.
