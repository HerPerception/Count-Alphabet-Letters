package ascii

import "strings"

func ArtGenerator(text string, bannerMap map[rune][]string) string {
	wordSlice := SplitInput(text)
	var result []string
	for _, word := range wordSlice {
		for row := range 8 {
			var builder strings.Builder
			for _, char := range word {
				builder.WriteString(bannerMap[char][row])
			}
			result = append(result, builder.String())
		}
	}
	return strings.Join(result, "\n")
}
