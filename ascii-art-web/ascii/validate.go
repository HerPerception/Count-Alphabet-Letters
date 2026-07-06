package ascii

import (
	"fmt"
	"strings"
)

func ValidateText(text string) error {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	for _, char := range text {
		if char != '\n' && (char < 32 || char > 126) {
			return fmt.Errorf("Text has unsupported character: %c", char)
		}
	}
	return nil
}
