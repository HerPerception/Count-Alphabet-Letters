package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"
)

var tmpl = template.Must(template.ParseGlob("templates/*.html"))

func ArtistHandler(w http.ResponseWriter, r *http.Request) {
	// r.URL.Path strictly holds paths like "/artist/5". Trim just the path prefix.
	id := strings.TrimPrefix(r.URL.Path, "/artist/")

	idNumber, err := strconv.Atoi(id)
	fmt.Printf("%d\n", idNumber)
	if err != nil {
		http.Error(w, "Invalid Artist ID Structure", http.StatusBadRequest)
		return
	}

	var found bool
	for _, Each := range Artists {
		if Each.ID == idNumber {
			found = true
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			err = tmpl.ExecuteTemplate(w, "artist.html", Each)
			if err != nil {
				// Internal code processing errors should return StatusInternalServerError (500)
				http.Error(w, "Template Execution Failure: "+err.Error(), http.StatusInternalServerError)
				return
			}
			break // Optimization: Exit loop immediately once the match is found
		}
	}

	// Safely trigger a 404 block if the loop completes but the ID doesn't exist
	if !found {
		http.Error(w, "Artist Record Not Found", http.StatusNotFound)
	}
}
