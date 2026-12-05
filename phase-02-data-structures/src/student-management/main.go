package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Student groups the information we store for one student.
type Student struct {
	ID   int
	Name string
	Age  int
}

func main() {
	// A Scanner reads one line at a time, including names with spaces.
	input := bufio.NewScanner(os.Stdin)

	// The map lets us find a student quickly by their ID.
	students := map[int]Student{
		1: {ID: 1, Name: "Ada Lovelace", Age: 20},
	}

	// Keep showing the menu until the user chooses to quit or input ends.
	for {
		fmt.Println("\nStudent Management")
		fmt.Println("1. List students")
		fmt.Println("2. Add student")
		fmt.Println("3. Remove student")
		fmt.Println("4. Quit")

		choice, ok := readLine(input, "Choose an option: ")
		if !ok {
			return
		}

		// A switch keeps each menu action in its own simple branch.
		switch choice {
		case "1":
			listStudents(students)
		case "2":
			addStudent(input, students)
		case "3":
			removeStudent(input, students)
		case "4":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Choose 1, 2, 3, or 4.")
		}
	}
}

// readLine prints a prompt and returns the next line without surrounding spaces.
func readLine(input *bufio.Scanner, prompt string) (string, bool) {
	fmt.Print(prompt)
	if !input.Scan() {
		// Scan returns false when input ends or cannot be read.
		return "", false
	}
	return strings.TrimSpace(input.Text()), true
}

// readInt reads a line and converts it into an integer.
func readInt(input *bufio.Scanner, prompt string) (int, bool) {
	text, ok := readLine(input, prompt)
	if !ok {
		return 0, false
	}

	number, err := strconv.Atoi(text)
	if err != nil {
		fmt.Println("Enter a whole number.")
		return 0, false
	}
	return number, true
}

// listStudents prints every student currently stored in the map.
func listStudents(students map[int]Student) {
	if len(students) == 0 {
		fmt.Println("There are no students yet.")
		return
	}

	// Map order is not guaranteed, which is fine for this simple example.
	for _, student := range students {
		fmt.Printf("ID: %d | Name: %s | Age: %d\n", student.ID, student.Name, student.Age)
	}
}

// addStudent reads the fields and saves the new struct under its ID.
func addStudent(input *bufio.Scanner, students map[int]Student) {
	id, ok := readInt(input, "Student ID: ")
	if !ok {
		return
	}
	if _, exists := students[id]; exists {
		fmt.Println("That ID is already in use.")
		return
	}

	name, ok := readLine(input, "Student name: ")
	if !ok || name == "" {
		fmt.Println("A name is required.")
		return
	}

	age, ok := readInt(input, "Student age: ")
	if !ok || age < 0 {
		fmt.Println("Enter a valid age.")
		return
	}

	// A struct literal gives each field its value before storing the record.
	students[id] = Student{ID: id, Name: name, Age: age}
	fmt.Println("Student added.")
}

// removeStudent uses delete to remove the entry associated with an ID.
func removeStudent(input *bufio.Scanner, students map[int]Student) {
	id, ok := readInt(input, "Student ID to remove: ")
	if !ok {
		return
	}

	if _, exists := students[id]; !exists {
		fmt.Println("No student has that ID.")
		return
	}

	delete(students, id)
	fmt.Println("Student removed.")
}
