# Module 07: File System & OS

## Overview

Understanding file systems and OS interactions is crucial for infrastructure tools. This module covers file I/O, process management, signals, and system calls. These skills are essential for building tools that interact with the underlying system.

**Why this matters for Infrastructure Engineering:**
- Container runtimes manipulate files and processes
- Configuration management requires file operations
- Daemons need proper signal handling
- System tools require low-level OS access

---

## Prerequisites

- Completed Part 1: Go Foundations
- Basic understanding of Unix/Linux concepts

---

## Learning Objectives

By the end of this module, you will be able to:

- [ ] Read and write files efficiently
- [ ] Walk directory trees
- [ ] Execute external commands
- [ ] Handle signals properly
- [ ] Work with environment variables
- [ ] Use file locks
- [ ] Monitor file changes

---

## Key Concepts

### 1. File I/O Basics

```go
import (
    "bufio"
    "io"
    "os"
)

// Reading entire file
func readFile(path string) ([]byte, error) {
    return os.ReadFile(path)
}

// Writing entire file
func writeFile(path string, data []byte) error {
    return os.WriteFile(path, data, 0644)
}

// Reading with more control
func readWithReader(path string) error {
    file, err := os.Open(path)
    if err != nil {
        return err
    }
    defer file.Close()

    // Read all
    data, err := io.ReadAll(file)
    if err != nil {
        return err
    }
    fmt.Println(string(data))
    return nil
}

// Reading line by line
func readLines(path string) ([]string, error) {
    file, err := os.Open(path)
    if err != nil {
        return nil, err
    }
    defer file.Close()

    var lines []string
    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        lines = append(lines, scanner.Text())
    }

    return lines, scanner.Err()
}

// Writing with buffering
func writeBuffered(path string, lines []string) error {
    file, err := os.Create(path)
    if err != nil {
        return err
    }
    defer file.Close()

    writer := bufio.NewWriter(file)
    for _, line := range lines {
        writer.WriteString(line + "\n")
    }

    return writer.Flush()
}

// Appending to file
func appendToFile(path string, data []byte) error {
    file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
    if err != nil {
        return err
    }
    defer file.Close()

    _, err = file.Write(data)
    return err
}
```

### 2. File Operations

```go
import (
    "os"
    "path/filepath"
)

// Check if file exists
func fileExists(path string) bool {
    _, err := os.Stat(path)
    return !os.IsNotExist(err)
}

// Get file info
func fileInfo(path string) error {
    info, err := os.Stat(path)
    if err != nil {
        return err
    }

    fmt.Printf("Name: %s\n", info.Name())
    fmt.Printf("Size: %d bytes\n", info.Size())
    fmt.Printf("Mode: %s\n", info.Mode())
    fmt.Printf("ModTime: %s\n", info.ModTime())
    fmt.Printf("IsDir: %v\n", info.IsDir())

    return nil
}

// Copy file
func copyFile(src, dst string) error {
    source, err := os.Open(src)
    if err != nil {
        return err
    }
    defer source.Close()

    dest, err := os.Create(dst)
    if err != nil {
        return err
    }
    defer dest.Close()

    _, err = io.Copy(dest, source)
    return err
}

// Move/rename file
func moveFile(src, dst string) error {
    return os.Rename(src, dst)
}

// Delete file
func deleteFile(path string) error {
    return os.Remove(path)
}

// Create directory
func createDir(path string) error {
    return os.MkdirAll(path, 0755)
}

// Remove directory (with contents)
func removeDir(path string) error {
    return os.RemoveAll(path)
}

// Temporary file
func createTempFile() (*os.File, error) {
    return os.CreateTemp("", "prefix-*.txt")
}

// Temporary directory
func createTempDir() (string, error) {
    return os.MkdirTemp("", "myapp-")
}
```

### 3. Walking Directories

