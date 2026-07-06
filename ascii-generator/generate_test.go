package main

import (
	"strings"
	"testing"
)

func TestArtGenerator(t *testing.T) {
	banner, err := MakeBanner("standard.txt")
	if err != nil {
		t.Fatalf("Could not load banner: %v", err)
	}
	tests := []struct {
		name          string
		input         string
		expectedLines int
		wantErr       bool
	}{
		{name: "Empty input produces nothing", input: "", expectedLines: 0, wantErr: false},
		{name: "Single newline produces one blank line", input: "\n", expectedLines: 1, wantErr: false},
		{name: "Single word", input: "hello", expectedLines: 8, wantErr: false},
		{name: "Text with trailing newline 'Hello\\n'", input: "hello\n", expectedLines: 9, wantErr: false},
		{name: "Multiple newlines", input: "\n\n\n", expectedLines: 3, wantErr: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			art, err := ArtGenerator(tt.input, banner)
			if err != nil && tt.wantErr == false {
				t.Errorf("%s: Expected nil error for %s input, got %v", tt.name, tt.input, err)
			}
			lines := strings.Split(art, "\n")
			if len(lines) != tt.expectedLines {
				t.Errorf("%s: Expected %d lines of output, got %d", tt.name, tt.expectedLines, len(lines))
			}
		})
	}
}
