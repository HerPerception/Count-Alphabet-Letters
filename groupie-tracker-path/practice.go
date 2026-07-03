package main

import (
	"encoding/json"
	"fmt"
)

type Movie struct {
	// 1. Rename this field to "movie_title" in JSON
	Title string `json:"movie_title"`

	// 2. Hide this field completely from JSON
	Budget int `json:"-"`

	// 3. Rename to "year" AND hide it if it is 0
	Year int `json:"year,omitempty"`
}

func Marshal2() {
	m := Movie{
		Title:  "The Matrix",
		Budget: 63000000,
		Year:   0, // Empty/unknown year
	}

	bytes, _ := json.Marshal(m)
	fmt.Println(string(bytes))

	// YOUR GOAL OUTPUT MUST BE:
	// {"movie_title":"The Matrix"}
}
