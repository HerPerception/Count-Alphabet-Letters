package ascii

import (
	"fmt"
	"os"
)

func MakeBanner(filename string) (map[rune][]string, error) {
	data, err := os.ReadFile("banners/" + filename + ".txt")
	if err != nil {
		return nil, err
	}
	lines := SplitInput(string(data))
	lines = lines[1:]

	if len(lines) != 855 {
		return nil, fmt.Errorf("invalid file content")
	}

	bannerMap := make(map[rune][]string)

	for char := ' '; char <= '~'; char++ {
		charblock := int(char-32) * 9
		end := charblock + 8
		bannerMap[char] = lines[charblock:end]
	}
	return bannerMap, nil
}
