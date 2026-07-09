package main

import (
	"fmt"
	"log"
	"net/http"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	err := tmpl.ExecuteTemplate(w, "index.html", Artists)
	if err != nil {
		return
	}
	// fmt.Fprintln(w, html)
}
func main() {
	err := fetchAll()
	if err != nil {
		log.Fatal(err)
	}
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/artist/", ArtistHandler)
	fmt.Println("Started server at port 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
