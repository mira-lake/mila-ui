package architecture_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

type goListPkg struct {
	ImportPath string
	Dir        string
	Export     string
	GoFiles    []string
}

type packageIndex struct {
	packages []goListPkg
	exports  map[string]string
}

func listGoPackages(t *testing.T, _ string) ([]goListPkg, map[string]string) {
	t.Helper()
	index, err := loadPackages()
	if err != nil {
		t.Fatal(err)
	}
	return index.packages, index.exports
}

var loadPackages = sync.OnceValues(func() (packageIndex, error) {
	root := "../.."
	cmd := exec.Command("go", "list", "-deps", "-export", "-json", "./ui/...", "./internal/uishared/...")
	cmd.Dir = root
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return packageIndex{}, fmt.Errorf("list production packages: %w: %s", err, stderr.String())
	}

	exports := make(map[string]string)
	var packages []goListPkg
	dec := json.NewDecoder(bytes.NewReader(out))
	for dec.More() {
		var p goListPkg
		if err := dec.Decode(&p); err != nil {
			return packageIndex{}, err
		}
		if p.Export != "" {
			exports[p.ImportPath] = p.Export
		}
		packages = append(packages, p)
	}
	return packageIndex{packages, exports}, nil
})

func newExportImporter(fset *token.FileSet, exports map[string]string) types.Importer {
	return importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) {
		exp, ok := exports[path]
		if !ok || exp == "" {
			return nil, fmt.Errorf("no export data for %q", path)
		}
		return os.Open(exp)
	})
}

type productionFile struct {
	file *ast.File
	info *types.Info
}

func newTypeInfo() *types.Info {
	return &types.Info{
		Types:      make(map[ast.Expr]types.TypeAndValue),
		Defs:       make(map[*ast.Ident]types.Object),
		Uses:       make(map[*ast.Ident]types.Object),
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
	}
}

var loadProduction = sync.OnceValues(func() (map[string]productionFile, error) {
	index, err := loadPackages()
	if err != nil {
		return nil, err
	}
	result := map[string]productionFile{}
	fset := token.NewFileSet()
	conf := types.Config{Importer: newExportImporter(fset, index.exports)}
	for _, pkg := range index.packages {
		rel := strings.TrimPrefix(pkg.ImportPath, modulePath+"/")
		if !strings.HasPrefix(rel, "ui/") && !strings.HasPrefix(rel, "internal/uishared/") {
			continue
		}
		info := newTypeInfo()
		var files []*ast.File
		for _, name := range pkg.GoFiles {
			f, err := parser.ParseFile(fset, filepath.Join(pkg.Dir, name), nil, 0)
			if err != nil {
				return nil, err
			}
			files = append(files, f)
			result[rel+"/"+name] = productionFile{f, info}
		}
		if _, err := conf.Check(pkg.ImportPath, fset, files, info); err != nil {
			return nil, err
		}
	}
	// Parse inactive files separately so mutually exclusive declarations never share a type check.
	for _, tree := range []string{"ui", "internal/uishared"} {
		err := fs.WalkDir(os.DirFS("../.."), tree, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			if _, ok := result[path]; !ok {
				f, err := parser.ParseFile(fset, filepath.Join("../..", path), nil, 0)
				if err != nil {
					return err
				}
				result[path] = productionFile{file: f}
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return result, nil
})

func productionFiles(t *testing.T) map[string]productionFile {
	t.Helper()
	files, err := loadProduction()
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// declarationNodes identifies individual declarations within grouped const and var blocks.
func declarationNodes(file *ast.File, visit func(string, ast.Decl)) {
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			name := d.Name.Name
			if d.Recv != nil {
				r := types.ExprString(d.Recv.List[0].Type)
				name = "(" + r + ")." + name
			}
			visit(name, d)
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				var name string
				switch s := spec.(type) {
				case *ast.TypeSpec:
					name = s.Name.Name
				case *ast.ValueSpec:
					if len(s.Names) > 1 && len(s.Names) == len(s.Values) {
						for i, id := range s.Names {
							value := *s
							value.Names = []*ast.Ident{id}
							value.Values = []ast.Expr{s.Values[i]}
							group := *d
							group.Specs = []ast.Spec{&value}
							visit(id.Name, &group)
						}
						continue
					}
					names := make([]string, len(s.Names))
					for i, id := range s.Names {
						names[i] = id.Name
					}
					name = strings.Join(names, ",")
				default:
					continue
				}
				group := *d
				group.Specs = []ast.Spec{spec}
				visit(name, &group)
			}
		}
	}
}

func symbolDifferences[T comparable](actual, allowed map[string]T) []string {
	var errors []string
	for k, v := range actual {
		if v != allowed[k] {
			errors = append(errors, fmt.Sprintf("%s: got %+v, want %+v", k, v, allowed[k]))
		}
	}
	for k, v := range allowed {
		if _, ok := actual[k]; !ok {
			errors = append(errors, fmt.Sprintf("%s: missing %+v", k, v))
		}
	}
	return errors
}
func testSymbolDifferences[T comparable](t *testing.T, one, two T) {
	t.Helper()
	allowed := map[string]T{"file symbol": one}
	for _, actual := range []map[string]T{{"file symbol": two}, {"file symbol": one, "file other": one}, {}} {
		if len(symbolDifferences(actual, allowed)) != 1 {
			t.Fatalf("unexpected comparison of %v and %v", actual, allowed)
		}
	}
}
func TestSharedSymbolBudgets(t *testing.T) {
	testSymbolDifferences(t, tokenDebt{colorLit: 1}, tokenDebt{colorLit: 2})
	testSymbolDifferences(t, customPatternBudget{rawMillis: 1}, customPatternBudget{rawMillis: 2})
}
