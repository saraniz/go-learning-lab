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

## Step 2 – Go workspace and project structure

A Go module is a collection of packages tracked together. Create a project folder and initialize a module from inside it:

```text
mkdir hello
cd hello
go mod init example.com/hello
```

`go mod init` creates `go.mod`. This file identifies the module and records the Go language version and, as dependencies are added, the modules the project needs. For example:

```go
module example.com/hello

go 1.26
```

The version shown is illustrative; use the version installed for your project. Do not edit dependency entries by hand unless you understand why they are needed—commands such as `go get` and `go mod tidy` maintain them.

A simple project might look like:

```text
hello/
├── go.mod
├── main.go
└── greeting/
    └── greeting.go
```

The module path is the import prefix for packages in the module. For example, a package in `greeting/` can be imported as `example.com/hello/greeting`. Keep related source files in the same directory when they belong to the same package.

Create `main.go` for the first executable:

```go
package main

import "fmt"

func main() {
    fmt.Println("My first Go program")
}
```

For an executable, `package main` identifies the package as a command, and `func main()` is the entry point called when the program starts. `main` takes no arguments and returns no values. Run the program from the directory containing `go.mod` and `main.go`:

```text
go run .
```

`go run .` builds and runs the current package. You can also run a named file with `go run main.go`.

## Step 3 – Packages and imports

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

Use `fmt.Println` to print values followed by a newline, `fmt.Print` to print without automatically adding a newline, and `fmt.Printf` to format values:

```go
fmt.Println("Hello", "Go")
fmt.Print("One line; ")
fmt.Print("still the same line\n")
fmt.Printf("Name: %s, age: %d\n", "Ada", 37)
```

Common format verbs include `%s` for strings, `%d` for integers, `%f` for floating-point values, `%t` for booleans, and `%T` for a value's type. A mismatched verb can produce a formatting diagnostic such as `%!d(string=hello)`.

Import multiple packages in one parenthesized import block. For example, use `strings` to transform text and `fmt` to display it:

```go
import (
    "fmt"
    "strings"
)

fmt.Println(strings.ToUpper("hello"))
```

Package names are conventionally short and lowercase. A name beginning with an uppercase letter is exported and accessible to other packages; a lowercase name is package-private. For example, `strings.ToUpper` is exported.

## Step 4 – Variables (`var`, `:=`)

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

Declare several variables with a `var` block, or use a short declaration for local variables:

```go
var (
    firstName string = "Ada"
    score     int    = 100
)

func updateScore() {
    score := 90 // This is a new local variable, not the package-level score.
    score = score + 5
    fmt.Println(firstName, score)
}
```

Use `=` to reassign an already-declared variable; `:=` declares at least one new variable in the current block. Go identifiers are case-sensitive. Use short mixed-case names such as `totalCount` rather than underscores; exported names start with an uppercase letter (`CalculateTotal`), while unexported package names start lowercase (`calculateTotal`). Choose meaningful names and avoid confusing names such as `l` and `O`.

## Step 5 – Constants (`const`)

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

Declare related constants in a block:

```go
const (
    statusReady = "ready"
    maxUsers    = 100
)
```

An untyped constant has no fixed type until it is used in a context that requires one. This lets it be used with compatible numeric types:

```go
const untypedLimit = 10
const typedLimit int = 10

var small int8 = untypedLimit // Valid if the constant fits in int8.
// var other int8 = typedLimit // Compile error: int and int8 differ.
```

Constants cannot be reassigned. Use a typed constant when the type is part of the intended API or calculation; otherwise, untyped constants are often convenient.

## Step 6 – Basic data types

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

Use `fmt.Printf` with `%T` to inspect a value's type and suitable verbs to display it:

```go
var count int = 12
var ratio float64 = 2.5
var active bool = true
var greeting string = "hello"
var symbol byte = 'A'
var character rune = '世'

fmt.Printf("count=%d (%T)\n", count, count)
fmt.Printf("ratio=%f (%T)\n", ratio, ratio)
fmt.Printf("active=%t (%T)\n", active, active)
fmt.Printf("greeting=%s (%T)\n", greeting, greeting)
fmt.Printf("byte=%c (%T), rune=%c (%T)\n", symbol, symbol, character, character)
```

