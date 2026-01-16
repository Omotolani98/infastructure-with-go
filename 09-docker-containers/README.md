# Module 09: Docker & Containers

## Overview

Understanding containers at the code level is essential for infrastructure engineering. This module covers the Docker SDK for Go, container runtimes, and building tools that interact with containers. You'll learn how tools like Docker CLI and container orchestrators work under the hood.

**Why this matters for Infrastructure Engineering:**
- Docker, containerd, and Kubernetes are written in Go
- Building custom container tools requires SDK knowledge
- Understanding container internals helps debug issues
- Many infrastructure tools integrate with container runtimes

---

## Prerequisites

- Completed Part 1 & 2
- Docker installed locally
- Basic understanding of container concepts

---

## Learning Objectives

By the end of this module, you will be able to:

- [ ] Use the Docker SDK to manage containers
- [ ] Build and push images programmatically
- [ ] Monitor container events and logs
- [ ] Create container networking
- [ ] Work with volumes and mounts
- [ ] Build custom container tooling

---

## Key Concepts

### 1. Docker Client Setup

```go
import (
    "context"

    "github.com/docker/docker/api/types"
    "github.com/docker/docker/api/types/container"
    "github.com/docker/docker/client"
)

// Create Docker client
func newDockerClient() (*client.Client, error) {
    // Uses DOCKER_HOST env var or defaults to unix socket
    return client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
}

// With explicit configuration
func newDockerClientCustom() (*client.Client, error) {
    return client.NewClientWithOpts(
        client.WithHost("unix:///var/run/docker.sock"),
        client.WithAPIVersionNegotiation(),
    )
}

// Check Docker connection
func pingDocker(ctx context.Context, cli *client.Client) error {
    _, err := cli.Ping(ctx)
    return err
}
```

### 2. Managing Containers

```go
import (
    "github.com/docker/docker/api/types/container"
    "github.com/docker/docker/api/types/network"
    "github.com/docker/go-connections/nat"
)

// Create and start a container
func runContainer(ctx context.Context, cli *client.Client) (string, error) {
    // Container configuration
    config := &container.Config{
        Image: "nginx:latest",
        Env:   []string{"NGINX_PORT=80"},
        ExposedPorts: nat.PortSet{
            "80/tcp": struct{}{},
        },
    }

    // Host configuration
    hostConfig := &container.HostConfig{
        PortBindings: nat.PortMap{
            "80/tcp": []nat.PortBinding{
                {HostIP: "0.0.0.0", HostPort: "8080"},
            },
        },
        RestartPolicy: container.RestartPolicy{
            Name:              "on-failure",
            MaximumRetryCount: 3,
        },
        Resources: container.Resources{
            Memory:   256 * 1024 * 1024, // 256MB
            NanoCPUs: 500000000,          // 0.5 CPU
        },
    }

    // Network configuration
    networkConfig := &network.NetworkingConfig{}

    // Create container
    resp, err := cli.ContainerCreate(ctx, config, hostConfig, networkConfig, nil, "my-nginx")
    if err != nil {
        return "", err
    }

    // Start container
    if err := cli.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
        return "", err
    }

    return resp.ID, nil
}

// Stop container
func stopContainer(ctx context.Context, cli *client.Client, containerID string) error {
    timeout := 30 // seconds
    return cli.ContainerStop(ctx, containerID, container.StopOptions{Timeout: &timeout})
}

// Remove container
func removeContainer(ctx context.Context, cli *client.Client, containerID string) error {
    return cli.ContainerRemove(ctx, containerID, container.RemoveOptions{
        Force:         true,
        RemoveVolumes: true,
    })
}

// List containers
func listContainers(ctx context.Context, cli *client.Client, all bool) ([]types.Container, error) {
    return cli.ContainerList(ctx, container.ListOptions{All: all})
}

// Get container info
func inspectContainer(ctx context.Context, cli *client.Client, containerID string) (types.ContainerJSON, error) {
    return cli.ContainerInspect(ctx, containerID)
}

// Execute command in container
func execInContainer(ctx context.Context, cli *client.Client, containerID string, cmd []string) error {
    execConfig := types.ExecConfig{
        Cmd:          cmd,
        AttachStdout: true,
        AttachStderr: true,
    }

    execID, err := cli.ContainerExecCreate(ctx, containerID, execConfig)
    if err != nil {
        return err
    }

    resp, err := cli.ContainerExecAttach(ctx, execID.ID, types.ExecStartCheck{})
    if err != nil {
        return err
    }
    defer resp.Close()

    // Read output
    io.Copy(os.Stdout, resp.Reader)

    return nil
}
```

### 3. Container Logs

