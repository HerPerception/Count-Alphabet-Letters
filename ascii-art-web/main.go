package main

import (
	"ascii-art-web/handlers"
	"fmt"
	"net/http"
)

func main() {
	// htpp. := http.NewServeMux()
	http.HandleFunc("/", handlers.HomeHandler)
	http.HandleFunc("/ascii-art", handlers.AsciiHandler)
	http.HandleFunc("/ascii-switch", handlers.AsciiswitchHandler)
	fmt.Println("sever is running on port 8080")
	http.ListenAndServe(":8080", nil)

}
