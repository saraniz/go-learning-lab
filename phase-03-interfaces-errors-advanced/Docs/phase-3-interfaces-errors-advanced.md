# Phase 3 – Interfaces, Error Handling & Advanced Go Features

**Goal:** Learn how Go describes behavior with interfaces, reports errors, and reuses functions and types.

Keep the examples small and try them in a module using a recent Go version. Many snippets are fragments to place inside a package; add imports such as `fmt` or `errors` where shown.

## Step 1 – Interfaces

An interface describes behavior by listing methods. A value can be used as an interface when it has those methods:

```go
type Speaker interface {
    Speak() string
}
```

An interface value can hold different concrete values that provide the required behavior.

## Step 2 – Implicit interface implementation

Go does not require a type to declare that it implements an interface. The type satisfies the interface automatically when it has all the required methods:

```go
type Person struct {
    Name string
}

func (p Person) Speak() string {
    return "Hello, I am " + p.Name
}

var speaker Speaker = Person{Name: "Ada"}
fmt.Println(speaker.Speak())
```

This keeps a type independent of the interface that uses it.

## Step 3 – Empty interface (`any`)

`any` is an alias for `interface{}`. It can hold a value of any type, but the value's specific operations are not available until you check or convert its type:

```go
var value any = "hello"
fmt.Println(value)
```

Use `any` when values genuinely can be different types. Prefer a specific type or interface when possible because it makes expected behavior clearer.

## Step 4 – Type assertions

A type assertion checks whether an interface value contains a particular concrete type:

```go
var value any = "hello"

text, ok := value.(string)
if ok {
    fmt.Println(text)
}
```

The two-result form returns `ok == false` rather than panicking if the value has another type. A one-result assertion panics on a mismatch, so use it only when the type is certain.

## Step 5 – Type switches

A type switch checks several possible concrete types held by an interface:

```go
switch value := value.(type) {
case string:
    fmt.Println("text:", value)
case int:
    fmt.Println("integer:", value)
default:
    fmt.Printf("other type: %T\n", value)
}
```

Use a type switch when each supported type needs different handling.

## Step 6 – Interface composition

Interface composition combines small behavior descriptions into a larger one. A type satisfying both smaller interfaces also satisfies the combined interface:

```go
type Reader interface {
    Read() string
}

type Writer interface {
    Write(string)
}

type ReadWriter interface {
    Reader
    Writer
}
```

Small interfaces are easier to reuse and implement.

## Step 7 – Interface embedding

Embedding an interface in another interface includes its methods. The example above embeds `Reader` and `Writer` in `ReadWriter`; any `ReadWriter` must provide both methods. This is interface embedding, not struct embedding.

## Step 8 – Polymorphism using interfaces

Polymorphism means using different concrete types through the same interface:

```go
type Dog struct{}
func (Dog) Speak() string { return "woof" }

type Cat struct{}
func (Cat) Speak() string { return "meow" }

func say(s Speaker) {
    fmt.Println(s.Speak())
}

say(Dog{})
say(Cat{})
```

The caller uses `Speaker` behavior without needing to know which concrete type it received.

## Step 9 – The `error` interface

Go errors are values. The built-in `error` interface has one method:

```go
type error interface {
    Error() string
}
```

A function commonly returns an error as its last result. `nil` means success; a non-nil error describes a failure.

## Step 10 – `errors.New()`

Use `errors.New` for a simple fixed error message:

```go
import "errors"

var errInvalidAge = errors.New("age must be positive")
```

Return the error when input is invalid, then let the caller decide how to respond.

## Step 11 – `fmt.Errorf()`

Use `fmt.Errorf` to create an error message that includes values:

```go
err := fmt.Errorf("invalid score: %d", score)
```

For ordinary formatting, use verbs such as `%s` or `%d`. To wrap an existing error and retain its identity, use `%w`.

## Step 12 – Error wrapping (`%w`)

Wrapping adds context while preserving the original error for later inspection:

```go
if err != nil {
    return fmt.Errorf("load student: %w", err)
}
```

Use `%w` for one wrapped error. Use `%v` when you only want to display an error and do not need callers to inspect it.

## Step 13 – `errors.Is()`

`errors.Is` checks whether an error or one of its wrapped errors matches a known error:

```go
if errors.Is(err, errInvalidAge) {
    fmt.Println("Please enter a positive age")
}
```

This is more reliable than comparing error message strings.

## Step 14 – `errors.As()`

`errors.As` finds an error of a particular type in an error chain. It is useful when a custom error contains additional information:

