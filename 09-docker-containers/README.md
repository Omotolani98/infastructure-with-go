# Module 09: Docker & Containers 🐳

> **The pitch:** You've *used* Docker. Now you're going to *puppet* it — start containers, stream their logs, watch their events, all from Go code. The Docker CLI itself is just a Go program calling this same SDK. After this module, "how does Docker actually work?" stops being a mystery.

**⏱️ Total: ~5–6 hours in 20–30 min quests.**

**You need:** Modules 01–03 + 06 (Quest 4's HTTP-client instincts help — the Docker SDK is basically a fancy HTTP client), Docker installed and running.

---

## 🚀 Quick Win (5 minutes — your Go code lists your containers)

```bash
mkdir -p ~/go-quests/09 && cd ~/go-quests/09
go mod init quests/09
go get github.com/docker/docker/client
cat << 'EOF' > main.go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/docker/docker/api/types/container"
    "github.com/docker/docker/client"
)

func main() {
    cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
    if err != nil {
        log.Fatal(err)
    }
    containers, err := cli.ContainerList(context.Background(), container.ListOptions{All: true})
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("🐳 found %d containers:\n", len(containers))
    for _, c := range containers {
        fmt.Printf("  %s  %s  (%s)\n", c.ID[:12], c.Image, c.State)
    }
}
EOF
go run main.go
```

That's `docker ps -a`, except **you wrote it**. (If it lists zero containers, `docker run -d nginx` first — or your `pg` and `redis` friends from Module 08 might still be there. 👋) ✅

> 🔁 **Back after a break?** Run your `docker ps` clone, then next unticked box.

---

## 🗺️ Quest Map

| Quest | Time | You get |
|-------|------|---------|
| 1. Run a container from Go 🌟 | ~30 min | The create→start→stop→remove lifecycle |
| 2. Logs | ~20 min | Your own `docker logs -f` |
| 3. Exec | ~20 min | Run commands *inside* containers |
| 4. Images | ~20 min | Pull & build programmatically |
| 5. Events | ~20 min | The live feed of everything Docker does |
| 6. Stats & health | ~25 min | CPU/memory monitoring per container |
| 🏗️ Boss fight | ~2 hrs | Mini docker-compose (yes, really) |

---

## Quest 1: Run a Container from Go 🌟 ⏱️ ~30 min

**One sentence:** A container's life is create → start → stop → remove, and each step is one SDK call with a config struct.

```go
// The full birth of a container:
config := &container.Config{
    Image: "nginx:latest",
    ExposedPorts: nat.PortSet{"80/tcp": struct{}{}},
}
hostConfig := &container.HostConfig{
    PortBindings: nat.PortMap{
        "80/tcp": []nat.PortBinding{{HostIP: "0.0.0.0", HostPort: "8080"}},
    },
    RestartPolicy: container.RestartPolicy{Name: "on-failure", MaximumRetryCount: 3},
}

resp, err := cli.ContainerCreate(ctx, config, hostConfig, nil, nil, "my-nginx")
if err != nil { return err }
err = cli.ContainerStart(ctx, resp.ID, container.StartOptions{})

// ...and its death:
timeout := 10
cli.ContainerStop(ctx, resp.ID, container.StopOptions{Timeout: &timeout})
cli.ContainerRemove(ctx, resp.ID, container.RemoveOptions{Force: true})
```

Recognize `RestartPolicy`? That's your Module 07 process supervisor, as a product feature. You already built this idea from scratch.

**👐 Try it now:** Write a program that creates an nginx container on port 8080, starts it, prints "check http://localhost:8080", waits for Enter, then stops and removes it. Clean entrance, clean exit.

**🎯 Done when:** you see the nginx welcome page in your browser, press Enter, and `docker ps -a` shows no leftovers. Your code did the whole lifecycle.

- [ ] Quest 1 complete 🌟

---

## Quest 2: Logs ⏱️ ~20 min

**One sentence:** `ContainerLogs` returns a reader — read it all for a snapshot, or set `Follow: true` and stream forever.

```go
reader, err := cli.ContainerLogs(ctx, containerID, container.LogsOptions{
    ShowStdout: true,
    ShowStderr: true,
    Follow:     true,      // ← the -f in `docker logs -f`
    Tail:       "50",
    Timestamps: true,
})
if err != nil { return err }
defer reader.Close()

scanner := bufio.NewScanner(reader)
for scanner.Scan() {
    fmt.Println(scanner.Text())
}
```

**👐 Try it now:** Start a chatty container (`docker run -d --name chatty busybox sh -c 'while true; do date; sleep 1; done'`) and stream its logs from Go. You've rebuilt `docker logs -f`.

**🎯 Done when:** timestamps scroll by live in your terminal, produced by a container, delivered by your code.

- [ ] Quest 2 complete

---

## Quest 3: Exec ⏱️ ~20 min

**One sentence:** Exec creates a command *inside* a running container and attaches you to its output — `docker exec`, deconstructed.

```go
execID, err := cli.ContainerExecCreate(ctx, containerID, types.ExecConfig{
    Cmd:          []string{"cat", "/etc/os-release"},
    AttachStdout: true,
    AttachStderr: true,
})
if err != nil { return err }

resp, err := cli.ContainerExecAttach(ctx, execID.ID, types.ExecStartCheck{})
if err != nil { return err }
defer resp.Close()

io.Copy(os.Stdout, resp.Reader)
```

**👐 Try it now:** Ask your nginx container what OS it thinks it's running (`cat /etc/os-release`), list its processes (`ps aux` — spoiler: barely any!). That near-empty process list *is* the "containers are just isolated processes" lesson, seen from inside.

**🎯 Done when:** you can explain why `ps aux` in a container shows ~2 processes while your host shows hundreds.

- [ ] Quest 3 complete

---

## Quest 4: Images ⏱️ ~20 min

**One sentence:** Pulling and building images are SDK calls that stream progress JSON back at you.

```go
// Pull — the stream is the funky JSON progress you see in `docker pull`:
reader, err := cli.ImagePull(ctx, "redis:7", image.PullOptions{})
if err != nil { return err }
defer reader.Close()
io.Copy(os.Stdout, reader)     // must drain it, or the pull may not finish!

// List, with sizes:
images, _ := cli.ImageList(ctx, image.ListOptions{})
for _, img := range images {
    fmt.Printf("%v  %.1f MB\n", img.RepoTags, float64(img.Size)/1e6)
}
```

**👐 Try it now:** Build `image-hog` — lists all local images sorted by size, biggest first, with human-readable MB. (You wrote this exact tool for files in Module 07 Quest 2. Different API, same shape. Learning is compounding.)

**🎯 Done when:** you know which image is hogging your disk (it's always something surprising).

- [ ] Quest 4 complete

---

## Quest 5: Events ⏱️ ~20 min

**One sentence:** Docker broadcasts everything it does — start, stop, die, pull — on an event channel your code can subscribe to.

```go
eventsChan, errChan := cli.Events(ctx, events.ListOptions{})

for {
    select {
    case event := <-eventsChan:
        fmt.Printf("📡 %s %s %s\n", event.Type, event.Action, event.Actor.Attributes["name"])
    case err := <-errChan:
        return err
    case <-ctx.Done():
        return ctx.Err()
    }
}
```

**👐 Try it now:** Run your event watcher in one terminal. In another: `docker run --rm hello-world`. Watch the full lifecycle blast by: create → attach → start → die → destroy. It's like a police scanner for your container runtime.

**🎯 Done when:** you can narrate a container's life story from the event feed alone. (Also: channels + select doing real work — Module 03 says hi.)

- [ ] Quest 5 complete

---

## Quest 6: Stats & Health ⏱️ ~25 min

**One sentence:** `ContainerStats` streams CPU/memory JSON, and health checks let Docker itself judge whether a container is *actually* okay.

```go
stats, err := cli.ContainerStats(ctx, containerID, false)
if err != nil { return err }
defer stats.Body.Close()

var s container.StatsResponse
json.NewDecoder(stats.Body).Decode(&s)

memUsage := s.MemoryStats.Usage
memLimit := s.MemoryStats.Limit
fmt.Printf("mem: %.1f%% (%.1f MB)\n",
    float64(memUsage)/float64(memLimit)*100, float64(memUsage)/1e6)
```

```go
// Health checks — attach a self-test to a container at creation:
config := &container.Config{
    Image: "nginx:latest",
    Healthcheck: &container.HealthConfig{
        Test:     []string{"CMD", "curl", "-f", "http://localhost/"},
        Interval: 30 * time.Second,
        Retries:  3,
    },
}
// later: cli.ContainerInspect(...).State.Health.Status → "healthy"
```

**👐 Try it now:** Write `top-lite` — every 2 seconds, print one line per running container: name, mem %, mem MB. Leave it running while you stop/start containers in another terminal.

**🎯 Done when:** your terminal shows live per-container memory like a budget `docker stats`.

- [ ] Quest 6 complete

---

## 🏗️ Boss Fight: Mini Docker Compose ⏱️ ~2 hrs (a genuinely epic 3–4 sessions)

Build `micro-compose` — read a YAML file, bring up a multi-container app. This is the biggest boss yet, and it's a portfolio centerpiece: everyone knows what docker-compose does, and you built one.

**The spec — `micro-compose.yaml`:**

```yaml
services:
  db:
    image: postgres:16
    env:
      - POSTGRES_PASSWORD=secret
  web:
    image: nginx:latest
    ports:
      - "8080:80"
    depends_on:
      - db
```

1. `micro-compose up` — parse YAML (`gopkg.in/yaml.v3`, struct tags from Module 02!), pull missing images (Quest 4), create + start each service (Quest 1)
2. Respect `depends_on` ordering — start `db` before `web`
3. Prefix each container's streamed logs with its color-free service name: `[db] ...` `[web] ...` (Quest 2 + goroutines)
4. Ctrl+C = stop and remove everything, cleanly (Module 07 signals!)
5. `micro-compose ps` — table of your services and their states (Module 05 tabwriter!)

**Session split:** ① YAML parsing + up for one service, ② multi-service + depends_on, ③ log streaming, ④ Ctrl+C teardown + `ps`.

**🎯 Done when:** `micro-compose up` boots a 2-service app with interleaved prefixed logs, and Ctrl+C leaves `docker ps -a` spotless. Count how many past modules you just used. (I count seven.)

- [ ] 🏆 Boss down — **commit:** `git commit -am "Module 09: I built docker-compose from scratch 🐳🔥"`

---

## 🧪 Optional Side Quests

- **Auto-healer** (~30 min): watch events (Quest 5); when a container dies, restart it and log the resurrection. Your Module 07 supervisor, containerized.
- **Log aggregator** (~40 min): stream logs from ALL running containers into one interleaved, name-prefixed feed. One goroutine per container.
- **Threshold alerter** (~30 min): poll stats; if any container exceeds N MB memory, print a loud warning. Congratulations, you've invented monitoring — see Module 13 for the industrial version.

---

## 😵 Overwhelmed? The minimum viable module

Quests 1, 2, 5 + a boss fight without `depends_on` and `ps`. Lifecycle, logs, and events are the concepts Kubernetes builds on — the rest is bonus muscle.

---

## 📚 If you want more

- [Docker SDK examples](https://docs.docker.com/reference/api/engine/sdk/examples/) — official, copy-paste friendly
- [moby/moby client source](https://github.com/moby/moby/tree/master/client) — you can now actually read this
- Curious how deep the rabbit hole goes? Look up "containers from scratch in Go" talks — namespaces + cgroups in ~100 lines.

---

## ➡️ Next up

**[10-kubernetes-basics](../10-kubernetes-basics/)** — the big leagues. And here's the secret: Kubernetes is just this module's ideas (lifecycle, events, health checks, restart policies) at planetary scale. You're more ready than you think.
