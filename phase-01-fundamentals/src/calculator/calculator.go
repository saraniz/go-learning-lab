package main

import "fmt"

// myCalculator performs one of the four basic integer calculations.
func myCalculator(firstNum int, secondNum int, operation string) (int, error) {
	// Use a switch to choose the calculation from the operator.
	switch operation {
	case "+":
		return firstNum + secondNum, nil
	case "-":
		return firstNum - secondNum, nil
	case "*":
		return firstNum * secondNum, nil
	case "/":
		// Integer division by zero would panic, so report it as an error.
		if secondNum == 0 {
			return 0, fmt.Errorf("cannot divide by zero")
		}
		// Because these are integers, a division such as 7 / 2 returns 3.
		return firstNum / secondNum, nil
	default:
		// Return an error for an operator the calculator does not support.
		return 0, fmt.Errorf("unsupported operation %q", operation)
	}
}
