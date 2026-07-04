# Go for Infrastructure Engineering 🚀

> **The goal:** You, writing the same kind of Go code that powers Docker, Kubernetes, and Terraform. Not someday. In small, fun chunks, starting today.

This is a hands-on curriculum rebuilt for **brains that need momentum, not marathons**. Every module gives you something running in the first 5 minutes, breaks work into 15–25 minute quests, and tells you exactly when you're done.

---

## ⚡ Start RIGHT NOW (2 minutes)

Don't read the rest of this page yet. Do this first:

```bash
# Got Go? (any version 1.21+ is fine)
go version

# No? One line:
# macOS:  brew install go
# Linux:  sudo snap install go --classic   (or see go.dev/dl)
```

Then run your first program without even creating a file:

```bash
cat << 'EOF' > /tmp/hello.go
package main

import "fmt"

func main() {
    fmt.Println("I'm learning the language that runs Kubernetes. 😤")
}
EOF
go run /tmp/hello.go
```

**Did it print? Congratulations, you've started.** Starting is the hardest part and it's already behind you. Now go open [Module 01](./01-go-fundamentals/) and do its 5-minute quick win — or keep reading to see how this whole thing works.

---

## 🧠 The ADHD Operating Manual (read this once)

This curriculum is designed around a few rules. They're not suggestions — they're the system:

### Rule 1: Sessions, not weeks
There is **no schedule** here. No "Week 3-4". A "session" is 15–25 minutes of doing one quest. Some days you'll do three sessions, some weeks you'll do zero. **Both are fine.** The only failure state is deleting the repo.

### Rule 2: The 25-minute contract
Never plan to sit down for "a few hours of studying." That plan dies every time. Instead:
1. Set a timer for 25 minutes.
2. Do ONE quest (each module lists them with time estimates).
3. When the timer rings, you're allowed to stop — **even mid-sentence**. Tick the box, close the laptop, feel good.

If you hit hyperfocus and want to keep going? Great, ride the wave. But you never *owe* more than 25 minutes.

### Rule 3: The re-entry ritual (for when you vanish for 2 weeks)
You *will* disappear for a while at some point. That's not falling off the wagon — it's just how it goes. When you come back:
1. **Do NOT restart from Module 01.** Restarting from the beginning is how people do Module 01 five times and quit. You still know what a variable is.
2. Open the last module you touched, find the last unticked box.
3. Do the module's "🚀 Quick Win" again as a warm-up (it takes 5 minutes and reminds your hands what Go feels like).
4. Continue from the unticked box.

### Rule 4: Boredom is a signal, not a sin
Bored of a module? You have official permission to:
- **Skip to the mini-project** and learn the concepts by getting stuck.
- **Jump ahead** to a shinier module (the "Minimum Path" below shows what actually depends on what).
- **Switch modules entirely.** Half-finished modules are fine. This is a video game with side quests, not a novel.

### Rule 5: Tick the boxes
Every module has small checkboxes. Ticking a box after 20 minutes of work is a real, physical dopamine hit — do not skip it. Commit the ticked README to git. Your commit history becomes your streak tracker, and streaks feel *good*:

```bash
git add -A && git commit -m "Module 03: survived channels ✅"
```

---

## 🗺️ The World Map

```
 PART 1: LEARN THE WEAPON        PART 2: FIGHT REAL SYSTEMS      PART 3: THE CONTAINER SAGA
 ┌──────────────────────┐        ┌──────────────────────┐        ┌──────────────────────┐
 │ 01 Go Fundamentals   │        │ 05 CLI Tools ⭐      │        │ 09 Docker            │
 │ 02 Go Intermediate   │  ───▶  │ 06 Networking        │  ───▶  │ 10 Kubernetes Basics │
 │ 03 Concurrency 🔥    │        │ 07 Files & OS        │        │ 11 K8s Controllers   │
 │ 04 Testing           │        │ 08 Databases         │        │ 12 K8s Operators 🏆  │
 └──────────────────────┘        └──────────────────────┘        └──────────────────────┘
                                                                            │
                              ┌──────────────────────┐                     ▼
                              │  CAPSTONE PROJECTS   │        ┌──────────────────────┐
                              │  (the victory lap)   │  ◀───  │ PART 4: POWER-UPS    │
                              └──────────────────────┘        │ 13 Prometheus        │
                                                              │ 14 Terraform/Pulumi  │
                                                              │ 15 Service Mesh      │
                              ⭐ = most fun    🔥 = hardest    🏆 = the boss fight
```

