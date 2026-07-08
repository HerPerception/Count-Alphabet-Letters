package ascii

import (
	"strings"
)

func ArtGenerator(text string, banner map[rune][]string) (string, error) {
	// Split text by calling the SplitText function
	textSlice := SplitText(text)

	// Create an empty slice where each row of string will be added
	var result []string

	// Loop through the splitted text and add each row to the new slice
	for _, each := range textSlice {
		if each == "" {
			result = append(result, "")
			continue
		}
		for row := range 8 {
			// Create an empty string builder to hold each row of string
			var builder strings.Builder
			// Loop through each string in the slice and build the string from
			// each row in the slice value of the key in the bannermap.
			for _, ch := range each {
				builder.WriteString(banner[ch][row])
			}
			// Append the built string to the new slice
			result = append(result, builder.String())
		}
	}

	return strings.Join(result, "\n"), nil
}
