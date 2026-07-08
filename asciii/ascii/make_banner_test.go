package ascii

import (
	"os"
	"testing"
)

func TestMakeBanner(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		banner   map[rune][]string
		wantErr  bool
	}{
		{name: "Missing file", filename: "notfound.txt", banner: nil, wantErr: true},
		{name: "Empty file", filename: "empty.txt", banner: nil, wantErr: true},
		{name: "Returns Correct CharCount", filename: "../banners/standard.txt", wantErr: false},
		{name: "Invalid banner content", filename: "empty.txt", wantErr: true},
		{name: "Length of each slice is 8", filename: "../banners/shadow.txt", wantErr: false},
		{name: "All printable characters present", filename: "../banners/thinkertoy.txt", wantErr: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			banner, err := MakeBanner(tt.filename)
			if err == nil && tt.wantErr == true {
				t.Errorf("%s: Expected non-nil error for missing file, got nil", tt.name)
			}
			if err != nil && tt.wantErr == false {
				t.Errorf("%s: Expected nil error for missing file, got %v", tt.name, err)
			}
			if tt.name == "Invalid banner content" || tt.name == "empty file" {
				f, err := os.CreateTemp("", "empty_*.txt")

				if err != nil {

					t.Fatal(err)

				}

				defer os.Remove(f.Name())

				_, err = MakeBanner(f.Name())

				if err == nil {

					t.Error("expected error for empty file, got nil")

				}
				_, _ = f.WriteString("this is not a valid banner file\nonly two lines\n")
				f.Close()
				_, err = MakeBanner(f.Name())
				if err == nil {

					t.Error("expected error for invalid banner content, got nil")

				}
			}
			if tt.name == "Returns Correct CharCount" {
				length := (126 - 31)
				if len(banner) != length {
					t.Errorf("%s: Expected length of bannerMap %d, got %d", tt.name, length, len(banner))
				}
			}
			if tt.name == "Length of each slice is 8" {
				for _, each := range banner {
					if len(each) != 8 {
						t.Errorf("%s: Expected length of 8 for each slice in the map, got %d", tt.name, len(each))
					}
				}
			}
			if tt.name == "All printable characters present" {
				for ch := ' '; ch <= '~'; ch++ {
					if _, ok := banner[ch]; !ok {
						t.Errorf("%s: Missing character %c", tt.name, ch)
					}
				}
			}

		})
	}
}
