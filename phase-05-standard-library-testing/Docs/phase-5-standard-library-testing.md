# Phase 5 – Go Standard Library, Testing & Advanced Programming

**Goal:** Organize Go programs well, use useful standard-library packages, and test and build programs confidently.

Use small terminal examples and the standard library first. A third-party package such as Testify is optional; learn the built-in `testing` package before adding dependencies.

## Step 1 – Go modules (`go.mod`, `go.sum`)

A module is a collection of Go packages managed together. `go.mod` declares the module path, Go version, and required modules:

```text
go mod init example.com/my-tool
```

When dependencies are downloaded, Go may record their checksums in `go.sum`. Keep both files with the project when they are created. `go mod tidy` adds missing requirements and removes unused ones.

## Step 2 – Package organization

Packages group related source files. Files in the same directory normally belong to the same package; different directories are separate packages. Keep packages focused and use directories that describe their purpose. A small project does not need many packages.

## Step 3 – Exported and unexported identifiers

An identifier beginning with an uppercase letter is exported and can be used by other packages. A lowercase first letter keeps it package-private:

```go
func FormatName(name string) string { // exported
    return name
}

func normalizeName(name string) string { // unexported
    return name
}
```

Export only the names other packages need.

## Step 4 – Package initialization (`init`)

An `init` function runs automatically when its package is initialized. It takes no arguments and returns no values:

```go
func init() {
    // Package initialization.
}
```

Use `init` sparingly because it runs implicitly and can make behavior harder to trace. Prefer explicit constructors or setup functions when initialization is important to understand.

## Step 5 – Standard library overview

Go's standard library includes packages for common tasks such as strings, number conversion, time, JSON, sorting, regular expressions, testing, and command-line flags. Start with the package docs and examples before looking for an external dependency.

## Step 6 – The `strings` package

`strings` provides operations on UTF-8 strings:

```go
strings.Contains("gopher", "ph") // true
strings.ToUpper("go")            // "GO"
strings.TrimSpace("  Go  ")      // "Go"
strings.Split("a,b,c", ",")      // []string{"a", "b", "c"}
```

Strings are immutable; these functions return new strings or slices rather than changing the original.

## Step 7 – The `strconv` package

`strconv` converts between strings and basic values. Parsing can fail, so check the returned error:

```go
number, err := strconv.Atoi("42")
if err != nil {
    return err
}
text := strconv.Itoa(number)
```

`ParseFloat`, `ParseBool`, and the corresponding formatting functions handle other common types.

## Step 8 – The `math` package

`math` provides floating-point helpers and constants:

```go
root := math.Sqrt(81)
roundedUp := math.Ceil(3.2)
fmt.Println(root, roundedUp)
```

For integer absolute values and integer operations, check which package and types are appropriate rather than assuming a float helper accepts an integer.

## Step 9 – `sort` and `slices` packages

The `sort` package provides sorting helpers, and the modern `slices` package provides typed slice operations:

```go
numbers := []int{3, 1, 2}
slices.Sort(numbers)
fmt.Println(numbers)
```

`slices` is included in recent Go versions. Sorting changes the slice's elements; it does not return a newly sorted copy.

## Step 10 – The `maps` package

The `maps` package provides helpers for maps:

```go
first := map[string]int{"a": 1}
second := maps.Clone(first)
fmt.Println(maps.Equal(first, second))
```

`maps.Clone` makes a shallow copy: nested reference-like values in the map are not recursively copied.

## Step 11 – The `time` package

`time` represents dates, times, and durations:

```go
now := time.Now()
later := now.Add(30 * time.Minute)
elapsed := later.Sub(now)
fmt.Println(now, elapsed)
```

Use `time.Duration` values for elapsed time and timeouts. Avoid comparing formatted date strings when time values can be compared directly.

## Step 12 – JSON encoding and decoding

Use `encoding/json` to convert between Go values and JSON. Exported struct fields are encoded; tags customize field names:

```go
type Task struct {
    Title string `json:"title"`
    Done  bool   `json:"done"`
}

data, err := json.Marshal(Task{Title: "Study Go"})
if err != nil {
    return err
}

var task Task
if err := json.Unmarshal(data, &task); err != nil {
    return err
}
```

`json.Marshal` returns JSON bytes, and `json.Unmarshal` needs a pointer to the destination. This in-memory example does not require file handling.

## Step 13 – Regular expressions

The `regexp` package matches text with regular expressions:

```go
pattern, err := regexp.Compile(`^[a-z]+$`)
if err != nil {
    return err
}
fmt.Println(pattern.MatchString("gopher"))
```

Compile a pattern once and reuse it when matching repeatedly. Use simpler string functions when they are sufficient.

## Step 14 – Command-line arguments and flags

`os.Args` provides raw command-line arguments. The `flag` package parses named options:

```go
message := flag.String("message", "hello", "message to print")
flag.Parse()
fmt.Println(*message)
```

