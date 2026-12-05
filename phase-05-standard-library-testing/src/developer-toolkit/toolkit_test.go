package main

import "testing"

// TestRunTool checks representative inputs for each toolkit operation.
func TestRunTool(t *testing.T) {
	// Each row describes an input and the output we expect.
	tests := []struct {
		name    string
		tool    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "uppercase", tool: "upper", input: "hello go", want: "HELLO GO"},
		{name: "word count", tool: "words", input: "learn Go today", want: "3"},
		{name: "sort numbers", tool: "sort", input: "8, 2, 5", want: "2, 5, 8"},
		{name: "invalid number", tool: "sort", input: "2, nope", wantErr: true},
		{name: "unknown tool", tool: "other", input: "", wantErr: true},
	}

	// Run each case as a named subtest so a failure identifies the behavior.
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := runTool(test.tool, test.input)

			// Check whether the function returned the kind of error expected.
			if (err != nil) != test.wantErr {
				t.Fatalf("runTool() error = %v, wantErr %t", err, test.wantErr)
			}

			// If there was no error, compare the actual and expected text.
			if err == nil && got != test.want {
				t.Errorf("runTool() = %q, want %q", got, test.want)
			}
		})
	}
}