```go
import (
    "bufio"
    "io"

    "github.com/docker/docker/api/types/container"
)

// Get container logs
func getContainerLogs(ctx context.Context, cli *client.Client, containerID string) (string, error) {
    options := container.LogsOptions{
        ShowStdout: true,
        ShowStderr: true,
        Timestamps: true,
        Tail:       "100", // Last 100 lines
    }

    reader, err := cli.ContainerLogs(ctx, containerID, options)
    if err != nil {
        return "", err
    }
    defer reader.Close()

    logs, err := io.ReadAll(reader)
    return string(logs), err
}

// Stream container logs
func streamContainerLogs(ctx context.Context, cli *client.Client, containerID string) error {
    options := container.LogsOptions{
        ShowStdout: true,
        ShowStderr: true,
        Follow:     true, // Stream logs
        Timestamps: true,
    }

    reader, err := cli.ContainerLogs(ctx, containerID, options)
    if err != nil {
        return err
    }
    defer reader.Close()

    scanner := bufio.NewScanner(reader)
    for scanner.Scan() {
        fmt.Println(scanner.Text())
    }

    return scanner.Err()
}

// Logs with time filter
func getLogsSince(ctx context.Context, cli *client.Client, containerID string, since time.Time) (string, error) {
    options := container.LogsOptions{
        ShowStdout: true,
        ShowStderr: true,
        Since:      since.Format(time.RFC3339),
    }

    reader, err := cli.ContainerLogs(ctx, containerID, options)
    if err != nil {
        return "", err
    }
    defer reader.Close()

    logs, err := io.ReadAll(reader)
    return string(logs), err
}
```

### 4. Images

```go
import (
    "encoding/base64"
    "encoding/json"
    "io"

    "github.com/docker/docker/api/types"
    "github.com/docker/docker/api/types/image"
    "github.com/docker/docker/api/types/registry"
)

// Pull image
func pullImage(ctx context.Context, cli *client.Client, imageName string) error {
    reader, err := cli.ImagePull(ctx, imageName, image.PullOptions{})
    if err != nil {
        return err
    }
    defer reader.Close()

    // Print pull progress
    io.Copy(os.Stdout, reader)
    return nil
}

// Pull with authentication
func pullImageWithAuth(ctx context.Context, cli *client.Client, imageName, username, password string) error {
    authConfig := registry.AuthConfig{
        Username: username,
        Password: password,
    }

    authJSON, _ := json.Marshal(authConfig)
    authStr := base64.URLEncoding.EncodeToString(authJSON)

    reader, err := cli.ImagePull(ctx, imageName, image.PullOptions{
        RegistryAuth: authStr,
    })
    if err != nil {
        return err
    }
    defer reader.Close()

    io.Copy(os.Stdout, reader)
    return nil
}

// List images
func listImages(ctx context.Context, cli *client.Client) ([]image.Summary, error) {
    return cli.ImageList(ctx, image.ListOptions{})
}

// Remove image
func removeImage(ctx context.Context, cli *client.Client, imageID string) error {
    _, err := cli.ImageRemove(ctx, imageID, image.RemoveOptions{Force: true})
    return err
}

// Build image from Dockerfile
func buildImage(ctx context.Context, cli *client.Client, contextPath, dockerfilePath, tag string) error {
    // Create tar archive of build context
    buildContext, err := archive.TarWithOptions(contextPath, &archive.TarOptions{})
    if err != nil {
        return err
    }

    buildOptions := types.ImageBuildOptions{
        Dockerfile: dockerfilePath,
        Tags:       []string{tag},
        Remove:     true,
    }

    resp, err := cli.ImageBuild(ctx, buildContext, buildOptions)
    if err != nil {
        return err
    }
    defer resp.Body.Close()

    // Print build output
    io.Copy(os.Stdout, resp.Body)
    return nil
}

// Push image
func pushImage(ctx context.Context, cli *client.Client, imageName, authStr string) error {
    reader, err := cli.ImagePush(ctx, imageName, image.PushOptions{
        RegistryAuth: authStr,
    })
    if err != nil {
        return err
    }
    defer reader.Close()

    io.Copy(os.Stdout, reader)
    return nil
}
```

### 5. Networks

```go
import (
    "github.com/docker/docker/api/types/network"
)

// Create network
func createNetwork(ctx context.Context, cli *client.Client, name string) (string, error) {
    resp, err := cli.NetworkCreate(ctx, name, network.CreateOptions{
        Driver: "bridge",
        IPAM: &network.IPAM{
            Config: []network.IPAMConfig{
                {Subnet: "172.28.0.0/16"},
            },
        },
    })
    return resp.ID, err
}

// List networks
func listNetworks(ctx context.Context, cli *client.Client) ([]types.NetworkResource, error) {
    return cli.NetworkList(ctx, network.ListOptions{})
}

// Connect container to network
func connectToNetwork(ctx context.Context, cli *client.Client, networkID, containerID string) error {
    return cli.NetworkConnect(ctx, networkID, containerID, nil)
}

// Disconnect container from network
func disconnectFromNetwork(ctx context.Context, cli *client.Client, networkID, containerID string) error {
    return cli.NetworkDisconnect(ctx, networkID, containerID, false)
}

// Remove network
func removeNetwork(ctx context.Context, cli *client.Client, networkID string) error {
    return cli.NetworkRemove(ctx, networkID)
}
```

