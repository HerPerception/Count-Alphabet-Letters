package ascii

import "fmt"

func ValidateText(text string) error {
	for _, ch := range text {
		// Checking for the boundaries of 32 and 126
		if ch != '\n' && (ch < 32 || ch > 126) {
			// return an error if it is not within range 32 - 126
			return fmt.Errorf("Text has unsupported character: %c", ch)
		}
	}
	// Return nil if every character in the string is within the range of 32 and 126
	return nil
}