```go
import (
    "io/fs"
    "os"
    "path/filepath"
)

// Walk directory tree
func walkDir(root string) error {
    return filepath.Walk(root, func(path string, info fs.FileInfo, err error) error {
        if err != nil {
            return err
        }

        if info.IsDir() {
            fmt.Println("DIR:", path)
        } else {
            fmt.Println("FILE:", path)
        }

        return nil
    })
}

// WalkDir (Go 1.16+, more efficient)
func walkDirNew(root string) error {
    return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
        if err != nil {
            return err
        }

        if d.IsDir() {
            // Skip hidden directories
            if strings.HasPrefix(d.Name(), ".") {
                return filepath.SkipDir
            }
        }

        fmt.Println(path)
        return nil
    })
}

// Find files by pattern
func findFiles(root, pattern string) ([]string, error) {
    var matches []string

    err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
        if err != nil {
            return err
        }

        if !d.IsDir() {
            matched, err := filepath.Match(pattern, d.Name())
            if err != nil {
                return err
            }
            if matched {
                matches = append(matches, path)
            }
        }

        return nil
    })

    return matches, err
}

// Read directory contents
func listDir(path string) ([]os.DirEntry, error) {
    return os.ReadDir(path)
}

// Glob pattern matching
func globFiles(pattern string) ([]string, error) {
    return filepath.Glob(pattern)
}
```

### 4. Executing Commands

```go
import (
    "bytes"
    "context"
    "os/exec"
    "time"
)

// Simple command execution
func runCommand(name string, args ...string) (string, error) {
    cmd := exec.Command(name, args...)
    output, err := cmd.Output()
    return string(output), err
}

// With combined stdout/stderr
func runCommandCombined(name string, args ...string) (string, error) {
    cmd := exec.Command(name, args...)
    output, err := cmd.CombinedOutput()
    return string(output), err
}

// Separate stdout and stderr
func runCommandSeparate(name string, args ...string) (stdout, stderr string, err error) {
    cmd := exec.Command(name, args...)

    var outBuf, errBuf bytes.Buffer
    cmd.Stdout = &outBuf
    cmd.Stderr = &errBuf

    err = cmd.Run()
    return outBuf.String(), errBuf.String(), err
}

// With timeout
func runCommandWithTimeout(timeout time.Duration, name string, args ...string) (string, error) {
    ctx, cancel := context.WithTimeout(context.Background(), timeout)
    defer cancel()

    cmd := exec.CommandContext(ctx, name, args...)
    output, err := cmd.Output()

    if ctx.Err() == context.DeadlineExceeded {
        return "", fmt.Errorf("command timed out")
    }

    return string(output), err
}

// With environment variables
func runCommandWithEnv(name string, args []string, env map[string]string) (string, error) {
    cmd := exec.Command(name, args...)

    // Start with current env
    cmd.Env = os.Environ()

    // Add custom vars
    for k, v := range env {
        cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", k, v))
    }

    output, err := cmd.Output()
    return string(output), err
}

// With working directory
func runInDir(dir, name string, args ...string) (string, error) {
    cmd := exec.Command(name, args...)
    cmd.Dir = dir
    output, err := cmd.Output()
    return string(output), err
}

// Interactive command (stdin/stdout)
func runInteractive(name string, args ...string) error {
    cmd := exec.Command(name, args...)
    cmd.Stdin = os.Stdin
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr
    return cmd.Run()
}

// Streaming output
func runWithStreaming(name string, args ...string) error {
    cmd := exec.Command(name, args...)

    stdout, err := cmd.StdoutPipe()
    if err != nil {
        return err
    }

    if err := cmd.Start(); err != nil {
        return err
    }

    scanner := bufio.NewScanner(stdout)
    for scanner.Scan() {
        fmt.Println("OUTPUT:", scanner.Text())
    }

    return cmd.Wait()
}
```

### 5. Signal Handling

