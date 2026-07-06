package main

import (
	"fmt"
	"os"
	"strings"
)

func MakeBanner(filename string) (map[rune][]string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("empty file")
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	lines = lines[1:]
	if len(lines) != 855 {
		return nil, fmt.Errorf("invalid file content")
	}
	bannerMap := make(map[rune][]string)
	for ch := ' '; ch <= '~'; ch++ {
		pos := int(ch-32) * 9
		bannerMap[ch] = lines[pos : pos+8]
	}
	return bannerMap, nil
}

func main() {
	banner, err := MakeBanner("standard.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	text := "Hello"
	result, err := ArtGenerator(text, banner)
	lines := strings.Split(result, "\n")
	fmt.Println(len(lines))
	fmt.Println(result)
}
