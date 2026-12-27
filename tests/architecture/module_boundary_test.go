package architecture_test

import (
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

// Inspect all build targets, including tests, without resolving imports through go.work.
func TestLibraryModuleBoundary(t *testing.T) {
	root := repoRoot(t)
	files, err := repositoryFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	nested := make(map[string]bool)
	for _, file := range files {
		if strings.HasSuffix(file, "/go.mod") {
			nested[path.Dir(file)] = true
		}
	}
	for _, dir := range []string{"cmd/gallery", "internal/gallery", "internal/galleryfont", "tests"} {
		if !nested[dir] {
			t.Errorf("%s must stay outside the library module", dir)
		}
	}
	insideNested := func(name string) bool {
		for dir := range nested {
			if name == dir || strings.HasPrefix(name, dir+"/") {
				return true
			}
		}
		return false
	}
	for _, file := range files {
		if !strings.HasSuffix(file, ".go") || insideNested(file) {
			continue
		}
		src, err := parser.ParseFile(token.NewFileSet(), filepath.Join(root, file), nil, parser.ImportsOnly)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range fileImports(src) {
			if rel, ok := strings.CutPrefix(name, modulePath+"/"); ok && insideNested(rel) {
				t.Errorf("%s imports checkout-only package %s", file, name)
			}
		}
	}
}