```go
import (
    "context"
    "os"
    "os/signal"
    "syscall"
)

// Basic signal handling
func handleSignals() {
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

    sig := <-sigChan
    fmt.Printf("Received signal: %v\n", sig)
}

// With context cancellation
func runWithSignalContext() {
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

    go func() {
        <-sigChan
        fmt.Println("Shutting down...")
        cancel()
    }()

    // Run your application with ctx
    run(ctx)
}

// Graceful shutdown pattern
func gracefulShutdown(server *http.Server) {
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

    <-quit
    fmt.Println("Shutdown signal received")

    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    if err := server.Shutdown(ctx); err != nil {
        log.Printf("Server shutdown error: %v", err)
    }

    fmt.Println("Server gracefully stopped")
}

// Multiple signal handlers
func multipleSignals() {
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)

    for sig := range sigChan {
        switch sig {
        case syscall.SIGINT, syscall.SIGTERM:
            fmt.Println("Terminating...")
            return
        case syscall.SIGHUP:
            fmt.Println("Reloading configuration...")
            reloadConfig()
        }
    }
}
```

### 6. Environment Variables

```go
import "os"

// Get environment variable
func getEnv(key string) string {
    return os.Getenv(key)
}

// Get with default
func getEnvWithDefault(key, defaultVal string) string {
    if val := os.Getenv(key); val != "" {
        return val
    }
    return defaultVal
}

// Check if set
func envIsSet(key string) bool {
    _, ok := os.LookupEnv(key)
    return ok
}

// Set environment variable
func setEnv(key, value string) error {
    return os.Setenv(key, value)
}

// Unset environment variable
func unsetEnv(key string) error {
    return os.Unsetenv(key)
}

// Get all environment variables
func getAllEnv() []string {
    return os.Environ()
}

// Parse environment into struct
type Config struct {
    Host     string
    Port     int
    Debug    bool
    LogLevel string
}

func loadConfig() Config {
    return Config{
        Host:     getEnvWithDefault("HOST", "localhost"),
        Port:     getEnvInt("PORT", 8080),
        Debug:    getEnvBool("DEBUG", false),
        LogLevel: getEnvWithDefault("LOG_LEVEL", "info"),
    }
}

func getEnvInt(key string, defaultVal int) int {
    if val := os.Getenv(key); val != "" {
        if i, err := strconv.Atoi(val); err == nil {
            return i
        }
    }
    return defaultVal
}

func getEnvBool(key string, defaultVal bool) bool {
    if val := os.Getenv(key); val != "" {
        if b, err := strconv.ParseBool(val); err == nil {
            return b
        }
    }
    return defaultVal
}
```

### 7. File Locking

```go
import (
    "os"
    "syscall"
)

// File lock using flock
type FileLock struct {
    path string
    file *os.File
}

func NewFileLock(path string) *FileLock {
    return &FileLock{path: path}
}

func (l *FileLock) Lock() error {
    file, err := os.OpenFile(l.path, os.O_CREATE|os.O_RDWR, 0644)
    if err != nil {
        return err
    }

    err = syscall.Flock(int(file.Fd()), syscall.LOCK_EX)
    if err != nil {
        file.Close()
        return err
    }

    l.file = file
    return nil
}

func (l *FileLock) TryLock() (bool, error) {
    file, err := os.OpenFile(l.path, os.O_CREATE|os.O_RDWR, 0644)
    if err != nil {
        return false, err
    }

    err = syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
    if err != nil {
        file.Close()
        if err == syscall.EWOULDBLOCK {
            return false, nil
        }
        return false, err
    }

    l.file = file
    return true, nil
}

func (l *FileLock) Unlock() error {
    if l.file == nil {
        return nil
    }

    err := syscall.Flock(int(l.file.Fd()), syscall.LOCK_UN)
    l.file.Close()
    l.file = nil
    return err
}
```

### 8. File Watching

```go
import "github.com/fsnotify/fsnotify"

func watchFiles(paths []string) error {
    watcher, err := fsnotify.NewWatcher()
    if err != nil {
        return err
    }
    defer watcher.Close()

    done := make(chan bool)

    go func() {
        for {
            select {
            case event, ok := <-watcher.Events:
                if !ok {
                    return
                }

                fmt.Printf("Event: %s %s\n", event.Op, event.Name)

                if event.Op&fsnotify.Write == fsnotify.Write {
                    fmt.Println("Modified file:", event.Name)
                }
                if event.Op&fsnotify.Create == fsnotify.Create {
                    fmt.Println("Created file:", event.Name)
                }
                if event.Op&fsnotify.Remove == fsnotify.Remove {
                    fmt.Println("Removed file:", event.Name)
                }

            case err, ok := <-watcher.Errors:
                if !ok {
                    return
                }
                fmt.Println("Error:", err)
            }
        }
    }()

    for _, path := range paths {
        if err := watcher.Add(path); err != nil {
            return err
        }
    }

    <-done
    return nil
}
```

