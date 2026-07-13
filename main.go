// Package main is the entry point for the ASCII Web application.
// It sets up HTTP routes and starts the server on port 8080.
package main

import (
	"ascii-web/utils"
	"fmt"
	"net/http"
)

// main initializes the HTTP server with routes for ASCII art generation.
// Routes:
//   - GET / : Serve the home page
//   - POST /ascii-art : Generate ASCII art from user input
//   - POST /download : Download generated ASCII art as text file
//   - /static/ : Serve static files (CSS, JS, etc.)
func main() {
	mux := http.NewServeMux()
	
	// Serve static files from the static directory
	fs := http.FileServer(http.Dir("./static/"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))
	
	// Register route handlers
	mux.HandleFunc("/", utils.HandleHome)
	mux.HandleFunc("/ascii-art", utils.HandleASCII)
	mux.HandleFunc("/download", utils.HandleDownload)
	
	// Start server
	fmt.Println("Listening on :8080")
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		panic(err)
	}
}
