# Module 05: CLI Tools

## Overview

Command-line tools are the backbone of infrastructure engineering. This module covers building production-quality CLI applications using Cobra and Viper - the same libraries used by kubectl, docker, and hugo. You'll learn argument parsing, configuration management, and CLI best practices.

**Why this matters for Infrastructure Engineering:**
- kubectl, terraform, helm - all are Go CLIs
- Infrastructure automation requires robust command-line tools
- Good CLIs improve developer experience and adoption
- Understanding CLI patterns helps you use and extend existing tools

---

## Prerequisites

- Completed Part 1: Go Foundations
- Comfortable with structs, interfaces, and error handling

---

## Learning Objectives

By the end of this module, you will be able to:

- [ ] Build CLIs with Cobra
- [ ] Manage configuration with Viper
- [ ] Handle flags and arguments properly
- [ ] Implement subcommands
- [ ] Add shell completion
- [ ] Create interactive prompts
- [ ] Package and distribute CLI tools

---

## Key Concepts

### 1. Basic CLI with Standard Library

```go
package main

import (
    "flag"
    "fmt"
    "os"
)

func main() {
    // Define flags
    name := flag.String("name", "World", "name to greet")
    count := flag.Int("count", 1, "number of greetings")
    verbose := flag.Bool("verbose", false, "verbose output")

    // Parse flags
    flag.Parse()

    // Access positional arguments
    args := flag.Args()

    if *verbose {
        fmt.Printf("Greeting %s, %d times\n", *name, *count)
    }

    for i := 0; i < *count; i++ {
        fmt.Printf("Hello, %s!\n", *name)
    }

    if len(args) > 0 {
        fmt.Println("Additional args:", args)
    }
}
```

### 2. Cobra Basics

```bash
# Install Cobra
go get -u github.com/spf13/cobra/cobra

# Initialize new CLI project
cobra-cli init myctl
```

```go
// cmd/root.go
package cmd

import (
    "fmt"
    "os"

    "github.com/spf13/cobra"
)

var cfgFile string

var rootCmd = &cobra.Command{
    Use:   "myctl",
    Short: "A CLI tool for managing my infrastructure",
    Long: `myctl is a CLI tool that helps you manage
infrastructure resources efficiently.

Examples:
  myctl get pods
  myctl create deployment nginx --replicas=3`,
}

func Execute() {
    if err := rootCmd.Execute(); err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
}

func init() {
    cobra.OnInitialize(initConfig)

    rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "",
        "config file (default is $HOME/.myctl.yaml)")
}

func initConfig() {
    // Configuration initialization
}
```

### 3. Subcommands

```go
// cmd/get.go
package cmd

import (
    "fmt"

    "github.com/spf13/cobra"
)

var getCmd = &cobra.Command{
    Use:   "get [resource]",
    Short: "Get resources",
    Long:  `Get one or more resources from the system.`,
    Args:  cobra.MinimumNArgs(1),
    Run: func(cmd *cobra.Command, args []string) {
        resource := args[0]
        namespace, _ := cmd.Flags().GetString("namespace")
        output, _ := cmd.Flags().GetString("output")

        fmt.Printf("Getting %s in namespace %s (format: %s)\n",
            resource, namespace, output)
    },
}

func init() {
    rootCmd.AddCommand(getCmd)

    // Local flags (only for this command)
    getCmd.Flags().StringP("namespace", "n", "default", "namespace")
    getCmd.Flags().StringP("output", "o", "table", "output format (table, json, yaml)")
}

// cmd/create.go
var createCmd = &cobra.Command{
    Use:   "create",
    Short: "Create resources",
}

var createDeploymentCmd = &cobra.Command{
    Use:   "deployment [name]",
    Short: "Create a deployment",
    Args:  cobra.ExactArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        name := args[0]
        replicas, _ := cmd.Flags().GetInt("replicas")
        image, _ := cmd.Flags().GetString("image")

        if image == "" {
            return fmt.Errorf("--image is required")
        }

        fmt.Printf("Creating deployment %s with %d replicas using %s\n",
            name, replicas, image)
        return nil
    },
}

func init() {
    rootCmd.AddCommand(createCmd)
    createCmd.AddCommand(createDeploymentCmd)

    createDeploymentCmd.Flags().IntP("replicas", "r", 1, "number of replicas")
    createDeploymentCmd.Flags().StringP("image", "i", "", "container image")
    createDeploymentCmd.MarkFlagRequired("image")
}
```

### 4. Viper Configuration

