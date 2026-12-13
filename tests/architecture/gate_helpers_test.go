package architecture_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"iter"
	"strconv"
	"strings"
	"testing"
)

func fixtureTracks(t *testing.T, src string, check func(*testing.T, productionFile)) {
	f := appearanceFixture(t, src)
	for _, track := range []struct {
		name string
		file productionFile
	}{
		{"typed", f}, {"syntax", newProductionFile(f.file, nil)},
	} {
		t.Run(track.name, func(t *testing.T) { check(t, track.file) })
	}
}

func checkGateBudget[T comparable](t *testing.T, actual, allowed map[string]T) {
	t.Helper()
	for _, problem := range symbolDifferences(actual, allowed) {
		t.Error(problem)
	}
}

func gateMember(f productionFile, expr ast.Expr, path string) string {
	if f.info == nil {
		return syntaxImportMember(expr, f.importNames(), path)
	}
	obj := calledObject(ast.Unparen(expr), f.info)
	if obj != nil && obj.Pkg() != nil && obj.Pkg().Path() == path {
		return obj.Name()
	}
	return ""
}

func sdkMethod(f productionFile, sel *ast.SelectorExpr, name string) bool {
	return sdkMethodWithPackage(f, nil, sel, name)
}

func sdkMethodWithPackage(f productionFile, pkg *syntaxPackageIndex, sel *ast.SelectorExpr, name string) bool {
	if f.info != nil {
		return methodOn(f.info, sel, mygoUIImportPath, name)
	}
	imports := f.importNames()
	if syntaxSDKType(sel.X, imports, name, 0) {
		return true
	}
	if name == "Context" && syntaxContextKeyCall(pkg, f.file, sel.X, imports, 0) {
		return true
	}
	return syntaxPromotedSDKMethodWithPackage(pkg, f.file, pkg.receiverType(sel.X, 0), sel.Sel.Name, imports, name, 0)
}

func sdkMethodInPackage(f productionFile, indexes []*syntaxPackageIndex, sel *ast.SelectorExpr, name string) bool {
	if f.info != nil || len(indexes) == 0 {
		return sdkMethodWithPackage(f, nil, sel, name)
	}
	for _, pkg := range indexes {
		if sdkMethodWithPackage(f, pkg, sel, name) {
			return true
		}
	}
	return false
}

func gateBinding(f productionFile, expr ast.Expr) any {
	return radiusBinding(f, expr)
}

func gatePairs(root ast.Node, visit func(ast.Expr, ast.Expr)) {
	for n := range ast.Preorder(root) {
		gatePairsAt(n, visit)
	}
}

func gatePairsAt(n ast.Node, visit func(ast.Expr, ast.Expr)) {
	switch s := n.(type) {
	case *ast.AssignStmt:
		if s.Tok != token.ASSIGN && s.Tok != token.DEFINE {
			return
		}
		if len(s.Lhs) == len(s.Rhs) {
			for i, lhs := range s.Lhs {
				visit(lhs, s.Rhs[i])
			}
		}
	case *ast.ValueSpec:
		if len(s.Names) == len(s.Values) {
			for i, lhs := range s.Names {
				visit(lhs, s.Values[i])
			}
		}
	}
}

func gateSelector(expr ast.Expr, name string) *ast.SelectorExpr {
	s, _ := ast.Unparen(expr).(*ast.SelectorExpr)
	if s != nil && s.Sel.Name == name {
		return s
	}
	return nil
}

func eventField(name string) bool {
	return len(name) > 2 && strings.HasPrefix(name, "On") && name[2] >= 'A' && name[2] <= 'Z'
}

func gateUnderlying(f productionFile, expr ast.Expr) types.Type {
	if f.info != nil {
		if typ := f.info.TypeOf(expr); typ != nil {
			return typ.Underlying()
		}
	}
	return nil
}

// syntaxDeclType follows local type declarations in an inactive file.
func syntaxDeclType(expr ast.Expr) ast.Expr {
	for range 16 {
		id, ok := ast.Unparen(expr).(*ast.Ident)
		if !ok || id.Obj == nil {
			return ast.Unparen(expr)
		}
		decl, ok := id.Obj.Decl.(*ast.TypeSpec)
		if !ok {
			return id
		}
		expr = decl.Type
	}
	return expr
}

func sdkMethodExpression(f productionFile, sel *ast.SelectorExpr, name string) bool {
	if f.info != nil {
		selection := f.info.Selections[sel]
		return selection != nil && selection.Kind() == types.MethodExpr
	}
	return syntaxMethodExpression(f, sel, name)
}

