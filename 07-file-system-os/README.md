# Module 07: Files & OS 🕵️

> **The pitch:** This is the "hacker vibes" module — reading files, spawning processes, catching signals, watching directories for changes. It's how Docker manipulates containers and how every dev tool with a `--watch` flag works. Bonus: it's the least abstract module in the curriculum. Everything here does something you can *see* on your own machine.

**⏱️ Total: ~5–6 hours in 15–25 min quests. Quests here are unusually independent — do them in any order that sounds fun.**

**You need:** Modules 01–03.

---

## 🚀 Quick Win (5 minutes — spy on your own filesystem)

```bash
mkdir -p ~/go-quests/07 && cd ~/go-quests/07
go mod init quests/07
cat << 'EOF' > main.go
package main

import (
    "fmt"
    "io/fs"
    "path/filepath"
)

func main() {
    var count int
    var bytes int64
    filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
        if err != nil || d.IsDir() {
            return nil
        }
        info, _ := d.Info()
        count++
        bytes += info.Size()
        return nil
    })
    fmt.Printf("🔍 %d files, %.1f KB — scanned in Go\n", count, float64(bytes)/1024)
}
EOF
go run main.go
# now aim it at something bigger — edit "." to "/usr/local" or your home dir 👀
```

You just walked a directory tree — the core move behind `du`, backup tools, and linters. ✅

> 🔁 **Back after a break?** Run the scanner on a random directory, then next unticked box. Quests here don't depend on each other much — pick whatever looks shiny.

---

## 🗺️ Quest Map

| Quest | Time | You get |
|-------|------|---------|
| 1. Files in & out | ~20 min | Read/write/append like it's nothing |
| 2. Walking & finding | ~20 min | Search entire directory trees |
| 3. Running commands 🌟 | ~25 min | Your Go code drives other programs |
| 4. Signals | ~15 min | Catch Ctrl+C like a professional |
| 5. Env vars | ~15 min | 12-factor config in 20 lines |
| 6. File watching | ~20 min | React to changes in real time |
| 🏗️ Boss fight | ~90 min | A process supervisor (mini-systemd!) |

---

## Quest 1: Files In & Out ⏱️ ~20 min

**One sentence:** For small files it's one-liners (`os.ReadFile`/`os.WriteFile`); for big files you stream line-by-line with a scanner.

```go
// The one-liners (fine for configs & small stuff):
data, err := os.ReadFile("config.yaml")
err = os.WriteFile("out.txt", []byte("hello"), 0644)

// Line-by-line for big files (doesn't load the whole thing):
file, err := os.Open("huge.log")
if err != nil { return err }
defer file.Close()

scanner := bufio.NewScanner(file)
for scanner.Scan() {
    line := scanner.Text()
    // ...
}

// Appending (the flag combo to memorize-ish):
f, _ := os.OpenFile("app.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
defer f.Close()
f.Write([]byte("new entry\n"))
```

**👐 Try it now:** Write a program that appends a timestamped line to `~/journal.txt` from a CLI arg: `go run . "did quest 1"`. You now have a one-line journaling tool. (ADHD bonus: capture thoughts without opening an app.)

**🎯 Done when:** running it three times gives three timestamped lines. `defer file.Close()` is in your muscle memory.

- [ ] Quest 1 complete

---

## Quest 2: Walking & Finding ⏱️ ~20 min

**One sentence:** `filepath.WalkDir` visits every file under a root and your callback decides what happens — including skipping whole directories.

```go
filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
    if err != nil {
        return err
    }
    if d.IsDir() && d.Name() == ".git" {
        return filepath.SkipDir          // don't even go in there
    }
    if !d.IsDir() && filepath.Ext(path) == ".go" {
        fmt.Println("found:", path)
    }
    return nil
})

// For simple cases, Glob is even less code:
matches, _ := filepath.Glob("*.log")
```

**👐 Try it now:** Build `bigfiles` — walks a directory, prints the 10 largest files with human-readable sizes. Run it on your home directory and discover what's eating your disk. (Genuinely useful output within 20 minutes of learning the API. That's the module in a nutshell.)

**🎯 Done when:** you found at least one file you forgot existed.

- [ ] Quest 2 complete

---

## Quest 3: Running Commands 🌟 ⏱️ ~25 min

**One sentence:** `os/exec` lets your Go program run other programs — which is secretly how half of all infrastructure tools work (yes, really, lots of them shell out to `git`/`kubectl`/`terraform`).

```go
// Simple: run, capture output
out, err := exec.Command("git", "status", "--short").Output()

// With a timeout — Module 03 context, back again:
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
out, err := exec.CommandContext(ctx, "sleep", "100").Output() // dies at 5s

// Streaming output live (for long-running commands):
cmd := exec.Command("ping", "-c", "5", "go.dev")
stdout, _ := cmd.StdoutPipe()
cmd.Start()
scanner := bufio.NewScanner(stdout)
for scanner.Scan() {
    fmt.Println("LIVE:", scanner.Text())
}
cmd.Wait()
```

**👐 Try it now:** Write `run-timed` — takes a command as args, runs it with live-streamed output, and prints the exit code and duration at the end. `go run . ping -c 3 go.dev`.

**🎯 Done when:** your wrapper streams output line-by-line *as it happens*, not all at once at the end.

- [ ] Quest 3 complete 🌟

---

## Quest 4: Signals ⏱️ ~15 min

