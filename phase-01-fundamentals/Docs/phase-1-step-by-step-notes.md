# Phase 1 – Step-by-Step Notes

Use these notes alongside `phase-1-go-fundamentals.md`. Each step introduces syntax, explains what it does, and suggests a small practice task. The Go snippets are teaching examples; put them inside a suitable `package main` file and add the imports they use.

## Step 2 – Go workspace and project structure

Create a folder, enter it, and initialize a module:

```text
mkdir hello
cd hello
go mod init example.com/hello
```

`go mod init` creates `go.mod`, which identifies the module and records the Go version and dependencies. A module is the root used for resolving package imports. A typical small program has `go.mod` and `main.go` in the same folder.

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello from my project")
}
```

`package main` marks an executable package. `func main()` is the program entry point: it takes no arguments and returns no values. Run the package from its module folder:

```text
go run .
```

**Practice:** Create a new module, add `main.go`, change the greeting, and run it with `go run .`.

## Step 3 – Packages and imports

A package groups Go source files in one directory. Every `.go` file begins with a package clause. Executables use `package main`; reusable packages use a descriptive lowercase name. Import a package to use its exported identifiers:

```go
import "fmt"

func main() {
    fmt.Println("Prints a line")
    fmt.Print("Prints without a newline ")
    fmt.Printf("Formatted: %s (%d)\n", "Go", 1)
}
```

Use parentheses to import multiple packages:

```go
import (
    "fmt"
    "strings"
)

func main() {
    fmt.Println(strings.ToUpper("hello"))
}
```

`Println` adds a newline, `Print` does not, and `Printf` uses format verbs such as `%s` (string), `%d` (integer), `%f` (float), `%t` (boolean), and `%T` (type). An exported identifier starts with an uppercase letter, for example `strings.ToUpper`.

**Practice:** Import `fmt` and `strings`; print a sentence normally, without a newline, and in uppercase.

## Step 4 – Variables

`var` declares a variable, optionally with a type and initial value:

```go
var count int
var language string = "Go"
var ready = true
```

Inside a function, `:=` declares and initializes a local variable, inferring its type:

```go
func main() {
    count := 1
    name, score := "Ada", 95
    count = count + 1 // Use = to reassign an existing variable.
    fmt.Println(count, name, score)
}
```

Use `var` at package scope or when declaring without an initial value. Use `:=` for concise local declarations; at least one name on its left side must be new in the current block. Go names are case-sensitive and conventionally use mixedCaps (`totalCount`). Uppercase first letters make package-level identifiers exported; lowercase names are unexported.

**Practice:** Declare a name and a score, print them, then update the score using `=`.

## Step 5 – Constants

Declare a constant with `const`. Its value cannot be reassigned and must be known at compile time:

```go
const appName = "Go Lab"
const maxAttempts int = 3

const (
    statusReady = "ready"
    statusDone  = "done"
)
```

An untyped constant, such as `const limit = 10`, can be used in different compatible numeric contexts. A typed constant, such as `const typedLimit int = 10`, has a specific type and is not implicitly interchangeable with another numeric type.

**Practice:** Define a constant for a course title and another for the number of lessons. Try changing one after declaration and observe the compile-time error.

## Step 6 – Basic data types

Frequently used Go types:

| Type | Typical use |
| --- | --- |
| `int`, `int8`, `int32`, `int64` | Whole numbers |
| `float32`, `float64` | Numbers with fractional parts |
| `bool` | `true` or `false` |
| `string` | Text |
| `byte` | Alias for `uint8`, one byte |
| `rune` | Alias for `int32`, a Unicode code point |

Use `%T` with `fmt.Printf` to display a value's type:

```go
var age int = 25
var ratio float64 = 1.5
var active bool = true
var title string = "Go"
var letter byte = 'G'
var character rune = '世'

fmt.Printf("%d %T\n", age, age)
fmt.Printf("%f %T\n", ratio, ratio)
fmt.Printf("%t %T\n", active, active)
fmt.Printf("%s %T\n", title, title)
fmt.Printf("%c %T; %c %T\n", letter, letter, character, character)
```

A byte represents a single byte; a rune can represent a Unicode code point such as `'世'`. A Go string contains bytes, usually UTF-8 encoded.

**Practice:** Declare one value of each type and print each value alongside `%T`.

## Step 7 – Zero values

When a variable is declared without an initializer, Go gives it the type's zero value:

| Type | Zero value |
| --- | --- |
| Integer and floating-point types | `0` |
| `bool` | `false` |
| `string` | `""` |
| Pointer, map, slice, function, interface, channel | `nil` |

```go
var count int
var price float64
var available bool
var message string

