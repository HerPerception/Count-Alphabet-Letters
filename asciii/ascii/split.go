package ascii

import "strings"

// SplitText function splits the input string by newline after
// removing all carriage returns '\r'
func SplitText(text string) []string {
	return strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
}
