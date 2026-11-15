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
		renderPage(w, core.CreateStaticPageData(path, title))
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

		renderPage(w, core.CreateHomePageData())
		return
	}

	entryHTML, ok := core.RenderEntryBySlug(slug)
	if !ok {
		serveNotFound(w)
		return
	}

	prevSlug, prevTitle, nextSlug, nextTitle := core.GetAdjacentEntries(slug)
	renderPage(w, core.CreateEntryPageData(slug, entryHTML, prevSlug, prevTitle, nextSlug, nextTitle))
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
	renderPage(w, core.CreateLetterPageData(letter, entries, prevLetter, nextLetter))
}

// TematicHandler handles requests for the thematic index page.
func TematicHandler(w http.ResponseWriter, _ *http.Request) {
	renderPage(w, core.CreateTematicPageData())
}

// renderPage executes the main template and logs any rendering error.
func renderPage(w http.ResponseWriter, pageData core.PageData) {
	err := core.MainTemplate.Execute(w, pageData)
	if err != nil {
		log.Printf("Error executing template: %v", err)
	}
}

// serveNotFound renders a standard 404 Not Found error page.
func serveNotFound(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNotFound)
	renderPage(w, core.Create404PageData())
}