```go
_, err := strconv.Atoi("not a number")
var numberError *strconv.NumError
if errors.As(err, &numberError) {
    fmt.Println("Could not parse:", numberError.Num)
}
```

This needs the `errors`, `fmt`, and `strconv` packages. The second argument is a pointer to a variable of the target error type.

## Step 15 – Custom error types

A custom error type is a type with an `Error() string` method:

```go
type InsufficientFundsError struct {
    Balance int
    Cost    int
}

func (e InsufficientFundsError) Error() string {
    return fmt.Sprintf("balance %d is less than cost %d", e.Balance, e.Cost)
}
```

Return it as an `error`, then use `errors.As` when a caller needs its fields. Use custom errors when the caller needs to make a decision based on structured details; a simple message is enough for many cases.

## Step 16 – `defer`

`defer` schedules a function call to run when the surrounding function returns. Deferred calls run in last-in, first-out order:

```go
func showOrder() {
    defer fmt.Println("first deferred")
    defer fmt.Println("second deferred")
    fmt.Println("function body")
}
```

The body prints first, then `second deferred`, then `first deferred`. `defer` is often useful for cleanup and keeping a cleanup action near the code that needs it.

## Step 17 – `panic` and `recover`

`panic` stops normal execution in the current goroutine and begins unwinding deferred calls. Use it for unrecoverable programmer errors, not routine invalid input; ordinary failures should usually be returned as errors.

`recover` can stop a panic only when called by a deferred function in the same goroutine:

```go
func guarded() {
    defer func() {
        if value := recover(); value != nil {
            fmt.Println("recovered:", value)
        }
    }()

    panic("example panic")
}
```

Do not use `recover` as a replacement for normal error handling.

## Step 18 – Closures

A closure is a function value that can use variables from the surrounding function:

```go
func makeCounter() func() int {
    count := 0
    return func() int {
        count++
        return count
    }
}

counter := makeCounter()
fmt.Println(counter(), counter()) // 1 2
```

Each call to `makeCounter` creates a closure with its own `count`.

## Step 19 – Higher-order functions

A higher-order function accepts a function as an argument, returns a function, or both:

```go
func apply(value int, operation func(int) int) int {
    return operation(value)
}

result := apply(5, func(n int) int { return n * 2 })
```

This lets code customize one part of an operation without duplicating the surrounding logic.

## Step 20 – First-class functions

Functions are first-class values: they can be stored in variables, passed to other functions, and returned:

```go
double := func(n int) int { return n * 2 }
fmt.Println(double(4))
```

Higher-order functions use this feature. Use named functions when a behavior is reused or deserves a clear name; use an anonymous function for short local behavior.

## Step 21 – Generics

Generics let a function or type work with multiple types while retaining compile-time type checking. A type parameter is written in square brackets:

```go
func Identity[T any](value T) T {
    return value
}

number := Identity(10)
word := Identity("Go")
```

The compiler infers `T` from the argument in these calls.

## Step 22 – Type constraints

A constraint describes which types a type parameter can use. The predeclared `any` constraint accepts any type. A union can list allowed types:

```go
type Number interface {
    ~int | ~float64
}

func AddNumbers[T Number](a, b T) T {
    return a + b
}

total := AddNumbers(2, 3)
```

The `~` allows types whose underlying type is `int` or `float64`, including named types based on them. `AddNumbers` can use `+` because every allowed type supports it. A constraint can also list methods; the type must then provide those methods.

## Step 23 – Generic functions

A generic function declares type parameters and uses them in its arguments or results:

```go
func First[T any](values []T) (T, bool) {
    if len(values) == 0 {
        var zero T
        return zero, false
    }
    return values[0], true
}
```

The boolean tells the caller whether a value was present. A generic function is useful when the same logic works for several types without losing type safety.

## Step 24 – Generic structs

A generic struct uses type parameters in its fields:

```go
type Box[T any] struct {
    Value T
}

box := Box[string]{Value: "hello"}
fmt.Println(box.Value)
```

Methods on a generic type repeat the type parameter list in the receiver:

```go
func (b Box[T]) Get() T {
    return b.Value
}
```

## Practice project – Banking and payment simulation

Build a small in-memory terminal program; do not connect to a real bank or payment service.

1. Define an `Account` struct with an ID and balance.
2. Write deposit and withdrawal functions that return errors for invalid amounts or insufficient balance.
3. Use an interface for a payment method, with simple cash and card simulation types.
4. Use a custom error for one case that needs structured details.
5. Add a small generic helper only where it removes real duplication.
6. Exercise success and failure cases from a `main` function.

**Keep it simple:** use a few values in memory, print results, and focus on interfaces and errors rather than authentication, networks, or databases.
