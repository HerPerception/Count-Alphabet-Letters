package main

import (
	"ascii-art-web/handlers"
	"fmt"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handlers.HomeHandler)
	mux.HandleFunc("/ascii-art", handlers.AsciiHandler)
	mux.HandleFunc("/ascii-switch", handlers.AsciiswitchHandler)

	fmt.Println("sever is running on port 8080")
	http.ListenAndServe(":8080", mux)

}