**One sentence:** Ctrl+C sends SIGINT, Kubernetes sends SIGTERM before killing your pod, and catching them is a channel receive.

```go
sigChan := make(chan os.Signal, 1)
signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

fmt.Println("working... press Ctrl+C")
sig := <-sigChan
fmt.Printf("\ncaught %v — cleaning up properly 🧹\n", sig)
// close files, flush buffers, THEN exit
```

Fun fact you now understand: this is why `kubectl delete pod` usually takes a moment — the pod gets SIGTERM and ~30 seconds to do exactly this dance before SIGKILL ends the conversation.

**👐 Try it now:** A program that prints a counter every second and, on Ctrl+C, prints "saved progress at N" before exiting. Instant respect for every well-behaved daemon you've ever stopped.

**🎯 Done when:** Ctrl+C triggers your cleanup message instead of an abrupt death.

- [ ] Quest 4 complete

---

## Quest 5: Env Vars ⏱️ ~15 min

**One sentence:** `os.Getenv` + defaults = the entire "12-factor app" config pattern that containers are built on.

```go
func getEnvWithDefault(key, def string) string {
    if val := os.Getenv(key); val != "" {
        return val
    }
    return def
}

type Config struct {
    Host  string
    Port  int
    Debug bool
}

func loadConfig() Config {
    port, _ := strconv.Atoi(getEnvWithDefault("PORT", "8080"))
    debug, _ := strconv.ParseBool(getEnvWithDefault("DEBUG", "false"))
    return Config{
        Host:  getEnvWithDefault("HOST", "localhost"),
        Port:  port,
        Debug: debug,
    }
}
```

**👐 Try it now:** `loadConfig()` + print the result. Run it plain, then as `PORT=9999 DEBUG=true go run .`. This is exactly how your apps will read config inside Docker in Module 09.

**🎯 Done when:** the env var run prints different config than the plain run.

- [ ] Quest 5 complete

---

## Quest 6: File Watching ⏱️ ~20 min

**One sentence:** [fsnotify](https://github.com/fsnotify/fsnotify) pushes filesystem events into a channel — and suddenly you can build anything with `--watch` in its name.

```go
watcher, _ := fsnotify.NewWatcher()
defer watcher.Close()
watcher.Add(".")

for {
    select {
    case event := <-watcher.Events:
        if event.Op&fsnotify.Write == fsnotify.Write {
            fmt.Println("✏️  modified:", event.Name)
        }
    case err := <-watcher.Errors:
        fmt.Println("error:", err)
    }
}
```

**👐 Try it now:** Run it, then edit any file in that directory from another window and watch the events roll in. Then the combo move: on every `.go` file change, use Quest 3 to run `go build ./...` — **you just built a hot-reloader.** People download tools that do this.

**🎯 Done when:** saving a file triggers your reaction automatically.

- [ ] Quest 6 complete

---

## 🏗️ Boss Fight: Process Supervisor (mini-systemd) ⏱️ ~90 min

Build a supervisor that keeps processes alive — the core idea behind systemd, Docker's restart policies, and Kubernetes' restart loop, in miniature.

**The spec:**
1. Read a config of services to run — env vars or a simple file, your call (Quest 5): e.g. `SVC1="ping -i 2 go.dev"`, `SVC2="sleep 10"`
2. Start each service (Quest 3), streaming output prefixed with its name: `[svc1] 64 bytes from...`
3. If a service exits, log it and **restart it after 2 seconds** (this is the supervisor magic — one goroutine per service, Module 03)
4. On Ctrl+C (Quest 4): stop restarting, terminate children, exit cleanly
5. Stretch: max-5-restarts cap → mark service as `failed` (congratulations, you've invented CrashLoopBackOff)

**Session split:** ① run one service with streamed prefixed output, ② the restart loop, ③ multi-service + clean shutdown.

**🎯 Done when:** `sleep 10` visibly resurrects every time it dies, and Ctrl+C brings the whole family down cleanly. When you meet CrashLoopBackOff in Module 10, you'll smile knowingly.

- [ ] 🏆 Boss down — **commit:** `git commit -am "Module 07: I am become systemd 👹"`

---

## 🧪 Optional Side Quests

- **Duplicate finder** (~30 min): walk a tree, hash file contents (`crypto/sha256`), report dupes. Weirdly satisfying results on a real Downloads folder.
- **Log rotator** (~40 min): when `app.log` exceeds N bytes, rename to `app.log.1`, keep last 3. Classic infra chore, good reps.
- **.env loader** (~20 min): parse `KEY=value` lines into the environment. Then peek at [godotenv](https://github.com/joho/godotenv) and see how close you got.

---

## 😵 Overwhelmed? The minimum viable module

Quests 1, 3, 4 + boss fight (skip config-from-env; hardcode the service list). Files, processes, signals — that's the OS trifecta the later modules assume.

---

## 📚 If you want more

- [Go by Example: Reading Files](https://gobyexample.com/reading-files) · [Exec'ing Processes](https://gobyexample.com/execing-processes) · [Signals](https://gobyexample.com/signals)
- [fsnotify](https://github.com/fsnotify/fsnotify) · [afero](https://github.com/spf13/afero) (filesystem as an interface — great for tests, very Module 04)

---

## ➡️ Next up

**[08-databases](../08-databases/)** — Postgres, Redis, and etcd (the database that *is* Kubernetes' memory). Or skip ahead to **[09-docker-containers](../09-docker-containers/)** if the container saga is calling — 08 can wait.
