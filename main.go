package main

import (
	"ascii-web/utils"
	"fmt"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	fs := http.FileServer(http.Dir("./static/"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))
	mux.HandleFunc("/", utils.HandleHome)
	mux.HandleFunc("/ascii-art", utils.HandleASCII)
	mux.HandleFunc("/download", utils.HandleDownload)
	fmt.Println("Listening on :8080")
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		panic(err)
	}
}
