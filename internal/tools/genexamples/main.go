// Command genexamples extracts //mila:example annotated Go functions under
// examples/ and generates static compiled lookup tables for internal/gallery.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/mira-lake/mila-ui/internal/tools/genexamples/extract"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("genexamples", flag.ContinueOnError)
	fs.SetOutput(stderr)

	examplesDir := fs.String("examples-dir", "examples", "root directory containing canonical Go example packages")
	outPath := fs.String("out", "internal/gallery/examples_gen.go", "output Go file path")
	catalogDir := fs.String("catalog-dir", "internal/gallery", "gallery directory used to validate form codes (empty disables validation)")
	pkgName := fs.String("pkg", "gallery", "Go package name for generated files")
	maxLines := fs.Int("max-lines", 900, "maximum lines per generated file before sharding (0 disables sharding)")
	checkOnly := fs.Bool("check", false, "verify generated files match disk without writing")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(stderr, "genexamples: unexpected positional arguments: %v\n", fs.Args())
		return 2
	}
	if *maxLines < 0 {
		fmt.Fprintf(stderr, "genexamples: invalid --max-lines %d: must be >= 0\n", *maxLines)
		return 2
	}

	examples, err := extract.DiscoverExamples(*examplesDir)
	if err != nil {
		fmt.Fprintf(stderr, "genexamples: %v\n", err)
		return 1
	}
	if *catalogDir != "" {
		valid, err := extract.LoadCatalogCodes(*catalogDir)
		if err != nil {
			fmt.Fprintf(stderr, "genexamples: %v\n", err)
			return 1
		}
		reading, err := extract.LoadReadingCodes(*catalogDir)
		if err != nil {
			fmt.Fprintf(stderr, "genexamples: %v\n", err)
			return 1
		}
		if err := extract.ValidateCodes(examples, valid, reading); err != nil {
			fmt.Fprintf(stderr, "genexamples: %v\n", err)
			return 1
		}
	}
	if err := extract.SyncDir(*outPath, *pkgName, examples, *maxLines, *checkOnly); err != nil {
		fmt.Fprintf(stderr, "genexamples: %v\n", err)
		return 1
	}
	if !*checkOnly {
		fmt.Fprintf(stdout, "generated %d gallery example(s) -> %s\n", len(examples), *outPath)
	}
	return 0
}
