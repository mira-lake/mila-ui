package main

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
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	milaModulePath = "github.com/mira-lake/mila-ui"
	milaUIPrefix   = milaModulePath + "/ui/"
	milaPropImport = milaModulePath + "/ui/prop"
	mygoUIImport   = "github.com/egoist/mygo/ui"
)

type goListPkg struct {
	ImportPath   string
	Name         string
	Dir          string
	Export       string
	ForTest      string
	GoFiles      []string
	TestGoFiles  []string
	XTestGoFiles []string
	ImportMap    map[string]string
}

// loadedFile holds one parsed and type-checked Go source file ready for passes.
type loadedFile struct {
	Path    string // absolute path on disk
	RelPath string // slash-separated path relative to repo root
	PkgPath string
	IsTest  bool
	Src     []byte
	Fset    *token.FileSet
	File    *ast.File
	Info    *types.Info
	Imports map[string]string // alias -> import path
}

func newTypeInfo() *types.Info {
	return &types.Info{
		Types:      make(map[ast.Expr]types.TypeAndValue),
		Instances:  make(map[*ast.Ident]types.Instance),
		Defs:       make(map[*ast.Ident]types.Object),
		Uses:       make(map[*ast.Ident]types.Object),
		Implicits:  make(map[ast.Node]types.Object),
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
		Scopes:     make(map[ast.Node]*types.Scope),
	}
}

func newExportImporter(fset *token.FileSet, exports map[string]string, importMap map[string]string) types.Importer {
	return importer.ForCompiler(fset, "gc", func(importPath string) (io.ReadCloser, error) {
		if mapped, ok := importMap[importPath]; ok {
			if exp, ok := exports[mapped]; ok && exp != "" {
				return os.Open(exp)
			}
		}
		if exp, ok := exports[importPath]; ok && exp != "" {
			return os.Open(exp)
		}
		return nil, fmt.Errorf("no export data for %q", importPath)
	})
}

func fileImportMap(f *ast.File) map[string]string {
	m := make(map[string]string, len(f.Imports))
	for _, spec := range f.Imports {
		dep, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		name := path.Base(dep)
		if spec.Name != nil {
			name = spec.Name.Name
		}
		m[name] = dep
	}
	return m
}

// loadTargetFiles loads, parses, and type-checks all target packages using
// `go list -e -deps -export -test -json` (std lib only).
func loadTargetFiles(rootDir string, patterns []string) ([]*loadedFile, error) {
	absRoot, err := filepath.Abs(rootDir)
	if err != nil {
		return nil, err
	}
	args := append([]string{"list", "-e", "-deps", "-export", "-test", "-json"}, patterns...)
	cmd := exec.Command("go", args...)
	cmd.Dir = absRoot
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list %v: %w: %s", patterns, err, stderr.String())
	}

	exports := make(map[string]string)
	var allPkgs []goListPkg
	dec := json.NewDecoder(bytes.NewReader(out))
	for dec.More() {
		var p goListPkg
		if err := dec.Decode(&p); err != nil {
			return nil, fmt.Errorf("decode go list json: %w", err)
		}
		if p.Export != "" {
			exports[p.ImportPath] = p.Export
		}
		allPkgs = append(allPkgs, p)
	}

	// Determine which package directories match the requested patterns (direct
	// targets only, not third-party or stdlib dependencies).
	directArgs := append([]string{"list", "-e", "-json"}, patterns...)
	directCmd := exec.Command("go", directArgs...)
	directCmd.Dir = absRoot
	var directStderr bytes.Buffer
	directCmd.Stderr = &directStderr
	directOut, err := directCmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list targets %v: %w: %s", patterns, err, directStderr.String())
	}
	targetDirs := make(map[string]bool)
	directDec := json.NewDecoder(bytes.NewReader(directOut))
	for directDec.More() {
		var p goListPkg
		if err := directDec.Decode(&p); err != nil {
			return nil, err
		}
		if p.Dir != "" {
			targetDirs[filepath.Clean(p.Dir)] = true
		}
	}

	seenFile := make(map[string]bool)
	var result []*loadedFile

	checkGroup := func(pkg goListPkg, importPath string, fileNames []string) error {
		if len(fileNames) == 0 || pkg.Dir == "" {
			return nil
		}
		// Filter out synthetic generated files (e.g. _testmain.go in GOCACHE),
		// which `go list -test` emits as absolute paths outside pkg.Dir.
		var realFiles []string
		for _, name := range fileNames {
			if filepath.IsAbs(name) {
				continue
			}
			realFiles = append(realFiles, name)
		}
		if len(realFiles) == 0 {
			return nil
		}
		// Check whether at least one file in this group hasn't been seen yet.
		hasNew := false
		for _, name := range realFiles {
			absPath := filepath.Clean(filepath.Join(pkg.Dir, name))
			if !seenFile[absPath] {
				hasNew = true
				break
			}
		}
		if !hasNew {
			return nil
		}

		fset := token.NewFileSet()
		info := newTypeInfo()
		var parsedFiles []*ast.File
		var absPaths []string
		var sources [][]byte

		for _, name := range realFiles {
			absPath := filepath.Clean(filepath.Join(pkg.Dir, name))
			src, err := os.ReadFile(absPath)
			if err != nil {
				return err
			}
			f, err := parser.ParseFile(fset, absPath, src, parser.ParseComments)
			if err != nil {
				return fmt.Errorf("parse %s: %w", absPath, err)
			}
			parsedFiles = append(parsedFiles, f)
			absPaths = append(absPaths, absPath)
			sources = append(sources, src)
		}

		conf := types.Config{
			Importer: newExportImporter(fset, exports, pkg.ImportMap),
			Error:    func(error) {},
		}
		_, _ = conf.Check(importPath, fset, parsedFiles, info)

		for i, absPath := range absPaths {
			if seenFile[absPath] {
				continue
			}
			seenFile[absPath] = true
			rel, err := filepath.Rel(absRoot, absPath)
			if err != nil {
				rel = absPath
			}
			relSlash := filepath.ToSlash(rel)
			result = append(result, &loadedFile{
				Path:    absPath,
				RelPath: relSlash,
				PkgPath: importPath,
				IsTest:  strings.HasSuffix(absPath, "_test.go"),
				Src:     sources[i],
				Fset:    fset,
				File:    parsedFiles[i],
				Info:    info,
				Imports: fileImportMap(parsedFiles[i]),
			})
		}
		return nil
	}

	// First pass: check test-augmented variants (`P [P.test]` and `P_test [P.test]`)
	// so internal tests resolve unexported symbols and external tests use ImportMap.
	for _, pkg := range allPkgs {
		if !targetDirs[filepath.Clean(pkg.Dir)] {
			continue
		}
		if pkg.ForTest != "" && strings.HasSuffix(pkg.ImportPath, ".test]") {
			pkgPath := pkg.ForTest
			if strings.HasSuffix(pkg.Name, "_test") {
				pkgPath = pkg.ForTest + "_test"
			}
			if err := checkGroup(pkg, pkgPath, pkg.GoFiles); err != nil {
				return nil, err
			}
		}
	}

	// Second pass: check standard non-test packages and any remaining external tests.
	for _, pkg := range allPkgs {
		if !targetDirs[filepath.Clean(pkg.Dir)] {
			continue
		}
		if pkg.ForTest == "" && len(pkg.GoFiles) > 0 {
			if err := checkGroup(pkg, pkg.ImportPath, pkg.GoFiles); err != nil {
				return nil, err
			}
		}
		if pkg.ForTest == "" && len(pkg.XTestGoFiles) > 0 {
			if err := checkGroup(pkg, pkg.ImportPath+"_test", pkg.XTestGoFiles); err != nil {
				return nil, err
			}
		}
	}

	return result, nil
}

