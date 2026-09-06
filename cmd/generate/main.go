// Package main implements the static site generator.
//
// The generator is responsible for the following:
//   - Loading dictionary data from JSON files.
//   - Parsing HTML templates for rendering web pages.
//   - Generating all static HTML pages.
//   - Optionally minifying HTML and precompressing HTML/CSS/JS/SVG files.
package main

import (
	"flag"
	"log"

	"github.com/softcatala/diccionari-erotic/internal/core"
	"github.com/softcatala/diccionari-erotic/internal/generator"
)

func main() {
	precompress := flag.Bool("precompress", true, "generate precompressed .gz and .br assets")
	minify := flag.Bool("minify", true, "minify generated HTML")
	flag.Parse()

	err := core.Init()
	if err != nil {
		log.Fatal(err)
	}

	err = generator.GenerateStaticSiteWithOptions(generator.Options{
		Precompress: *precompress,
		Minify:      *minify,
	})
	if err != nil {
		log.Fatalf("Failed to generate static site: %v", err)
	}
}
