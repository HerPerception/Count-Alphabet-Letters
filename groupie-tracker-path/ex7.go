package main

import (
	"html/template"
	"net/http"
	"strconv"
	"strings"
)

var tmpl = template.Must(template.ParseFiles("templates/artist.html"))

func ArtistHandler(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "https://groupietrackers.herokuapp.com/api/artists/")
	idNumber, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	for _, Each := range Artists {
		if Each.ID == idNumber {
			err = tmpl.ExecuteTemplate(w, "", Each)
			if err != nil {
				http.Error(w, "Not found", 404)
				return
			}
		}
	}

}
