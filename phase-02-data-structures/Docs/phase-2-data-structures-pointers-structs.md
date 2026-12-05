# Phase 2 – Go Data Structures, Pointers & Structs

**Goal:** Understand how Go stores, organizes, accesses, and manipulates data using arrays, slices, maps, structs, and pointers.

These notes follow the 22 learning steps. Code snippets are examples to place in a Go source file; add the imports shown where needed. Each step includes a practice suggestion.

## Step 1 – Learn arrays

An array stores a fixed number of values of one type. Its length is part of its type, so `[3]int` and `[4]int` are different types.

```go
var scores [3]int
scores[0] = 85
scores[1] = 92

temperatures := [3]float64{18.5, 20, 21.3}
names := [...]string{"Ada", "Grace", "Linus"}
```

Use an index starting at zero to read or update an element. An index outside `0` through `len(array)-1` causes a run-time panic. `len` returns the number of array elements:

```go
fmt.Println(scores[0])
scores[2] = 100
fmt.Println(len(scores)) // 3
```

Iterate with an index loop or `range`:

```go
for i := 0; i < len(temperatures); i++ {
    fmt.Println(i, temperatures[i])
}

for index, name := range names {
    fmt.Println(index, name)
}
```

Arrays have fixed size and are values. Assigning an array copies all its elements:

```go
original := [3]int{1, 2, 3}
copyOfArray := original
copyOfArray[0] = 99
fmt.Println(original[0]) // 1
```

**Practice:** Declare an array of five integers, update two elements, print its length, and copy it to another array. Change the copy and confirm the original is unchanged.

## Step 2 – Learn slices

A slice is a flexible view of elements in an underlying array. Unlike an array, a slice's length can change as elements are appended. A slice type is written `[]T`; its type does not include a length.

```go
var empty []int // nil slice
numbers := []int{10, 20, 30}
words := []string{"Go", "is", "fun"}
```

Slices support indexing and updating just like arrays:

```go
fmt.Println(numbers[1]) // 20
numbers[1] = 25
```

Create a slice from an array with a slice expression. The lower bound is included and the upper bound is excluded:

```go
values := [5]int{10, 20, 30, 40, 50}
middle := values[1:4] // contains 20, 30, 40
```

You can also use a slice literal directly, as with `[]int{10, 20, 30}`. Iterate using an index loop or `range`:

```go
for i := 0; i < len(words); i++ {
    fmt.Println(words[i])
}
for index, word := range words {
    fmt.Println(index, word)
}
```

**Practice:** Create a slice of colors, update one color, then make and print a slice containing only part of an array.

## Step 3 – Understand slice length and capacity

`len(slice)` is the number of elements currently in the slice. `cap(slice)` is the number of elements available from the start of the slice to the end of its underlying array. Capacity is not the same as the number of initialized, accessible elements.

Use `make` to create a slice with a chosen length, and optionally a larger capacity:

```go
items := make([]string, 2)    // length 2, capacity at least 2
buffer := make([]int, 2, 5)   // length 2, capacity 5
fmt.Println(len(buffer), cap(buffer))

buffer[0] = 10
buffer[1] = 20
buffer = append(buffer, 30) // length becomes 3
fmt.Println(len(buffer), cap(buffer))
```

Only indexes below `len` can be accessed directly. To add elements beyond the current length, use `append`. Appending may increase capacity by allocating a larger underlying array. The exact growth strategy is an implementation detail; do not rely on a specific capacity increase.

**Practice:** Make a slice with length 2 and capacity 5. Print both, append values, and observe when the length changes.

## Step 4 – Learn `append()` and `copy()`

`append` adds elements to a slice and returns the resulting slice. Always assign the result because it may refer to a new, larger underlying array:

```go
numbers := []int{1, 2}
numbers = append(numbers, 3)
numbers = append(numbers, 4, 5)

more := []int{6, 7}
numbers = append(numbers, more...)
```

The `...` expands a slice into individual arguments for a variadic function such as `append`.

`copy(destination, source)` copies elements from one slice to another and returns the number copied. It copies at most the length of the shorter slice:

```go
source := []int{1, 2, 3}
destination := make([]int, 2)
copied := copy(destination, source)
fmt.Println(destination, copied) // [1 2], 2
```