Call `flag.Parse()` before reading flag values. This small example can be run with `go run . -message=Go`.

## Step 15 – Environment variables

Use `os.Getenv` to read an environment variable or `os.LookupEnv` when you need to distinguish an unset variable from an empty one:

```go
value, exists := os.LookupEnv("APP_MODE")
if !exists {
    value = "development"
}
fmt.Println(value)
```

Environment variables are configuration values supplied by the process environment; do not put secrets directly in source code.

## Step 16 – Reflection

Reflection, provided by `reflect`, inspects types and values at run time:

```go
fmt.Println(reflect.TypeOf(42))
fmt.Println(reflect.ValueOf("Go"))
```

Reflection is powerful but less direct and more error-prone than ordinary typed code. Learn it for cases where types genuinely need to be inspected dynamically; do not use it to avoid simple interfaces or generics.

## Step 17 – Unit testing

Go tests live in files ending with `_test.go`. Test functions start with `Test` and accept `*testing.T`:

```go
func Add(a, b int) int {
    return a + b
}

func TestAdd(t *testing.T) {
    if got := Add(2, 3); got != 5 {
        t.Fatalf("Add(2, 3) = %d, want 5", got)
    }
}
```

Run tests with:

```text
go test ./...
```

Tests should verify observable behavior and explain failures clearly.

## Step 18 – Table-driven testing

Table-driven tests store related cases in a slice and run them in a loop:

```go
tests := []struct {
    name string
    a, b int
    want int
}{
    {"positive", 2, 3, 5},
    {"zero", 0, 4, 4},
}

for _, test := range tests {
    t.Run(test.name, func(t *testing.T) {
        if got := Add(test.a, test.b); got != test.want {
            t.Fatalf("Add(%d, %d) = %d, want %d", test.a, test.b, got, test.want)
        }
    })
}
```

Each subtest has a descriptive name. Keep test cases focused on meaningful behavior.

## Step 19 – Testify and mocking

Testify is a third-party testing library that provides assertion helpers and mock tools. You can learn Go testing without it; add it only if a project benefits from its features.

A mock is a small test implementation that behaves predictably. In Go, a simple fake that implements an interface is often enough:

```go
type PriceSource interface {
    Price(string) int
}
```

Create a test-only fake `PriceSource` with known values to test the code that depends on it. If you choose Testify later, follow its installation and version instructions for your module.

## Step 20 – Benchmark testing

Benchmark functions start with `Benchmark` and accept `*testing.B`:

```go
func BenchmarkAdd(b *testing.B) {
    for i := 0; i < b.N; i++ {
        Add(2, 3)
    }
}
```

Run benchmarks with:

```text
go test -bench=. ./...
```

Use benchmarks to measure performance before optimizing. Benchmark results depend on the machine and environment.

## Step 21 – Fuzz testing

Fuzz tests explore many inputs automatically. A fuzz test starts with `Fuzz` and accepts `*testing.F`:

```go
func FuzzTrimSpace(f *testing.F) {
    f.Add(" Go ")
    f.Fuzz(func(t *testing.T, input string) {
        trimmed := strings.TrimSpace(input)
        if strings.TrimSpace(trimmed) != trimmed {
            t.Fatalf("TrimSpace(%q) still has surrounding whitespace", trimmed)
        }
    })
}
```

Run fuzzing with `go test -fuzz=FuzzTrimSpace`. Start with a clear property that should hold for all inputs; Go will use seed cases and generate more input.

## Step 22 – Race detector

The race detector looks for unsynchronized concurrent memory access:

```text
go test -race ./...
```

It is a testing tool, not a proof that no race exists. Run it on code paths that exercise concurrent behavior.

## Step 23 – Go documentation

Write package comments to explain a package's purpose and exported identifier comments to describe public behavior. Use `go doc` to read documentation from the terminal:

```text
go doc strings
go doc strings.Contains
```

Keep comments accurate and focused on what a caller needs to know.

## Step 24 – Build and compile commands

Useful Go commands include:

```text
go run .
go build .
go test ./...
go fmt ./...
go vet ./...
```

`go run` builds and runs a package, `go build` compiles it, `go test` runs tests, `go fmt` formats source files, and `go vet` checks for suspicious code patterns. Run commands from the module directory.

## Practice project – Developer utility toolkit

Build a small terminal program containing a few independent commands, such as counting words in a supplied string, sorting numbers provided as arguments, or converting a value using `strconv`.

1. Use `flag` to choose a simple operation.
2. Put reusable logic in small functions or packages.
3. Use standard-library packages such as `strings`, `strconv`, `slices`, or `math`.
4. Add unit and table-driven tests.
5. Add a benchmark for one operation if there is something measurable.
6. Run `go test ./...`, `go vet ./...`, and `go build ./...`.

**Keep it simple:** provide input through command-line arguments; the project does not need APIs, a database, a framework, or file operations.