---

## Hands-on Exercises

### Exercise 1: File Utilities
Build file utility functions:
1. Copy directory recursively
2. Find duplicate files by content
3. Count lines in all files
4. Calculate directory size

### Exercise 2: Log Rotator
Create a log rotation utility:
1. Rotate log when size exceeds limit
2. Keep N rotated files
3. Compress old files
4. Handle concurrent writes

### Exercise 3: Command Runner
Build a command execution wrapper:
1. Run commands with timeout
2. Capture stdout/stderr separately
3. Stream output in real-time
4. Handle signals properly

### Exercise 4: File Watcher
Create a file watching tool:
1. Watch directories recursively
2. Filter by file pattern
3. Execute command on changes
4. Debounce rapid changes

### Exercise 5: Environment Manager
Build an environment variable manager:
1. Load from .env files
2. Support variable expansion
3. Validate required variables
4. Export to different formats

---

## Mini-Projects

### Project 1: Backup Tool
Build a file backup utility.

**Requirements:**
- Incremental backups
- Compression support
- Exclude patterns
- Restore functionality
- Progress reporting

### Project 2: Process Manager
Create a simple process supervisor.

**Requirements:**
- Start/stop processes
- Auto-restart on failure
- Log management
- Health checks
- Graceful shutdown

### Project 3: Config Reloader
Build a configuration hot-reload system.

**Requirements:**
- Watch config files
- Validate new config
- Atomic updates
- Rollback on error
- Signal handlers

### Project 4: Disk Usage Analyzer
Create a disk usage analysis tool.

**Requirements:**
- Scan directory tree
- Calculate sizes
- Find largest files
- Visualize results
- Export reports

---

## Resources

### Official Documentation
- [os Package](https://pkg.go.dev/os)
- [io Package](https://pkg.go.dev/io)
- [path/filepath Package](https://pkg.go.dev/path/filepath)
- [os/exec Package](https://pkg.go.dev/os/exec)

### Libraries
- [fsnotify](https://github.com/fsnotify/fsnotify) - File system notifications
- [afero](https://github.com/spf13/afero) - Filesystem abstraction
- [godotenv](https://github.com/joho/godotenv) - .env file loader

### Tutorials
- [Working with Files in Go](https://gobyexample.com/writing-files)
- [Go by Example - Exec'ing Processes](https://gobyexample.com/execing-processes)

---

## Checklist

### File I/O
- [ ] Read entire file
- [ ] Read line by line
- [ ] Write file
- [ ] Append to file
- [ ] Buffered I/O

### File Operations
- [ ] Check file existence
- [ ] Get file info
- [ ] Copy files
- [ ] Move/rename files
- [ ] Delete files/directories
- [ ] Create temporary files

### Directory Operations
- [ ] Walk directory tree
- [ ] List directory contents
- [ ] Create directories
- [ ] Glob patterns

### Process Execution
- [ ] Run simple commands
- [ ] Capture output
- [ ] Handle timeout
- [ ] Set environment
- [ ] Set working directory
- [ ] Stream output

### Signal Handling
- [ ] Catch signals
- [ ] Graceful shutdown
- [ ] Context cancellation
- [ ] Multiple signal types

### Environment
- [ ] Get/set variables
- [ ] Default values
- [ ] Parse to struct

### Advanced
- [ ] File locking
- [ ] File watching
- [ ] Permissions

---

## Next Steps

Once you've completed this module, move on to:

**[08-databases](../08-databases/)** - Working with SQL databases, Redis, and etcd.
