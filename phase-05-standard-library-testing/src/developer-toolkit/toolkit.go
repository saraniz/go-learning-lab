package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// runTool selects one operation and returns its output or an error.
func runTool(tool string, input string) (string, error) {
	switch tool {
	case "upper":
		// ToUpper returns a new string with letters changed to uppercase.
		return strings.ToUpper(input), nil

	case "words":
		// Fields separates text using whitespace; len counts the words.
		return strconv.Itoa(len(strings.Fields(input))), nil

	case "sort":
		// An empty input represents an empty list of numbers.
		if strings.TrimSpace(input) == "" {
			return "", nil
		}

		// Split the comma-separated input into individual number strings.
		numberTexts := strings.Split(input, ",")
		numbers := make([]int, 0, len(numberTexts))

		for _, numberText := range numberTexts {
			// TrimSpace lets the user include spaces after commas.
			number, err := strconv.Atoi(strings.TrimSpace(numberText))
			if err != nil {
				return "", fmt.Errorf("invalid number %q: %w", numberText, err)
			}
			numbers = append(numbers, number)
		}

		// Sort changes the numbers slice in place.
		sort.Ints(numbers)

		// Convert the sorted integers back to strings for display.
		sortedTexts := make([]string, len(numbers))
		for index, number := range numbers {
			sortedTexts[index] = strconv.Itoa(number)
		}
		return strings.Join(sortedTexts, ", "), nil

	default:
		// Report unsupported tool names instead of silently doing nothing.
		return "", fmt.Errorf("unknown tool %q; choose upper, words, or sort", tool)
	}
}