`byte` represents one byte, while `rune` represents a Unicode code point. A character such as `'世'` cannot fit in a `byte`, but can be represented as a `rune`.

## Step 7 – Zero values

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

Zero values make many types useful without a separate initialization step. Floats default to `0` (displayed as `0` or `0.000000` depending on formatting). A nil map can be read but must be initialized with `make` before assigning keys.

```go
var whole int
var decimal float64
var enabled bool
var text string

fmt.Printf("int=%d float=%f bool=%t string=%q\n",
    whole, decimal, enabled, text)
```

The `%q` verb shows the empty string clearly as `""`. Declaring a variable without an explicit initializer is called zero-value initialization; it is valid for both local and package-level variables.

## Step 8 – Type conversion

Go does not automatically convert between different numeric types. Convert explicitly with `Type(value)`:

```go
var whole int = 12
decimal := float64(whole)
roundedDown := int(3.9) // 3: conversion truncates toward zero
```

Conversions can lose information, such as when a large integer is converted to a narrower type or a float is converted to an integer. A float-to-integer conversion truncates toward zero; it does not round.

Use `strconv.Itoa` to convert an integer to a string. Use `strconv.Atoi` to parse a string as an integer; it returns both the parsed value and an error:

```go
import (
    "fmt"
    "strconv"
)

whole := 42
asText := strconv.Itoa(whole)
fmt.Println(asText)

parsed, err := strconv.Atoi("123")
if err != nil {
    fmt.Println("invalid integer:", err)
    return
}
fmt.Println(parsed)
```

Always check parsing errors before using the result. For input such as `"12x"`, `Atoi` returns a non-nil error. Explicit conversions use the syntax `TargetType(value)`; they are different from parsing text, which uses library functions.

## Step 9 – Operators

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

Assignment operators include `=`, `+=`, `-=`, and `*=`. Go also has `/=` and `%=`:

```go
count := 10
count += 2 // count = count + 2
count -= 1
count *= 3
count /= 2
count %= 4
```

`++` and `--` are standalone statements in Go; they cannot be used inside expressions or assignments (for example, `x = count++` is invalid).

Operator precedence determines which operation is evaluated first. From tighter to looser, arithmetic multiplication/division/remainder precede addition/subtraction; comparisons follow arithmetic; `&&` precedes `||`. Use parentheses to make intent clear:

```go
result := (2 + 3) * 4
allowed := isMember || (age >= 18 && hasPermission)
```

## Step 10 – Conditional statements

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

Nested conditions put an `if` inside another `if`. Use them when the inner decision only matters after the outer condition succeeds:

```go
if loggedIn {
    if isAdmin {
        fmt.Println("Admin dashboard")
    } else {
        fmt.Println("User dashboard")
    }
}
```

A `switch` case can list multiple matching values separated by commas, as in the weekday/weekend example. A `switch` without an expression evaluates the boolean conditions in its cases from top to bottom and runs the first matching case.

## Step 11 – Loops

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

Use a `for` loop to count over a numeric range:

```go
for number := 1; number <= 5; number++ {
    fmt.Println(number)
}
```

`range` over an array or slice returns its index and element. You can ignore an unused result with `_`:

```go
colors := [3]string{"red", "green", "blue"}
for index, color := range colors {
    fmt.Println(index, color)
}
for _, color := range colors {
    fmt.Println(color)
}
```

When ranging over a string, the index is a byte offset and the value is a `rune`, so it handles multi-byte UTF-8 characters:

```go
for byteIndex, character := range "Go世" {
    fmt.Printf("%d: %c\n", byteIndex, character)
}
```

## Step 12 – `break` and `continue`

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

In nested loops, an unlabeled `break` or `continue` affects only the innermost loop. To skip to the next outer-loop iteration from an inner loop, label the outer loop and use `continue label`:

