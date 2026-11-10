package mila_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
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
			// The embedded icon vocabularies (icons and icons/brands) are leaf resources, not domains.
			if filepath.Dir(path) == "." && strings.HasPrefix(target, module+"/") && target != module+"/icons" && target != module+"/icons/brands" {
				t.Errorf("foundation root %s imports a higher project package %s", path, target)
			}
			if (filepath.ToSlash(filepath.Dir(path)) == "icons" || filepath.ToSlash(filepath.Dir(path)) == "icons/brands") && (target == module || strings.HasPrefix(target, module+"/")) {
				t.Errorf("icon resource %s imports a higher project package %s", path, target)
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

func TestRepositoryLayoutAndMarkdownLinks(t *testing.T) {
	allowedDocsDirs := map[string]bool{
		"docs":              true,
		"docs/architecture": true,
		"docs/contributing": true,
	}
	linkPattern := regexp.MustCompile(`\[[^\]]+\]\(([^)#]+)(?:#[^)]*)?\)`)
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		slash := filepath.ToSlash(path)
		if d.IsDir() {
			if path != "." && (strings.HasPrefix(d.Name(), ".") || path == "vendor" || path == "out") {
				return filepath.SkipDir
			}
			if strings.HasPrefix(slash, "docs/") && !allowedDocsDirs[slash] {
				t.Errorf("unexpected docs subdirectory %s; component usage docs must live flat under docs/<name>.md", slash)
			}
			return nil
		}
		if !strings.HasSuffix(path, ".md") {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, m := range linkPattern.FindAllStringSubmatch(string(raw), -1) {
			target := strings.TrimSpace(m[1])
			if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") || strings.HasPrefix(target, "mailto:") {
				continue
			}
			resolved := filepath.Join(filepath.Dir(path), filepath.FromSlash(target))
			if _, statErr := os.Stat(resolved); statErr != nil {
				t.Errorf("%s: broken relative link %q", slash, target)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
