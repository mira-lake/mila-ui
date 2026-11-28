package architecture_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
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
		typ := lookup(pos.Filename, name)
		if typ == nil {
			return
		}
		for _, field := range unclosedResourceFields(typ) {
			t.Errorf("%s: %s.%s must declare Close() to release field %s (%s)", pos, pkg, name, field.Name(), field.Type())
		}
	})
}

func unclosedResourceFields(typ *types.TypeName) []*types.Var {
	fields, ok := typ.Type().Underlying().(*types.Struct)
	if !ok || externalNamedType(typ.Type()) || declaresResourceClose(typ) {
		return nil
	}
	var unclosed []*types.Var
	for field := range fields.Fields() {
		if !borrowsResource(typ.Type(), field) && holdsResource(field.Type(), make(map[types.Type]bool)) {
			unclosed = append(unclosed, field)
		}
	}
	return unclosed
}

func TestResourceOwnerFixtures(t *testing.T) {
	const source = `package fixture
import "time"
type buffer struct{}
func (*buffer) Close() error { return nil }
type resources struct { events map[int][]chan int }
type Document struct { cache resources }
type Preview struct { images [2]*buffer }
type Controller struct { *buffer }
type Scope struct { events chan int }
func (*Scope) Close(id string) {}
type Owner struct { cache resources }
func (*Owner) Close() {}
type Alias = Owner
type Clock = time.Ticker
type ClockOwner struct { clock *Clock }
type Node struct { next *Node }
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "fixture.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	_, exports := listGoPackages(t, repoRoot(t))
	conf := types.Config{Importer: newExportImporter(fset, exports)}
	pkg, err := conf.Check(milaUIPrefix+"fixture", fset, []*ast.File{file}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string][]string{
		"Document": {"cache"}, "Preview": {"images"}, "Controller": {"buffer"}, "Scope": {"events"},
		"Owner": nil, "Alias": nil, "Clock": nil, "ClockOwner": {"clock"}, "Node": nil,
	} {
		var got []string
		for _, field := range unclosedResourceFields(pkg.Scope().Lookup(name).(*types.TypeName)) {
			got = append(got, field.Name())
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s unclosed fields = %v, want %v", name, got, want)
		}
	}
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
	named, ok := types.Unalias(typ.Type()).(*types.Named)
	if !ok {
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

// Options borrow their host's state, snapshots share images, and request
// tokens refer back to the owner that validates them. Other fields of these
// structs still participate in the cleanup contract.
var borrowedResourceFields = map[string]string{
	"badge.PresenceAvatarOptions.Image":      "*" + mygoUIImportPath + ".Bitmap",
	"composer.AttachmentOptions.Files":       "*" + milaUIPrefix + "dropzone.State",
	"composer.AttachmentOptions.ImageViewer": "*" + milaUIPrefix + "imageviewer.State",
	"composer.ContextOptions.State":          "*" + milaUIPrefix + "meter.ContextCapacityState",
	"dropzone.Candidate.Thumbnail":           "*" + mygoUIImportPath + ".Bitmap", // Supplied by the host or handed to the selection on adoption.
	"dropzone.Item.Thumbnail":                "*" + mygoUIImportPath + ".Bitmap",
	"dropzone.ItemSummary.Thumbnail":         "*" + mygoUIImportPath + ".Bitmap",
	"dropzone.UploadAttempt.state":           "*" + milaUIPrefix + "dropzone.State",
	"floatingpanel.DraftToken.owner":         "*" + milaUIPrefix + "floatingpanel.State",
	"helptip.Options.Scope":                  "*" + milaUIPrefix + "hovercard.Scope",
	"hovercard.Options.Scope":                "*" + milaUIPrefix + "hovercard.Scope",
	"markdown.MediaItem.Picture":             "*" + mygoUIImportPath + ".Bitmap",
	"sidebar.SessionHoverCardOptions.Scope":  "*" + milaUIPrefix + "hovercard.Scope",
	"sidebar.WorktreeHoverCardOptions.Scope": "*" + milaUIPrefix + "hovercard.Scope",
	"treetable.TreeTableRequest.owner":       "*" + milaUIPrefix + "treetable.State",
}

func TestBorrowedResourceFieldsExist(t *testing.T) {
	// A field may only be declared on one SDK track.
	missing := maps.Clone(borrowedResourceFields)
	uiRoot := filepath.Join(repoRoot(t), "ui")
	forEachPublicUIType(t, func(_ string, decl *ast.TypeSpec, pos token.Position) {
		fields, ok := ast.Unparen(decl.Type).(*ast.StructType)
		if !ok {
			return
		}
		dir, err := filepath.Rel(uiRoot, filepath.Dir(pos.Filename))
		if err != nil {
			t.Fatal(err)
		}
		owner := filepath.ToSlash(dir) + "." + decl.Name.Name + "."
		for _, field := range fields.Fields.List {
			for _, name := range field.Names {
				delete(missing, owner+name.Name)
			}
		}
	})
	for field := range missing {
		t.Errorf("remove the borrowed resource entry for missing field %s", field)
	}
}

func borrowsResource(owner types.Type, field *types.Var) bool {
	named, ok := types.Unalias(owner).(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	pkg, local := strings.CutPrefix(obj.Pkg().Path(), milaUIPrefix)
	if !local {
		return false
	}
	want, ok := borrowedResourceFields[pkg+"."+obj.Name()+"."+field.Name()]
	if !ok {
		return false
	}
	ptr, ok := types.Unalias(field.Type()).(*types.Pointer)
	return ok && want == "*"+types.TypeString(types.Unalias(ptr.Elem()), nil)
}

func externalNamedType(typ types.Type) bool {
	named, ok := types.Unalias(typ).(*types.Named)
	return ok && named.Obj().Pkg() != nil && !strings.HasPrefix(named.Obj().Pkg().Path(), modulePath+"/")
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
		// An imported SDK or standard-library value owns its private fields.
		// Follow the library's own named and anonymous aggregates.
		if externalNamedType(typ) {
			return false
		}
		for field := range underlying.Fields() {
			if !borrowsResource(typ, field) && holdsResource(field.Type(), seen) {
				return true
			}
		}
	}
	return false
}
