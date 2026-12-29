// Command mila-ui-mcp serves source-backed Mila UI documentation over MCP stdio.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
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
	rootPath, version, err := findRoot(explicitRoot, cwd, executable)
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
	return serve(os.Stdin, os.Stdout, source, version)
}

// Keep reads confined to the root and allow streaming validation.
type rootSource struct {
	fs.StatFS
}

func openRootSource(root *os.Root) fs.FS {
	return rootSource{root.FS().(fs.StatFS)}
}

func findRoot(explicit, cwd, executable string) (string, string, error) {
	if explicit != "" {
		root, err := filepath.Abs(explicit)
		if err != nil {
			return "", "", err
		}
		if !isModuleRoot(root) {
			return "", "", fmt.Errorf("%q is not a %s module root", root, modulePath)
		}
		return root, "dev", nil
	}
	if root := checkoutRoot(cwd); root != "" {
		return root, "dev", nil
	}
	// A project pin takes precedence over the checkout that houses a binary.
	if dir, version, err := projectModule(cwd); err != nil || dir != "" {
		return dir, version, err
	}
	if executable != "" {
		if resolved, err := filepath.EvalSymlinks(executable); err == nil {
			executable = resolved
		}
		if root := checkoutRoot(filepath.Dir(executable)); root != "" {
			return root, "dev", nil
		}
	}
	return "", "", fmt.Errorf("run from a Go project with %s downloaded or pass --root pointing to a Mila UI checkout", modulePath)
}

func checkoutRoot(dir string) string {
	for dir != "" {
		if isModuleRoot(dir) {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return ""
}

func projectModule(cwd string) (string, string, error) {
	// Vendor omits guides and Gallery assets. Ask Go for the full module.
	// With lookups disabled, -u suppresses go.work.sum writes even in a
	// workspace, where -mod=readonly alone still allows them.
	cmd := exec.Command("go", "list", "-m", "-mod=readonly", "-u", "-json", modulePath)
	cmd.Dir = cwd
	cmd.Env = append(cmd.Environ(), "GOTOOLCHAIN=local", "GOPROXY=off", "GONOPROXY=none", "GOSUMDB=off")
	out, err := cmd.Output()
	if err != nil {
		// A missing project or dependency allows a checkout fallback.
		// A broken project graph must not silently select another version.
		if exit, ok := err.(*exec.ExitError); ok {
			msg := strings.TrimSpace(string(exit.Stderr))
			if !strings.Contains(msg, "go.mod file not found") && !strings.Contains(msg, "not a known dependency") {
				return "", "", fmt.Errorf("go list: %s; use --root to select a checkout", msg)
			}
		}
		return "", "", nil
	}
	var mod struct {
		Dir, Version string
		Replace      *struct{ Version string }
	}
	if err := json.Unmarshal(out, &mod); err != nil {
		return "", "", fmt.Errorf("go list: %w", err)
	}
	if mod.Dir == "" {
		return "", "", fmt.Errorf("run go mod download %s or pass --root pointing to a Mila UI checkout", modulePath)
	}
	if mod.Replace != nil {
		mod.Version = mod.Replace.Version
	}
	if mod.Version == "" {
		mod.Version = "dev"
	}
	return mod.Dir, mod.Version, nil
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