func knownSyntaxReceiver(expr ast.Expr) bool {
	if syntaxReceiverType(expr, 0) != nil {
		return true
	}
	switch e := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return e.Obj != nil
	case *ast.StarExpr:
		return knownSyntaxReceiver(e.X)
	}
	return false
}

// referenceExpressions yields each qualified reference once and skips field names.
func referenceExpressions(root ast.Node) iter.Seq[ast.Expr] {
	return func(yield func(ast.Expr) bool) {
		skipped := map[*ast.Ident]bool{}
		for n := range ast.Preorder(root) {
			switch x := n.(type) {
			case *ast.SelectorExpr:
				skipped[x.Sel] = true
				if !yield(x) {
					return
				}
			case *ast.KeyValueExpr:
				if id, ok := x.Key.(*ast.Ident); ok {
					skipped[id] = true
				}
			case *ast.Ident:
				if !skipped[x] && !yield(x) {
					return
				}
			}
		}
	}
}

// packageFixture loads files together so cross-file references exercise the
// same semantic and syntax-only boundaries as production variants.
func packageFixture(t *testing.T, sources ...string) []productionFile {
	t.Helper()
	set := token.NewFileSet()
	var files []*ast.File
	for i, src := range sources {
		f, err := parser.ParseFile(set, "fixture"+strconv.Itoa(i)+".go", "package fixture\n"+src, 0)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	_, exports := listGoPackages(t, repoRoot(t))
	conf := types.Config{Importer: newExportImporter(set, exports)}
	info := newTypeInfo()
	if _, err := conf.Check("fixture", set, files, info); err != nil {
		t.Fatal(err)
	}
	var out []productionFile
	for _, f := range files {
		out = append(out, newProductionFile(f, info))
	}
	return out
}

const milaPropImportPath = milaUIPrefix + "prop"

// isPropAlias reports whether expr denotes ui/prop.Text or ui/prop.Bool on
// either the typed or syntax-only track.
func isPropAlias(f productionFile, expr ast.Expr) bool {
	return propAliasKind(f, expr) != ""
}

func propAliasKind(f productionFile, expr ast.Expr) string {
	if expr == nil {
		return ""
	}
	expr = ast.Unparen(expr)
	if f.info != nil {
		if typ := f.info.TypeOf(expr); typ != nil {
			for a, ok := typ.(*types.Alias); ok; a, ok = a.Rhs().(*types.Alias) {
				if obj := a.Obj(); obj != nil && obj.Pkg() != nil && obj.Pkg().Path() == milaPropImportPath {
					if obj.Name() == "Text" || obj.Name() == "Bool" {
						return obj.Name()
					}
				}
			}
		}
		if name := gateMember(f, expr, milaPropImportPath); name == "Text" || name == "Bool" {
			return name
		}
		return ""
	}
	resolved := syntaxDeclType(expr)
	if name := gateMember(f, resolved, milaPropImportPath); name == "Text" || name == "Bool" {
		return name
	}
	return ""
}

// returnsUIElement reports whether call returns github.com/egoist/mygo/ui.Element
// (either as its sole result or as the first element of a tuple result).
func returnsUIElement(f productionFile, call *ast.CallExpr) bool {
	if call == nil {
		return false
	}
	if f.info != nil {
		typ := f.info.TypeOf(call)
		if typ == nil {
			return false
		}
		if tup, ok := typ.(*types.Tuple); ok {
			if tup.Len() == 0 {
				return false
			}
			typ = tup.At(0).Type()
		}
		return sdkType(typ, "Element")
	}
	return syntaxReturnsUIElement(f, call, 0)
}

func funcDeclReturnsUIElement(f productionFile, decl *ast.FuncDecl) bool {
	if decl == nil || decl.Type == nil || decl.Type.Results == nil || len(decl.Type.Results.List) == 0 {
		return false
	}
	if f.info != nil {
		if fn, ok := f.info.Defs[decl.Name].(*types.Func); ok {
			sig := fn.Signature()
			for i := range sig.Results().Len() {
				if sdkType(sig.Results().At(i).Type(), "Element") {
					return true
				}
			}
			return false
		}
	}
	for _, res := range decl.Type.Results.List {
		if isSyntaxUIElementType(f, res.Type) {
			return true
		}
	}
	return false
}

func isSyntaxUIElementType(f productionFile, expr ast.Expr) bool {
	expr = ast.Unparen(expr)
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = ast.Unparen(star.X)
	}
	return gateMember(f, syntaxDeclType(expr), mygoUIImportPath) == "Element"
}