### 6. Volumes

```go
import (
    "github.com/docker/docker/api/types/volume"
)

// Create volume
func createVolume(ctx context.Context, cli *client.Client, name string) (volume.Volume, error) {
    return cli.VolumeCreate(ctx, volume.CreateOptions{
        Name: name,
        Labels: map[string]string{
            "app": "myapp",
        },
    })
}

// List volumes
func listVolumes(ctx context.Context, cli *client.Client) ([]*volume.Volume, error) {
    resp, err := cli.VolumeList(ctx, volume.ListOptions{})
    if err != nil {
        return nil, err
    }
    return resp.Volumes, nil
}

// Remove volume
func removeVolume(ctx context.Context, cli *client.Client, volumeName string) error {
    return cli.VolumeRemove(ctx, volumeName, false)
}

// Container with volume mount
func runWithVolume(ctx context.Context, cli *client.Client) (string, error) {
    config := &container.Config{
        Image: "nginx:latest",
    }

    hostConfig := &container.HostConfig{
        Mounts: []mount.Mount{
            {
                Type:   mount.TypeVolume,
                Source: "my-volume",
                Target: "/usr/share/nginx/html",
            },
            {
                Type:   mount.TypeBind,
                Source: "/host/path",
                Target: "/container/path",
            },
        },
    }

    resp, err := cli.ContainerCreate(ctx, config, hostConfig, nil, nil, "nginx-with-volume")
    if err != nil {
        return "", err
    }

    return resp.ID, cli.ContainerStart(ctx, resp.ID, container.StartOptions{})
}
```

### 7. Events and Stats

```go
import (
    "github.com/docker/docker/api/types"
    "github.com/docker/docker/api/types/events"
)

// Watch Docker events
func watchEvents(ctx context.Context, cli *client.Client) error {
    eventsChan, errChan := cli.Events(ctx, types.EventsOptions{})

    for {
        select {
        case event := <-eventsChan:
            fmt.Printf("Event: %s %s %s\n", event.Type, event.Action, event.Actor.ID)
        case err := <-errChan:
            return err
        case <-ctx.Done():
            return ctx.Err()
        }
    }
}

// Filter events
func watchContainerEvents(ctx context.Context, cli *client.Client) error {
    filters := filters.NewArgs()
    filters.Add("type", "container")
    filters.Add("event", "start")
    filters.Add("event", "stop")
    filters.Add("event", "die")

    eventsChan, errChan := cli.Events(ctx, types.EventsOptions{
        Filters: filters,
    })

    for {
        select {
        case event := <-eventsChan:
            handleContainerEvent(event)
        case err := <-errChan:
            return err
        }
    }
}

// Container stats
func getContainerStats(ctx context.Context, cli *client.Client, containerID string) error {
    stats, err := cli.ContainerStats(ctx, containerID, false)
    if err != nil {
        return err
    }
    defer stats.Body.Close()

    var statsJSON types.StatsJSON
    if err := json.NewDecoder(stats.Body).Decode(&statsJSON); err != nil {
        return err
    }

    // Calculate CPU percentage
    cpuDelta := float64(statsJSON.CPUStats.CPUUsage.TotalUsage - statsJSON.PreCPUStats.CPUUsage.TotalUsage)
    systemDelta := float64(statsJSON.CPUStats.SystemUsage - statsJSON.PreCPUStats.SystemUsage)
    cpuPercent := (cpuDelta / systemDelta) * float64(len(statsJSON.CPUStats.CPUUsage.PercpuUsage)) * 100.0

    // Memory usage
    memUsage := statsJSON.MemoryStats.Usage
    memLimit := statsJSON.MemoryStats.Limit
    memPercent := float64(memUsage) / float64(memLimit) * 100.0

    fmt.Printf("CPU: %.2f%%, Memory: %.2f%% (%d / %d)\n",
        cpuPercent, memPercent, memUsage, memLimit)

    return nil
}

// Stream stats
func streamContainerStats(ctx context.Context, cli *client.Client, containerID string) error {
    stats, err := cli.ContainerStats(ctx, containerID, true) // true = stream
    if err != nil {
        return err
    }
    defer stats.Body.Close()

    decoder := json.NewDecoder(stats.Body)
    for {
        var statsJSON types.StatsJSON
        if err := decoder.Decode(&statsJSON); err != nil {
            if err == io.EOF {
                return nil
            }
            return err
        }
        // Process stats...
    }
}
```

