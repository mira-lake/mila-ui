// Command mila-ui-mcp serves source-backed Mila UI documentation over MCP stdio.
package main

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const modulePath = "github.com/mira-lake/mila-ui"

func main() {
	rootFlag := flag.String("root", "", "path to a Mila UI checkout")
	generate := flag.Bool("generate-skill-index", false, "print the generated Skill catalog index")
	exportWebCatalog := flag.Bool("export-web-catalog", false, "print the live component catalog as JSON for web publishing")
	flag.Parse()
	if flag.NArg() != 0 || (*generate && *exportWebCatalog) {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*rootFlag, *generate, *exportWebCatalog); err != nil {
		fmt.Fprintln(os.Stderr, "mila-ui-mcp:", err)
		os.Exit(1)
	}
}

func run(explicitRoot string, generateSkillIndex, exportWebCatalog bool) error {
	cwd, _ := os.Getwd()
	executable, _ := os.Executable()
	rootPath, err := findRoot(explicitRoot, cwd, executable)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(rootPath)
	if err != nil {
		return err
	}
	defer root.Close()
	source := openRootSource(root)
	if generateSkillIndex {
		return writeSkillIndex(os.Stdout, source)
	}
	if exportWebCatalog {
		return writeWebCatalog(os.Stdout, source)
	}
	return serve(os.Stdin, os.Stdout, source)
}

// Keep reads confined to the root and allow streaming validation.
type rootSource struct {
	fs.StatFS
}

func openRootSource(root *os.Root) fs.FS {
	return rootSource{root.FS().(fs.StatFS)}
}

func findRoot(explicit, cwd, executable string) (string, error) {
	if explicit != "" {
		root, err := filepath.Abs(explicit)
		if err != nil {
			return "", err
		}
		if !isModuleRoot(root) {
			return "", fmt.Errorf("%q is not a %s module root", root, modulePath)
		}
		return root, nil
	}
	if resolved, err := filepath.EvalSymlinks(executable); err == nil {
		executable = resolved
	}
	starts := []string{cwd}
	if executable != "" {
		starts = append(starts, filepath.Dir(executable))
	}
	for _, dir := range starts {
		for dir != "" {
			if isModuleRoot(dir) {
				return dir, nil
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	return "", fmt.Errorf("cannot find the %s module root from cwd or executable; pass --root", modulePath)
}

func isModuleRoot(dir string) bool {
	data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return false
	}
	for line := range strings.Lines(string(data)) {
		directive, _, _ := strings.Cut(line, "//")
		fields := strings.Fields(directive)
		if len(fields) == 2 && fields[0] == "module" {
			return strings.Trim(fields[1], "\"") == modulePath
		}
	}
	return false
}

func isProductionGo(entry fs.DirEntry) bool {
	name := entry.Name()
	return !entry.IsDir() && !strings.HasPrefix(name, ".") && !strings.HasPrefix(name, "_") &&
		strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go")
}
