package mila_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Compile-time cycles are rejected by Go. This also rejects otherwise legal
// dependency reversals that would couple production components to consumers.
func TestProductionDependencyBoundaries(t *testing.T) {
	const module = "github.com/mira-lake/mila-ui"
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != "." && (strings.HasPrefix(d.Name(), ".") || path == "enhancements" || path == "vendor" || path == "out") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		public := !strings.HasPrefix(filepath.ToSlash(path), "internal/") && !strings.HasPrefix(filepath.ToSlash(path), "cmd/")
		for _, im := range f.Imports {
			target, err := strconv.Unquote(im.Path.Value)
			if err != nil {
				return err
			}
			if public && (strings.HasPrefix(target, module+"/internal/") || strings.HasPrefix(target, module+"/cmd/")) {
				t.Errorf("production library %s imports consumer/private %s", path, target)
			}
			if filepath.Dir(path) == "." && strings.HasPrefix(target, module+"/") {
				t.Errorf("foundation root %s imports a higher project package %s", path, target)
			}
			if strings.HasPrefix(target, module+"/internal/testutil") {
				t.Errorf("production %s imports test helper %s", path, target)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
