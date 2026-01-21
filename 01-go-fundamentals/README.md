# Module 01: Go Fundamentals

## Overview

This module covers the foundational concepts of Go programming. You'll learn the syntax, data types, control structures, and functions that form the building blocks of every Go program. Mastering these basics is essential before moving to more advanced topics like concurrency and systems programming.

**Why this matters for Infrastructure Engineering:**
- Go is the language of cloud infrastructure (Docker, Kubernetes, Terraform, Prometheus)
- Strong fundamentals enable you to read and contribute to major infrastructure projects
- Go's simplicity and explicit error handling make it ideal for reliable systems

---

## Prerequisites

- Basic programming experience in any language
- Command line familiarity
- Text editor or IDE set up for Go

---

## Learning Objectives

By the end of this module, you will be able to:

- [x] Set up a Go development environment
- [x] Understand Go's type system and variable declarations
- [x] Write functions with multiple return values
- [x] Use control flow structures (if, for, switch)
- [x] Work with arrays, slices, and maps
- [x] Understand pointers and their use cases
- [x] Create and organize Go packages

---

## Key Concepts

### 1. Hello World & Project Structure

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, Infrastructure Engineer!")
}
```

**Go Module Initialization:**
```bash
mkdir myproject && cd myproject
go mod init github.com/yourusername/myproject
```

### 2. Variables & Types

```go
// Variable declarations
var name string = "gopher"
var age int = 10
var isActive bool = true

// Short declaration (inside functions)
count := 42
message := "Hello"

// Constants
const MaxConnections = 100
const (
    StatusOK    = 200
    StatusError = 500
)

// Basic types
// int, int8, int16, int32, int64
// uint, uint8, uint16, uint32, uint64
// float32, float64
// complex64, complex128
// bool
// string
// byte (alias for uint8)
// rune (alias for int32, represents Unicode code point)
```

### 3. Functions

```go
// Basic function
func add(a int, b int) int {
    return a + b
}

// Multiple return values (idiomatic Go)
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}

// Named return values
func rectangle(width, height float64) (area, perimeter float64) {
    area = width * height
    perimeter = 2 * (width + height)
    return // naked return
}

// Variadic functions
func sum(nums ...int) int {
    total := 0
    for _, n := range nums {
        total += n
    }
    return total
}
```

### 4. Control Flow

```go
// If statements
if x > 0 {
    fmt.Println("positive")
} else if x < 0 {
    fmt.Println("negative")
} else {
    fmt.Println("zero")
}

// If with initialization
if err := doSomething(); err != nil {
    log.Fatal(err)
}

// For loop (the only loop in Go)
for i := 0; i < 10; i++ {
    fmt.Println(i)
}

// While-style loop
for condition {
    // ...
}

// Infinite loop
for {
    // break when needed
}

// Range over collections
for index, value := range slice {
    fmt.Printf("%d: %v\n", index, value)
}

// Switch
switch day {
case "Monday":
    fmt.Println("Start of week")
case "Friday":
    fmt.Println("Almost weekend")
default:
    fmt.Println("Regular day")
}

// Type switch
switch v := value.(type) {
case int:
    fmt.Printf("Integer: %d\n", v)
case string:
    fmt.Printf("String: %s\n", v)
}
```

### 5. Arrays, Slices, and Maps

```go
// Arrays (fixed size)
var arr [5]int
arr[0] = 1
arr2 := [3]string{"a", "b", "c"}

// Slices (dynamic, most commonly used)
slice := []int{1, 2, 3, 4, 5}
slice = append(slice, 6)          // Add element
subslice := slice[1:4]            // [2, 3, 4]
length := len(slice)              // 6
capacity := cap(slice)            // depends on growth

// Make slice with capacity
buffer := make([]byte, 0, 1024)

// Maps
userAges := map[string]int{
    "alice": 30,
    "bob":   25,
}
userAges["charlie"] = 35          // Add/update
delete(userAges, "bob")           // Delete
age, exists := userAges["alice"]  // Check existence

// Make map
config := make(map[string]string)
```

### 6. Pointers

```go
// Pointers hold memory addresses
x := 10
p := &x        // p is a pointer to x
fmt.Println(*p) // dereference: prints 10
*p = 20        // modify x through pointer

// Pointers in functions (modify original value)
func increment(val *int) {
    *val++
}

count := 5
increment(&count)
fmt.Println(count) // 6

