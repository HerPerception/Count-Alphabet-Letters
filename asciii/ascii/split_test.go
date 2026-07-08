package ascii

import (
	"testing"
)

func TestSpliText(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		output []string
	}{
		{name: "no newline sequence", input: "Hello", output: []string{"Hello"}},
		{name: "single newline between two words", input: "Hello\nthere", output: []string{"Hello", "there"}},
		{name: "double newline produces empty middle segment", input: "Hello\n\nThere", output: []string{"Hello", "", "There"}},
		{name: "leading newline", input: "\nHello", output: []string{"", "Hello"}},
		{name: "trailing newline", input: "Hello\n", output: []string{"Hello", ""}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SplitText(tt.input)
			if len(got) != len(tt.output) {
				t.Errorf("%s: Expected %v, got %v", tt.name, tt.output, got)
			}
		})
	}
}
