package ascii

import "testing"

func TestValidatetext(t *testing.T) {
	tests := []struct {
		name    string
		input   []string
		wantErr bool
	}{
		{name: "Valid String", input: []string{"Hello", "1234567890", "~`!@#$%^&*()-_=+[]{}|;':\",./<>?", " "}, wantErr: false},
		{name: "Invalid Characters", input: []string{"héllo", "naïve", "café", "こんにちは", "\x01hello", "hello\x7F", "😀"}, wantErr: true},
		{name: "Returns First Invalid Only", input: []string{"hel😀lo\x7F", "こんにちは"}, wantErr: true},
		{name: "Boundaries ASCII 32 and 126", input: []string{" ", "~"}, wantErr: false},
		{name: "Valid Prefix Before Invalid", input: []string{"Hello World é"}, wantErr: true},
		{name: "Empty String", input: []string{""}, wantErr: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, word := range tt.input {
				err := ValidateText(word)
				if tt.wantErr && err == nil {
					t.Errorf("%s: Expected non-nil error for input %q, got nil", tt.name, word)
				}
				if !tt.wantErr && err != nil {
					t.Errorf("%s: Expected nil error for valid input %q, got %v", tt.name, word, err)
				}
			}
		})
	}
}