// Why pointers matter:
// 1. Avoid copying large structs
// 2. Allow functions to modify values
// 3. Share data efficiently
```

### 7. Packages & Imports

```go
// Standard library imports
import (
    "fmt"
    "os"
    "strings"
)

// External package
import "github.com/spf13/cobra"

// Aliased import
import (
    "fmt"
    json "encoding/json"
)

// Blank import (for side effects)
import _ "github.com/lib/pq"

// Creating your own package
// In file: mypackage/helper.go
package mypackage

// Exported (uppercase first letter)
func PublicFunction() {}

// Unexported (lowercase first letter)
func privateFunction() {}
```

---

## Hands-on Exercises

### Exercise 1: Variable Practice
Create a program that:
1. Declares variables of different types
2. Demonstrates type conversion
3. Uses constants

### Exercise 2: FizzBuzz
Write the classic FizzBuzz program:
- Print numbers 1-100
- For multiples of 3, print "Fizz"
- For multiples of 5, print "Buzz"
- For multiples of both, print "FizzBuzz"

### Exercise 3: Slice Operations
Create a program that:
1. Creates a slice of integers
2. Appends elements
3. Removes an element by index
4. Finds the min, max, and average

### Exercise 4: Word Counter
Build a word frequency counter:
1. Take a string input
2. Count occurrences of each word
3. Return a map[string]int

### Exercise 5: Simple Calculator
Create a calculator that:
1. Takes two numbers and an operator
2. Returns result and error for invalid operations
3. Handles division by zero gracefully

---

## Mini-Projects

### Project 1: Temperature Converter
Build a CLI tool that converts between Celsius, Fahrenheit, and Kelvin.

**Requirements:**
- Accept input from command line arguments
- Support all three conversion directions
- Handle invalid input gracefully
- Format output nicely

### Project 2: Simple Data Processor
Create a program that reads a list of numbers and outputs statistics.

**Requirements:**
- Read numbers from a slice (hardcoded is fine)
- Calculate: sum, average, min, max, median
- Find all even/odd numbers
- Sort the numbers

### Project 3: Contact Book
Build an in-memory contact book.

**Requirements:**
- Store contacts with name, email, phone
- Add new contacts
- Search by name
- List all contacts
- Delete contacts

---

## Resources

### Official Documentation
- [A Tour of Go](https://go.dev/tour/) - Interactive tutorial
- [How to Write Go Code](https://go.dev/doc/code)
- [Effective Go](https://go.dev/doc/effective_go)

### Tutorials
- [Go by Example](https://gobyexample.com/) - Annotated examples
- [Learn Go with Tests](https://quii.gitbook.io/learn-go-with-tests/) - TDD approach
- [Gophercises](https://gophercises.com/) - Free coding exercises

### Videos
- [Go Programming - Derek Banas](https://www.youtube.com/watch?v=YS4e4q9oBaU)
- [Learn Go in 12 Minutes](https://www.youtube.com/watch?v=C8LgvuEBraI)

### Books
- "The Go Programming Language" - Donovan & Kernighan (Chapter 1-5)
- "Head First Go" - Jay McGavren

---

## Checklist

### Environment Setup
- [x] Go installed (1.21+)
- [x] GOPATH configured
- [x] IDE/editor set up with Go support
- [x] First "Hello World" program running

### Variables & Types
- [x] Understand var vs := declaration
- [x] Know all basic types
- [x] Can do type conversions
- [x] Understand zero values
- [x] Can use constants and iota

### Functions
- [x] Write basic functions
- [x] Use multiple return values
- [x] Understand named returns
- [x] Write variadic functions
- [x] Use anonymous functions

### Control Flow
- [x] if/else statements
- [x] for loops (all variations)
- [x] switch statements
- [x] range over collections
- [x] break, continue, goto

### Collections
- [x] Arrays vs slices
- [x] Slice operations (append, copy, slice)
- [x] Map operations (create, read, update, delete)
- [x] Iterate over collections

### Pointers
- [x] Understand & and * operators
- [x] Pass pointers to functions
- [x] Know when to use pointers

### Packages
- [x] Create a Go module
- [x] Import standard library packages
- [x] Import external packages
- [x] Create your own package
- [x] Understand exported vs unexported

---

## Next Steps

Once you've completed this module and checked all boxes, move on to:

**[02-go-intermediate](../02-go-intermediate/)** - Structs, interfaces, error handling, and more advanced patterns.