// derefNamed unwraps aliases and pointers to recover the underlying named type.
func derefNamed(t types.Type) *types.Named {
	if t == nil {
		return nil
	}
	t = types.Unalias(t)
	if ptr, ok := t.(*types.Pointer); ok {
		t = types.Unalias(ptr.Elem())
	}
	named, _ := t.(*types.Named)
	return named
}

// namedTypeKey returns "pkg/path.TypeName" for a named type, or "".
func namedTypeKey(t types.Type) (pkgPath string, typeName string, fullKey string) {
	named := derefNamed(t)
	if named == nil || named.Obj() == nil {
		return "", "", ""
	}
	typeName = named.Obj().Name()
	if pkg := named.Obj().Pkg(); pkg != nil {
		pkgPath = pkg.Path()
		fullKey = pkgPath + "." + typeName
	} else {
		fullKey = typeName
	}
	return pkgPath, typeName, fullKey
}

// isStructType reports whether t (after deref/unalias) is a struct.
func isStructType(t types.Type) bool {
	if t == nil {
		return false
	}
	t = types.Unalias(t)
	if ptr, ok := t.(*types.Pointer); ok {
		t = types.Unalias(ptr.Elem())
	}
	_, ok := t.Underlying().(*types.Struct)
	return ok
}

// returnsElementWithDisabled reports whether call returns a single value
// that has a Disabled method (covering ui.Element and concrete element
// pointers). Multi-value returns (tuples such as (ui.Element, *ui.MenuParts))
// cannot be chained with .Disabled(...) directly and return false.
func returnsElementWithDisabled(info *types.Info, call *ast.CallExpr) bool {
	if info == nil {
		return false
	}
	tv, ok := info.Types[call]
	if !ok || tv.Type == nil {
		return false
	}
	ret := tv.Type
	if tup, ok := ret.(*types.Tuple); ok {
		if tup.Len() != 1 {
			return false
		}
		ret = tup.At(0).Type()
	}
	obj, _, _ := types.LookupFieldOrMethod(ret, true, nil, "Disabled")
	if fn, ok := obj.(*types.Func); ok && fn != nil {
		return true
	}
	pkg, name, _ := namedTypeKey(ret)
	return pkg == mygoUIImport && name == "Element"
}

func isBoolLiteral(expr ast.Expr) (val bool, ok bool) {
	id, isIdent := expr.(*ast.Ident)
	if !isIdent {
		return false, false
	}
	if id.Name == "true" {
		return true, true
	}
	if id.Name == "false" {
		return false, true
	}
	return false, false
}

func isEmptyStringLit(expr ast.Expr) bool {
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return false
	}
	unquoted, err := strconv.Unquote(lit.Value)
	return err == nil && unquoted == ""
}

func isStringLit(expr ast.Expr) bool {
	lit, ok := expr.(*ast.BasicLit)
	return ok && lit.Kind == token.STRING
}

func kvKeyName(expr ast.Expr) (string, bool) {
	kv, ok := expr.(*ast.KeyValueExpr)
	if !ok {
		return "", false
	}
	id, ok := kv.Key.(*ast.Ident)
	if !ok {
		return "", false
	}
	return id.Name, true
}

func buildParentMap(root ast.Node) map[ast.Node]ast.Node {
	parents := make(map[ast.Node]ast.Node)
	var stack []ast.Node
	ast.Inspect(root, func(n ast.Node) bool {
		if n == nil {
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
			return false
		}
		if len(stack) > 0 {
			parents[n] = stack[len(stack)-1]
		}
		stack = append(stack, n)
		return true
	})
	return parents
}
