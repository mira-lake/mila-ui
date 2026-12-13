// Command codemod runs zero-dependency Go AST + go/types migration passes across
// Mila UI packages and tests.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"strings"
)

type passRunner func(f *loadedFile, schema *DispositionSchema, report *MigrationReport) ([]TextEdit, error)

var passRegistry = map[string]passRunner{
	"reduce-motion": runPassReduceMotion,
	"disabled":      runPassDisabled,
	"prop":          runPassProp,
	"drop-func":     runPassDropFunc,
}

func parsePassList(raw string) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, fmt.Errorf("-pass is required (comma-separated: reduce-motion, disabled, prop, drop-func)")
	}
	var passes []string
	seen := make(map[string]bool)
	for _, part := range strings.Split(raw, ",") {
		name := strings.TrimSpace(part)
		if name == "" {
			continue
		}
		if _, ok := passRegistry[name]; !ok {
			return nil, fmt.Errorf("unknown pass %q (valid: reduce-motion, disabled, prop, drop-func)", name)
		}
		if !seen[name] {
			seen[name] = true
			passes = append(passes, name)
		}
	}
	if len(passes) == 0 {
		return nil, fmt.Errorf("-pass must specify at least one valid pass")
	}
	return passes, nil
}

func parsePackageList(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		p := strings.TrimSpace(part)
		if p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return []string{"./..."}
	}
	return out
}

func runCodemod(rootDir string, patterns []string, passes []string, schema *DispositionSchema, write bool) (*MigrationReport, error) {
	report := &MigrationReport{Passes: passes}
	modifiedPaths := make(map[string]bool)

	for _, passName := range passes {
		files, err := loadTargetFiles(rootDir, patterns)
		if err != nil {
			return nil, err
		}
		if len(files) > report.FilesScanned {
			report.FilesScanned = len(files)
		}
		runner := passRegistry[passName]
		for _, f := range files {
			edits, err := runner(f, schema, report)
			if err != nil {
				return nil, fmt.Errorf("%s (%s): %w", f.RelPath, passName, err)
			}
			if len(edits) == 0 {
				continue
			}
			updated, err := applyEdits(f.Src, edits)
			if err != nil {
				return nil, fmt.Errorf("apply %s edits to %s: %w", passName, f.RelPath, err)
			}
			if bytes.Equal(updated, f.Src) {
				continue
			}
			report.EditsApplied += len(edits)
			modifiedPaths[f.RelPath] = true
			if write {
				if err := os.WriteFile(f.Path, updated, 0o644); err != nil {
					return nil, fmt.Errorf("write %s: %w", f.Path, err)
				}
			}
		}
	}
	report.FilesModified = len(modifiedPaths)
	report.SortItems()
	return report, nil
}

func main() {
	passFlag := flag.String("pass", "", "comma-separated passes: reduce-motion,disabled,prop,drop-func")
	pkgsFlag := flag.String("pkgs", "./...", "comma-separated Go package patterns")
	dirFlag := flag.String("dir", ".", "module root directory")
	dispositionFlag := flag.String("disposition", "", "path to field_disposition.json")
	writeFlag := flag.Bool("write", false, "write modified files back to disk")
	reportFlag := flag.String("report", "", "optional path to write migration-report.json")
	flag.Parse()

	passes, err := parsePassList(*passFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	schema, err := LoadDispositionSchema(*dispositionFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	patterns := parsePackageList(*pkgsFlag)

	report, err := runCodemod(*dirFlag, patterns, passes, schema, *writeFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if *reportFlag != "" {
		if err := report.WriteFile(*reportFlag); err != nil {
			fmt.Fprintf(os.Stderr, "write report %s: %v\n", *reportFlag, err)
			os.Exit(1)
		}
	}
	mode := "dry-run"
	if *writeFlag {
		mode = "write"
	}
	fmt.Printf(
		"codemod (%s) passes=%s: scanned=%d modified=%d edits=%d report_items=%d\n",
		mode,
		strings.Join(passes, ","),
		report.FilesScanned,
		report.FilesModified,
		report.EditsApplied,
		len(report.Items),
	)
}