### 8. Health Checks

```go
// Container with health check
func runWithHealthCheck(ctx context.Context, cli *client.Client) (string, error) {
    config := &container.Config{
        Image: "nginx:latest",
        Healthcheck: &container.HealthConfig{
            Test:     []string{"CMD", "curl", "-f", "http://localhost/"},
            Interval: 30 * time.Second,
            Timeout:  10 * time.Second,
            Retries:  3,
        },
    }

    resp, err := cli.ContainerCreate(ctx, config, nil, nil, nil, "healthy-nginx")
    if err != nil {
        return "", err
    }

    return resp.ID, cli.ContainerStart(ctx, resp.ID, container.StartOptions{})
}

// Check container health
func checkHealth(ctx context.Context, cli *client.Client, containerID string) (string, error) {
    inspect, err := cli.ContainerInspect(ctx, containerID)
    if err != nil {
        return "", err
    }

    if inspect.State.Health != nil {
        return inspect.State.Health.Status, nil
    }

    return "no healthcheck", nil
}

// Wait for healthy state
func waitForHealthy(ctx context.Context, cli *client.Client, containerID string, timeout time.Duration) error {
    deadline := time.Now().Add(timeout)

    for time.Now().Before(deadline) {
        status, err := checkHealth(ctx, cli, containerID)
        if err != nil {
            return err
        }

        if status == "healthy" {
            return nil
        }

        time.Sleep(time.Second)
    }

    return fmt.Errorf("timeout waiting for container to be healthy")
}
```

---

## Hands-on Exercises

### Exercise 1: Container Manager
Build a CLI to manage containers:
1. List running containers
2. Start/stop containers
3. View logs
4. Execute commands

### Exercise 2: Image Registry Client
Create a tool to:
1. List local images
2. Pull images
3. Tag images
4. Push to registry

### Exercise 3: Container Monitor
Build a monitoring tool:
1. Watch container events
2. Collect CPU/memory stats
3. Alert on thresholds
4. Export metrics

### Exercise 4: Development Environment
Create a dev environment manager:
1. Define services in config
2. Start all services
3. Show service status
4. Clean up on exit

### Exercise 5: Container Health Checker
Build a health check system:
1. Monitor multiple containers
2. Custom health checks
3. Auto-restart unhealthy
4. Notification on failures

---

## Mini-Projects

### Project 1: Mini Docker Compose
Build a simplified docker-compose clone.

**Requirements:**
- YAML configuration
- Start/stop services
- Network creation
- Volume management
- Dependency ordering

### Project 2: Container Log Aggregator
Create a log collection system.

**Requirements:**
- Collect logs from all containers
- Parse JSON logs
- Search functionality
- Stream to output
- Filter by container/time

### Project 3: Container Backup Tool
Build a container backup utility.

**Requirements:**
- Export container filesystem
- Backup volumes
- Scheduled backups
- Restore functionality
- Compression

### Project 4: Registry Mirror
Create a registry caching proxy.

**Requirements:**
- Cache pulled images
- Serve cached images
- Background refresh
- Storage management
- Access logging

---

## Resources

### Official Documentation
- [Docker SDK for Go](https://docs.docker.com/engine/api/sdk/)
- [Docker API Reference](https://docs.docker.com/engine/api/)
- [containerd](https://containerd.io/docs/)

### Libraries
- [docker/docker](https://github.com/moby/moby/tree/master/client) - Docker client
- [containerd/containerd](https://github.com/containerd/containerd) - Container runtime
- [containers/podman](https://github.com/containers/podman) - Podman

### Tutorials
- [Docker SDK Examples](https://docs.docker.com/engine/api/sdk/examples/)

---

## Checklist

### Client Setup
- [ ] Create Docker client
- [ ] Handle authentication
- [ ] Version negotiation
- [ ] Error handling

### Containers
- [ ] Create containers
- [ ] Start/stop containers
- [ ] Remove containers
- [ ] List containers
- [ ] Inspect containers
- [ ] Execute commands

### Images
- [ ] Pull images
- [ ] Build images
- [ ] Push images
- [ ] List/remove images

### Logs
- [ ] Get logs
- [ ] Stream logs
- [ ] Filter by time

### Networks
- [ ] Create networks
- [ ] Connect containers
- [ ] List networks

### Volumes
- [ ] Create volumes
- [ ] Mount volumes
- [ ] Bind mounts

### Monitoring
- [ ] Watch events
- [ ] Collect stats
- [ ] Health checks

---

## Next Steps

Once you've completed this module, move on to:

**[10-kubernetes-basics](../10-kubernetes-basics/)** - Kubernetes architecture and client-go fundamentals.
