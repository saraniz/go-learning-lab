# User Input in Go – Taking Input from Users

This guide covers reading input from a terminal, storing it in variables, and handling common input errors.

## Why use user input?

So far, values may have been assigned directly in the program:

```go
package main

import "fmt"

func main() {
    name := "Amie"
    age := 22

    fmt.Println("Name:", name)
    fmt.Println("Age:", age)
}
```

With user input, the program asks for values while it runs instead of relying on hardcoded values.

## Read a value with `fmt.Scan`

`fmt.Scan` reads whitespace-separated values from standard input. Pass the address of each variable so the function can store the scanned value there:

```go
package main

import "fmt"

func main() {
    var name string

    fmt.Print("Enter your name: ")
    if _, err := fmt.Scan(&name); err != nil {
        fmt.Println("Could not read name:", err)
        return
    }

    fmt.Println("Hello", name)
}
```

`&name` is the address of the variable. `Scan` needs that address to update the variable with the input. The number of scanned values and an error are returned; check the error before using the value.

## Read different data types

Declare variables with the type you expect, then pass their addresses to `Scan`:

```go
var age int
var gpa float64
var isStudent bool

fmt.Print("Enter age: ")
if _, err := fmt.Scan(&age); err != nil {
    fmt.Println("Invalid age:", err)
    return
}

fmt.Print("Enter GPA: ")
if _, err := fmt.Scan(&gpa); err != nil {
    fmt.Println("Invalid GPA:", err)
    return
}

fmt.Print("Are you a student? (true/false): ")
if _, err := fmt.Scan(&isStudent); err != nil {
    fmt.Println("Invalid student status:", err)
    return
}

fmt.Println("Age:", age)
fmt.Println("GPA:", gpa)
fmt.Println("Student:", isStudent)
```

The entered text must be valid for the destination type. For example, entering `twenty` for an `int` produces a scanning error.

## Read multiple values

Pass multiple variable addresses to one call. `Scan` matches whitespace-separated values with the variables in order:

```go
var name string
var age int
var gpa float64

fmt.Print("Enter a one-word name, age, and GPA: ")
if _, err := fmt.Scan(&name, &age, &gpa); err != nil {
    fmt.Println("Invalid input:", err)
    return
}

fmt.Println("Name:", name)
fmt.Println("Age:", age)
fmt.Println("GPA:", gpa)
```

The input can be on one line, such as `Amie 22 3.65`, or split across lines. Spaces, tabs, and newlines separate values.

## `fmt.Scan` reads tokens, not full lines

`fmt.Scan(&name)` stops at whitespace. If the user enters `Amie Athukorala`, `name` receives only `Amie`. To read a full line containing spaces, use a buffered reader.

```go
package main

import (
    "bufio"
    "fmt"
    "os"
    "strings"
)

func main() {
    reader := bufio.NewReader(os.Stdin)

    fmt.Print("Enter your full name: ")
    name, err := reader.ReadString('\n')
    if err != nil {
        fmt.Println("Could not read name:", err)
        return
    }

    name = strings.TrimSpace(name)
    fmt.Println("Your name:", name)
}
```

`os.Stdin` represents terminal input. `bufio.NewReader` creates a buffered reader, and `ReadString('\n')` reads through the newline. `strings.TrimSpace` removes the line ending and surrounding whitespace.

`ReadString` returns both the text and an error. For input ending at end-of-file without a final newline, it can return the final text together with `io.EOF`. If your program should accept that final line, handle EOF separately rather than ignoring all errors.

## `Scan`, `Scanln`, `Scanf`, and buffered input

| Function | Behavior |
| --- | --- |
| `fmt.Scan` | Reads whitespace-separated values; newlines count as whitespace. |
| `fmt.Scanln` | Reads whitespace-separated values and stops at a newline; the final input item should be followed by a newline or end-of-file. |
| `fmt.Scanf` | Reads values according to format verbs you provide. |
| `bufio.Reader` | Reads buffered input, including full lines with spaces. |

Example using `Scanf`:

```go
var name string
var age int

fmt.Print("Enter a one-word name and age: ")
if _, err := fmt.Scanf("%s %d", &name, &age); err != nil {
    fmt.Println("Invalid input:", err)
    return
}
fmt.Println("Name:", name)
fmt.Println("Age:", age)
```

`%s` reads a whitespace-delimited string and `%d` reads an integer. `Scanf` is useful when the input format is known; for simple exercises, `Scan` is often easier.

