package architecture_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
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
import (
 "time"
 "github.com/egoist/mygo/ui"
 "github.com/egoist/mygo/ui/editor"
)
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
type Listener struct { Done <-chan struct{} }
type Producer struct { send chan<- int; done <-chan struct{} }
type Mixed struct { events chan int; reader ui.Reader[bool]; active *ui.Signal[int] }
type View struct { picture *ui.Bitmap; ticks []*time.Timer }
type Invalid struct { events chan int }
func (*Invalid) Close() bool { return true }
type Controls struct { find *editor.FindBar; jump *editor.GoToLineBar; cache *buffer }
type Container struct { nested *Owner }
type AliasOwner struct { nested Alias }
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
		"Listener": nil, "Producer": {"send"}, "Mixed": {"events"}, "View": {"picture", "ticks"},
		"Invalid": {"events"}, "Controls": {"cache"}, "Container": {"nested"}, "AliasOwner": {"nested"},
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
	walkPublicUIPackages(t, func(name string, fset *token.FileSet, src uiSource) {
		if strings.HasSuffix(name, "_test.go") {
			return
		}
		file := src.syntax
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
	})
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
				if isPublicImportPath(pkg.ImportPath) {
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
// structs still participate in the cleanup contract. Mount scopes and
// previews borrow the host binding or state that created them.
var borrowedResourceFields = map[string]string{
	"badge.AvatarItem.Image":                              "*" + mygoUIImportPath + ".Bitmap",
	"x/composer.AttachmentOptions.Files":                  "*" + milaUIPrefix + "dropzone.State",
	"x/composer.AttachmentOptions.ImageViewer":            "*" + milaUIPrefix + "imageviewer.State",
	"x/composer.ContextOptions.State":                     "*" + milaXPrefix + "meter.ContextCapacityState",
	"dropzone.Candidate.Thumbnail":                        "*" + mygoUIImportPath + ".Bitmap", // Supplied by the host or handed to the selection on adoption.
	"dropzone.Item.Thumbnail":                             "*" + mygoUIImportPath + ".Bitmap",
	"dropzone.ItemSummary.Thumbnail":                      "*" + mygoUIImportPath + ".Bitmap",
	"dropzone.UploadAttempt.state":                        "*" + milaUIPrefix + "dropzone.State",
	"floatingpanel.DraftToken.owner":                      "*" + milaUIPrefix + "floatingpanel.State",
	"helptip.Options.Scope":                               "*" + milaUIPrefix + "hovercard.Scope",
	"hovercard.Options.Scope":                             "*" + milaUIPrefix + "hovercard.Scope",
	"markdown.FocusRailScope.state":                       "*" + milaUIPrefix + "markdown.FocusRailState",
	"searchresults.Preview.state":                         "*" + milaUIPrefix + "searchresults.State",
	"markdown.MediaItem.Picture":                          "*" + mygoUIImportPath + ".Bitmap",
	"x/sidebar.SessionHoverCardOptions.Scope":             "*" + milaUIPrefix + "hovercard.Scope",
	"x/sidebar.WorktreeHoverCardOptions.Scope":            "*" + milaUIPrefix + "hovercard.Scope",
	"x/threadpanel.CompanionCollabCardOptions.HoverScope": "*" + milaUIPrefix + "hovercard.Scope",
	"treetable.TreeTableRequest.owner":                    "*" + milaUIPrefix + "treetable.State",
}

func TestBorrowedResourceFieldsExist(t *testing.T) {
	lookup := compiledUITypeLookup(t)
	missing := maps.Clone(borrowedResourceFields)
	root := repoRoot(t)
	forEachPublicUIType(t, func(_ string, decl *ast.TypeSpec, pos token.Position) {
		fields, ok := ast.Unparen(decl.Type).(*ast.StructType)
		if !ok {
			return
		}
		dir, err := filepath.Rel(root, filepath.Dir(pos.Filename))
		if err != nil {
			t.Fatal(err)
		}
		pkgKey := filepath.ToSlash(dir)
		if trimmed, ok := strings.CutPrefix(pkgKey, "ui/"); ok {
			pkgKey = trimmed
		}
		owner := pkgKey + "." + decl.Name.Name + "."
		for _, field := range fields.Fields.List {
			for _, name := range field.Names {
				key := owner + name.Name
				if _, ok := missing[key]; !ok {
					continue
				}
				if typ := lookup(pos.Filename, decl.Name.Name); typ != nil {
					obj, _, _ := types.LookupFieldOrMethod(typ.Type(), false, typ.Pkg(), name.Name)
					v, ok := obj.(*types.Var)
					if !ok || !borrowsResource(typ.Type(), v) {
						t.Errorf("borrowed resource %s must still have type %s", key, missing[key])
					} else if !holdsResource(v.Type(), make(map[types.Type]bool)) {
						t.Errorf("remove the borrowed resource entry for %s: field no longer contains a resource", key)
					}
				}
				delete(missing, key)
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
	ns, rest, local := trimPublicImportPath(obj.Pkg().Path())
	if !local {
		return false
	}
	pkg := rest
	if ns != "ui" {
		pkg = ns + "/" + rest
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
	if ptr, ok := typ.(*types.Pointer); ok {
		return holdsResource(ptr.Elem(), seen)
	}
	if named, ok := typ.(*types.Named); ok {
		obj := named.Obj()
		if pkg := obj.Pkg(); pkg != nil {
			// These editor parts use Close to dismiss a bar and restore
			// keyboard focus. The editor owns their lifetime.
			if pkg.Path() == mygoUIImportPath+"/editor" && (obj.Name() == "FindBar" || obj.Name() == "GoToLineBar") {
				return false
			}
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
		// Only the sending side can close a channel.
		return underlying.Dir() != types.RecvOnly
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
