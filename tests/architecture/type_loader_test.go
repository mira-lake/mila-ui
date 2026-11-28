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
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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
		rel, local := strings.CutPrefix(pkg.ImportPath, modulePath+"/")
		if !local {
			continue
		}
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
	slices.Sort(errors)
	return errors
}

func TestSharedSymbolBudgets(t *testing.T) {
	const path = "internal/uishared/fixture/sample.go"
	const src = `package sample
 import("time";"github.com/egoist/mygo/ui")
 const (short=time.Millisecond; long=time.Millisecond)
 var alpha=float32(.5)
 var color ui.Color
 var fade=color.Alpha
 type T struct{}
 func (*T) M(){fade(alpha)}
 func init(){_=ui.Color{A:1};_=time.Millisecond}
 func init(){_=ui.Color{A:2};_=time.Millisecond}
 `
	file, info := runtimeFixture(t, "sample", src)
	files := map[string]productionFile{path: {file, info}}
	tokens := map[string]tokenDebt{path + " (*T).M": {staticAlpha: 1}, path + " init": {colorLit: 2}}
	patterns := map[string]customPatternBudget{path + " short": {rawMillis: 1}, path + " long": {rawMillis: 1}, path + " init": {rawMillis: 2}}
	checkSymbolFixtures(t, tokens, path+" init", tokenDebt{colorLit: 1}, func(b map[string]tokenDebt) []string { return sharedTokenProblems(files, b) })
	checkSymbolFixtures(t, patterns, path+" init", customPatternBudget{rawMillis: 1}, func(b map[string]customPatternBudget) []string { return sharedCustomPatternProblems(files, b) })
	// A nonconstant assignment elsewhere in the file disqualifies the alpha variable.
	file, info = runtimeFixture(t, "sample", src+"func update(x float32){alpha=x}")
	files[path] = productionFile{file, info}
	delete(tokens, path+" (*T).M")
	if problems := sharedTokenProblems(files, tokens); len(problems) != 0 {
		t.Fatal(problems)
	}
}

func checkSymbolFixtures[T comparable](t *testing.T, allowed map[string]T, key string, one T, check func(map[string]T) []string) {
	t.Helper()
	if problems := check(allowed); len(problems) != 0 {
		t.Fatal(problems)
	}
	for _, change := range []func(map[string]T){
		func(b map[string]T) { b[key] = one },
		func(b map[string]T) { delete(b, key) },
		func(b map[string]T) { b["missing"] = one },
	} {
		budget := maps.Clone(allowed)
		change(budget)
		if problems := check(budget); len(problems) != 1 {
			t.Fatalf("unexpected budget diagnostics: %v", problems)
		}
	}
}
