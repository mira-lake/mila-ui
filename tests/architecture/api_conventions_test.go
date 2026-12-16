package architecture_test

import (
	"fmt"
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
type Popover struct { open bool }
func (*Popover) Dismiss() {}
type Resettable struct { cache []string }
func (*Resettable) Reset() {}
type TransientHolder struct { pop *Popover; reset *Resettable }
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
		"TransientHolder": nil,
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
// structs still participate in the cleanup contract.
var borrowedResourceFields = map[string]string{
	"badge.AvatarItem.Image":             "*" + mygoUIImportPath + ".Bitmap",
	"x/composer.AttachmentOptions.Files": "*" + milaUIPrefix + "dropzone.State",
	"dropzone.Candidate.Thumbnail":       "*" + mygoUIImportPath + ".Bitmap", // Supplied by the host or handed to the selection on adoption.
	"dropzone.Item.Thumbnail":            "*" + mygoUIImportPath + ".Bitmap",
	"dropzone.ItemSummary.Thumbnail":     "*" + mygoUIImportPath + ".Bitmap",
	"dropzone.UploadAttempt.state":       "*" + milaUIPrefix + "dropzone.State",
	"markdown.MediaItem.Picture":         "*" + mygoUIImportPath + ".Bitmap",
	"treetable.TreeTableRequest.owner":   "*" + milaUIPrefix + "treetable.State",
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

// TestPublicCloseLifecycleGate enforces a zero-budget lifecycle contract across
// every public package under ui/* and x/*:
//   - Exported Close methods on exported types must use the canonical signature
//     Close() or Close() error.
//   - Their GoDoc must declare permanent disposal, non-reusability, nil-receiver
//     safety, and idempotency, and must not describe reusable or dismiss-only
//     behavior.
//   - Their body must not be a trivial wrapper delegating solely to Dismiss,
//     Reset, SetOpen(false), SetMoreOpen(false), or a bare open-flag clear.
func TestPublicCloseLifecycleGate(t *testing.T) {
	walkPublicUIPackages(t, func(name string, fset *token.FileSet, src uiSource) {
		if strings.HasSuffix(name, "_test.go") {
			return
		}
		for _, msg := range checkPublicCloseLifecycle(fset, src.syntax) {
			t.Error(msg)
		}
	})
}

func checkPublicCloseLifecycle(fset *token.FileSet, file *ast.File) []string {
	var errs []string
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || len(fn.Recv.List) == 0 || fn.Name.Name != "Close" {
			continue
		}
		recvType, recvVar := closeReceiverInfo(fn.Recv.List[0])
		if recvType == "" || !ast.IsExported(recvType) {
			continue
		}
		pos := fset.Position(fn.Pos())
		label := fmt.Sprintf("%s: %s.%s.Close", pos, file.Name.Name, recvType)

		if !validCloseSignatureAST(fn.Type) {
			errs = append(errs, fmt.Sprintf("%s must have signature Close() or Close() error", label))
		}
		if reason := validateCloseGoDoc(fn.Doc); reason != "" {
			errs = append(errs, fmt.Sprintf("%s GoDoc %s", label, reason))
		}
		if reason := trivialTransientCloseBody(fn.Body, recvVar); reason != "" {
			errs = append(errs, fmt.Sprintf("%s %s; use Dismiss() or Reset() instead", label, reason))
		}
	}
	return errs
}

func closeReceiverInfo(field *ast.Field) (typeName, varName string) {
	if len(field.Names) > 0 {
		varName = field.Names[0].Name
	}
	expr := field.Type
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name, varName
	case *ast.IndexExpr:
		if id, ok := t.X.(*ast.Ident); ok {
			return id.Name, varName
		}
	case *ast.IndexListExpr:
		if id, ok := t.X.(*ast.Ident); ok {
			return id.Name, varName
		}
	}
	return "", varName
}

func validCloseSignatureAST(ft *ast.FuncType) bool {
	if ft == nil {
		return false
	}
	if ft.Params != nil && len(ft.Params.List) > 0 {
		return false
	}
	if ft.Results == nil || len(ft.Results.List) == 0 {
		return true
	}
	if len(ft.Results.List) != 1 || len(ft.Results.List[0].Names) > 1 {
		return false
	}
	id, ok := ft.Results.List[0].Type.(*ast.Ident)
	return ok && id.Name == "error"
}

