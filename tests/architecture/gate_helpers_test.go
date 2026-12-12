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
