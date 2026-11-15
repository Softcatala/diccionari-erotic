// Package generator provides the static site generation logic.
package generator

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	brotli "github.com/molecule-man/go-brrr"
	"github.com/softcatala/diccionari-erotic/internal/core"
	"github.com/tdewolff/minify/v2"
	"github.com/tdewolff/minify/v2/html"
	"github.com/tdewolff/minify/v2/js"
	"golang.org/x/sync/errgroup"
)

const (
	outputDir = "build"
)

// Options controls how the static site is generated.
type Options struct {
	Precompress bool
	Minify      bool
}

type generator struct {
	minifier *minify.M
}

// buildDate is shared by all generated pages so their asset URLs are invalidated together.
var buildDate = time.Now().UTC().Format("20060102-150405")

// GenerateStaticSite generates all static HTML files for the dictionary website.
func GenerateStaticSite() error {
	return GenerateStaticSiteWithOptions(Options{
		Precompress: true,
		Minify:      true,
	})
}

// GenerateStaticSiteWithOptions generates all static HTML files for the
// dictionary website using the provided options.
// Calls must not overlap because they replace the same output directory.
func GenerateStaticSiteWithOptions(options Options) error {
	siteGenerator := generator{}
	if options.Minify {
		siteGenerator.minifier = minify.New()
		htmlMinifier := &html.Minifier{
			KeepDocumentTags: true,
			KeepEndTags:      true,
		}
		siteGenerator.minifier.AddFunc("application/javascript", js.Minify)
		siteGenerator.minifier.AddFunc("text/javascript", js.Minify)
		siteGenerator.minifier.AddFunc("text/html", htmlMinifier.Minify)
	}

	log.Println("Starting static site generation...")
	if !options.Minify {
		log.Println("HTML minification disabled.")
	}

	err := os.RemoveAll(outputDir)
	if err != nil {
		return fmt.Errorf("failed to remove old output directory: %w", err)
	}

	err = os.MkdirAll(outputDir, 0o755)
	if err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	log.Println("Generating home page...")
	err = siteGenerator.writeHTMLFile("index.html", core.CreateHomePageData())
	if err != nil {
		return fmt.Errorf("failed to generate home page: %w", err)
	}

	log.Printf("Generating %d entry pages...", len(core.AllEntries))
	err = siteGenerator.generateEntryPages()
	if err != nil {
		return fmt.Errorf("failed to generate entry pages: %w", err)
	}

	log.Printf("Generating %d letter pages...", len(core.DictionaryLetters))
	err = siteGenerator.generateLetterPages()
	if err != nil {
		return fmt.Errorf("failed to generate letter pages: %w", err)
	}

	log.Println("Generating thematic index page...")
	err = siteGenerator.writeHTMLFile("tematic.html", core.CreateTematicPageData())
	if err != nil {
		return fmt.Errorf("failed to generate thematic page: %w", err)
	}

	log.Println("Generating static pages...")
	err = siteGenerator.generateStaticPages()
	if err != nil {
		return fmt.Errorf("failed to generate static pages: %w", err)
	}

	log.Println("Generating 404 page...")
	err = siteGenerator.writeHTMLFile("404.html", core.Create404PageData())
	if err != nil {
		return fmt.Errorf("failed to generate 404 page: %w", err)
	}

	log.Println("Copying assets...")
	err = os.CopyFS(outputDir, os.DirFS("public"))
	if err != nil {
		return fmt.Errorf("failed to copy assets: %w", err)
	}
	// public.go is only used for go:embed in the live server.
	_ = os.Remove(filepath.Join(outputDir, "public.go"))

	if options.Precompress {
		log.Println("Compressing files...")
		err = compressFiles()
		if err != nil {
			return fmt.Errorf("failed to compress files: %w", err)
		}
	} else {
		log.Println("Precompression disabled.")
	}

	log.Println("Static site generation completed successfully.")
	log.Printf("Output directory: %s", outputDir)
	return nil
}

// generateEntryPages generates all individual entry pages.
func (g *generator) generateEntryPages() error {
	for _, entry := range core.AllEntries {
		entryHTML := core.RenderEntry(entry)
		prevSlug, prevTitle, nextSlug, nextTitle := core.GetAdjacentEntries(entry.Slug)
		outputPath := filepath.Join("lema", entry.Slug+".html")

		err := g.writeHTMLFile(
			outputPath,
			core.CreateEntryPageData(entry.Slug, entryHTML, prevSlug, prevTitle, nextSlug, nextTitle),
		)
		if err != nil {
			return fmt.Errorf("failed to generate entry %s: %w", entry.Slug, err)
		}
	}

	return nil
}

