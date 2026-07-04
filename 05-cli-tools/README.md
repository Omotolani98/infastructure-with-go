# Module 05: CLI Tools ⭐

> **The pitch:** `kubectl`, `terraform`, `helm`, `gh`, `docker` — you've typed these a thousand times. They're all Go programs built with the *same two libraries* you're about to learn. By the end you'll have your own `myctl` command that feels eerily like kubectl. This is the most instantly-gratifying module in the whole curriculum.

**⏱️ Total: ~5–6 hours in 15–30 min quests.**

**You need:** Modules 01–02. That's all — if you're arriving here as a motivation-boost detour, welcome, that's a legal move.

---

## 🚀 Quick Win (7 minutes — your own command with subcommands)

```bash
mkdir -p ~/go-quests/05/myctl && cd ~/go-quests/05/myctl
go mod init quests/myctl
go get github.com/spf13/cobra@latest
cat << 'EOF' > main.go
package main

import (
    "fmt"
    "os"

    "github.com/spf13/cobra"
)

func main() {
    root := &cobra.Command{Use: "myctl", Short: "My infrastructure CLI 😎"}

    root.AddCommand(&cobra.Command{
        Use:   "ping",
        Short: "Check if myctl is alive",
        Run: func(cmd *cobra.Command, args []string) {
            fmt.Println("pong 🏓")
        },
    })

    if err := root.Execute(); err != nil {
        os.Exit(1)
    }
}
EOF
go run . ping        # → pong 🏓
go run . --help      # → auto-generated help, like a real tool
```

Look at that `--help` output. **Cobra wrote professional help text for you.** You now have the same skeleton kubectl is built on. ✅

> 🔁 **Back after a break?** `go run . --help` in your myctl folder — seeing your own commands listed is the best re-entry drug there is. Then next unticked box.

---

## 🗺️ Quest Map

| Quest | Time | You get |
|-------|------|---------|
| 1. Flags (std lib) | ~15 min | Understand what Cobra automates |
| 2. Cobra subcommands 🌟 | ~25 min | `myctl get pods` — the kubectl feel |
| 3. Flags done right | ~20 min | `-n`, `--output`, required flags |
| 4. Output formats | ~25 min | table / json / yaml, like the pros |
| 5. Viper config | ~25 min | config file + env vars + flags, merged |
| 6. Polish | ~20 min | exit codes, colors, shell completion |
| 🏗️ Boss fight | ~90 min | A full `todo` CLI you'll actually use |

---

## Quest 1: Flags with the Standard Library ⏱️ ~15 min

**One sentence:** Go's built-in `flag` package handles simple tools in 10 lines — and knowing it makes Cobra feel like a luxury, not magic.

```go
name := flag.String("name", "World", "name to greet")
count := flag.Int("count", 1, "number of greetings")
flag.Parse()

for i := 0; i < *count; i++ {
    fmt.Printf("Hello, %s!\n", *name)
}
// flag.Args() gives whatever's left over (positional args)
```

**👐 Try it now:** Build it, run `go run . -name=You -count=3`, then `go run . -h`. Free help text even here!

**🎯 Done when:** you know why the variables are `*name` not `name`. (Flag functions return pointers — Module 01 Quest 5 paying rent already.)

- [ ] Quest 1 complete

---

## Quest 2: Cobra Subcommands 🌟 ⏱️ ~25 min

**One sentence:** Cobra structures a CLI as a tree of commands — `myctl` → `get` → `pods` — exactly like kubectl, because kubectl *is* Cobra.

Structure it like real projects do (Module 02 Quest 7!):

```go
// cmd/root.go
var rootCmd = &cobra.Command{
    Use:   "myctl",
    Short: "A CLI for managing my infrastructure",
}

func Execute() {
    if err := rootCmd.Execute(); err != nil {
        os.Exit(1)
    }
}

// cmd/get.go
var getCmd = &cobra.Command{
    Use:   "get [resource]",
    Short: "Get resources",
    Args:  cobra.MinimumNArgs(1),       // Cobra validates for you
    Run: func(cmd *cobra.Command, args []string) {
        fmt.Printf("Getting %s...\n", args[0])
    },
}

func init() {
    rootCmd.AddCommand(getCmd)
}

// main.go is just:  func main() { cmd.Execute() }
```

