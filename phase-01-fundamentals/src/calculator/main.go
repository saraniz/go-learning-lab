package main

import "fmt"

func main() {
	// Ask which of the two Phase 1 practice programs to run.
	fmt.Println("Choose a program:")
	fmt.Println("1. Calculator")
	fmt.Println("2. Number guessing game")

	var choice string
	fmt.Print("Choice: ")
	if _, err := fmt.Scan(&choice); err != nil {
		fmt.Println("Could not read your choice:", err)
		return
	}

	// Run only the program selected by the user.
	switch choice {
	case "1":
		runCalculator()
	case "2":
		numberGuess()
	default:
		fmt.Println("Choose 1 or 2.")
	}
}

func runCalculator() {
	// Declare the values the calculator needs from the user.
	var firstNum int
	var secondNum int
	var operation string

	// Scan stores each entered value at the address passed with &.
	fmt.Print("Enter first number: ")
	if _, err := fmt.Scan(&firstNum); err != nil {
		fmt.Println("Invalid first number:", err)
		return
	}

	fmt.Print("Enter second number: ")
	if _, err := fmt.Scan(&secondNum); err != nil {
		fmt.Println("Invalid second number:", err)
		return
	}

	fmt.Print("Enter operation (+, -, *, /): ")
	if _, err := fmt.Scan(&operation); err != nil {
		fmt.Println("Invalid operation:", err)
		return
	}

	// Call the calculator function and handle a possible error.
	result, err := myCalculator(firstNum, secondNum, operation)
	if err != nil {
		fmt.Println("Calculation error:", err)
		return
	}

	fmt.Println("Result:", result)
}
