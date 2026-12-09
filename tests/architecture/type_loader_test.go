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
	"iter"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strconv"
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
	cmd := exec.Command("go", "list", "-deps", "-export", "-json", "./ui/...", "./internal/uishared/...", "./internal/uikernel/...", "./internal/gallery", "./internal/showcase/...")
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
	file    *ast.File
	info    *types.Info
	imports map[string]string
}

func newProductionFile(file *ast.File, info *types.Info) productionFile {
	return productionFile{file: file, info: info, imports: importedNames(file)}
}

func (f productionFile) importNames() map[string]string {
	if f.imports != nil {
		return f.imports
	}
	return importedNames(f.file)
}

func fileImports(f *ast.File) iter.Seq2[string, string] {
	return func(yield func(string, string) bool) {
		for _, spec := range f.Imports {
			dependency, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				continue
			}
			name := path.Base(dependency)
			if spec.Name != nil {
				name = spec.Name.Name
			}
			if !yield(name, dependency) {
				return
			}
		}
	}
}

type uiSources struct {
	fset  *token.FileSet
	files map[string]uiSource
	names []string
}

// Keep the syntax read-only so the source checks share one parse of all build variants.
var uiSourceFiles = sync.OnceValues(func() (uiSources, error) {
	root, err := filepath.Abs("../..")
	if err != nil {
		return uiSources{}, err
	}
	sources := uiSources{fset: token.NewFileSet(), files: map[string]uiSource{}}
	err = walkGoSources(root, "ui", func(name, filename string) error {
		data, err := os.ReadFile(filename)
		if err != nil {
			return err
		}
		file, err := parser.ParseFile(sources.fset, filename, data, parser.ParseComments)
		if err != nil {
			return err
		}
		if !strings.HasSuffix(name, officialSuffix) && !strings.HasSuffix(name, enhancedSuffix) {
			data = nil
		}
		sources.files[name] = uiSource{file, data}
		sources.names = append(sources.names, name)
		return nil
	})
	return sources, err
})

func walkGoSources(root, tree string, visit func(name, filename string) error) error {
	return fs.WalkDir(os.DirFS(root), tree, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(name, ".go") {
			return err
		}
		return visit(name, filepath.Join(root, filepath.FromSlash(name)))
	})
}

func walkPublicUIPackages(t *testing.T, visit func(string, *token.FileSet, uiSource)) {
	t.Helper()
	sources, err := uiSourceFiles()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range sources.names {
		visit(name, sources.fset, sources.files[name])
	}
}

func walkLibrarySources(t *testing.T, visit func(string, *ast.File)) {
	t.Helper()
	walkPublicUIPackages(t, func(name string, _ *token.FileSet, source uiSource) {
		if !strings.HasSuffix(name, "_test.go") {
			visit(name, source.syntax)
		}
	})
	files, err := internalLibrarySyntax()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		visit(f.name, f.file)
	}
}

type namedSyntax struct {
	name string
	file *ast.File
}