**👐 Try it now:** Restructure your Quick Win into `cmd/` files and add `get` and `delete` commands. Run `go run . get pods` and `go run . delete server web-01`. Feel the power.

**🎯 Done when:** `go run . --help` lists your commands, and `go run . get` (no args) politely errors thanks to `MinimumNArgs`.

- [ ] Quest 2 complete 🌟

---

## Quest 3: Flags Done Right ⏱️ ~20 min

**One sentence:** Local flags belong to one command, persistent flags cascade to all children, and Cobra enforces required ones so you don't have to.

```go
func init() {
    // -n shorthand, "default" default — just like kubectl:
    getCmd.Flags().StringP("namespace", "n", "default", "namespace")
    getCmd.Flags().StringP("output", "o", "table", "output format (table|json|yaml)")

    // persistent = this command AND all subcommands:
    rootCmd.PersistentFlags().Bool("verbose", false, "verbose output")

    createCmd.Flags().StringP("image", "i", "", "container image")
    createCmd.MarkFlagRequired("image")   // Cobra yells if missing. Free validation!
}

// Reading them inside Run:
namespace, _ := cmd.Flags().GetString("namespace")
```

**👐 Try it now:** Add `-n/--namespace` and `-o/--output` to your `get` command and print them. Then run `go run . create -h` and admire the auto-documented required flag.

**🎯 Done when:** `go run . get pods -n prod -o json` prints both values, and omitting a required flag produces a clean error (not a panic).

- [ ] Quest 3 complete

---

## Quest 4: Output Formats ⏱️ ~25 min

**One sentence:** Real tools let you choose `-o table|json|yaml`, and it's just a switch statement over three encoders.

```go
type Resource struct {
    Name      string `json:"name" yaml:"name"`
    Namespace string `json:"namespace" yaml:"namespace"`
    Status    string `json:"status" yaml:"status"`
}

func printResources(resources []Resource, format string) error {
    switch format {
    case "json":
        enc := json.NewEncoder(os.Stdout)
        enc.SetIndent("", "  ")
        return enc.Encode(resources)
    case "yaml":
        return yaml.NewEncoder(os.Stdout).Encode(resources)  // gopkg.in/yaml.v3
    case "table":
        w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
        defer w.Flush()
        fmt.Fprintln(w, "NAME\tNAMESPACE\tSTATUS")
        for _, r := range resources {
            fmt.Fprintf(w, "%s\t%s\t%s\n", r.Name, r.Namespace, r.Status)
        }
        return nil
    default:
        return fmt.Errorf("unknown format: %s (use table, json, or yaml)", format)
    }
}
```

**👐 Try it now:** Hardcode 3 fake resources, wire `-o` to this function, and run all three formats. The aligned table columns from `tabwriter` are *chef's kiss*.

**🎯 Done when:** `go run . get pods -o table` looks suspiciously like actual kubectl output. Screenshot-worthy moment.

- [ ] Quest 4 complete

---

## Quest 5: Viper Config ⏱️ ~25 min

**One sentence:** Viper merges config file + env vars + flags into one lookup, with a fixed pecking order: **flag beats env var beats config file beats default**.

```go
func initConfig() {
    viper.AddConfigPath("$HOME")
    viper.AddConfigPath(".")
    viper.SetConfigType("yaml")
    viper.SetConfigName(".myctl")     // finds .myctl.yaml

    viper.SetEnvPrefix("MYCTL")       // MYCTL_SERVER_HOST → server.host
    viper.AutomaticEnv()

    viper.ReadInConfig()              // fine if missing — that's what defaults are for
}

// Anywhere in the app:
host := viper.GetString("server.host")
```

