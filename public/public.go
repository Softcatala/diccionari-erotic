// Package public provides embedded static assets for the application.
package public

import "embed"

// FS contains the embedded public assets.
//
//go:embed css/* js/* img/* favicon.svg robots.txt
var FS embed.FS
