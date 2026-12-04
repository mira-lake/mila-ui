package architecture_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func isStdlibImport(impPath string) bool {
	first, _, _ := strings.Cut(impPath, "/")
	return first != "" && !strings.Contains(first, ".")
}

// TestShowcaseBlackBoxImports verifies that standalone showcase packages under
// internal/showcase/ consume only Go standard library packages, MyGo, and
// public github.com/mira-lake/mila-ui/ui/* APIs. Production files may not
// import any internal/* package (including sibling showcase packages) or
// unapproved third-party dependencies; external *_test.go files may additionally
// import only the showcase package under test.
func TestShowcaseBlackBoxImports(t *testing.T) {
	root := repoRoot(t)
	showcaseRoot := filepath.Join(root, "internal", "showcase")
	if _, err := os.Stat(showcaseRoot); os.IsNotExist(err) {
		return
	}

	fset := token.NewFileSet()
	err := filepath.WalkDir(showcaseRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".go") {
			return nil
		}
		file, parseErr := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if parseErr != nil {
			t.Errorf("parse %s: %v", path, parseErr)
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		pkgRelDir := filepath.ToSlash(filepath.Dir(rel))
		selfPkg := modulePath + "/" + pkgRelDir
		isTestFile := strings.HasSuffix(d.Name(), "_test.go")

		for _, imp := range file.Imports {
			impPath, unquoteErr := strconv.Unquote(imp.Path.Value)
			if unquoteErr != nil {
				t.Errorf("%s: invalid import literal %s: %v", rel, imp.Path.Value, unquoteErr)
				continue
			}
			switch {
			case isStdlibImport(impPath):
			case impPath == "github.com/egoist/mygo" || strings.HasPrefix(impPath, "github.com/egoist/mygo/"):
			case strings.HasPrefix(impPath, modulePath+"/ui/"):
			case isTestFile && impPath == selfPkg:
			default:
				t.Errorf("%s: black-box showcase must not import %s (only stdlib, MyGo, and public ui/* APIs are allowed)", rel, impPath)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", showcaseRoot, err)
	}
}