fmt.Printf("%d %f %t %q\n", count, price, available, message)
```

Zero-value initialization means an explicit initializer is not required for a variable to have a valid starting value. Some zero values, such as a nil map, have limitations; initialize a map with `make` before assigning entries.

**Practice:** Remove initial values from several declarations and print the values you get.

## Step 8 – Type conversion

Go requires explicit conversion between numeric types:

```go
whole := 7
decimal := float64(whole)
truncated := int(3.9) // 3: truncates toward zero; it does not round.
```

To convert between numbers and text, use `strconv`:

```go
import (
    "fmt"
    "strconv"
)

text := strconv.Itoa(42)
number, err := strconv.Atoi("123")
if err != nil {
    fmt.Println("Could not parse integer:", err)
    return
}
fmt.Println(text, number)
```

`Atoi` reports invalid input through its error result. Check that error before using the parsed value. Converting a float to an integer or a large integer to a narrower type can lose information.

**Practice:** Parse `"256"` and then `"25x"`; handle both outcomes without ignoring the error.

## Step 9 – Operators

Arithmetic: `+`, `-`, `*`, `/`, `%` (integer remainder). Comparison: `==`, `!=`, `>`, `<`, `>=`, `<=`. Logical: `&&`, `||`, `!`.

Assignment operators update an existing variable:

```go
count := 10
count += 2
count -= 1
count *= 3
count /= 2
count %= 4
```

`++` and `--` are statements, not expressions:

```go
count++
count--
```

Multiplication, division, and remainder bind more tightly than addition and subtraction. Comparisons are evaluated after arithmetic; `&&` binds more tightly than `||`. Parentheses make intended grouping clear:

```go
result := (2 + 3) * 4
allowed := isMember || (age >= 18 && hasPermission)
```

**Practice:** Compute the same expression with and without parentheses and explain the different result.

## Step 10 – Conditional statements

Go conditions do not use parentheses, and braces are required:

```go
if score >= 90 {
    fmt.Println("Excellent")
} else if score >= 60 {
    fmt.Println("Passed")
} else {
    fmt.Println("Try again")
}
```

An `if` can contain an initializer scoped to that `if` and its `else`:

```go
if length := len(name); length > 0 {
    fmt.Println("Name length:", length)
}
```

Use `switch` to choose among cases. Multiple values can share a case, and Go does not fall through to the next case by default:

```go
switch day {
case "Saturday", "Sunday":
    fmt.Println("Weekend")
default:
    fmt.Println("Weekday")
}
```

A `switch` without an expression is useful when each case has a condition:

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

Nested `if` statements put one decision inside another. Use nesting when the inner decision only matters if the outer condition is true.

**Practice:** Classify a score into three grades, then classify a day as weekday or weekend.

## Step 11 – Loops

Go uses `for` for counting loops, while-style loops, and infinite loops. A counting loop has initialization, condition, and post statements:

```go
for i := 0; i < 5; i++ {
    fmt.Println(i)
}
```

A while-style loop keeps only the condition:

```go
count := 0
for count < 3 {
    count++
}
```

An infinite loop omits the condition; it normally needs a `break` or another way to return. Loops can be nested to visit rows and columns:

```go
for row := 0; row < 2; row++ {
    for column := 0; column < 3; column++ {
        fmt.Println(row, column)
    }
}
```

`range` gives an index and value for arrays and slices. Use `_` to ignore an unused result:

```go
colors := [3]string{"red", "green", "blue"}
for index, color := range colors {
    fmt.Println(index, color)
}
for _, color := range colors {
    fmt.Println(color)
}
```

Ranging over a string gives byte offsets and `rune` values, so it handles multi-byte UTF-8 characters:

```go
for byteIndex, character := range "Go世" {
    fmt.Printf("%d: %c\n", byteIndex, character)
}
```

**Practice:** Print 1 through 10, make a multiplication grid with nested loops, and range over a string containing a non-ASCII character.

## Step 12 – `break` and `continue`

`break` exits the innermost loop. `continue` skips the remainder of the current iteration:

```go
for n := 0; n < 10; n++ {
    if n%2 == 0 {
        continue
    }
    if n > 7 {
        break
    }
    fmt.Println(n)
}
```

In nested loops, an unlabeled `break` or `continue` affects only the innermost loop. A label lets control flow target an outer loop:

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

Labels are best used sparingly; clear loop conditions or helper functions are often easier to read.

**Practice:** Stop a search when you find a target. In another nested loop, skip to the next row when a condition is met.

## Step 13 – Functions

Functions package reusable work behind a name. Declare a function with `func`, then call it by writing its name and parentheses:

```go
func greet() {
    fmt.Println("Hello")
}

func main() {
    greet()
}
```

Named functions are declared at package scope. Function names conventionally use mixedCaps. An uppercase first letter exports a package-level function; a lowercase first letter keeps it package-private. `main` is the entry point of an executable.

**Practice:** Write two small functions without parameters and call both from `main`.

## Step 14 – Parameters and return values

Parameters describe the inputs to a function. The result type follows the parameter list:

```go
func add(a, b int) int {
    return a + b
}