func syntaxReturnsUIElement(f productionFile, call *ast.CallExpr, depth int) bool {
	if call == nil || depth > 16 {
		return false
	}
	fun := ast.Unparen(call.Fun)
	switch idx := fun.(type) {
	case *ast.IndexExpr:
		fun = ast.Unparen(idx.X)
	case *ast.IndexListExpr:
		fun = ast.Unparen(idx.X)
	}
	switch gateMember(f, fun, mygoUIImportPath) {
	case "Box", "Row", "Column", "Stack", "Text", "Button", "ButtonBase", "ScrollView",
		"Spacer", "Canvas", "Image", "Icon", "Themed", "Overlay", "Popup", "Tooltip",
		"TextField", "TextArea", "CheckBox", "Switch", "Slider", "Progress", "Divider",
		"Spinner", "Menu", "Popover":
		return true
	}
	if id, ok := fun.(*ast.Ident); ok && id.Obj != nil {
		if decl, ok := id.Obj.Decl.(*ast.FuncDecl); ok {
			return funcDeclReturnsUIElement(f, decl)
		}
	}
	sel, ok := fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	switch sel.Sel.Name {
	case "Style", "Children", "Disabled", "Hidden", "Label", "Description", "Tooltip",
		"Role", "Key", "OnClick", "OnHover", "OnPress", "OnKey", "OnFocus", "OnBlur",
		"PassThrough", "DimDisabled", "Checked", "Selected", "Focusable", "Cursor",
		"HitTest", "Draw", "DrawOver", "Ref", "ID":
		if inner, ok := ast.Unparen(sel.X).(*ast.CallExpr); ok {
			return syntaxReturnsUIElement(f, inner, depth+1)
		}
		if recv := syntaxReceiverType(sel.X, 0); recv != nil {
			return isSyntaxUIElementType(f, recv)
		}
	}
	return false
}

func TestGateHelpersPropAliasAndReturnsUIElement(t *testing.T) {
	// Test isPropAlias on both typed (with Go 1.27 *types.Alias) and syntax tracks.
	fset := token.NewFileSet()
	propFile, err := parser.ParseFile(fset, "prop.go", `package prop
type Text = func() string
type Bool = func() bool
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	propPkg, err := (&types.Config{}).Check(milaPropImportPath, fset, []*ast.File{propFile}, nil)
	if err != nil {
		t.Fatal(err)
	}
	useFile, err := parser.ParseFile(fset, "use.go", `package use
import p "github.com/mira-lake/mila-ui/ui/prop"
type LocalText = p.Text
type Opts struct {
	Label p.Text
	Busy  p.Bool
	Alias LocalText
	Plain func() string
}
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := newTypeInfo()
	if _, err := (&types.Config{Importer: mapPackageImporter{milaPropImportPath: propPkg}}).Check("use", fset, []*ast.File{useFile}, info); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name string
		pf   productionFile
	}{
		{"typed", newProductionFile(useFile, info)},
		{"syntax", newProductionFile(useFile, nil)},
	} {
		t.Run("isPropAlias/"+tc.name, func(t *testing.T) {
			got := map[string]bool{}
			ast.Inspect(useFile, func(n ast.Node) bool {
				st, ok := n.(*ast.StructType)
				if !ok {
					return true
				}
				for _, field := range st.Fields.List {
					for _, id := range field.Names {
						got[id.Name] = isPropAlias(tc.pf, field.Type)
					}
				}
				return false
			})
			want := map[string]bool{"Label": true, "Busy": true, "Alias": true, "Plain": false}
			for field, w := range want {
				if got[field] != w {
					t.Errorf("%s: isPropAlias(%s) = %t, want %t", tc.name, field, got[field], w)
				}
			}
		})
	}

	// Test returnsUIElement on both typed and syntax tracks.
	fixtureTracks(t, `import "github.com/egoist/mygo/ui"
func makeBox() ui.Element { return ui.Box() }
func makeInt() int { return 42 }
func sample() {
	_ = ui.Button("ok").Label("ok")
	_ = makeBox()
	_ = makeInt()
}
`, func(t *testing.T, f productionFile) {
		hits := 0
		ast.Inspect(f.file, func(n ast.Node) bool {
			fn, ok := n.(*ast.FuncDecl)
			if !ok || fn.Name.Name != "sample" {
				return true
			}
			for _, stmt := range fn.Body.List {
				assign, ok := stmt.(*ast.AssignStmt)
				if !ok || len(assign.Rhs) != 1 {
					continue
				}
				call, ok := assign.Rhs[0].(*ast.CallExpr)
				if ok && returnsUIElement(f, call) {
					hits++
				}
			}
			return false
		})
		if hits != 2 {
			t.Fatalf("returnsUIElement matched %d calls in sample(), want 2", hits)
		}
	})
}
