// Command lint-vegeu-self reports "Vegeu ..." references that resolve to the
// dictionary entry containing the reference.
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

	refs := core.SelfVegeuRefs()
	fmt.Print(core.FormatSelfVegeuReport(refs))
	if len(refs) > 0 {
		os.Exit(1)
	}
}