```go
package cmd

import (
    "fmt"
    "os"

    "github.com/spf13/cobra"
    "github.com/spf13/viper"
)

func initConfig() {
    if cfgFile != "" {
        viper.SetConfigFile(cfgFile)
    } else {
        home, err := os.UserHomeDir()
        cobra.CheckErr(err)

        viper.AddConfigPath(home)
        viper.AddConfigPath(".")
        viper.SetConfigType("yaml")
        viper.SetConfigName(".myctl")
    }

    // Read environment variables
    viper.SetEnvPrefix("MYCTL")
    viper.AutomaticEnv()

    // Read config file
    if err := viper.ReadInConfig(); err == nil {
        fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
    }
}

// Example config file (.myctl.yaml)
/*
server:
  host: localhost
  port: 8080
database:
  url: postgres://localhost:5432/mydb
log:
  level: info
  format: json
*/

// Accessing config values
func connectToServer() {
    host := viper.GetString("server.host")
    port := viper.GetInt("server.port")

    fmt.Printf("Connecting to %s:%d\n", host, port)
}

// Binding flags to viper
func init() {
    rootCmd.PersistentFlags().String("server-host", "localhost", "server host")
    viper.BindPFlag("server.host", rootCmd.PersistentFlags().Lookup("server-host"))

    // Environment variable binding
    viper.BindEnv("server.host", "MYCTL_SERVER_HOST")
}

// Config priority (highest to lowest):
// 1. Explicit Set
// 2. Flag
// 3. Environment variable
// 4. Config file
// 5. Default value
```

### 5. Output Formatting

```go
import (
    "encoding/json"
    "fmt"
    "os"
    "text/tabwriter"

    "gopkg.in/yaml.v3"
)

type Resource struct {
    Name      string `json:"name" yaml:"name"`
    Namespace string `json:"namespace" yaml:"namespace"`
    Status    string `json:"status" yaml:"status"`
}

func printResources(resources []Resource, format string) error {
    switch format {
    case "json":
        return printJSON(resources)
    case "yaml":
        return printYAML(resources)
    case "table":
        return printTable(resources)
    default:
        return fmt.Errorf("unknown format: %s", format)
    }
}

func printJSON(v interface{}) error {
    encoder := json.NewEncoder(os.Stdout)
    encoder.SetIndent("", "  ")
    return encoder.Encode(v)
}

func printYAML(v interface{}) error {
    encoder := yaml.NewEncoder(os.Stdout)
    return encoder.Encode(v)
}

func printTable(resources []Resource) error {
    w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
    defer w.Flush()

    // Header
    fmt.Fprintln(w, "NAME\tNAMESPACE\tSTATUS")

    // Rows
    for _, r := range resources {
        fmt.Fprintf(w, "%s\t%s\t%s\n", r.Name, r.Namespace, r.Status)
    }

    return nil
}
```

### 6. Interactive Prompts

```go
import (
    "bufio"
    "fmt"
    "os"
    "strings"

    "github.com/AlecAivazis/survey/v2"
)

// Simple prompt
func simplePrompt() string {
    reader := bufio.NewReader(os.Stdin)
    fmt.Print("Enter your name: ")
    name, _ := reader.ReadString('\n')
    return strings.TrimSpace(name)
}

// Using survey library
func interactivePrompt() error {
    answers := struct {
        Name      string
        Namespace string
        Replicas  int
        Confirm   bool
    }{}

    questions := []*survey.Question{
        {
            Name:     "name",
            Prompt:   &survey.Input{Message: "Deployment name:"},
            Validate: survey.Required,
        },
        {
            Name: "namespace",
            Prompt: &survey.Select{
                Message: "Namespace:",
                Options: []string{"default", "production", "staging"},
            },
        },
        {
            Name: "replicas",
            Prompt: &survey.Input{
                Message: "Number of replicas:",
                Default: "1",
            },
        },
        {
            Name:   "confirm",
            Prompt: &survey.Confirm{Message: "Create deployment?"},
        },
    }

    if err := survey.Ask(questions, &answers); err != nil {
        return err
    }

    if answers.Confirm {
        fmt.Printf("Creating %s in %s with %d replicas\n",
            answers.Name, answers.Namespace, answers.Replicas)
    }

    return nil
}
```

### 7. Shell Completion

```go
// cmd/completion.go
var completionCmd = &cobra.Command{
    Use:   "completion [bash|zsh|fish|powershell]",
    Short: "Generate shell completion scripts",
    Long: `Generate shell completion scripts for myctl.

To load completions:

Bash:
  $ source <(myctl completion bash)
  # To load for each session:
  $ echo "source <(myctl completion bash)" >> ~/.bashrc

Zsh:
  $ source <(myctl completion zsh)

Fish:
  $ myctl completion fish | source
`,
    Args:      cobra.ExactValidArgs(1),
    ValidArgs: []string{"bash", "zsh", "fish", "powershell"},
    RunE: func(cmd *cobra.Command, args []string) error {
        switch args[0] {
        case "bash":
            return rootCmd.GenBashCompletion(os.Stdout)
        case "zsh":
            return rootCmd.GenZshCompletion(os.Stdout)
        case "fish":
            return rootCmd.GenFishCompletion(os.Stdout, true)
        case "powershell":
            return rootCmd.GenPowerShellCompletion(os.Stdout)
        }
        return nil
    },
}

// Custom completion for flags
func init() {
    getCmd.RegisterFlagCompletionFunc("namespace", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
        // Return dynamic list of namespaces
        namespaces := []string{"default", "kube-system", "production", "staging"}
        return namespaces, cobra.ShellCompDirectiveNoFileComp
    })
}
```

### 8. Error Handling & Exit Codes