func describe(name string, age int) string {
    return fmt.Sprintf("%s is %d", name, age)
}
```

Call the function with arguments of the declared types and save a returned value:

```go
sum := add(2, 3)
description := describe("Ada", 37)
fmt.Println(sum, description)
```

When adjacent parameters share a type, write it once after the names, as in `(a, b int)`. A function without a result type returns nothing. Go passes arguments by value.

**Practice:** Create functions that accept different types, return a result, and are called with several argument values.

## Step 15 – Multiple return values

A Go function can return multiple values. Callers receive them in declared order:

```go
func minMax(a, b int) (int, int) {
    if a < b {
        return a, b
    }
    return b, a
}

smallest, largest := minMax(8, 3)
```

Use `_` to deliberately ignore a result:

```go
_, largest = minMax(8, 3)
```

A common pattern returns a value and an error:

```go
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, fmt.Errorf("cannot divide by zero")
    }
    return a / b, nil
}

result, err := divide(10, 2)
if err != nil {
    fmt.Println("Error:", err)
    return
}
fmt.Println(result)
```

Check errors instead of discarding them or using a result after an operation failed.

**Practice:** Return two computed values from one function, then return an error for an invalid input.

## Step 16 – Named return values

Names can be included in the result list. They act like local result variables, initialized to their zero values:

```go
func rectangle(width, height int) (area int, perimeter int) {
    area = width * height
    perimeter = 2 * (width + height)
    return
}
```

The bare `return` is called a naked return; it returns the current named results. The equivalent function with regular results is:

```go
func rectangleArea(width, height int) int {
    return width * height
}
```

Named returns can clarify the meaning of multiple results, but naked returns can make longer functions harder to follow. Prefer explicit return expressions when they improve clarity.

**Practice:** Write the same two-result function with named results and with explicit result expressions.

## Step 17 – Scope and shadowing

Package-level variables are declared outside functions and are visible within their package. Local variables and parameters are available only in their enclosing function or block. Blocks are formed by braces, including function, `if`, and loop bodies.

An inner declaration can shadow an outer variable:

```go
message := "outer"
if true {
    message := "inner"
    fmt.Println(message) // inner
}
fmt.Println(message) // outer
```

The inner `:=` declares a different variable. Use `=` if the intention is to update the existing variable. Short declarations in `if` statements and loop initializers also have limited scope:

```go
if length := len(message); length > 0 {
    fmt.Println(length)
}
// length is out of scope here.
```

Shadowing can accidentally hide errors or other values. Check whether `:=` should instead be `=` when reusing a name.

**Practice:** Create an outer variable, shadow it inside an `if`, then change the example to update the outer variable instead.

## Step 18 – Anonymous functions

An anonymous function has no declared name. It can be stored in a variable:

```go
double := func(n int) int {
    return n * 2
}
fmt.Println(double(4))
```

It can also be created and called immediately:

```go
func(message string) {
    fmt.Println(message)
}("called immediately")
```

Anonymous functions can be passed as arguments when a function expects a function value:

```go
func apply(n int, operation func(int) int) int {
    return operation(n)
}

result := apply(5, func(n int) int {
    return n * n
})
```

They can capture variables from their surrounding scope; a function value that uses such captured variables is a closure.

**Practice:** Pass an anonymous function to `apply` to double and then square a number.

## Step 19 – Variadic functions

A variadic function accepts zero or more arguments of one type. Its variadic parameter uses `...` and must be the final parameter:

```go
func sum(values ...int) int {
    total := 0
    for _, value := range values {
        total += value
    }
    return total
}

fmt.Println(sum(1, 2, 3))
fmt.Println(sum())
```

Inside the function, `values` behaves like a slice. To pass an existing slice as the variadic arguments, add `...` at the call site:

```go
numbers := []int{1, 2, 3}
fmt.Println(sum(numbers...))
```

**Practice:** Write a variadic function that finds the largest number. Call it with individual values and with a slice expanded using `...`.

## Step 20 – Recursion

A recursive function calls itself. It needs a base case that stops recursion and a recursive case that moves toward that base case:

```go
func factorial(n int) int {
    if n <= 1 {
        return 1
    }
    return n * factorial(n-1)
}
```

For nonnegative inputs, Fibonacci can be described recursively with two base cases:

```go
func fibonacci(n int) int {
    if n < 2 {
        return n
    }
    return fibonacci(n-1) + fibonacci(n-2)
}
```

These examples assume valid, small, nonnegative inputs. The direct Fibonacci implementation repeats calculations, so it becomes slow as input grows. Recursive calls use stack space; very deep or unbounded recursion can consume substantial resources. For some problems, an iterative loop or memoized solution is more efficient.

**Practice:** Trace `factorial(4)` by hand, print the first several Fibonacci values, and identify the base case and recursive case in both functions.
