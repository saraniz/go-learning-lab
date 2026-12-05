package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	// Flags let the user choose a small tool and provide its input.
	tool := flag.String("tool", "upper", "tool to run: upper, words, or sort")
	input := flag.String("input", "", "text or comma-separated numbers to process")
	flag.Parse()

	// runTool keeps the individual operations separate from command-line parsing.
	output, err := runTool(*tool, *input)
	if err != nil {
		// Print errors to stderr and use a non-zero exit code to signal failure.
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}

	fmt.Println(output)
}
