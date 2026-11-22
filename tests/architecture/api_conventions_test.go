package architecture_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

func TestNoPackageStutteringTypes(t *testing.T) {
	suffixes := []string{"Options", "Style", "State", "Tone", "Size", "Variant", "Item", "Entry"}
	forEachPublicUIType(t, func(pkg string, decl *ast.TypeSpec, pos token.Position) {
		name := decl.Name.Name
		for _, suffix := range suffixes {
			prefix, ok := strings.CutSuffix(name, suffix)
			if ok && strings.EqualFold(prefix, pkg) {
				t.Errorf("%s: %s.%s repeats the package name; use %s.%s", pos, pkg, name, pkg, suffix)
				return
			}
		}
	})
}

func TestOptionStructNaming(t *testing.T) {
	lookup := compiledUITypeLookup(t)
	forEachPublicUIType(t, func(pkg string, decl *ast.TypeSpec, pos token.Position) {
		name := decl.Name.Name
		if !strings.HasSuffix(name, "Config") && !strings.HasSuffix(name, "Props") {
			return
		}
		_, isStruct := ast.Unparen(decl.Type).(*ast.StructType)
		if !isStruct {
			if typ := lookup(pos.Filename, name); typ != nil {
				_, isStruct = typ.Type().Underlying().(*types.Struct)
			}
		}
		if isStruct {
			t.Errorf("%s: name the configuration struct %s.%s with an Options suffix", pos, pkg, name)
		}
	})
}

func TestStateResourceCloseContract(t *testing.T) {
	lookup := compiledUITypeLookup(t)
	forEachPublicUIType(t, func(pkg string, decl *ast.TypeSpec, pos token.Position) {
		name := decl.Name.Name
		if !strings.HasSuffix(name, "State") {
			return
		}
		typ := lookup(pos.Filename, name)
		if typ == nil {
			return
		}
		fields, ok := typ.Type().Underlying().(*types.Struct)
		if !ok || declaresResourceClose(typ) {
			return
		}
		for i := 0; i < fields.NumFields(); i++ {
			field := fields.Field(i)
			if holdsResource(field.Type(), make(map[types.Type]bool)) {
				t.Errorf("%s: %s.%s must declare Close() to release field %s (%s)", pos, pkg, name, field.Name(), field.Type())
			}
		}
	})
}

// Naming rules cover all source files, including inactive build variants.
func forEachPublicUIType(t *testing.T, visit func(string, *ast.TypeSpec, token.Position)) {
	t.Helper()
	fset := token.NewFileSet()
	err := filepath.WalkDir(filepath.Join(repoRoot(t), "ui"), func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		for _, decl := range file.Decls {
			group, ok := decl.(*ast.GenDecl)
			if !ok || group.Tok != token.TYPE {
				continue
			}
			for _, spec := range group.Specs {
				typ := spec.(*ast.TypeSpec)
				if typ.Name.IsExported() {
					visit(file.Name.Name, typ, fset.Position(typ.Pos()))
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Compiler export data resolves field types and method sets for the active SDK.
// Load it only when an AST declaration needs semantic information.
func compiledUITypeLookup(t *testing.T) func(file, name string) *types.TypeName {
	t.Helper()
	var importer types.Importer
	files := make(map[string]string)
	return func(file, name string) *types.TypeName {
		if importer == nil {
			packages, exports := listGoPackages(t, repoRoot(t))
			importer = newExportImporter(token.NewFileSet(), exports)
			for _, pkg := range packages {
				if strings.HasPrefix(pkg.ImportPath, milaUIPrefix) {
					for _, filename := range pkg.GoFiles {
						files[filepath.Join(pkg.Dir, filename)] = pkg.ImportPath
					}
				}
			}
		}
		path, ok := files[file]
		if !ok {
			return nil // This file belongs to another build variant.
		}
		pkg, err := importer.Import(path)
		if err != nil {
			t.Fatalf("import %s: %v", path, err)
		}
		typ, ok := pkg.Scope().Lookup(name).(*types.TypeName)
		if !ok {
			t.Fatalf("%s: missing exported type %s in %s", file, name, path)
		}
		return typ
	}
}

func declaresResourceClose(typ *types.TypeName) bool {
	named, ok := typ.Type().(*types.Named)
	if !ok || typ.IsAlias() {
		return false
	}
	for method := range named.Methods() {
		if isResourceClose(method) {
			return true
		}
	}
	return false
}

func isResourceClose(obj types.Object) bool {
	method, ok := obj.(*types.Func)
	if !ok || method.Name() != "Close" {
		return false
	}
	sig := method.Signature()
	results := sig.Results()
	return sig.Params().Len() == 0 && (results.Len() == 0 ||
		(results.Len() == 1 && types.Identical(results.At(0).Type(), types.Universe.Lookup("error").Type())))
}

func holdsResource(typ types.Type, seen map[types.Type]bool) bool {
	typ = types.Unalias(typ)
	if seen[typ] {
		return false
	}
	seen[typ] = true
	if named, ok := typ.(*types.Named); ok {
		obj := named.Obj()
		if pkg := obj.Pkg(); pkg != nil {
			if pkg.Path() == "time" && (obj.Name() == "Timer" || obj.Name() == "Ticker") ||
				pkg.Path() == mygoUIImportPath && obj.Name() == "Bitmap" {
				return true
			}
		}
	}
	method, _, _ := types.LookupFieldOrMethod(typ, true, nil, "Close")
	if isResourceClose(method) {
		return true
	}
	switch underlying := typ.Underlying().(type) {
	case *types.Chan:
		return true
	case *types.Pointer:
		return holdsResource(underlying.Elem(), seen)
	case *types.Array:
		return holdsResource(underlying.Elem(), seen)
	case *types.Slice:
		return holdsResource(underlying.Elem(), seen)
	case *types.Map:
		return holdsResource(underlying.Key(), seen) || holdsResource(underlying.Elem(), seen)
	case *types.Struct:
		if typ == underlying {
			for i := 0; i < underlying.NumFields(); i++ {
				if holdsResource(underlying.Field(i).Type(), seen) {
					return true
				}
			}
		}
	}
	return false
}