| # | Module | What you'll actually build | Vibe |
|---|--------|---------------------------|------|
| 01 | [Go Fundamentals](./01-go-fundamentals/) | A contact book & calculator | Gentle warm-up |
| 02 | [Go Intermediate](./02-go-intermediate/) | A task manager with real error handling | Where Go "clicks" |
| 03 | [Concurrency](./03-concurrency/) | A parallel web checker | Mind-bending, fun |
| 04 | [Testing](./04-testing/) | Bulletproof versions of your own code | Satisfying |
| 05 | [CLI Tools](./05-cli-tools/) | Your own `kubectl`-style command | ⭐ Very fun |
| 06 | [Networking](./06-networking/) | HTTP servers, a chat over TCP, gRPC | Powerful |
| 07 | [Files & OS](./07-file-system-os/) | A process manager & file watcher | Hacker vibes |
| 08 | [Databases](./08-databases/) | A URL shortener with Postgres & Redis | Practical |
| 09 | [Docker](./09-docker-containers/) | Control Docker *from Go code* | "Wait, I can do that?" |
| 10 | [Kubernetes Basics](./10-kubernetes-basics/) | Scripts that talk to a real cluster | The big leagues |
| 11 | [K8s Controllers](./11-kubernetes-controllers/) | A controller that heals your cluster | Wizardry |
| 12 | [K8s Operators](./12-kubernetes-operators/) | Your own `kind: MyThing` resource | 🏆 Boss fight |
| 13 | [Prometheus](./13-prometheus-observability/) | Dashboards for your own apps | Pretty graphs |
| 14 | [Terraform/Pulumi](./14-terraform-pulumi/) | Your own Terraform provider | Deep magic |
| 15 | [Service Mesh](./15-service-mesh/) | Envoy filters & traffic control | End-game content |
| 🏁 | [Capstone Projects](./projects/) | Portfolio pieces | The victory lap |

---

## 🏃 The Minimum Path (when motivation is low)

You do **not** need all 15 modules to be dangerous. If you only have limited fuel, spend it here:

```
01 → 02 → 03 → 05 → 06 → 09 → 10 → 11
```

That path alone = "person who can build infra tools in Go and work with Kubernetes." Modules 04, 07, 08, 12–15 are upgrades you can grab whenever they sound fun. (Do come back to 04 — Testing — before you write anything you care about.)

**Dependency cheat sheet** (what you *actually* need before jumping ahead):
- Want **05 CLI Tools**? Just 01–02.
- Want **09 Docker**? Just 01–03 + a bit of 06.
- Want **10–12 Kubernetes**? 01–03, 06, and 09 helps a lot.
- Want **13 Prometheus**? Just 01–02 + 06.

---

## 🛠️ Setup (one session, ~20 min, do it once)

```bash
# 1. Install Go 1.21+  (macOS: brew install go | Linux: see go.dev/dl)
go version

# 2. Editor: VS Code + the official "Go" extension. That's it.
#    (When prompted "Install Go tools?" click yes. Done.)

# 3. Optional power tools — grab later, not now:
go install github.com/go-delve/delve/cmd/dlv@latest    # debugger
go install honnef.co/go/tools/cmd/staticcheck@latest   # static analysis
```

> 🧠 **ADHD trap warning:** Configuring the perfect editor setup for 3 hours *feels* like progress but isn't. VS Code + Go extension, defaults, move on. You can rice your setup as a reward after Module 03.

---

## 📊 Progress Tracker

Tick as you go. Half-done modules count — tick the sub-boxes inside each module.

- [ ] 01 Fundamentals · [ ] 02 Intermediate · [ ] 03 Concurrency · [ ] 04 Testing
- [ ] 05 CLI · [ ] 06 Networking · [ ] 07 Files/OS · [ ] 08 Databases
- [ ] 09 Docker · [ ] 10 K8s Basics · [ ] 11 Controllers · [ ] 12 Operators
- [ ] 13 Prometheus · [ ] 14 Terraform · [ ] 15 Service Mesh · [ ] 🏁 Capstone

---

## 📚 Resources (bookmark, don't binge)

- [A Tour of Go](https://go.dev/tour/) — interactive, great for 10-minute sessions
- [Go by Example](https://gobyexample.com/) — the "how do I do X again?" site
- [Learn Go with Tests](https://quii.gitbook.io/learn-go-with-tests/) — free book, small chapters
- Community: [Gophers Slack](https://gophers.slack.com/) · [r/golang](https://reddit.com/r/golang)

---

**Your next click: [01-go-fundamentals](./01-go-fundamentals/) → do the Quick Win. 5 minutes. Go.**
