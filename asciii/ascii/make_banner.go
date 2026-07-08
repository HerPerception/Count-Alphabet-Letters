package ascii

import (
	"fmt"
	"os"
	"strings"
)

func MakeBanner(filename string) (map[rune][]string, error) {
	// Read the font or banner file and check for errors
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	// Check if the file is empty and return an error if it is
	if len(data) == 0 {
		return nil, fmt.Errorf("empty file")
	}

	// Split file by calling the SplitText function which splits by newline
	// and remove the first empty line
	lines := SplitText(string(data))
	lines = lines[1:]

	// Check for invalid banner file and return an error if invalid
	if len(lines) != 855 {
		return nil, fmt.Errorf("invalid file content")
	}

	// Create a bannerMap and loop from rune 32 to 126, adding
	// each character block to the map as value and the
	// ascii values as the keys.
	bannerMap := make(map[rune][]string)

	// Loop from the space character to the tilde
	for ch := ' '; ch <= '~'; ch++ {
		// Get the character block of that character, that is the start position and the end
		position := int(ch-32) * 9
		end := position + 8
		// Slice from start to end and add it to the bannerMap as the value
		//  while the character is the key
		bannerMap[ch] = lines[position:end]
	}
	// return the map with nil for error
	return bannerMap, nil
}

func main() {
	banner, err := MakeBanner("standard.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	for ch := ' '; ch <= '~'; ch++ {
		v := banner[ch]
		for _, ch := range v {
			fmt.Println(ch)
		}
	}
	text := "Hello\nThere"
	result, err := ArtGenerator(text, banner)
	lines := strings.Split(result, "\n")
	fmt.Println(len(lines))
	fmt.Println(result)
}
