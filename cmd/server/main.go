// Package main implements a web server.
//
// The server is responsible for the following:
//   - Loading dictionary data from a JSON file.
//   - Parsing HTML templates for rendering web pages.
//   - Handling HTTP requests.
//   - Serving static assets such as CSS, JavaScript, and images.
//
// Note: Autocomplete/search functionality is implemented client-side in JavaScript.
package main

import (
	"log"
	"net/http"

	"github.com/softcatala/diccionari-erotic/internal/core"
	"github.com/softcatala/diccionari-erotic/internal/server"
	"github.com/softcatala/diccionari-erotic/public"
)

func main() {
	err := core.Init()
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", server.IndexAndEntryHandler)
	mux.HandleFunc("GET /lema/{slug}", server.IndexAndEntryHandler)
	mux.HandleFunc("GET /lletra/{letter}", server.LetterHandler)
	mux.HandleFunc("GET /tematic", server.TematicHandler)
	for _, page := range core.StaticPages {
		mux.HandleFunc("GET /"+page.Path, server.BasicPageHandler(page.Path, page.Title))
	}

	mux.Handle("GET /css/", http.FileServerFS(public.FS))
	mux.Handle("GET /js/", http.FileServerFS(public.FS))
	mux.Handle("GET /img/", http.FileServerFS(public.FS))
	mux.Handle("GET /favicon.svg", http.FileServerFS(public.FS))
	mux.Handle("GET /robots.txt", http.FileServerFS(public.FS))

	serverAddress := core.GetServerAddress()
	httpServer := &http.Server{
		Addr:    serverAddress,
		Handler: mux,
	}
	log.Println("Server started at", serverAddress)
	log.Fatal(httpServer.ListenAndServe())
}
