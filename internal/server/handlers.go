// Package server provides the HTTP server handlers.
package server

import (
	"log"
	"net/http"

	"github.com/softcatala/diccionari-erotic/internal/core"
)

// BasicPageHandler returns an HTTP handler function for rendering basic static pages.
func BasicPageHandler(path, title string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		pageData := core.CreateStaticPageData(path, title)
		err := core.MainTemplate.Execute(w, pageData)
		if err != nil {
			log.Printf("Error executing template: %v", err)
		}
	}
}

// IndexAndEntryHandler handles requests for the homepage and individual entry pages.
func IndexAndEntryHandler(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if slug == "" {
		if r.URL.Path != "/" {
			serveNotFound(w)
			return
		}

		pageData := core.CreateHomePageData()
		err := core.MainTemplate.Execute(w, pageData)
		if err != nil {
			log.Printf("Error executing template: %v", err)
		}
		return
	}

	entryHTML, ok := core.RenderEntryBySlug(slug)
	if !ok {
		serveNotFound(w)
		return
	}

	prevSlug, prevTitle, nextSlug, nextTitle := core.GetAdjacentEntries(slug)
	pageData := core.CreateEntryPageData(slug, entryHTML, prevSlug, prevTitle, nextSlug, nextTitle)
	err := core.MainTemplate.Execute(w, pageData)
	if err != nil {
		log.Printf("Error executing template: %v", err)
	}
}

// LetterHandler handles requests for browsing dictionary entries by first letter.
func LetterHandler(w http.ResponseWriter, r *http.Request) {
	letter := r.PathValue("letter")
	if len(letter) != 1 || letter[0] < 'a' || letter[0] > 'z' {
		serveNotFound(w)
		return
	}

	entries := core.GetEntriesByFirstLetter(letter)
	if len(entries) == 0 {
		serveNotFound(w)
		return
	}

	prevLetter, nextLetter := core.GetNavigationLetters(letter)
	pageData := core.CreateLetterPageData(letter, entries, prevLetter, nextLetter)
	err := core.MainTemplate.Execute(w, pageData)
	if err != nil {
		log.Printf("Error executing template: %v", err)
	}
}

// TematicHandler handles requests for the thematic index page.
func TematicHandler(w http.ResponseWriter, _ *http.Request) {
	pageData := core.CreateTematicPageData()
	err := core.MainTemplate.Execute(w, pageData)
	if err != nil {
		log.Printf("Error executing template: %v", err)
	}
}

// serveNotFound renders a standard 404 Not Found error page.
func serveNotFound(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNotFound)
	pageData := core.Create404PageData()
	err := core.MainTemplate.Execute(w, pageData)
	if err != nil {
		log.Printf("Error executing template: %v", err)
	}
}
