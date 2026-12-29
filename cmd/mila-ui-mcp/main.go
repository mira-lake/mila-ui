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
	"regexp"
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

// GOFLAGS allows quotes around a whole flag, including a path with spaces.
var goFlagWords = regexp.MustCompile(`'[^']*'|"[^"]*"|\S+`)

func projectModfile(cwd string) string {
	flags := os.Getenv("GOFLAGS")
	if flags == "" {
		// go env -w settings apply even when the environment variable is empty.
		cmd := exec.Command("go", "env", "GOFLAGS")
		cmd.Dir = cwd
		cmd.Env = append(cmd.Environ(), "GOTOOLCHAIN=local")
		out, _ := cmd.Output()
		flags = string(out)
	}
	var file string
	for _, word := range goFlagWords.FindAllString(flags, -1) {
		name, value, ok := strings.Cut(strings.Trim(word, "'\""), "=")
		if ok && (name == "-modfile" || name == "--modfile") {
			file = value
		}
	}
	return file
}

func projectModule(cwd string) (string, string, error) {
	// Vendor omits guides and Gallery assets. Ask Go for the full module.
	// With lookups disabled, -u suppresses go.work.sum writes even in a
	// workspace, where -mod=readonly alone still allows them.
	args := []string{"list", "-m", "-mod=readonly", "-u", "-e", "-json"}
	if file := projectModfile(cwd); file != "" {
		args = append(args, "-modfile="+file)
	}
	cmd := exec.Command("go", append(args, modulePath)...)
	cmd.Dir = cwd
	// A blank word also masks GOFLAGS persisted by go env -w.
	cmd.Env = append(cmd.Environ(), "GOFLAGS= ", "GOTOOLCHAIN=local", "GOPROXY=off", "GONOPROXY=none", "GOSUMDB=off")
	out, err := cmd.Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			msg := strings.TrimSpace(string(exit.Stderr))
			if !strings.Contains(msg, "go.mod file not found") {
				return "", "", fmt.Errorf("go list: %s; use --root to select a checkout", msg)
			}
		}
		return "", "", nil
	}
	// With -e an unrelated, incomplete graph can yield no record. A
	// declared but uncached dependency still has a selected version.
	if len(out) == 0 {
		return "", "", nil
	}
	var mod struct {
		Dir, Version string
		Replace      *struct{ Version string }
		Error        *struct{ Err string }
	}
	if err := json.Unmarshal(out, &mod); err != nil {
		return "", "", fmt.Errorf("go list: %w", err)
	}
	if mod.Error != nil && mod.Version == "" && mod.Replace == nil {
		return "", "", nil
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
