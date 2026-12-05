package main

import (
	"fmt"
	"math/rand"
)

func numberGuess() {
	// Intn returns a number from 0 up to, but not including, its argument.
	// Using 101 makes the possible guesses 0 through 100.
	number := rand.Intn(101)
	limit := 5
	var guess int

	// The loop gives the player at most five guesses.
	for count := 0; count < limit; count++ {
		fmt.Printf("Guess the number between 0 and 100 (%d attempts left): ", limit-count)
		if _, err := fmt.Scan(&guess); err != nil {
			fmt.Println("Please enter a whole number:", err)
			return
		}

		// Compare the guess with the random number and give a useful hint.
		if guess < number {
			fmt.Println("Guess is too low")
		} else if guess > number {
			fmt.Println("Guess is too high")
		} else {
			fmt.Println("Guess is correct")
			return
		}
	}

	// Reaching this line means all guesses were used.
	fmt.Println("Number of attempts reached. Please try again later.")
}
