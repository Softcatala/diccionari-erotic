// Package data provides the embedded data for the dictionary.
package data

import "embed"

// FS contains the embedded dictionary data files.
//
//go:embed dictionary.json tematic.json
var FS embed.FS