func validateCloseGoDoc(doc *ast.CommentGroup) string {
	if doc == nil {
		return "is missing; document permanent disposal, non-reusability, nil safety, and idempotency"
	}
	norm := strings.ToLower(strings.Join(strings.Fields(doc.Text()), " "))
	if !containsAnySubstring(norm, "permanent", "permanently", "dispose", "disposes", "disposal", "terminal") {
		return "must declare permanent disposal semantics"
	}
	if !containsAnySubstring(norm, "cannot be reused", "not reusable", "must not be reused", "never reused", "cannot reuse") {
		return "must explicitly state that a closed instance cannot be reused"
	}
	if badNil := firstMatchingSubstring(norm,
		"unsafe on nil", "unsafe on a nil", "not safe on nil", "not safe on a nil",
		"not nil-safe", "not nil safe", "not nil-receiver safe", "not nil receiver safe",
		"panics on nil", "panic on nil", "must not be nil", "requires a non-nil",
	); badNil != "" {
		return fmt.Sprintf("must document nil-receiver safety (found %q)", badNil)
	}
	if !containsAnySubstring(norm,
		"nil-safe", "nil safe", "nil-receiver safe", "nil receiver safe",
		"safe on a nil", "safe on nil", "no-op on nil", "noop on nil", "ignores nil",
	) {
		return "must document nil-receiver safety"
	}
	if badIdem := firstMatchingSubstring(norm,
		"not idempotent", "non-idempotent",
		"must not be repeated", "cannot be repeated",
		"not safe to call repeatedly", "do not call repeatedly", "must not be called repeatedly",
		"must not be called more than once", "cannot be called more than once",
		"must not be called multiple times",
	); badIdem != "" {
		return fmt.Sprintf("must document idempotent repeated calls (found %q)", badIdem)
	}
	if !containsAnySubstring(norm, "idempotent", "more than once", "repeated", "repeatedly", "multiple times") {
		return "must document idempotent repeated calls"
	}
	scrubbed := norm
	for _, neg := range []string{
		"not reusable", "cannot be reused", "must not be reused", "never reused", "cannot reuse",
		"cannot reopen", "cannot be reopened", "never reopened", "must not be reopened",
	} {
		scrubbed = strings.ReplaceAll(scrubbed, neg, "")
	}
	if bad := firstMatchingSubstring(scrubbed,
		"reusable", "can be reused", "reuse the state", "may reuse",
		"can be mounted again", "mounted again", "mount again", "reopen",
		"dismisses only", "dismisses the popover", "closes the popover",
	); bad != "" {
		return fmt.Sprintf("contains transient/reusable phrasing %q inconsistent with permanent Close()", bad)
	}
	return ""
}

func containsAnySubstring(s string, subs ...string) bool {
	return firstMatchingSubstring(s, subs...) != ""
}

func firstMatchingSubstring(s string, subs ...string) string {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return sub
		}
	}
	return ""
}

