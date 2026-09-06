// Command lint-vegeu reports "Vegeu …" cross-references that do not resolve
// to a dictionary entry or numbered subentry.
//
//	go run ./cmd/lint-vegeu
package main

import (
	"fmt"
	"os"

	"github.com/softcatala/diccionari-erotic/internal/core"
)

func main() {
	if err := core.Init(); err != nil {
		fmt.Fprintf(os.Stderr, "failed to load data: %v\n", err)
		os.Exit(2)
	}

	refs := core.UnresolvedVegeuRefs()
	fmt.Print(core.FormatUnresolvedVegeuReport(refs))
	if len(refs) > 0 {
		os.Exit(1)
	}
}