// generateLetterPages generates all letter browsing pages.
func (g *generator) generateLetterPages() error {
	for _, letter := range core.DictionaryLetters {
		entries := core.GetEntriesByFirstLetter(letter)
		if len(entries) == 0 {
			continue
		}

		prevLetter, nextLetter := core.GetNavigationLetters(letter)

		outputPath := filepath.Join("lletra", letter+".html")
		err := g.writeHTMLFile(outputPath, core.CreateLetterPageData(letter, entries, prevLetter, nextLetter))
		if err != nil {
			return fmt.Errorf("failed to generate letter page %s: %w", letter, err)
		}
	}

	return nil
}

// generateStaticPages generates static pages as flat files.
func (g *generator) generateStaticPages() error {
	for _, page := range core.StaticPages {
		outputPath := page.Path + ".html"
		err := g.writeHTMLFile(outputPath, core.CreateStaticPageData(page.Path, page.Title))
		if err != nil {
			return fmt.Errorf("failed to generate page %s: %w", page.Path, err)
		}
	}

	return nil
}

// writeHTMLFile writes a rendered HTML page to the output directory.
func (g *generator) writeHTMLFile(relativePath string, data core.PageData) error {
	data.AssetVersion = buildDate
	fullPath := filepath.Join(outputDir, relativePath)
	err := os.MkdirAll(filepath.Dir(fullPath), 0o755)
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	err = core.MainTemplate.Execute(&buf, data)
	if err != nil {
		return err
	}

	output := buf.Bytes()
	if g.minifier != nil {
		minifiedBytes, minifyErr := g.minifier.Bytes("text/html", output)
		if minifyErr != nil {
			log.Printf("warning: could not minify %s: %v. Original content will be used.", relativePath, minifyErr)
		} else {
			output = minifiedBytes
		}
	}

	err = os.WriteFile(fullPath, output, 0o644)
	if err != nil {
		return err
	}

	return nil
}

// compressFiles compresses files using GZIP and Brotli in parallel.
func compressFiles() error {
	filesToCompress, err := getFilesToCompress()
	if err != nil {
		return err
	}

	var compressionGroup errgroup.Group
	compressionGroup.SetLimit(runtime.GOMAXPROCS(0))

	// Each task owns one input file and both of its compressed outputs.
	for _, path := range filesToCompress {
		compressionGroup.Go(func() error {
			return compressFile(path)
		})
	}

	err = compressionGroup.Wait()
	if err != nil {
		return err
	}

	log.Printf("  Compressed %d files", len(filesToCompress))
	return nil
}

// getFilesToCompress returns a list of files that should be compressed.
func getFilesToCompress() ([]string, error) {
	var files []string
	err := filepath.WalkDir(outputDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() && shouldCompress(path) {
			files = append(files, path)
		}

		return nil
	})

	return files, err
}

// compressFile reads a file and creates its .gz and .br versions.
func compressFile(path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read %s: %w", path, err)
	}

	err = compressFileGzip(path, content)
	if err != nil {
		return fmt.Errorf("failed to gzip %s: %w", path, err)
	}

	err = compressFileBrotli(path, content)
	if err != nil {
		return fmt.Errorf("failed to brotli %s: %w", path, err)
	}

	return nil
}

// shouldCompress returns true if the file should be compressed based on its extension.
func shouldCompress(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".css", ".js", ".svg", ".html":
		return true
	default:
		return false
	}
}

// compressFileGzip creates a pre-compressed .gz version of the given file.
func compressFileGzip(filePath string, content []byte) error {
	var buf bytes.Buffer
	gzWriter, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return fmt.Errorf("failed to create writer: %w", err)
	}

	_, err = gzWriter.Write(content)
	if err != nil {
		return fmt.Errorf("failed to write content: %w", err)
	}

	err = gzWriter.Close()
	if err != nil {
		return fmt.Errorf("failed to close gzip writer: %w", err)
	}

	return os.WriteFile(filePath+".gz", buf.Bytes(), 0o644)
}

// compressFileBrotli creates a pre-compressed .br version of the given file.
func compressFileBrotli(filePath string, content []byte) error {
	compressed, err := brotli.Compress(content, brotli.BestCompression)
	if err != nil {
		return err
	}

	return os.WriteFile(filePath+".br", compressed, 0o644)
}
