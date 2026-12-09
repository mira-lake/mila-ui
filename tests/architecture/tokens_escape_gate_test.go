package architecture_test

import (
	"go/ast"
	"go/types"
	"strings"
	"testing"
)

// Inspect inline callbacks at SDK registration sites. Named callbacks and tokens
// hidden behind interfaces or nested aggregates require separate analysis.
func retainedTokenUses(f productionFile) []*ast.Ident {
	var callbacks []*ast.FuncLit
	retained := map[*ast.FuncLit]bool{}
	for n := range ast.Preorder(f.file) {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			continue
		}
		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok || !methodOn(f.info, sel, mygoUIImportPath, "Element") {
			continue
		}
		switch sel.Sel.Name {
		case "Draw", "DrawOver", "DrawObjects", "OnClick", "OnChange", "OnSubmit", "OnShortcut", "OnPaste", "OnTextKey", "OnUnmount", "ObserveInput", "HandleInput", "HitTest", "CopyData", "DragDataFrom", "Access", "AccessChildren", "ItemKey":
		default:
			continue
		}
		for _, arg := range call.Args {
			lit, ok := ast.Unparen(arg).(*ast.FuncLit)
			if !ok {
				continue
			}
			callbacks = append(callbacks, lit)
			retained[lit] = true
		}
	}
	var hits []*ast.Ident
	for _, lit := range callbacks {
		seen := map[*types.Var]bool{}
		ast.Inspect(lit.Body, func(n ast.Node) bool {
			if nested, ok := n.(*ast.FuncLit); ok && retained[nested] {
				return false
			}
			id, ok := n.(*ast.Ident)
			if !ok {
				return true
			}
			v, ok := f.info.Uses[id].(*types.Var)
			if !ok || seen[v] || v.IsField() || v.Pkg() == nil || v.Parent() == v.Pkg().Scope() || v.Pos() >= lit.Pos() && v.Pos() < lit.End() {
				return true
			}
			if capturesTokens(v.Type()) {
				seen[v] = true
				hits = append(hits, id)
			}
			return true
		})
	}
	return hits
}

func capturesTokens(t types.Type) bool {
	if ptr, ok := types.Unalias(t).(*types.Pointer); ok {
		return namedType(ptr.Elem(), milaThemeImportPath, "Tokens")
	}
	if namedType(t, milaThemeImportPath, "Tokens") {
		return true
	}
	if st, ok := t.Underlying().(*types.Struct); ok {
		for field := range st.Fields() {
			if namedType(field.Type(), milaThemeImportPath, "Tokens") {
				return true
			}
		}
	}
	return false
}

func TestNoEscapingTokensCapture(t *testing.T) {
	src, err := uiSourceFiles()
	if err != nil {
		t.Fatal(err)
	}
	for name, f := range productionFiles(t) {
		if f.info == nil || !(strings.HasPrefix(name, "ui/") || applicationPackage(name)) {
			continue
		}
		for _, id := range retainedTokenUses(f) {
			t.Errorf("%s:%d: retained callback captures %s", name, src.fset.Position(id.Pos()).Line, id.Name)
		}
	}
}

func TestRetainedTokenFixtures(t *testing.T) {
	f := appearanceFixture(t, `import (sdk "github.com/egoist/mygo/ui"; th "github.com/mira-lake/mila-ui/ui/theme")
 func check(e sdk.Element,tok th.Tokens,ptr *th.Tokens){
 type builder struct{th.Tokens}; b:=builder{tok}
 type flatStyle struct{ink sdk.Color}; style:=flatStyle{tok.Text.Primary}
 color:=tok.Text.Primary
 e.Children(func(){_=tok;e.Draw(func(*sdk.Painter,sdk.Rect){_=tok})})
 e.DrawOver(func(*sdk.Painter,sdk.Rect){_=&tok})
 e.OnClick(func(){_=b;_=b;e.Draw(func(*sdk.Painter,sdk.Rect){_=tok;_=tok})})
 e.OnChange(func(){_=ptr})
 e.OnSubmit(func(){_=style;_=color;var tok th.Tokens;_=tok})
 }`)
	var names []string
	for _, id := range retainedTokenUses(f) {
		names = append(names, id.Name)
	}
	if strings.Join(names, ",") != "tok,tok,b,tok,ptr" {
		t.Fatal(names)
	}
}
