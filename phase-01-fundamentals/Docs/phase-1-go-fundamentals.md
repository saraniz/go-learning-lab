# Phase 1 – Go Fundamentals & Basic Syntax

This guide introduces the Go tools and core language syntax needed to write small programs. Examples are independent unless stated otherwise. To try a snippet, place it in a `.go` file with `package main` and any required imports.

## 1. Go installation and environment setup

Install Go using the official installer for your operating system, then open a new terminal and check that the tools are available:

```text
go version
go env
```

`go version` prints the installed compiler/toolchain version. `go env` displays Go configuration, including `GOROOT` (the Go installation) and `GOPATH` (a location for Go tools and caches). Modern Go projects do not need to be placed inside `GOPATH`; use a module-based project instead.

Common commands:

```text
go run .
go build .
go test ./...
go fmt ./...
```

Run these from the project directory. `go run .` compiles and runs the current package, `go build .` builds it, `go test ./...` tests packages in the module, and `go fmt ./...` formats Go source files.

## 2. Go workspace and project structure

A Go module is a collection of packages tracked together. Start one in a new project directory:

```text
mkdir hello
cd hello
go mod init example.com/hello
```

This creates `go.mod`, which records the module path and Go version. A simple project might look like:

```text
hello/
├── go.mod
├── main.go
└── greeting/
    └── greeting.go
```

The module path is the import prefix for packages in the module. For example, a package in `greeting/` can be imported as `example.com/hello/greeting`. Keep related source files in the same directory when they belong to the same package.

## 3. Packages and imports

Every Go source file starts with a package clause. An executable program uses `package main` and defines `func main()`:

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, Go")
}
```

`import` makes another package's exported names available. Use parentheses for multiple imports:

```go
import (
    "fmt"
    "strings"
)
```

Package names are conventionally short and lowercase. A name beginning with an uppercase letter is exported and accessible to other packages; a lowercase name is package-private. For example, `strings.ToUpper` is exported.

## 4. Variables (`var`, `:=`)

Use `var` for a declaration. The type can be written explicitly or inferred from the initializer:

```go
var count int
var name string = "Ada"
var ready = true
```

The short declaration `:=` declares and initializes one or more local variables:

```go
count := 3
name, age := "Ada", 37
```

Use `:=` inside functions, not at package level. At least one name on the left side must be new in the current block. Use `var` when you need a package-level variable or want to declare a variable without initializing it immediately.

## 5. Constants (`const`)

Constants are immutable values known at compile time:

```go
const appName = "Go Notes"
const maxAttempts int = 5

