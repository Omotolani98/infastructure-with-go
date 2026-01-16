# Go for Infrastructure Engineering - Learning Roadmap

A comprehensive, hands-on curriculum to master Go for infrastructure engineering, Kubernetes development, and cloud-native systems.

## Roadmap Overview

```
                    ┌─────────────────────────────────────────────────────────────┐
                    │                    LEARNING PATH                            │
                    └─────────────────────────────────────────────────────────────┘
                                              │
         ┌────────────────────────────────────┼────────────────────────────────────┐
         │                                    │                                    │
         ▼                                    ▼                                    ▼
┌─────────────────┐              ┌─────────────────────┐              ┌─────────────────┐
│  PART 1         │              │  PART 2             │              │  PART 3         │
│  Go Foundations │──────────────│  Systems            │──────────────│  Containers &   │
│  (01-04)        │              │  Programming (05-08)│              │  K8s (09-12)    │
└─────────────────┘              └─────────────────────┘              └─────────────────┘
         │                                    │                                    │
         │                                    │                                    │
         └────────────────────────────────────┼────────────────────────────────────┘
                                              │
                                              ▼
                              ┌───────────────────────────────┐
                              │  PART 4                       │
                              │  Infrastructure Tooling       │
                              │  (13-15)                      │
                              └───────────────────────────────┘
                                              │
                                              ▼
                              ┌───────────────────────────────┐
                              │  CAPSTONE PROJECTS            │
                              └───────────────────────────────┘
```

## Module Structure

### Part 1: Go Foundations
| Module | Topic | Key Skills |
|--------|-------|------------|
| [01-go-fundamentals](./01-go-fundamentals/) | Language Basics | Variables, types, functions, control flow |
| [02-go-intermediate](./02-go-intermediate/) | Advanced Concepts | Structs, interfaces, error handling, packages |
| [03-concurrency](./03-concurrency/) | Concurrent Programming | Goroutines, channels, sync primitives |
| [04-testing](./04-testing/) | Testing & Quality | Unit tests, benchmarks, mocks, coverage |

### Part 2: Systems Programming
| Module | Topic | Key Skills |
|--------|-------|------------|
| [05-cli-tools](./05-cli-tools/) | CLI Development | Cobra, Viper, argument parsing, config |
| [06-networking](./06-networking/) | Network Programming | HTTP, TCP/UDP, gRPC, protocols |
| [07-file-system-os](./07-file-system-os/) | OS Interactions | File I/O, processes, signals, syscalls |
| [08-databases](./08-databases/) | Data Persistence | PostgreSQL, Redis, etcd, migrations |

### Part 3: Containers & Orchestration
| Module | Topic | Key Skills |
|--------|-------|------------|
| [09-docker-containers](./09-docker-containers/) | Container Tech | Docker SDK, images, runtime |
| [10-kubernetes-basics](./10-kubernetes-basics/) | K8s Fundamentals | Architecture, client-go, API |
| [11-kubernetes-controllers](./11-kubernetes-controllers/) | Controller Development | controller-runtime, reconciliation |
| [12-kubernetes-operators](./12-kubernetes-operators/) | Operator Patterns | Operator SDK, CRDs, webhooks |

### Part 4: Infrastructure Tooling
| Module | Topic | Key Skills |
|--------|-------|------------|
| [13-prometheus-observability](./13-prometheus-observability/) | Observability | Metrics, instrumentation, alerting |
| [14-terraform-pulumi](./14-terraform-pulumi/) | Infrastructure as Code | Providers, plugins, state |
| [15-service-mesh](./15-service-mesh/) | Service Mesh | Istio, Envoy, xDS, WASM |

### Capstone
| Module | Topic |
|--------|-------|
| [projects](./projects/) | Real-world projects combining all skills |

---

## Prerequisites

Before starting this roadmap, you should have:

- [ ] Basic programming experience (any language)
- [ ] Familiarity with the command line/terminal
- [ ] Git basics (clone, commit, push, pull)
- [ ] Understanding of basic networking concepts (HTTP, TCP/IP)
- [ ] A Linux or macOS environment (or WSL2 on Windows)

