package handlers

import (
	"log"
	"net/http"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Error(w, "Page Not Found", http.StatusNotFound)
		return
	}
	err := tmpl.Execute(w, nil)
	if err != nil {
		log.Println(err)

		http.Error(w, "Error serving html template", http.StatusInternalServerError)
		return
	}
}
