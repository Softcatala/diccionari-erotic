// Package main implements the asset bundler.
//
// This command uses esbuild to bundle and optionally minify CSS and JavaScript
// files. It should be run before building the server or generating the static site.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/softcatala/diccionari-erotic/internal/core"
)

var browserTargets = []api.Engine{
	{Name: api.EngineChrome, Version: "100"},
	{Name: api.EngineFirefox, Version: "100"},
	{Name: api.EngineSafari, Version: "15"},
}

func main() {
	minify := flag.Bool("minify", true, "minify CSS and JavaScript assets")
	flag.Parse()

	log.Println("Building assets...")
	if !*minify {
		log.Println("Minification disabled.")
	}

	err := buildCSS(*minify)
	if err != nil {
		log.Fatalf("Failed to build CSS: %v", err)
	}

	err = generateTermsJSON()
	if err != nil {
		log.Fatalf("Failed to generate terms.json: %v", err)
	}

	err = buildJS(*minify)
	if err != nil {
		log.Fatalf("Failed to build JS: %v", err)
	}

	log.Println("Assets built successfully!")
}

func buildCSS(minify bool) error {
	log.Println("  Building CSS...")

	err := os.MkdirAll("public/css", 0o755)
	if err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	return buildAsset(api.BuildOptions{
		EntryPoints:       []string{"css/main.css"},
		Bundle:            true,
		MinifyWhitespace:  minify,
		MinifyIdentifiers: minify,
		MinifySyntax:      minify,
		Engines:           browserTargets,
		Outfile:           "public/css/main.min.css",
		Write:             true,
		LogLevel:          api.LogLevelInfo,
	})
}

// generateTermsJSON reads data/dictionary.json and writes js/data/terms.json
// for use by the client-side search autocomplete.
func generateTermsJSON() error {
	log.Println("  Generating terms.json...")

	f, err := os.Open("data/dictionary.json")
	if err != nil {
		return fmt.Errorf("failed to open dictionary.json: %w", err)
	}
	defer func() { _ = f.Close() }()

	var rawData map[string]string
	if err := json.NewDecoder(f).Decode(&rawData); err != nil {
		return fmt.Errorf("failed to decode dictionary.json: %w", err)
	}

	type term struct {
		T string `json:"t"` // slug
		D string `json:"d"` // plain display title (for the search input)
		H string `json:"h"` // HTML display title (for autocomplete items)
		S string `json:"s"` // normalized title for searching
	}

	terms := make([]term, 0, len(rawData))
	for key := range rawData {
		if key == "" {
			continue
		}
		terms = append(terms, term{
			T: strings.ReplaceAll(key, " ", "_"),
			D: core.FormatTitlePlain(key),
			H: string(core.FormatTitleHTML(key)),
			S: core.NormalizeSearchText(key),
		})
	}

	err = os.MkdirAll("js/data", 0o755)
	if err != nil {
		return fmt.Errorf("failed to create js/data directory: %w", err)
	}

	out, err := json.Marshal(terms)
	if err != nil {
		return fmt.Errorf("failed to marshal terms: %w", err)
	}

	err = os.WriteFile("js/data/terms.json", out, 0o644)
	if err != nil {
		return fmt.Errorf("failed to write terms.json: %w", err)
	}

	return nil
}

func buildJS(minify bool) error {
	log.Println("  Building JavaScript...")

	err := os.MkdirAll("public/js", 0o755)
	if err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	jsFiles := []string{"search.js", "search-tematic.js"}

	for _, file := range jsFiles {
		inputPath := filepath.Join("js", file)
		base := strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
		outputPath := filepath.Join("public/js", base+".min.js")

		err := buildAsset(api.BuildOptions{
			EntryPoints:       []string{inputPath},
			Bundle:            true,
			MinifyWhitespace:  minify,
			MinifyIdentifiers: minify,
			MinifySyntax:      minify,
			Target:            api.ES2022,
			Engines:           browserTargets,
			Format:            api.FormatIIFE,
			Outfile:           outputPath,
			Write:             true,
			LogLevel:          api.LogLevelInfo,
		})
		if err != nil {
			return fmt.Errorf("failed to build %s: %w", file, err)
		}
	}

	return nil
}

func buildAsset(options api.BuildOptions) error {
	result := api.Build(options)
	if len(result.Errors) > 0 {
		for _, err := range result.Errors {
			log.Printf("Build error: %s", err.Text)
		}
		return fmt.Errorf("build failed with %d errors", len(result.Errors))
	}

	return nil
}
