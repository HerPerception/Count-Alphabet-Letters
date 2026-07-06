package ascii

import "strings"

func SplitInput(input string) []string {
	inputSlice := strings.Split(strings.ReplaceAll(input, "\r\n", "\n"), "\n")
	return inputSlice
}