`copy` copies element values, not nested data recursively. For slices of pointers, maps, or other reference-like values, the copied elements still refer to the same underlying values.

**Practice:** Append one value, several values, and another slice. Copy a longer slice into a shorter one and print the returned count.

## Step 5 – Understand slice internals and underlying arrays

A slice value describes a section of an underlying array. Conceptually it contains a pointer to the array, a length, and a capacity. This is a useful mental model; programs should use Go's slice operations rather than depend on the exact runtime representation.

Two slices can share the same underlying array:

```go
values := []int{10, 20, 30, 40}
first := values[0:2]
second := values[1:3]

second[0] = 99
fmt.Println(first) // [10 99]
```

Changing an element through either slice is visible through the other when both still refer to the same array. Appending reuses that array if capacity allows; otherwise, it allocates a new array and copies the slice's elements. Because allocation depends on capacity, do not assume append always detaches a slice.

A two-index slice expression `s[low:high]` includes `low` and excludes `high`. The three-index form can limit capacity:

```go
base := []int{1, 2, 3, 4}
part := base[1:3:3] // length 2, capacity 2
```

Limiting capacity prevents an append to `part` from overwriting elements beyond its allowed capacity, though it does not itself copy the existing elements.

A small subslice can keep a large backing array reachable by the garbage collector. If the small portion must outlive the large source, copy it into a new slice:

```go
small := append([]int(nil), base[1:3]...)
```

**Practice:** Make overlapping slices, mutate an element through one, and observe the other. Compare appending to a slice with available capacity and one whose capacity is full.

## Step 6 – Learn multidimensional slices

A two-dimensional slice is a slice whose elements are themselves slices: `[][]T`. Rows can have different lengths:

```go
matrix := [][]int{
    {1, 2, 3},
    {4, 5, 6},
}
ragged := [][]int{
    {1},
    {2, 3},
    {4, 5, 6},
}
```

Access or update an element with two indexes:

```go
matrix[1][2] = 9
fmt.Println(matrix[1][2])
```

Iterate with nested `range` loops:

```go
for rowIndex, row := range matrix {
    for columnIndex, value := range row {
        fmt.Println(rowIndex, columnIndex, value)
    }
}
```

To allocate a rectangular matrix, allocate each row separately:

```go
rows, columns := 3, 4
grid := make([][]int, rows)
for row := range grid {
    grid[row] = make([]int, columns)
}
```

Each row has its own slice. Avoid assigning the same row slice repeatedly if each row should be independent.

**Practice:** Build a 3-by-3 grid, fill it with values using nested loops, and calculate the sum of each row.

## Step 7 – Learn maps

A map stores key-value pairs. Declare its type as `map[KeyType]ValueType`. Keys must be comparable types, such as strings, integers, booleans, pointers, or arrays of comparable values. Slices, maps, and functions cannot be map keys.

Create a map with `make` or a map literal:

```go
ages := make(map[string]int)
ages["Ada"] = 36

scores := map[string]int{
    "Grace": 95,
    "Linus": 90,
}
```

Read a value using its key:

```go
fmt.Println(scores["Grace"])
```

If a key is absent, a lookup returns the value type's zero value. Use the two-result form when you need to distinguish a missing key from a key storing that zero value.

Map iteration order is unspecified and may differ between iterations:

```go
for name, score := range scores {
    fmt.Println(name, score)
}
```

**Practice:** Create a map of item names to quantities, add a few entries, and print its key-value pairs without assuming a particular order.

## Step 8 – Learn map operations

Assigning to a key inserts it if absent or updates it if present. Retrieve a value with a single lookup or the two-value form:

```go
inventory := map[string]int{"pens": 4}
inventory["books"] = 2 // insert
inventory["pens"] = 5  // update

quantity, exists := inventory["pens"]
if exists {
    fmt.Println("Quantity:", quantity)
}

missingQuantity, exists := inventory["markers"]
if !exists {
    fmt.Println("No marker entry; zero value was", missingQuantity)
}
```

The `exists` result reports whether the key is present even when its stored value is zero. Delete an entry with `delete`; deleting a missing key is safe. Use `len` for the number of entries:

```go
delete(inventory, "books")
fmt.Println(len(inventory))
```

A nil map can be read and has length zero, but assigning to it panics. An empty map created by `make` or a literal can accept assignments:

```go
var nilMap map[string]int
fmt.Println(nilMap["missing"]) // 0

readyMap := make(map[string]int)
readyMap["present"] = 1
```

**Practice:** Build a word-frequency map, use the two-value lookup, delete a word, and print the final length.

## Step 9 – Learn structs

A struct groups named fields, which may have different types. Define a struct type with `type` and `struct`:

```go
type Person struct {
    Name string
    Age  int
}
```

Create a zero-valued struct or initialize it with field names:

```go
var unknown Person
person := Person{Name: "Ada", Age: 36}
```

Named-field literals are clear and resilient to field reordering. Positional literals must supply every field in declaration order:

```go
person = Person{"Grace", 85}
```

Access and update fields with dot notation:

```go
person.Age++
fmt.Println(person.Name, person.Age)
```

An uninitialized struct's fields each have their type's zero value. Struct values are copied when assigned or passed by value; the copy contains copies of each field value.

**Practice:** Define a `Book` with title, author, and page count. Create it using named fields, update the page count, and print its fields.

## Step 10 – Learn nested structs

A struct can include another struct as a field. This represents a composed value and keeps related data together:

```go
type Address struct {
    City    string
    Country string
}

type Customer struct {
    Name    string
    Address Address
}
```

Initialize nested values and access or update nested fields through repeated dot notation:

```go
customer := Customer{
    Name: "Ada",
    Address: Address{
        City:    "London",
        Country: "UK",
    },
}

fmt.Println(customer.Address.City)
customer.Address.City = "Oxford"
```

The nested struct is a value field, so its zero value is initialized along with the outer struct. Use named fields in nested literals to make the structure clear.

**Practice:** Model a `Student` with a nested `Contact` or `Address` struct and update one nested field.

## Step 11 – Learn struct tags

Struct tags are string metadata attached to fields, commonly used by packages such as `encoding/json`. Tags use backticks and contain quoted key-value text:

```go
type Student struct {
    Name     string  `json:"name"`
    Age      int     `json:"age"`
    GPA      float64 `json:"gpa,omitempty"`
    Enrolled bool    `json:"enrolled"`
}
```

`json:"name"` sets the JSON field name. `omitempty` tells the JSON encoder to omit a field when it has its empty value (such as `0`, `false`, `""`, or `nil`). Tags are metadata; they do not change the Go field's type or value.

JSON encoding and decoding use `encoding/json`:

```go
import (
    "encoding/json"
    "fmt"
)

func encodeAndDecode() error {
    student := Student{Name: "Ada", Age: 20, Enrolled: true}
    data, err := json.Marshal(student)
    if err != nil {
        return err
    }
    fmt.Println(string(data))

    var decoded Student
    if err := json.Unmarshal(data, &decoded); err != nil {
        return err
    }
    fmt.Println(decoded.Name)
    return nil
}
```

For JSON unmarshalling, pass a pointer to the destination. Struct fields generally need to be exported (start with uppercase letters) for `encoding/json` to read or write them. Unknown JSON fields are ignored by default; stricter validation requires additional decoder options.

**Practice:** Encode a struct with a JSON tag, decode it into a new struct value, and compare the fields.

## Step 12 – Learn anonymous structs

An anonymous struct is a struct value whose type is declared inline rather than given a reusable named type:

```go
person := struct {
    Name string
    Age  int
}{
    Name: "Ada",
    Age:  36,
}

person.Age++
fmt.Println(person.Name, person.Age)
```

Anonymous structs are useful for short-lived local data, small test values, or one-off JSON payloads. Their fields are accessed and updated in the same way as named struct fields. A named struct is usually better when the shape is reused, has behavior, or is part of a package's public API.

**Practice:** Create an anonymous struct for a temporary product record and print its fields.

## Step 13 – Learn pointers

A variable is stored somewhere in memory and has an address. A pointer stores an address for a value of a particular type:

```go
value := 42
pointer := &value
fmt.Println(pointer) // address (format is implementation-dependent)
```

