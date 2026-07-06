package handlers

import (
	"ascii-art-web/ascii"
	"html/template"
	"log"
	"net/http"
)

type ViewData struct {
	Result string
	Text   string
	Banner string
	Error  string
}

var tmpl = template.Must(template.ParseFiles("templates/index.html"))

func AsciiHandler(w http.ResponseWriter, r *http.Request) {
	data := ViewData{}
	if r.URL.Path != "/ascii-art" {
		http.Error(w, "Page Not Found", http.StatusNotFound)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	text := r.FormValue("text")
	banner := r.FormValue("banner")

	if text == "" {
		data.Error = "text must not be empty"
		tmpl.Execute(w, data)
	}

	err := ascii.ValidateText(text)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	bannerMap, err := ascii.MakeBanner(banner)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	data.Result = ascii.ArtGenerator(text, bannerMap)
	data.Text = text
	data.Banner = banner

	err = tmpl.Execute(w, data)
	if err != nil {
		log.Println(err)
		http.Error(w, "error serving html template", http.StatusInternalServerError)
		return
	}

}
