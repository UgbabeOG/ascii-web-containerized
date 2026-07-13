// Package utils contains the HTTP request handlers and ASCII art generation logic.
package utils

import (
	"html/template"
	"net/http"
	"strconv"
	"sync"
)

// tmpl is lazily loaded template for rendering responses.
var (
	tmpl     *template.Template
	tmplOnce sync.Once
)

// loadTemplate loads the HTML template. It uses sync.Once to ensure it's only loaded once.
func loadTemplate() {
	tmplOnce.Do(func() {
		var err error
		tmpl, err = template.ParseFiles("./templates/index.html")
		if err != nil {
			panic(err)
		}
	})
}

// PageData holds the data passed to the HTML template for rendering.
// It includes any error messages, generated ASCII art, user input, and selected banner style.
type PageData struct {
	ErrorMsg    string // Error message to display to the user
	ASCIIart    string // Generated ASCII art
	InputText   string // User's input text
	BannerStyle string // Selected banner style (standard, shadow, thinkertoy)
}

// HandleHome serves the home page.
// Only allows GET requests to the root path "/".
func HandleHome(w http.ResponseWriter, r *http.Request) {
	loadTemplate()
	
	// Ensure the request is to the root path
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	
	// Ensure the request uses GET method
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	// Render the home page with empty PageData
	err := tmpl.Execute(w, PageData{})
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
}

// HandleASCII generates ASCII art from user input and renders it on the page.
// Only allows POST requests with "text" and optional "banner" form parameters.
func HandleASCII(w http.ResponseWriter, r *http.Request) {
	// Ensure the request uses POST method
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	// Parse form data
	err := r.ParseForm()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	// Extract user input and banner style from form
	text := r.Form.Get("text")
	banner := r.Form.Get("banner")

	// Initialize page data with user input
	data := PageData{
		ASCIIart:    "",
		InputText:   text,
		BannerStyle: banner,
	}
	
	// Generate ASCII art
	ASCII, err := GenerateASCII(text, banner)
	if err != nil {
		// Store error message if generation fails
		data.ErrorMsg = err.Error()
	} else {
		// Store generated ASCII art if successful
		data.ASCIIart = ASCII
	}

	// Render the template with the generated data
	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
}

// HandleDownload generates ASCII art and sends it as a downloadable text file.
// Only allows POST requests with "text" and optional "banner" form parameters.
func HandleDownload(w http.ResponseWriter, r *http.Request) {
	// Ensure the request uses POST method
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	// Parse form data
	err := r.ParseForm()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	// Extract user input and banner style from form
	text := r.Form.Get("text")
	banner := r.Form.Get("banner")

	// Generate ASCII art
	ASCII, err := GenerateASCII(text, banner)
	if err != nil {
		http.Error(w, "Failed to generate ASCII art: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Set response headers for file download
	w.Header().Set("Content-Disposition", "attachment; filename=\"ascii-art.txt\"")
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Length", strconv.Itoa(len(ASCII)))
	
	// Write ASCII art to response body
	_, err = w.Write([]byte(ASCII))
	if err != nil {
		http.Error(w, "Failed to write ASCII art: "+err.Error(), http.StatusInternalServerError)
		return
	}
}