The `&` operator obtains a variable's address. The pointer type is written with `*`, such as `*int` for a pointer to an integer and `*string` for a pointer to a string.

Pointers let code refer to and modify an existing value, and can avoid copying large structs. They do not make Go pass arguments by reference: a pointer argument is itself passed by value, but its copied address still points to the same value.

**Practice:** Create an integer and print both its value and the value's address using `fmt.Printf("%p", pointer)`.

## Step 14 – Learn pointer declaration and dereferencing

Declare a pointer with its pointer type. Its zero value is `nil`. Use `&` to point it at a variable and `*pointer` to read or update the pointed-to value:

```go
var pointer *int
value := 10
pointer = &value

fmt.Println(*pointer) // read through the pointer
*pointer = 25          // update the original variable
fmt.Println(value)     // 25
```

Check for `nil` before dereferencing a pointer that might not refer to a value:

```go
if pointer != nil {
    fmt.Println(*pointer)
}
```

Dereferencing a nil pointer causes a run-time panic. Taking the address of a value and dereferencing its pointer do not create a second independent value.

**Practice:** Write a function that accepts `*int`, changes the pointed-to value, and safely handles a nil pointer.

## Step 15 – Learn pointers with structs

Use `&` to get a pointer to a struct. Go lets you access fields through a struct pointer using dot notation; `pointer.Name` is shorthand for `(*pointer).Name`:

```go
type Counter struct {
    Value int
}

counter := Counter{Value: 1}
pointer := &counter
pointer.Value++
fmt.Println(counter.Value) // 2
```

A function can receive a struct pointer to make changes visible to the caller:

```go
func increment(counter *Counter) {
    counter.Value++
}
```

Calling `increment(&counter)` updates the original struct. Passing a nil struct pointer and accessing a field through it will panic, so ensure it points to a value before use.

**Practice:** Write a function that accepts a pointer to a struct and updates one field. Confirm the original value changes.

## Step 16 – Understand value vs reference behaviour

Go uses value semantics: assignment and function calls copy the value being assigned or passed. What a copy contains depends on the type:

| Value assigned | What the copy contains |
| --- | --- |
| Array | A copy of all array elements |
| Struct | A copy of each field |
| Slice | A copy of the slice descriptor; it may still refer to the same backing array |
| Map | A copied map value referring to the same map data |
| Pointer | A copied address pointing to the same value |

This means a copied array is independent, while a copied slice can share elements:

```go
array := [2]int{1, 2}
arrayCopy := array
arrayCopy[0] = 9
fmt.Println(array[0]) // 1

slice := []int{1, 2}
sliceCopy := slice
sliceCopy[0] = 9
fmt.Println(slice[0]) // 9: shared backing array
```

Map assignment also shares the underlying map:

```go
original := map[string]int{"count": 1}
mapCopy := original
mapCopy["count"] = 2
fmt.Println(original["count"]) // 2
```

A struct copy is independent for its direct value fields, but a struct containing slices or maps still contains values that can refer to shared data. Go does not define slices and maps as pass-by-reference types; their descriptors or handles are copied by value.

**Practice:** Copy an array, a slice, a map, and a struct. Change each copy and note which changes are visible through the original.

## Step 17 – Learn pass by value

All Go function arguments are passed by value. The parameter receives a copy. For a basic integer, changing the parameter does not change the caller's variable:

```go
func setNumber(number int) {
    number = 100
}
```

Arrays are copied in full when passed as parameters. A pointer parameter is also copied, but it contains an address; dereferencing it changes the value at that address:

```go
func setThroughPointer(number *int) {
    *number = 100
}
```

Slices and maps are passed as copied values that still refer to shared data. Updating an existing slice element or a map entry can be visible to the caller. Reassigning a slice parameter or appending to it may update only the local slice descriptor; return the new slice if the caller needs it:

```go
func addValue(values []int, value int) []int {
    values = append(values, value)
    return values
}
```

**Practice:** Write functions that modify an integer, an array element, a slice element, a map entry, and an integer through a pointer. Compare what the caller observes.

## Step 18 – Learn methods

A method is a function associated with a receiver type. A method declaration places the receiver between `func` and the method name:

