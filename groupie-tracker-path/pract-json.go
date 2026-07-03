package main

import (
	"encoding/json"
	"fmt"
	"log"
)

type User struct {
	Name  string `json:"user_name"` // Custom JSON key
	Age   int    `json:"age"`
	Admin bool   `json:"-"` // Ignores this field in JSON
}

func Marshal() {
	u := User{Name: "Alice", Age: 30, Admin: true}

	// Marshal returns a byte slice ([]byte) and an error
	jsonData, err := json.Marshal(u)
	if err != nil {
		log.Fatalf("Error encoding JSON: %v", err)
	}

	fmt.Println(string(jsonData))
	// Output: {"user_name":"Alice","age":30}
}