Do not mix `reader.ReadString(...)` on a `bufio.Reader` with `fmt.Scan(...)` reading directly from `os.Stdin`. The reader may already have buffered bytes that the direct scan cannot see. If combining these styles, use `fmt.Fscan(reader, ...)` with that same reader, or read every field as a line and parse it.

## Check input errors

`fmt.Scan` returns the number of successfully scanned values and an error. Check both when you need to ensure exactly one value was read:

```go
var age int
fmt.Print("Enter your age: ")

n, err := fmt.Scan(&age)
if err != nil {
    fmt.Println("Could not read age:", err)
    return
}
if n != 1 {
    fmt.Println("Expected one age value")
    return
}

fmt.Println("Your age is:", age)
```

For a single destination, a non-nil error will usually indicate that the value could not be read or converted. Returning from `main` prevents the program from continuing with invalid data.

## Complete example: student registration

This example reads every field as a complete line, then parses typed values. Using one buffered reader consistently avoids mixing separate input buffers:

```go
package main

import (
    "bufio"
    "fmt"
    "io"
    "os"
    "strconv"
    "strings"
)

func readLine(reader *bufio.Reader, prompt string) (string, error) {
    fmt.Print(prompt)
    line, err := reader.ReadString('\n')
    if err != nil && err != io.EOF {
        return "", err
    }
    if err == io.EOF && len(line) == 0 {
        return "", io.EOF
    }
    return strings.TrimSpace(line), nil
}

func main() {
    reader := bufio.NewReader(os.Stdin)

    name, err := readLine(reader, "Enter your full name: ")
    if err != nil {
        fmt.Println("Could not read name:", err)
        return
    }

    ageText, err := readLine(reader, "Enter your age: ")
    if err != nil {
        fmt.Println("Could not read age:", err)
        return
    }
    age, err := strconv.Atoi(ageText)
    if err != nil {
        fmt.Println("Invalid age:", err)
        return
    }

    gpaText, err := readLine(reader, "Enter your GPA: ")
    if err != nil {
        fmt.Println("Could not read GPA:", err)
        return
    }
    gpa, err := strconv.ParseFloat(gpaText, 64)
    if err != nil {
        fmt.Println("Invalid GPA:", err)
        return
    }

    enrolledText, err := readLine(reader, "Are you enrolled? (true/false): ")
    if err != nil {
        fmt.Println("Could not read enrollment status:", err)
        return
    }
    isEnrolled, err := strconv.ParseBool(enrolledText)
    if err != nil {
        fmt.Println("Invalid enrollment status:", err)
        return
    }

    fmt.Println("\n===== STUDENT INFORMATION =====")
    fmt.Println("Name:", name)
    fmt.Println("Age:", age)
    fmt.Println("GPA:", gpa)
    fmt.Println("Enrolled:", isEnrolled)
}
```

`strconv.Atoi` parses an integer, `strconv.ParseFloat` parses a floating-point number, and `strconv.ParseBool` parses a boolean. Each returns an error when the text cannot be parsed. The example accepts the final line even if input ends without a newline, but still reports an error if no value was provided.

## Practice exercises

1. **Personal information:** Ask for a name, age, and university; display them.
2. **Calculator:** Read two numbers and display their sum, difference, product, and quotient. Handle division by zero.
3. **Rectangle calculator:** Read length and width, then display the area.
4. **Student details:** Read a student's full name, age, GPA, and enrollment status.
5. **Input validation:** Ask for an integer and display an error message if the input is invalid.

## Quick reference

| Task | Example |
| --- | --- |
| Read a token into a string | `fmt.Scan(&name)` |
| Read an integer | `fmt.Scan(&age)` |
| Read a float | `fmt.Scan(&gpa)` |
| Read a boolean | `fmt.Scan(&status)` |
| Read several whitespace-separated values | `fmt.Scan(&name, &age, &gpa)` |
| Read a full line | `reader.ReadString('\n')` |
| Get a variable's address | `&variable` |
| Parse text into an integer | `strconv.Atoi(text)` |
| Check an error | `if err != nil { ... }` |

## Suggested learning order

1. Read one value with `fmt.Scan`.
2. Read multiple whitespace-separated values.
3. Understand why the input function receives `&variable`.
4. Use `bufio.Reader` when input lines may contain spaces.
5. Check errors and parse text with `strconv`.