```go
type Circle struct {
    Radius float64
}

func (circle Circle) Area() float64 {
    return 3.14 * circle.Radius * circle.Radius
}
```

Call the method using a value of the receiver type:

```go
circle := Circle{Radius: 2}
fmt.Println(circle.Area())
```

A regular function is called by its package or name and receives all inputs as parameters. A method has a receiver, which associates its behavior with a type. Methods make APIs read naturally when behavior belongs to a value.

Methods can be declared on a defined type declared in the same package, subject to Go's receiver type rules. Receiver names are usually short and consistent.

**Practice:** Define a `Rectangle` type and add methods to calculate its area and perimeter.

## Step 19 – Learn value receivers

A value receiver receives a copy of the receiver value. It is suitable when the method only needs to read the value or when copying it is appropriate:

```go
type Score struct {
    Value int
}

func (score Score) Doubled() int {
    score.Value *= 2
    return score.Value
}
```

Changing a field in a value receiver changes only the receiver's copy, not the original:

```go
score := Score{Value: 10}
result := score.Doubled()
fmt.Println(result, score.Value) // 20 10
```

The method can return a new value if the caller should keep the change. A value receiver also copies any fields it contains; a field that is a slice or map may still refer to shared data.

**Practice:** Add a value-receiver method that changes a copy, then show that the original struct remains unchanged.

## Step 20 – Learn pointer receivers

A pointer receiver receives a pointer to the receiver, so it can update the original struct without returning a replacement:

```go
type Score struct {
    Value int
}

func (score *Score) Double() {
    score.Value *= 2
}

score := Score{Value: 10}
score.Double()
fmt.Println(score.Value) // 20
```

When a value is addressable, Go automatically takes its address for a pointer-receiver method call (`score.Double()` is shorthand for `(&score).Double()`). A nil pointer receiver can be used only if the method explicitly handles nil before accessing fields.

Use a pointer receiver when the method must modify the receiver or when copying the receiver is undesirable. Use a value receiver for small values when the method should work on a copy and does not need to mutate the original. Keep receiver choices consistent for a type.

**Practice:** Implement equivalent value- and pointer-receiver methods and compare their effects on the original struct.

## Step 21 – Learn struct embedding

Embedding places a type inside another struct without naming a separate field name:

```go
type Contact struct {
    Email string
}

type User struct {
    Name string
    Contact
}
```

The embedded field has the embedded type's name. Its fields and methods can be promoted so they can be accessed through the outer value:

```go
user := User{Name: "Ada", Contact: Contact{Email: "ada@example.com"}}
fmt.Println(user.Email) // promoted field
user.Email = "ada@go.example"
```

You can also access the embedded value explicitly with `user.Contact.Email`. If promoted names conflict with fields or methods on the outer type or another embedded type, selectors may be ambiguous and require explicit qualification. Embedding is composition and method promotion, not inheritance; it does not create a subtype relationship.

**Practice:** Embed an `Address` struct in a `Customer` and access both promoted and explicitly qualified fields.

## Step 22 – Learn custom types

A defined type creates a new, distinct type based on an existing type:

```go
type UserID int
type Status string

var id UserID = 42
var status Status = "active"
```

Defined types help express domain meaning and prevent accidental mixing of values. A `UserID` is not interchangeable with `int` without an explicit conversion:

```go
rawID := int(id)
anotherID := UserID(100)
```

You can define a custom type based on a struct and attach methods to a locally defined type:

```go
type Temperature float64

func (temperature Temperature) Celsius() float64 {
    return float64(temperature)
}
```

An alias uses `=` and is not a new distinct type:

```go
type UserIDAlias = int
```

Use a defined type when the value has its own meaning or behavior. Use an alias when you need another name for an existing type without creating a distinct type.

**Practice:** Define `UserID` and `Status` types, write a method for one of them, and try assigning plain `int` and `string` values to them with and without explicit conversions.

## Suggested practice layout

Keep practice programs under `phase-02-data-structures/src/`. Each Go directory is one package, so use separate subdirectories for separate executable examples (for example `arrays/`, `slices/`, `maps/`, and `structs/`). A directory containing an executable should use `package main` and have one `func main()`.
