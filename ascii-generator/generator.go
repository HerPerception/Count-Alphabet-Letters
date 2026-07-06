package main

import (
	"strings"
)

func ArtGenerator(text string, banner map[rune][]string) (string, error) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	err := ValidateText(text)
	if err != nil {
		return "", err
	}
	str := strings.Split(text, "\n")
	var result []string
	for _, each := range str {
		if each == "" {
			result = append(result, "")
			continue
		}
		for row := range 8 {
			var builder strings.Builder
			for _, ch := range each {
				builder.WriteString(banner[ch][row])
			}
			result = append(result, builder.String())
		}
	}
	
	return strings.Join(result, "\n"), nil
}
