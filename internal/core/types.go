package core

import "html/template"

// Entry represents a dictionary entry.
type Entry struct {
	Slug            string
	DisplayTitle    string
	NormalizedTitle string
	Content         string
}

// LetterEntry represents a minimal entry used by letter browsing pages.
type LetterEntry struct {
	Slug         string
	DisplayTitle template.HTML
}

// TematicItem represents a single leaf entry in the thematic index.
type TematicItem struct {
	Name string
	ID   int
	Slug string // non-empty when a matching dictionary entry exists
}

// TematicEntry represents one rendered row in the thematic index page:
// either a heading (Level 1–3) or a container of leaf items (Level 0).
type TematicEntry struct {
	Name  string
	Level int // 1, 2, 3 = heading level; 0 = leaf item container
	ID    int // for headings: index in source JSON; for containers: -1
	Items []TematicItem
}

// PageData represents the data for rendering a page.
type PageData struct {
	// AssetVersion is the build date used to invalidate cached assets.
	AssetVersion string

	// PlainTextTitle is used for rendering the page title in the <title> tag.
	PlainTextTitle string

	// PageType indicates the type of page being rendered.
	PageType string

	// Used in home page
	Letters []string

	// Used in entry pages
	PrevSlug      string
	PrevTitle     string
	PrevTitleHTML template.HTML
	NextSlug      string
	NextTitle     string
	NextTitleHTML template.HTML

	// Used in letter pages
	Letter     string
	PrevLetter string
	NextLetter string
	Entries    []LetterEntry

	// ContentHTML holds the main HTML content for entry pages.
	ContentHTML template.HTML

	// Used in the thematic index page
	TematicRows []TematicEntry
}
