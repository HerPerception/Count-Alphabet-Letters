package main

import "fmt"

func ValidateText(text string) error {
	for _, ch := range text {
		if ch != '\n' && (ch < 32 || ch > 126) {
			return fmt.Errorf("Text has unsupported character: %c", ch)
		}
	}
	return nil
}