**👐 Try it now:** Create `.myctl.yaml` with `server: {host: localhost, port: 8080}`, add a `config show` command that prints the values, then override with `MYCTL_SERVER_HOST=prod.example.com go run . config show`. Watch the env var win.

**🎯 Done when:** you've seen the same key resolve differently from file vs env var, and can recite the pecking order.

- [ ] Quest 5 complete

---

## Quest 6: Polish ⏱️ ~20 min

**One sentence:** Three tiny touches — error handling with `RunE`, real exit codes, free shell completion — separate "script" from "tool".

```go
var rootCmd = &cobra.Command{
    Use:          "myctl",
    SilenceUsage: true,   // errors shouldn't dump the whole usage screen
}

// Use RunE (return errors) instead of Run (swallow them):
RunE: func(cmd *cobra.Command, args []string) error {
    if err := doThing(); err != nil {
        return fmt.Errorf("doing thing: %w", err)  // Module 02 wrapping!
    }
    return nil
},

// Execute exits nonzero on error → scripts can check $?
func Execute() {
    if err := rootCmd.Execute(); err != nil {
        os.Exit(1)
    }
}
```

And the party trick — Cobra generates shell completion *for free*:

```bash
go run . completion zsh   # yes, tab-completion for YOUR tool
```

**🎯 Done when:** a failing command exits with code 1 (`echo $?` shows it) and prints one clean error line.

- [ ] Quest 6 complete

---

## 🏗️ Boss Fight: A Todo CLI You'll Actually Use ⏱️ ~90 min (split freely: it's 3 clean sessions)

Yes, a todo app — but hear me out: **you have ADHD and you're building your own task capture tool.** This boss fight pays rent forever.

**The spec:**
1. `todo add "email the landlord"` — appends to a JSON file in `$HOME/.todo.json`
2. `todo list` — table output with ID, age ("2d ago"), and text; done items dimmed or hidden
3. `todo done 3` — marks item 3 complete (`todo done 3 4 5` for a combo hit)
4. `todo list -o json` — because you're a professional now (Quest 4)
5. Errors are graceful: missing file = empty list, bad ID = clear message, exit code 1

**Session split:** ① `add` + JSON save/load, ② `list` with table, ③ `done` + polish.

**Stretch (only if hyperfocus strikes):** `todo nag` prints a random unfinished item — pipe it into your shell prompt for chaos-driven productivity.

**🎯 Done when:** you `go install` it and add a real todo from any directory:

```bash
go install .
todo add "finish module 06"
```

- [ ] 🏆 Boss down — **commit:** `git commit -am "Module 05: I have my own CLI now 🛠️"`

---

## 🧪 Optional Side Quests

- **Mock cloud CLI** (~45 min): `server list/create/delete` with fake data, region flags, all three output formats — basically your portfolio's kubectl cosplay.
- **Contexts manager** (~40 min): clone `kubectl config use-context` / `get-contexts` backed by a YAML file. Viper reps.
- **Interactive init** (~30 min): use the [survey](https://github.com/AlecAivazis/survey) library for an `init` wizard with arrow-key menus. Very shiny.

---

## 😵 Overwhelmed? The minimum viable module

Quests 2 + 3 + the boss fight (skip `-o json/yaml` and Viper — just table output). A working `todo` CLI with add/list/done is a complete victory.

---

## 📚 If you want more

- [Cobra docs](https://github.com/spf13/cobra) · [Viper docs](https://github.com/spf13/viper)
- Read real source for fun: [gh CLI](https://github.com/cli/cli) is the cleanest Cobra codebase to explore
- Shiny extras: [color](https://github.com/fatih/color) · [progressbar](https://github.com/schollz/progressbar)

---

## ➡️ Next up

**[06-networking](../06-networking/)** — HTTP servers in 10 lines, a TCP chat server, and gRPC. Your CLIs are about to learn to talk to the internet.