func main() {
    const taxRate = 0.08
    fmt.Println(appName, maxAttempts, taxRate)
}
```

Use `const` for fixed values rather than variables that should never change. A constant must be representable at compile time; function calls and other runtime results cannot be assigned to constants.

## 6. Basic data types

Common built-in types include:

| Category | Types | Example |
| --- | --- | --- |
| Boolean | `bool` | `true` |
| Text | `string` | `"hello"` |
| Signed integers | `int`, `int8`, `int16`, `int32`, `int64` | `42` |
| Unsigned integers | `uint`, `uint8`, `uint16`, `uint32`, `uint64` | `uint(42)` |
| Floating point | `float32`, `float64` | `3.14` |
| Complex numbers | `complex64`, `complex128` | `1 + 2i` |
| Unicode code point | `rune` (alias for `int32`) | `'世'` |
| Byte | `byte` (alias for `uint8`) | `'A'` |

Use `int` for general integer calculations and indexes unless a specific width is required. A Go `string` is an immutable sequence of bytes, typically UTF-8 encoded; use `rune` when working with Unicode code points.

## 7. Zero values

Every declared variable has a value, even without an initializer. Go assigns the type's zero value:

| Type | Zero value |
| --- | --- |
| Numeric types | `0` |
| `bool` | `false` |
| `string` | `""` |
| Pointer, function, interface, map, slice, channel | `nil` |
| Struct | A struct whose fields each have their zero values |

```go
var total int
var message string
var enabled bool
fmt.Println(total, message, enabled) // 0 "" false
```

Zero values make many types useful without a separate initialization step. A nil map can be read but must be initialized with `make` before assigning keys.

## 8. Type conversion

Go does not automatically convert between different numeric types. Convert explicitly with `Type(value)`:

```go
var whole int = 12
decimal := float64(whole)
roundedDown := int(3.9) // 3: conversion truncates toward zero
```

Conversions can lose information, such as when a large integer is converted to a narrower type or a float is converted to an integer. Convert strings and numbers with functions from `strconv`, such as `strconv.Atoi` and `strconv.Itoa`; these functions can return errors that should be checked.

## 9. Operators (arithmetic, logical, comparison)

Arithmetic operators include `+`, `-`, `*`, `/`, and `%` (remainder for integers). `++` and `--` are statements, not expressions:

```go
count++
count--
```

Comparison operators are `==`, `!=`, `<`, `<=`, `>`, and `>=`; they produce a `bool`. Logical operators are `&&` (and), `||` (or), and `!` (not):

```go
valid := age >= 18 && hasID
if !valid {
    fmt.Println("Access denied")
}
```

`&&` and `||` short-circuit: the right operand is evaluated only if needed. Parentheses can make complex expressions easier to read. Values of different numeric types must be converted before they can be used together.

## 10. Conditional statements (`if`, `else`, `switch`)

An `if` condition does not use parentheses. Braces are required:

```go
if score >= 90 {
    fmt.Println("A")
} else if score >= 80 {
    fmt.Println("B")
} else {
    fmt.Println("Keep practicing")
}
```

An `if` can include a short statement whose variable is limited to the `if` and `else` blocks:

```go
if n := len(name); n > 0 {
    fmt.Println("Name length:", n)
}
```

`switch` compares a value against cases and runs only the matching case; Go does not fall through by default:

```go
switch day {
case "Saturday", "Sunday":
    fmt.Println("Weekend")
case "Monday":
    fmt.Println("Start of the week")
default:
    fmt.Println("Weekday")
}
```

A condition-only switch works like a readable sequence of `if`/`else if` statements:

```go
switch {
case temperature < 0:
    fmt.Println("Freezing")
case temperature < 20:
    fmt.Println("Cool")
default:
    fmt.Println("Warm")
}
```

## 11. Loops (`for`, nested loops)

Go uses `for` for all loop forms. A three-part loop has an initializer, condition, and post statement:

```go
for i := 0; i < 5; i++ {
    fmt.Println(i)
}
```

A while-style loop omits the initializer and post statement:

```go
count := 0
for count < 3 {
    count++
}
```

An infinite loop omits the condition; use `break` when the work is done. To iterate over a collection, use `range`:

```go
for index, value := range []string{"red", "green", "blue"} {
    fmt.Println(index, value)
}
```

Nested loops are ordinary loops inside loops. Each loop has its own block and variables:

```go
for row := 0; row < 2; row++ {
    for column := 0; column < 3; column++ {
        fmt.Println(row, column)
    }
}
```

## 12. `break` and `continue`

`break` exits the innermost loop or switch. `continue` skips the rest of the current loop iteration and starts the next one:

```go
for n := 0; n < 10; n++ {
    if n%2 == 0 {
        continue // skip even numbers
    }
    if n > 7 {
        break
    }
    fmt.Println(n)
}
```

In nested loops, a labeled `break` can exit an outer loop:

```go
search:
    for row := 0; row < 3; row++ {
        for column := 0; column < 3; column++ {
            if row == column {
                break search
            }
        }
    }
```

Use labels sparingly; a helper function or a clear condition is often easier to follow.

## 13. Functions

Declare a function with `func`, a name, optional parameters, and an optional result type:

```go
func greet() {
    fmt.Println("Hello")
}

