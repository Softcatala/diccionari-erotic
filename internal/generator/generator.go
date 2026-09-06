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
	"sync"
	"sync/atomic"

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

var brotliWriterPool sync.Pool

// Options controls how the static site is generated.
type Options struct {
	Precompress bool
	Minify      bool
}

// currentOptions holds the options for the in-progress generation run.
var currentOptions Options

// GenerateStaticSite generates all static HTML files for the dictionary website.
func GenerateStaticSite() error {
	return GenerateStaticSiteWithOptions(Options{
		Precompress: true,
		Minify:      true,
	})
}

// GenerateStaticSiteWithOptions generates all static HTML files for the
// dictionary website using the provided options.
func GenerateStaticSiteWithOptions(options Options) error {
	currentOptions = options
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
	err = generateHomePage()
	if err != nil {
		return fmt.Errorf("failed to generate home page: %w", err)
	}

	log.Printf("Generating %d entry pages...\n", len(core.AllEntries))
	err = generateEntryPages()
	if err != nil {
		return fmt.Errorf("failed to generate entry pages: %w", err)
	}

	log.Printf("Generating %d letter pages...\n", len(core.DictionaryLetters))
	err = generateLetterPages()
	if err != nil {
		return fmt.Errorf("failed to generate letter pages: %w", err)
	}

	log.Println("Generating thematic index page...")
	err = generateTematicPage()
	if err != nil {
		return fmt.Errorf("failed to generate thematic page: %w", err)
	}

	log.Println("Generating static pages...")
	err = generateStaticPages()
	if err != nil {
		return fmt.Errorf("failed to generate static pages: %w", err)
	}

	log.Println("Generating 404 page...")
	err = generate404Page()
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
		log.Println("Skipping precompression.")
	}

	log.Println("Static site generation completed successfully.")
	log.Printf("Output directory: %s\n", outputDir)
	return nil
}

// generateHomePage generates the homepage (index.html).
func generateHomePage() error {
	pageData := core.CreateHomePageData()
	return writeHTMLFile("index.html", pageData)
}

// generateEntryPages generates all individual entry pages.
func generateEntryPages() error {
	for _, entry := range core.AllEntries {
		entryHTML := core.RenderEntry(entry)
		prevSlug, prevTitle, nextSlug, nextTitle := core.GetAdjacentEntries(entry.Slug)
		pageData := core.CreateEntryPageData(entry.Slug, entryHTML, prevSlug, prevTitle, nextSlug, nextTitle)
		outputPath := filepath.Join("lema", entry.Slug+".html")

		err := writeHTMLFile(outputPath, pageData)
		if err != nil {
			return fmt.Errorf("failed to generate entry %s: %w", entry.Slug, err)
		}
	}
	return nil
}

// generateLetterPages generates all letter browsing pages.
func generateLetterPages() error {
	for _, letter := range core.DictionaryLetters {
		entries := core.GetEntriesByFirstLetter(letter)
		if len(entries) == 0 {
			continue
		}

		prevLetter, nextLetter := core.GetNavigationLetters(letter)
		pageData := core.CreateLetterPageData(letter, entries, prevLetter, nextLetter)

		outputPath := filepath.Join("lletra", letter+".html")
		err := writeHTMLFile(outputPath, pageData)
		if err != nil {
			return fmt.Errorf("failed to generate letter page %s: %w", letter, err)
		}
	}
	return nil
}

// generateTematicPage generates the thematic index page.
func generateTematicPage() error {
	pageData := core.CreateTematicPageData()
	return writeHTMLFile("tematic.html", pageData)
}

// generateStaticPages generates static pages as flat files.
func generateStaticPages() error {
	for _, page := range core.StaticPages {
		pageData := core.CreateStaticPageData(page.Path, page.Title)

		outputPath := page.Path + ".html"
		err := writeHTMLFile(outputPath, pageData)
		if err != nil {
			return fmt.Errorf("failed to generate page %s: %w", page.Path, err)
		}
	}

	return nil
}

// generate404Page generates the 404 error page.
func generate404Page() error {
	pageData := core.Create404PageData()
	return writeHTMLFile("404.html", pageData)
}

// writeHTMLFile writes a rendered HTML page to the output directory.
func writeHTMLFile(relativePath string, data core.PageData) error {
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
	if currentOptions.Minify {
		m := minify.New()
		htmlMinifier := &html.Minifier{
			KeepDocumentTags: true,
			KeepEndTags:      true,
		}
		m.AddFunc("application/javascript", js.Minify)
		m.AddFunc("text/javascript", js.Minify)
		m.AddFunc("text/html", htmlMinifier.Minify)
		minifiedBytes, minifyErr := m.Bytes("text/html", output)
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

	total := len(filesToCompress)
	g := new(errgroup.Group)
	g.SetLimit(runtime.NumCPU())
	var processed atomic.Int64

	for _, path := range filesToCompress {
		g.Go(func() error {
			err := compressFile(path)
			if err != nil {
				return err
			}

			n := int(processed.Add(1))
			if n%100 == 0 || n == total {
				log.Printf("  Compressed %d/%d files\n", n, total)
			}

			return nil
		})
	}

	return g.Wait()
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
func compressFileGzip(filePath string, content []byte) (err error) {
	gzPath := filePath + ".gz"
	file, err := os.Create(gzPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}

	defer func() {
		cerr := file.Close()
		if cerr != nil && err == nil {
			err = fmt.Errorf("failed to close file: %w", cerr)
		}
	}()

	gzWriter, err := gzip.NewWriterLevel(file, gzip.BestCompression)
	if err != nil {
		return fmt.Errorf("failed to create writer: %w", err)
	}
	defer func() {
		cerr := gzWriter.Close()
		if cerr != nil && err == nil {
			err = fmt.Errorf("failed to close gzip writer: %w", cerr)
		}
	}()

	_, err = gzWriter.Write(content)
	if err != nil {
		return fmt.Errorf("failed to write content: %w", err)
	}

	return nil
}

// compressFileBrotli creates a pre-compressed .br version of the given file.
func compressFileBrotli(filePath string, content []byte) (err error) {
	brPath := filePath + ".br"
	file, err := os.Create(brPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}

	defer func() {
		cerr := file.Close()
		if cerr != nil && err == nil {
			err = fmt.Errorf("failed to close file: %w", cerr)
		}
	}()

	brWriter, err := acquireBrotliWriter(file)
	if err != nil {
		return fmt.Errorf("failed to create writer: %w", err)
	}

	defer func() {
		cerr := brWriter.Close()
		if cerr != nil && err == nil {
			err = fmt.Errorf("failed to close writer: %w", cerr)
		}
		if err == nil {
			brotliWriterPool.Put(brWriter)
		}
	}()

	_, err = brWriter.Write(content)
	if err != nil {
		return fmt.Errorf("failed to write content: %w", err)
	}

	return nil
}

// acquireBrotliWriter creates a reusable Brotli writer.
// Creating the NewWriter is very memory-expensive on level 11.
func acquireBrotliWriter(dst *os.File) (*brotli.Writer, error) {
	v := brotliWriterPool.Get()
	if v != nil {
		if w, ok := v.(*brotli.Writer); ok {
			w.Reset(dst)
			return w, nil
		}
	}
	return brotli.NewWriter(dst, brotli.BestCompression)
}