```go
rows:
    for row := 0; row < 3; row++ {
        for column := 0; column < 3; column++ {
            if column == 1 {
                continue rows
            }
            fmt.Println(row, column)
        }
    }
```

Use labeled control flow only when it makes the nested-loop behavior clearer.

## Step 13 – Functions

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

Functions package reusable behavior: they give a task a name, let callers provide inputs, and can return results. Function names use mixedCaps rather than underscores. An uppercase first letter makes a package-level function exported; a lowercase first letter keeps it unexported. The special `main` function is the entry point, not a function to export.

## Step 14 – Parameters and return values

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

Parameters and results can use different types. The caller must pass arguments with the declared types:

```go
func describe(name string, age int) string {
    return fmt.Sprintf("%s is %d years old", name, age)
}

description := describe("Ada", 37)
fmt.Println(description)
```

The function signature is `func name(parameters) resultType`. When parameters share a type, write it once after the last parameter name, such as `(width, height int)`.

## Step 15 – Multiple return values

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

The caller receives results in the same order as the function declares them:

```go
func minMax(a, b int) (int, int) {
    if a < b {
        return a, b
    }
    return b, a
}

smallest, largest := minMax(8, 3)
fmt.Println(smallest, largest)
```

Use `_` to ignore a result you intentionally do not need, for example `_, err := divide(10, 2)`. The caller must account for every returned value, either by assigning it to a name or `_`. Returning `(value, error)` is a common Go pattern; check a non-nil error before using the value.

## Step 16 – Named return values

Return values can have names in the function signature. They act like variables initialized to their zero values:

```go
func rectangle(width, height int) (area int, perimeter int) {
    area = width * height
    perimeter = 2 * (width + height)
    return
}
```

The bare `return` returns the current values of the named results. Named results can be useful when they clarify what each result means, but explicit return expressions are often clearer than a bare return in longer functions.

Compare named returns with regular returns:

```go
func rectangleArea(width, height int) int {
    return width * height
}

func rectangleDimensions(width, height int) (area int, perimeter int) {
    area = width * height
    perimeter = 2 * (width + height)
    return // Naked return: returns the named result variables.
}
```

Named results are initialized to their type's zero value. A naked return is valid only when results are named; prefer explicit return expressions when they make the result easier to understand.

## Step 17 – Scope and shadowing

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

Package-level variables are declared outside functions with `var` and are visible throughout their package. Local variables are declared inside functions and are available only in the enclosing function or block. A function parameter is local to that function. Braces introduce blocks, including the bodies of `if`, `switch`, and loops.

An `if` initializer and its variable are scoped to that `if` and its `else` branches:

```go
if count := len("Go"); count > 0 {
    fmt.Println(count)
}
// count is not available here.

for i := 0; i < 2; i++ {
    message := "inside loop"
    fmt.Println(i, message)
}
// i and message are not available here.
```

## Step 18 – Anonymous functions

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

An anonymous function can also be passed as an argument when a function expects a function value:

```go
func apply(n int, operation func(int) int) int {
    return operation(n)
}

result := apply(5, func(n int) int {
    return n * n
})
fmt.Println(result)
```

## Step 19 – Variadic functions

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

Calling a variadic function with no arguments is allowed; its variadic parameter is an empty slice. The `...` in the parameter declaration collects arguments, while `slice...` at a call site expands a slice into the variadic arguments.

## Step 20 – Recursion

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

Fibonacci numbers provide another recursion example. For a nonnegative input, define the first two values as the base cases, then sum the two preceding values:

```go
func fibonacci(n int) int {
    if n < 2 {
        return n
    }
    return fibonacci(n-1) + fibonacci(n-2)
}
```

This direct recursive version is easy to understand but repeats work and becomes very slow as `n` grows. Each call uses stack space until it returns; although Go stacks grow as needed, deep or unbounded recursion can still use substantial resources. For larger Fibonacci inputs, use an iterative approach or memoization.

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
