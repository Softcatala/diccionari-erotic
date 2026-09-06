// Package core provides the core logic and models.
package core

import (
	"embed"
	"html/template"
)

// AllEntries contains all dictionary entries loaded from the data file.
var AllEntries []Entry

// entryIndexBySlug maps an entry slug to its index in AllEntries.
var entryIndexBySlug map[string]int

// subentrySlugByName maps normalized numbered subentry names to their parent entry slug.
// Shared by the thematic index and in-content cross-reference linking.
var subentrySlugByName map[string]string

// DictionaryLetters contains the unique first letters of all entries.
var DictionaryLetters []string

// StaticPages contains the registry of static pages in the application.
var StaticPages = []struct {
	Path  string
	Title string
}{
	{"proleg", "Pròleg"},
	{"abreviatures", "Signes i abreviatures"},
	{"bibliografia", "Bibliografia"},
	{"credits", "Crèdits"},
}

// AllTematicRows contains the processed thematic index rows for rendering.
var AllTematicRows []TematicEntry

// MainTemplate is the parsed HTML template.
var MainTemplate *template.Template

//go:embed templates/*
var templateFS embed.FS