func main() {
    greet()
}
```

A function can be declared at package level and called by code in that package. Its name must be unique within the package's scope. Go does not support defining a named function inside another function; use an anonymous function for a function value local to a function.

## 14. Parameters and return values

Parameters specify the values a function receives. Give parameters of the same type a shared type declaration:

```go
func add(a, b int) int {
    return a + b
}
```

Call the function by passing arguments in order:

```go
sum := add(2, 3)
```

The return type follows the parameter list. A function without a result type returns nothing. Use `return` to leave a function and provide its result. Arguments are passed by value; for a pointer parameter, the pointer value is copied, but it can refer to data the caller also uses.

## 15. Multiple return values

A function can return more than one result. This is commonly used for a result and an error:

```go
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, fmt.Errorf("cannot divide by zero")
    }
    return a / b, nil
}

quotient, err := divide(10, 2)
if err != nil {
    log.Fatal(err)
}
fmt.Println(quotient)
```

The caller must receive all returned values, or explicitly discard an unneeded value with `_`. Check errors rather than silently ignoring them.

## 16. Named return values

Return values can have names in the function signature. They act like variables initialized to their zero values:

```go
func rectangle(width, height int) (area int, perimeter int) {
    area = width * height
    perimeter = 2 * (width + height)
    return
}
```

The bare `return` returns the current values of the named results. Named results can be useful when they clarify what each result means, but explicit return expressions are often clearer than a bare return in longer functions.

## 17. Scope and shadowing

A name is usable only within its scope. A variable declared inside a function or block is not available outside that block. A short declaration inside a nested block can shadow an outer variable with the same name:

```go
func main() {
    message := "outer"
    if true {
        message := "inner"
        fmt.Println(message) // inner
    }
    fmt.Println(message) // outer
}
```

The inner `:=` creates a new variable; it does not update the outer one. To assign to the existing variable, use `=`:

```go
message := "outer"
if true {
    message = "updated"
}
```

Be careful with shadowing, especially for `err`: an inner `err := ...` may leave an outer error unchanged. Prefer names and scopes that make the value being read or changed obvious.

## 18. Anonymous functions

An anonymous function has no declared name. It can be assigned to a variable or called immediately:

```go
double := func(n int) int {
    return n * 2
}
fmt.Println(double(4))

func(message string) {
    fmt.Println(message)
}("called immediately")
```

Anonymous functions can capture variables from their surrounding scope, which makes them closures:

```go
prefix := "Hello"
greet := func(name string) string {
    return prefix + ", " + name
}
fmt.Println(greet("Ada"))
```

## 19. Variadic functions

A variadic parameter accepts zero or more values of one type. It must be the final parameter and is available inside the function as a slice:

```go
func sum(values ...int) int {
    total := 0
    for _, value := range values {
        total += value
    }
    return total
}

fmt.Println(sum(1, 2, 3))
```

Pass a slice to a variadic function by adding `...`:

```go
numbers := []int{1, 2, 3}
fmt.Println(sum(numbers...))
```

Without `...`, the slice is one argument and will not match a function expecting individual `int` values.

## 20. Recursion

Recursion is when a function calls itself. Every recursive function needs a base case that stops the calls:

```go
func factorial(n int) int {
    if n <= 1 {
        return 1
    }
    return n * factorial(n-1)
}
```

For `factorial(4)`, the calls reduce the input until the base case, then return results back through the call stack. Validate inputs when the function's contract requires it. For large inputs or work that can be expressed iteratively, a loop may be simpler and avoid excessive call-stack use.

## A small complete program

This example puts packages, a function, conditionals, a loop, and error handling together:

```go
package main

import (
    "fmt"
    "log"
)

func isEven(n int) bool {
    return n%2 == 0
}

func main() {
    for n := 1; n <= 5; n++ {
        if isEven(n) {
            fmt.Println(n, "is even")
            continue
        }
        fmt.Println(n, "is odd")
    }

    if _, err := fmt.Println("Done"); err != nil {
        log.Fatal(err)
    }
}
```

Save it as `main.go` in a module directory and run `go run .`.