## Development Setup

### Required Tools

```bash
# Install Go (1.21+ recommended)
# macOS
brew install go

# Linux
wget https://go.dev/dl/go1.21.5.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.5.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin

# Verify installation
go version
```

### Recommended IDE Setup

1. **VS Code** with Go extension
   - Install VS Code
   - Install "Go" extension by Go Team at Google
   - Install Go tools: `Ctrl+Shift+P` -> "Go: Install/Update Tools"

2. **GoLand** (JetBrains)
   - Full-featured Go IDE
   - Free for students/open source

### Essential Go Tools

```bash
# Install common tools
go install golang.org/x/tools/gopls@latest          # Language server
go install github.com/go-delve/delve/cmd/dlv@latest # Debugger
go install golang.org/x/lint/golint@latest          # Linter
go install honnef.co/go/tools/cmd/staticcheck@latest # Static analysis
```

---

## How to Use This Repository

### 1. Follow the Modules in Order
Each module builds on previous knowledge. Start with `01-go-fundamentals` and progress sequentially.

### 2. Complete All Exercises
Each module contains:
- **Concepts**: Read and understand the theory
- **Exercises**: Hands-on coding challenges
- **Mini-Projects**: Practical applications
- **Checklist**: Track your progress

### 3. Build Your Own Code
Create your solutions in each module folder:
```
01-go-fundamentals/
├── README.md
├── exercises/
│   └── your-solutions-here/
└── projects/
    └── your-projects-here/
```

### 4. Track Your Progress
Use the checkboxes in each README to mark completed topics.

---

## Recommended Learning Order

```
Week 1-2:   01-go-fundamentals     → Get comfortable with Go syntax
Week 3-4:   02-go-intermediate     → Master structs, interfaces, errors
Week 5-6:   03-concurrency         → Understand goroutines & channels
Week 7:     04-testing             → Write testable, quality code

Week 8-9:   05-cli-tools           → Build real command-line tools
Week 10:    06-networking          → HTTP servers, clients, gRPC
Week 11:    07-file-system-os      → System interactions
Week 12:    08-databases           → Data persistence patterns

Week 13-14: 09-docker-containers   → Container fundamentals
Week 15-16: 10-kubernetes-basics   → K8s architecture & client-go
Week 17-18: 11-kubernetes-controllers → Build your first controller
Week 19-20: 12-kubernetes-operators → Full operator development

Week 21:    13-prometheus-observability → Metrics & monitoring
Week 22:    14-terraform-pulumi    → Infrastructure as Code
Week 23:    15-service-mesh        → Advanced networking

Week 24+:   projects/              → Capstone projects
```

---

## Key Resources

### Official Documentation
- [Go Documentation](https://go.dev/doc/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go by Example](https://gobyexample.com/)
- [Kubernetes Documentation](https://kubernetes.io/docs/)

### Books
- "The Go Programming Language" by Donovan & Kernighan
- "Concurrency in Go" by Katherine Cox-Buday
- "Programming Kubernetes" by Hausenblas & Schimanski
- "Cloud Native Go" by Titmus

### Community
- [Gophers Slack](https://gophers.slack.com/)
- [r/golang](https://reddit.com/r/golang)
- [Go Forum](https://forum.golangbridge.org/)

---

## Progress Tracker

| Part | Modules | Status |
|------|---------|--------|
| Part 1: Go Foundations | 01, 02, 03, 04 | [ ] Not Started |
| Part 2: Systems Programming | 05, 06, 07, 08 | [ ] Not Started |
| Part 3: Containers & K8s | 09, 10, 11, 12 | [ ] Not Started |
| Part 4: Infrastructure Tooling | 13, 14, 15 | [ ] Not Started |
| Capstone Projects | projects | [ ] Not Started |

---

## License

This learning roadmap is for personal educational use.

---

**Start your journey: [01-go-fundamentals](./01-go-fundamentals/)**