func trivialTransientCloseBody(body *ast.BlockStmt, recvVar string) string {
	if body == nil || recvVar == "" {
		return ""
	}
	stmts := stripTrailingNilReturn(body.List)
	stmts = unwrapNilGuardStmts(stmts, recvVar)
	stmts = stripTrailingNilReturn(stmts)
	if len(stmts) != 1 {
		return ""
	}
	switch st := stmts[0].(type) {
	case *ast.ExprStmt:
		call, ok := st.X.(*ast.CallExpr)
		if !ok {
			return ""
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || !isReceiverOrField(sel.X, recvVar) {
			return ""
		}
		switch sel.Sel.Name {
		case "Dismiss", "Reset":
			if len(call.Args) == 0 {
				return fmt.Sprintf("is a trivial wrapper around %s()", sel.Sel.Name)
			}
		case "SetOpen", "SetMoreOpen":
			if len(call.Args) == 1 {
				if id, ok := call.Args[0].(*ast.Ident); ok && id.Name == "false" {
					return fmt.Sprintf("is a trivial wrapper around %s(false)", sel.Sel.Name)
				}
			}
		case "Set":
			if len(call.Args) == 1 {
				if id, ok := call.Args[0].(*ast.Ident); ok && id.Name == "false" {
					if fieldSel, ok := sel.X.(*ast.SelectorExpr); ok && isIdent(fieldSel.X, recvVar) && strings.EqualFold(fieldSel.Sel.Name, "open") {
						return "only clears an open signal"
					}
				}
			}
		}
	case *ast.AssignStmt:
		if len(st.Lhs) == 1 && len(st.Rhs) == 1 && st.Tok == token.ASSIGN {
			if sel, ok := st.Lhs[0].(*ast.SelectorExpr); ok && isIdent(sel.X, recvVar) && strings.EqualFold(sel.Sel.Name, "open") {
				if id, ok := st.Rhs[0].(*ast.Ident); ok && id.Name == "false" {
					return "only clears an open flag"
				}
			}
		}
	}
	return ""
}

func unwrapNilGuardStmts(stmts []ast.Stmt, recvVar string) []ast.Stmt {
	if len(stmts) == 1 {
		if iff, ok := stmts[0].(*ast.IfStmt); ok && iff.Else == nil && isNilCheck(iff.Cond, recvVar, token.NEQ) {
			return iff.Body.List
		}
	}
	if len(stmts) >= 2 {
		if iff, ok := stmts[0].(*ast.IfStmt); ok && iff.Else == nil && isNilCheck(iff.Cond, recvVar, token.EQL) && returnsOnly(iff.Body.List) {
			return stmts[1:]
		}
	}
	return stmts
}

func stripTrailingNilReturn(stmts []ast.Stmt) []ast.Stmt {
	for len(stmts) > 0 && isBareOrNilReturn(stmts[len(stmts)-1]) {
		stmts = stmts[:len(stmts)-1]
	}
	return stmts
}

func isBareOrNilReturn(stmt ast.Stmt) bool {
	ret, ok := stmt.(*ast.ReturnStmt)
	if !ok {
		return false
	}
	return len(ret.Results) == 0 || (len(ret.Results) == 1 && isIdent(ret.Results[0], "nil"))
}

func isNilCheck(cond ast.Expr, recvVar string, op token.Token) bool {
	bin, ok := cond.(*ast.BinaryExpr)
	if !ok || bin.Op != op {
		return false
	}
	return (isIdent(bin.X, recvVar) && isIdent(bin.Y, "nil")) || (isIdent(bin.Y, recvVar) && isIdent(bin.X, "nil"))
}

func returnsOnly(stmts []ast.Stmt) bool {
	if len(stmts) != 1 {
		return false
	}
	_, ok := stmts[0].(*ast.ReturnStmt)
	return ok
}

func isReceiverOrField(expr ast.Expr, recvVar string) bool {
	if isIdent(expr, recvVar) {
		return true
	}
	if sel, ok := expr.(*ast.SelectorExpr); ok && isIdent(sel.X, recvVar) {
		return true
	}
	return false
}

func isIdent(expr ast.Expr, name string) bool {
	id, ok := expr.(*ast.Ident)
	return ok && id.Name == name
}

func TestPublicCloseLifecycleFixtures(t *testing.T) {
	t.Run("accepts compliant permanent Close and ignores non-Close or unexported", func(t *testing.T) {
		const src = `package fixture

type Owner struct {
	closed bool
	done   chan struct{}
}

// Close permanently disposes the owner and closes done; a closed Owner cannot
// be reused. Safe on a nil receiver and idempotent.
func (o *Owner) Close() {
	if o == nil || o.closed {
		return
	}
	o.closed = true
	if o.done != nil {
		close(o.done)
		o.done = nil
	}
}

type Stream struct {
	closed bool
}

// Close permanently disposes the stream; a closed Stream is not reusable and
// cannot reopen. Safe on a nil receiver and idempotent.
func (s *Stream) Close() error {
	if s == nil || s.closed {
		return nil
	}
	s.closed = true
	return nil
}

type internalHelper struct{}

func (h *internalHelper) Close() {}

type Popover struct{ open bool }

// Dismiss closes the popover.
func (p *Popover) Dismiss() { p.open = false }

// Reset clears transient state.
func (p *Popover) Reset() { p.open = false }
`
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, "good.go", src, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		if errs := checkPublicCloseLifecycle(fset, file); len(errs) != 0 {
			t.Fatalf("unexpected errors on compliant fixture: %v", errs)
		}
	})

	cases := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "trivial SetOpen(false) wrapper",
			src: `package fixture
type Popover struct{}
func (p *Popover) SetOpen(bool) {}
// Close permanently disposes the popover; cannot be reused. Nil-safe and idempotent.
func (p *Popover) Close() { p.SetOpen(false) }
`,
			want: "trivial wrapper around SetOpen(false)",
		},
		{
			name: "nil-guarded Dismiss alias",
			src: `package fixture
type Picker struct{}
func (p *Picker) Dismiss() {}
// Close permanently disposes the picker; cannot be reused. Nil-safe and idempotent.
func (p *Picker) Close() {
	if p != nil {
		p.Dismiss()
	}
}
`,
			want: "trivial wrapper around Dismiss()",
		},
		{
			name: "early-return nil-guarded Reset alias",
			src: `package fixture
type Panel struct{}
func (p *Panel) Reset() {}
// Close permanently disposes the panel; cannot be reused. Nil-safe and idempotent.
func (p *Panel) Close() {
	if p == nil {
		return
	}
	p.Reset()
}
`,
			want: "trivial wrapper around Reset()",
		},
		{
			name: "field-delegating Dismiss wrapper",
			src: `package fixture
type sub struct{}
func (s *sub) Dismiss() {}
type Group struct{ bar sub }
// Close permanently disposes the group; cannot be reused. Nil-safe and idempotent.
func (g *Group) Close() {
	if g != nil {
		g.bar.Dismiss()
	}
}
`,
			want: "trivial wrapper around Dismiss()",
		},
		{
			name: "missing permanent disposal GoDoc",
			src: `package fixture
type State struct{ closed bool }
// Close clears the state; cannot be reused. Nil-safe and idempotent.
func (s *State) Close() {
	if s == nil {
		return
	}
	s.closed = true
}
`,
			want: "must declare permanent disposal semantics",
		},
		{
			name: "missing non-reusable GoDoc",
			src: `package fixture
type State struct{ closed bool }
// Close permanently disposes the state. Nil-safe and idempotent.
func (s *State) Close() {
	if s == nil {
		return
	}
	s.closed = true
}
`,
			want: "cannot be reused",
		},
		{
			name: "reusable phrasing contradicts Close",
			src: `package fixture
type State struct{ closed bool }
// Close permanently disposes the state; cannot be reused, though it can be mounted again. Nil-safe and idempotent.
func (s *State) Close() {
	if s == nil {
		return
	}
	s.closed = true
}
`,
			want: "transient/reusable phrasing",
		},
		{
			name: "missing nil-safe GoDoc",
			src: `package fixture
type State struct{ closed bool }
// Close permanently disposes the state; cannot be reused. Idempotent.
func (s *State) Close() {
	if s == nil {
		return
	}
	s.closed = true
}
`,
			want: "nil-receiver safety",
		},
		{
			name: "missing idempotent GoDoc",
			src: `package fixture
type State struct{ closed bool }
// Close permanently disposes the state; cannot be reused. Safe on nil.
func (s *State) Close() {
	if s == nil {
		return
	}
	s.closed = true
}
`,
			want: "idempotent",
		},
		{
			name: "non-canonical parameter signature",
			src: `package fixture
type State struct{ closed bool }
// Close permanently disposes the state; cannot be reused. Nil-safe and idempotent.
func (s *State) Close(id string) {
	if s != nil {
		s.closed = true
	}
}
`,
			want: "signature Close() or Close() error",
		},
		{
			name: "error-returning Reset wrapper",
			src: `package fixture
type Panel struct{}
func (p *Panel) Reset() {}
// Close permanently disposes the panel; cannot be reused. Nil-safe and idempotent.
func (p *Panel) Close() error {
	p.Reset()
	return nil
}
`,
			want: "trivial wrapper around Reset()",
		},
		{
			name: "nil-guarded error-returning Reset wrapper",
			src: `package fixture
type Panel struct{}
func (p *Panel) Reset() {}
// Close permanently disposes the panel; cannot be reused. Nil-safe and idempotent.
func (p *Panel) Close() error {
	if p == nil {
		return nil
	}
	p.Reset()
	return nil
}
`,
			want: "trivial wrapper around Reset()",
		},
		{
			name: "negative nil phrasing rejected",
			src: `package fixture
type State struct{ closed bool }
// Close permanently disposes the state; cannot be reused. Panics on nil receiver; idempotent.
func (s *State) Close() {
	s.closed = true
}
`,
			want: "nil-receiver safety",
		},
		{
			name: "unsafe on nil phrasing rejected",
			src: `package fixture
type State struct{ closed bool }
// Close permanently disposes the state; cannot be reused. Unsafe on nil receiver; idempotent.
func (s *State) Close() {
	s.closed = true
}
`,
			want: "nil-receiver safety",
		},
		{
			name: "negative idempotency phrasing rejected",
			src: `package fixture
type State struct{ closed bool }
// Close permanently disposes the state; cannot be reused. Safe on nil; not idempotent.
func (s *State) Close() {
	if s == nil {
		return
	}
	s.closed = true
}
`,
			want: "idempotent",
		},
		{
			name: "must not be repeated phrasing rejected",
			src: `package fixture
type State struct{ closed bool }
// Close permanently disposes the state; cannot be reused. Safe on nil; must not be repeated.
func (s *State) Close() {
	if s == nil {
		return
	}
	s.closed = true
}
`,
			want: "idempotent",
		},
		{
			name: "non-canonical return signature",
			src: `package fixture
type State struct{ closed bool }
// Close permanently disposes the state; cannot be reused. Nil-safe and idempotent.
func (s *State) Close() bool {
	if s != nil {
		s.closed = true
	}
	return true
}
`,
			want: "signature Close() or Close() error",
		},
	}

	for _, tc := range cases {
		t.Run("rejects/"+tc.name, func(t *testing.T) {
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "bad.go", tc.src, parser.ParseComments)
			if err != nil {
				t.Fatal(err)
			}
			errs := checkPublicCloseLifecycle(fset, file)
			if len(errs) == 0 {
				t.Fatalf("expected violation containing %q, got none", tc.want)
			}
			if !strings.Contains(strings.Join(errs, "\n"), tc.want) {
				t.Fatalf("violations = %v, want substring %q", errs, tc.want)
			}
		})
	}
}
