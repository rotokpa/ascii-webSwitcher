package main

import (
	"html/template"
	"net/http"
)
var tmpl = template.Must(template.ParseFiles("template/index.html"))
type PageData struct {
	Result string
	Banner string
	Text   string
}

func HandleHome(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Error(w, "status not found", http.StatusNotFound)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}


	data := PageData{}

	err := tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "error executing template", http.StatusInternalServerError)
		return
	}
}

func HandleArtHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/ascii-art" {
		http.Error(w, "status not found", http.StatusNotFound)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	text := r.FormValue("text")
	banner := r.FormValue("banner")

	if text == "" {
		http.Error(w, "empty text", http.StatusBadRequest)
		return
	}

	if banner == "" {
		http.Error(w, "empty banner", http.StatusBadRequest)
		return
	}

	bannerline, err := readBanner(banner)
	if err != nil {
		http.Error(w, "invalid banner", http.StatusBadRequest)
		return
	}

	result := generate(text, bannerline)

	data := PageData{
		Result: result,
		Text:   text,
		Banner: banner,
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "error executing template", http.StatusInternalServerError)
		return
	}
}

func HandleSwitch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	text := r.URL.Query().Get("text")
	banner := r.URL.Query().Get("banner")

	if text == "" {
		http.Error(w, "empty text", http.StatusBadRequest)
		return
	}

	if banner == "" {
		http.Error(w, "empty banner", http.StatusBadRequest)
		return
	}

	bannerline, err := readBanner(banner)
	if err != nil {
		http.Error(w, "invalid banner", http.StatusBadRequest)
		return
	}

	result := generate(text, bannerline)

	data := PageData{
		Result: result,
		Text:   text,
		Banner: banner,
	}


	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "error executing template", http.StatusInternalServerError)
		return
	}
}