var internalLibrarySyntax = sync.OnceValues(func() ([]namedSyntax, error) {
	var files []namedSyntax
	root := "../.."
	fset := token.NewFileSet()
	for _, tree := range []string{"internal/uikernel", "internal/uishared"} {
		err := walkGoSources(root, tree, func(name, filename string) error {
			if strings.HasSuffix(name, "_test.go") {
				return nil
			}
			file, err := parser.ParseFile(fset, filename, nil, parser.SkipObjectResolution)
			if err == nil {
				files = append(files, namedSyntax{name, file})
			}
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	return files, nil
})

func newTypeInfo() *types.Info {
	return &types.Info{
		Types:      make(map[ast.Expr]types.TypeAndValue),
		Scopes:     make(map[ast.Node]*types.Scope),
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
	sources, err := uiSourceFiles()
	if err != nil {
		return nil, err
	}
	result := map[string]productionFile{}
	fset := sources.fset
	conf := types.Config{Importer: newExportImporter(fset, index.exports)}
	for _, pkg := range index.packages {
		rel, local := strings.CutPrefix(pkg.ImportPath, modulePath+"/")
		if !local {
			continue
		}
		if !strings.HasPrefix(rel, "ui/") && !strings.HasPrefix(rel, "internal/uishared/") && !strings.HasPrefix(rel, "internal/uikernel/") && !applicationPackage(rel) {
			continue
		}
		info := newTypeInfo()
		var files []*ast.File
		for _, name := range pkg.GoFiles {
			key := rel + "/" + name
			f := sources.files[key].syntax
			if f == nil {
				var err error
				f, err = parser.ParseFile(fset, filepath.Join(pkg.Dir, name), nil, parser.ParseComments)
				if err != nil {
					return nil, err
				}
			}
			files = append(files, f)
			result[key] = newProductionFile(f, info)
		}
		if _, err := conf.Check(pkg.ImportPath, fset, files, info); err != nil {
			return nil, err
		}
	}
	// Keep inactive variants available for checks that only need syntax.
	for name, source := range sources.files {
		if _, ok := result[name]; !ok && !strings.HasSuffix(name, "_test.go") {
			result[name] = newProductionFile(source.syntax, nil)
		}
	}
	for _, tree := range []string{"internal/uishared", "internal/uikernel"} {
		err = walkGoSources("../..", tree, func(name, filename string) error {
			if _, ok := result[name]; ok || strings.HasSuffix(name, "_test.go") {
				return nil
			}
			file, err := parser.ParseFile(fset, filename, nil, parser.ParseComments)
			if err == nil {
				result[name] = newProductionFile(file, nil)
			}
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	return result, nil
})

func applicationPackage(rel string) bool {
	return rel == "internal/gallery" || strings.HasPrefix(rel, "internal/gallery/") || strings.HasPrefix(rel, "internal/showcase/")
}

var loadLibrary = sync.OnceValues(func() (map[string]productionFile, error) {
	files, err := loadProduction()
	result := maps.Clone(files)
	maps.DeleteFunc(result, func(path string, _ productionFile) bool {
		return applicationPackage(path) || strings.HasPrefix(path, "internal/uikernel/")
	})
	return result, err
})

func libraryFiles(t *testing.T) map[string]productionFile {
	t.Helper()
	files, err := loadLibrary()
	if err != nil {
		t.Fatal(err)
	}
	return files
}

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
	files := map[string]productionFile{path: newProductionFile(file, info)}
	tokens := map[string]tokenDebt{path + " (*T).M": {staticAlpha: 1}, path + " init": {colorLit: 2}}
	patterns := map[string]customPatternBudget{path + " short": {rawMillis: 1}, path + " long": {rawMillis: 1}, path + " init": {rawMillis: 2}}
	checkSymbolFixtures(t, tokens, path+" init", tokenDebt{colorLit: 1}, func(b map[string]tokenDebt) []string { return sharedTokenProblems(files, b) })
	checkSymbolFixtures(t, patterns, path+" init", customPatternBudget{rawMillis: 1}, func(b map[string]customPatternBudget) []string { return sharedCustomPatternProblems(files, b) })
	// A nonconstant assignment elsewhere in the file disqualifies the alpha variable.
	file, info = runtimeFixture(t, "sample", src+"func update(x float32){alpha=x}")
	files[path] = newProductionFile(file, info)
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

// Each prefix has both an official and enhanced implementation.
var variantPrefixes = []string{
	"ui/markdown/find",
	"ui/markdown/layout",
	"ui/markdown/preview_scroll",
	"ui/markdown/reveal",
	"ui/markdown/tracking",
	"ui/motion/blur",
	"ui/motion/row",
	"ui/motion/shimmer",
	"ui/tableofcontents/layout",
	"ui/toolbar/layout",
	"ui/treetable/hook",
	"ui/working/text",
}

func inactiveManifest(enhanced, js bool) []string {
	suffix := enhancedSuffix
	if enhanced {
		suffix = officialSuffix
	}
	platform := "ui/shortcut/platform_js.go"
	if js {
		platform = "ui/shortcut/platform_native.go"
	}
	names := []string{platform}
	for _, prefix := range variantPrefixes {
		names = append(names, prefix+suffix)
	}
	slices.Sort(names)
	return names
}

func TestInactiveManifestVariants(t *testing.T) {
	for _, enhanced := range []bool{false, true} {
		for _, js := range []bool{false, true} {
			got := inactiveManifest(enhanced, js)
			for _, prefix := range variantPrefixes {
				if slices.Contains(got, prefix+officialSuffix) != enhanced || slices.Contains(got, prefix+enhancedSuffix) == enhanced {
					t.Fatalf("incorrect track for %s", prefix)
				}
			}
			if slices.Contains(got, "ui/shortcut/platform_native.go") != js || slices.Contains(got, "ui/shortcut/platform_js.go") == js {
				t.Fatal("incorrect platform")
			}
		}
	}
}

func TestInactiveProductionManifest(t *testing.T) {
	files := libraryFiles(t)
	enhanced := files["ui/markdown/find_enhanced.go"].info != nil
	js := files["ui/shortcut/platform_js.go"].info != nil
	want := inactiveManifest(enhanced, js)
	for _, path := range inactiveManifest(!enhanced, !js) {
		if files[path].info == nil {
			t.Errorf("%s: missing active partner", path)
		}
	}
	var got []string
	for path, f := range files {
		if f.info == nil {
			got = append(got, path)
		}
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("inactive production files %v, want %v", got, want)
	}
}

func importedNames(f *ast.File) map[string]string {
	m := map[string]string{}
	for alias, path := range fileImports(f) {
		if alias == "." {
			alias += path
		}
		m[alias] = path
	}
	return m
}

// methodOn uses the declaring receiver, including promoted methods.
func methodOn(info *types.Info, sel *ast.SelectorExpr, path, name string) bool {
	selection := info.Selections[sel]
	if selection == nil {
		return false
	}
	fn, ok := selection.Obj().(*types.Func)
	if !ok {
		return false
	}
	typ := fn.Signature().Recv().Type()
	if p, ok := types.Unalias(typ).(*types.Pointer); ok {
		typ = p.Elem()
	}
	return namedType(typ, path, name)
}