```go
const (
    ExitSuccess = 0
    ExitError   = 1
    ExitUsage   = 2
)

var rootCmd = &cobra.Command{
    Use:          "myctl",
    SilenceUsage: true,  // Don't show usage on error
    RunE: func(cmd *cobra.Command, args []string) error {
        // Return error instead of os.Exit
        return nil
    },
}

func Execute() {
    if err := rootCmd.Execute(); err != nil {
        // Error already printed by Cobra
        os.Exit(ExitError)
    }
}

// Custom error types
type UsageError struct {
    message string
}

func (e *UsageError) Error() string {
    return e.message
}

// In command
RunE: func(cmd *cobra.Command, args []string) error {
    if someCondition {
        cmd.SilenceUsage = false  // Show usage for this error
        return &UsageError{"invalid arguments provided"}
    }

    if err := doSomething(); err != nil {
        return fmt.Errorf("operation failed: %w", err)
    }

    return nil
},
```

---

## Hands-on Exercises

### Exercise 1: Basic CLI
Build a CLI that:
1. Takes a `--name` flag
2. Takes a `--count` flag
3. Prints a greeting the specified number of times

### Exercise 2: Subcommands
Create a `todo` CLI with subcommands:
1. `todo add "task description"`
2. `todo list`
3. `todo done <id>`
4. Store tasks in a JSON file

### Exercise 3: Configuration
Build a CLI that:
1. Reads config from file, env vars, and flags
2. Shows which config source is being used
3. Has a `config show` command

### Exercise 4: Output Formats
Create a CLI that:
1. Fetches data (mock it)
2. Supports `--output` flag (table, json, yaml)
3. Has nice table formatting with headers

### Exercise 5: Interactive Mode
Build a CLI that:
1. Has an interactive `init` command
2. Asks for project name, type, options
3. Generates a config file from answers

---

## Mini-Projects

### Project 1: Infrastructure CLI
Build a CLI for managing cloud resources (mock backend).

**Requirements:**
- Commands: `server list`, `server create`, `server delete`
- Flags for region, size, tags
- Configuration file support
- Multiple output formats
- Shell completion

### Project 2: Configuration Manager
Build a tool similar to `kubectl config`.

**Requirements:**
- Manage multiple contexts/clusters
- `config use-context`, `config get-contexts`
- `config set` for updating values
- Store in YAML file

### Project 3: Log Viewer
Create a CLI for viewing and filtering logs.

**Requirements:**
- Read from file or stdin
- Filter by level, time range, pattern
- Color-coded output
- Follow mode (`-f`)
- JSON log parsing

### Project 4: Release Manager
Build a CLI for managing releases.

**Requirements:**
- `release list`, `release create`, `release rollback`
- Git tag integration
- Changelog generation
- Semantic versioning support
- Confirmation prompts

---

## Resources

### Official Documentation
- [Cobra Documentation](https://github.com/spf13/cobra)
- [Viper Documentation](https://github.com/spf13/viper)
- [Go flag package](https://pkg.go.dev/flag)

### Tutorials
- [Building CLI Apps in Go](https://spf13.com/presentation/building-an-awesome-cli-app-in-go-oscon/)
- [Cobra Generator](https://github.com/spf13/cobra-cli)

### Libraries
- [cobra](https://github.com/spf13/cobra) - CLI framework
- [viper](https://github.com/spf13/viper) - Configuration
- [survey](https://github.com/AlecAivazis/survey) - Interactive prompts
- [color](https://github.com/fatih/color) - Terminal colors
- [tablewriter](https://github.com/olekukonko/tablewriter) - ASCII tables
- [progressbar](https://github.com/schollz/progressbar) - Progress bars

### Examples to Study
- [kubectl](https://github.com/kubernetes/kubectl)
- [hugo](https://github.com/gohugoio/hugo)
- [gh (GitHub CLI)](https://github.com/cli/cli)
- [terraform](https://github.com/hashicorp/terraform)

---

## Checklist

### Basic CLI
- [ ] Parse command-line flags
- [ ] Handle positional arguments
- [ ] Use short and long flag forms
- [ ] Set default values
- [ ] Mark required flags

### Cobra
- [ ] Create root command
- [ ] Add subcommands
- [ ] Use persistent vs local flags
- [ ] Implement command aliases
- [ ] Add command examples in help

### Viper
- [ ] Read from config files
- [ ] Support multiple formats (yaml, json, toml)
- [ ] Bind environment variables
- [ ] Bind flags to config
- [ ] Understand config precedence

### Output
- [ ] Support JSON output
- [ ] Support YAML output
- [ ] Create formatted tables
- [ ] Use colors appropriately
- [ ] Handle quiet/verbose modes

### User Experience
- [ ] Write good help text
- [ ] Add examples
- [ ] Implement shell completion
- [ ] Handle errors gracefully
- [ ] Use appropriate exit codes

### Advanced
- [ ] Interactive prompts
- [ ] Progress indicators
- [ ] Confirmation dialogs
- [ ] Configuration validation
- [ ] Plugin system

---

## Next Steps

Once you've completed this module, move on to:

**[06-networking](../06-networking/)** - HTTP servers, clients, gRPC, and network programming.
