package utils

import (
	"html/template"
	"net/http"
	"strconv"
)

var tmpl = template.Must(template.ParseFiles("./templates/index.html"))

type PageData struct {
	ErrorMsg    string
	ASCIIart    string
	InputText   string
	BannerStyle string
}

func HandleHome(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	err := tmpl.Execute(w, PageData{})
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
}

func HandleASCII(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	err := r.ParseForm()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	text := r.Form.Get("text")
	banner := r.Form.Get("banner")

	data := PageData{
		ASCIIart:    "",
		InputText:   text,
		BannerStyle: banner,
	}
	ASCII, err := GenerateASCII(text, banner)
	if err != nil {
		data.ErrorMsg = err.Error()
	} else {
		data.ASCIIart = ASCII
	}

	err = tmpl.Execute(w, data)
	if err != nil {

		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
}

func HandleDownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	err := r.ParseForm()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	text := r.Form.Get("text")
	banner := r.Form.Get("banner")

	ASCII, err := GenerateASCII(text, banner)
	if err != nil {
		http.Error(w, "Failed to generate ASCII art: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Disposition", "attachment; filename=\"ascii-art.txt\"")
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Length", strconv.Itoa(len(ASCII)))
	_, err = w.Write([]byte(ASCII))
	if err != nil {
		http.Error(w, "Failed to write ASCII art: "+err.Error(), http.StatusInternalServerError)
		return
	}
}
