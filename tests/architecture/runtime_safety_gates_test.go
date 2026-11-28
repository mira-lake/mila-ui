package architecture_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"testing"
)

// namedType matches the declaring package even when the source imports an alias.
func namedType(typ types.Type, path, name string) bool {
	if typ == nil {
		return false
	}
	n, ok := types.Unalias(typ).(*types.Named)
	return ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == path && n.Obj().Name() == name
}

func handleType(typ types.Type) bool {
	if typ == nil {
		return false
	}
	if p, ok := types.Unalias(typ).(*types.Pointer); ok {
		return namedType(p.Elem(), mygoUIImportPath, "Painter")
	}
	return namedType(typ, mygoUIImportPath, "Element")
}

func exprObject(expr ast.Expr, info *types.Info) types.Object {
	id, ok := ast.Unparen(expr).(*ast.Ident)
	if !ok {
		return nil
	}
	return info.ObjectOf(id)
}

func handleCall(call *ast.CallExpr, info *types.Info) *ast.SelectorExpr {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	method := info.Selections[sel]
	if method != nil && method.Kind() == types.MethodVal && handleType(method.Recv()) {
		return sel
	}
	return nil
}

func backgroundHandles(node ast.Node, info *types.Info) []token.Pos {
	var hits []token.Pos
	for n := range ast.Preorder(node) {
		g, ok := n.(*ast.GoStmt)
		if !ok {
			continue
		}
		if sel := handleCall(g.Call, info); sel != nil {
			hits = append(hits, sel.Pos())
			continue
		}
		closure, ok := ast.Unparen(g.Call.Fun).(*ast.FuncLit)
		if !ok {
			continue
		}
		ast.Inspect(closure.Body, func(n ast.Node) bool {
			if _, nested := n.(*ast.FuncLit); nested {
				return false
			}
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if sel := handleCall(call, info); sel != nil {
				// Parameters precede the body. Local bindings, including shadows, begin inside it.
				if v, ok := exprObject(sel.X, info).(*types.Var); ok && (v.Pos() < closure.Body.Pos() || v.Pos() > closure.End()) {
					hits = append(hits, sel.Pos())
				}
			}
			return true
		})
	}
	return hits
}

func TestNoGoroutineActiveUIHandles(t *testing.T) {
	for path, f := range productionFiles(t) {
		if f.info != nil {
			for _, pos := range backgroundHandles(f.file, f.info) {
				t.Errorf("%s: background use of active UI handle at offset %d", path, pos-f.file.FileStart)
			}
		}
	}
}

func textKeySource(expr ast.Expr, info *types.Info) bool {
	if call, ok := ast.Unparen(expr).(*ast.CallExpr); ok && len(call.Args) == 1 && info.Types[call.Fun].IsType() {
		if _, ok := info.TypeOf(call).Underlying().(*types.Interface); ok {
			return textKeySource(call.Args[0], info)
		}
	}
	return namedType(info.TypeOf(expr), mygoUIImportPath, "TextKey")
}

func composingCapability(expr ast.Expr, info *types.Info) bool {
	if expr == nil || info.TypeOf(expr) == nil {
		return false
	}
	iface, ok := info.TypeOf(expr).Underlying().(*types.Interface)
	if !ok {
		return false
	}
	for m := range iface.Methods() {
		if m.Name() == "Composing" {
			sig := m.Signature()
			return sig.Params().Len() == 0 && sig.Results().Len() == 1 && types.Identical(sig.Results().At(0).Type(), types.Typ[types.Bool])
		}
	}
	return false
}

func keyProbes(node ast.Node, info *types.Info) int {
	count := 0
	for n := range ast.Preorder(node) {
		switch v := n.(type) {
		case *ast.TypeAssertExpr:
			if textKeySource(v.X, info) && composingCapability(v.Type, info) {
				count++
			}
		case *ast.TypeSwitchStmt:
			var expr ast.Expr
			switch a := v.Assign.(type) {
			case *ast.ExprStmt:
				expr = a.X
			case *ast.AssignStmt:
				expr = a.Rhs[0]
			}
			if !textKeySource(expr.(*ast.TypeAssertExpr).X, info) {
				continue
			}
			for _, item := range v.Body.List {
				for _, typ := range item.(*ast.CaseClause).List {
					if composingCapability(typ, info) {
						count++
					}
				}
			}
		case *ast.CallExpr:
			if sel, ok := ast.Unparen(v.Fun).(*ast.SelectorExpr); ok && sel.Sel.Name == "Composing" && info.Selections[sel] != nil && namedType(info.Selections[sel].Recv(), mygoUIImportPath, "TextKey") {
				count++
			}
		}
	}
	return count
}

// flowValue records the editor and slot for a preedit sample, or the source of a timestamp.
type flowValue struct {
	kind         string
	editor, slot types.Object
}
type flowBindings struct {
	locals            map[types.Object]flowValue
	combined, written map[flowValue]bool
}
type runtimeFlow struct {
	flowBindings
	info    *types.Info
	matched map[flowValue]bool
	clocks  []token.Pos
}

func (b flowBindings) clone() flowBindings {
	return flowBindings{maps.Clone(b.locals), maps.Clone(b.combined), maps.Clone(b.written)}
}

// Keep facts established on both paths after a conditional.
func intersectFacts[K, V comparable](facts, other map[K]V) {
	maps.DeleteFunc(facts, func(k K, v V) bool { w, ok := other[k]; return !ok || v != w })
}

func calledObject(expr ast.Expr, info *types.Info) types.Object {
	switch e := ast.Unparen(expr).(type) {
	case *ast.IndexExpr:
		return calledObject(e.X, info)
	case *ast.SelectorExpr:
		return info.Uses[e.Sel]
	default:
		return exprObject(expr, info)
	}
}

func composerReceiver(sel *ast.SelectorExpr, info *types.Info) bool {
	selection := info.Selections[sel]
	if selection == nil {
		return false
	}
	typ := types.Unalias(selection.Recv())
	if ptr, ok := typ.(*types.Pointer); ok {
		typ = ptr.Elem()
	}
	return namedType(typ, milaUIPrefix+"composer", "State")
}

func (f *runtimeFlow) value(expr ast.Expr) flowValue {
	switch e := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return f.locals[f.info.ObjectOf(e)]
	case *ast.StarExpr:
		if slot := f.value(e.X); slot.kind == "slot" && !f.written[slot] {
			slot.kind = "previous"
			return slot
		}
	case *ast.SelectorExpr:
		if e.Sel.Name == "lastEscapeStopAt" && composerReceiver(e, f.info) {
			return flowValue{kind: "deadline"}
		}
	case *ast.CallExpr:
		obj := calledObject(e.Fun, f.info)
		if packageFunction(obj, "time", "Now") {
			return flowValue{kind: "wall"}
		}
		if packageFunction(obj, mygoUIImportPath, "Local") && len(e.Args) > 0 && types.Identical(f.info.TypeOf(e), types.NewPointer(types.Typ[types.Bool])) {
			if owner := exprObject(e.Args[0], f.info); owner != nil && namedType(owner.Type(), mygoUIImportPath, "Element") {
				return flowValue{kind: "slot", editor: owner}
			}
		}
		if sel, ok := e.Fun.(*ast.SelectorExpr); ok && f.info.Selections[sel] != nil {
			if sel.Sel.Name == "Add" && namedType(f.info.TypeOf(sel.X), "time", "Time") {
				return f.value(sel.X)
			}
			if sel.Sel.Name == "Composing" && namedType(f.info.TypeOf(sel.X), mygoUIImportPath, "Element") {
				if owner := exprObject(sel.X, f.info); owner != nil {
					return flowValue{kind: "current", editor: owner}
				}
			}
		}
	}
	return flowValue{}
}

func (f *runtimeFlow) checkClock(c *ast.CallExpr) {
	if len(c.Args) != 1 {
		return
	}
	arg := f.value(c.Args[0]).kind
	obj := calledObject(c.Fun, f.info)
	bad := arg == "deadline" && (packageFunction(obj, "time", "Since") || packageFunction(obj, "time", "Until"))
	if sel, ok := c.Fun.(*ast.SelectorExpr); ok && f.info.Selections[sel] != nil {
		switch sel.Sel.Name {
		case "EscapeStopArmed":
			bad = arg == "wall" && composerReceiver(sel, f.info)
		case "Before", "After", "Equal", "Sub":
			recv := f.value(sel.X).kind
			bad = (recv == "wall" && arg == "deadline" || recv == "deadline" && arg == "wall") && namedType(f.info.TypeOf(sel.X), "time", "Time")
		}
	}
	if bad {
		f.clocks = append(f.clocks, c.Pos())
	}
}

func (f *runtimeFlow) assign(lhs ast.Expr, value flowValue) {
	if ptr, ok := lhs.(*ast.StarExpr); ok {
		if slot := f.value(ptr.X); slot.kind == "slot" && value.kind == "current" && slot.editor == value.editor {
			f.written[slot] = true
			if f.combined[slot] {
				f.matched[slot] = true
			}
		}
	} else if obj := exprObject(lhs, f.info); obj != nil {
		if value.kind == "slot" && value.slot == nil {
			value.slot = obj
		}
		f.locals[obj] = value
	} else if f.value(lhs).kind == "deadline" && value.kind == "wall" {
		f.clocks = append(f.clocks, lhs.Pos())
	}
}

func (f *runtimeFlow) scan(root ast.Node) {
	if root == nil {
		return
	}
	ast.Inspect(root, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.IfStmt:
			// Only values common to both exits have unconditional provenance.
			f.scan(n.Init)
			f.scan(n.Cond)
			before := f.flowBindings.clone()
			f.scan(n.Body)
			then := f.flowBindings
			f.flowBindings = before
			f.scan(n.Else)
			intersectFacts(f.locals, then.locals)
			intersectFacts(f.combined, then.combined)
			intersectFacts(f.written, then.written)
			return false
		case *ast.CallExpr:
			f.checkClock(n)
		case *ast.BinaryExpr:
			if n.Op == token.LOR {
				a, b := f.value(n.X), f.value(n.Y)
				if a.kind == "previous" {
					a, b = b, a
				}
				if a.kind == "current" && b.kind == "previous" && a.editor == b.editor {
					b.kind = "slot"
					f.combined[b] = true
					if f.written[b] {
						f.matched[b] = true
					}
				}
			}
		case *ast.AssignStmt:
			if len(n.Lhs) == len(n.Rhs) {
				values := make([]flowValue, len(n.Rhs))
				for i, r := range n.Rhs {
					f.scan(r)
					values[i] = f.value(r)
				}
				for i, l := range n.Lhs {
					f.assign(l, values[i])
				}
				return false
			}
		case *ast.ValueSpec:
			if len(n.Names) == len(n.Values) {
				for i, id := range n.Names {
					f.assign(id, f.value(n.Values[i]))
				}
			}
		}
		return true
	})
}

func runtimeFindings(node ast.Node, info *types.Info) (latches int, clocks []token.Pos) {
	for n := range ast.Preorder(node) {
		var body *ast.BlockStmt
		switch d := n.(type) {
		case *ast.FuncDecl:
			body = d.Body
		case *ast.FuncLit:
			body = d.Body
		}
		if body == nil {
			continue
		}
		f := runtimeFlow{info: info, matched: map[flowValue]bool{}, flowBindings: flowBindings{locals: map[types.Object]flowValue{}, combined: map[flowValue]bool{}, written: map[flowValue]bool{}}}
		f.scan(body)
		clocks = append(clocks, f.clocks...)
		latches += len(f.matched)
	}
	return
}

func TestIMECompositionContracts(t *testing.T) {
	allowed := 0
	for path, f := range productionFiles(t) {
		if f.info == nil {
			continue
		}
		for _, decl := range f.file.Decls {
			probes := keyProbes(decl, f.info)
			if path == "internal/uishared/overlay/input.go" && namedFunction(decl, "TextKeyComposingState") {
				allowed += probes
			} else if probes != 0 {
				t.Errorf("%s: %d direct TextKey probes", path, probes)
			}
		}
		if n, _ := runtimeFindings(f.file, f.info); n != 0 {
			t.Errorf("%s: %d two-frame IME latches", path, n)
		}
	}
	if allowed != 1 {
		t.Errorf("TextKeyComposingState has %d capability probes, want 1", allowed)
	}
}

func TestNoWallClockOnUIDeadlines(t *testing.T) {
	for path, f := range productionFiles(t) {
		if f.info != nil {
			_, hits := runtimeFindings(f.file, f.info)
			for _, pos := range hits {
				t.Errorf("%s: wall clock on UI deadline at offset %d", path, pos-f.file.FileStart)
			}
		}
	}
}

type fixtureImports map[string]*types.Package

func (i fixtureImports) Import(path string) (*types.Package, error) {
	if pkg := i[path]; pkg != nil {
		return pkg, nil
	}
	return nil, fmt.Errorf("unknown fixture import %q", path)
}

func runtimeFixture(t *testing.T, path, src string) (*ast.File, *types.Info) {
	t.Helper()
	fset := token.NewFileSet()
	_, exports := listGoPackages(t, repoRoot(t))
	timePkg, err := newExportImporter(fset, exports).Import("time")
	if err != nil {
		t.Fatal(err)
	}
	imports := fixtureImports{"time": timePkg}
	check := func(path, src string) (*ast.File, *types.Info, *types.Package) {
		t.Helper()
		file, err := parser.ParseFile(fset, "fixture.go", src, 0)
		if err != nil {
			t.Fatal(err)
		}
		info := newTypeInfo()
		conf := types.Config{Importer: imports}
		pkg, err := conf.Check(path, fset, []*ast.File{file}, info)
		if err != nil {
			t.Fatal(err)
		}
		return file, info, pkg
	}
	_, _, imports[mygoUIImportPath] = check(mygoUIImportPath, `package ui
type Element struct{}
func(Element) Focus(){}
func(Element) Focused()bool{return false}
func(Element) ID()int{return 0}
func(Element) Bounds(){}
func(Element) Composing()bool{return false}
type Painter struct{}
func(*Painter) Fill(int){}
type Services struct{}
func(Services) Invalidate(){}
func Local[T any](Element,string,func()T)*T{return nil}
type TextKey struct{}
func(TextKey) Composing()bool{return false}
func Overlay(int,func()){}
`)
	_, _, imports["example.org/ui"] = check("example.org/ui", `package ui
func Overlay(int,func()){}
`)
	file, info, _ := check(path, src)
	return file, info
}

func TestRuntimeSafetyFixtures(t *testing.T) {
	const header = `package composer
import("time";"github.com/egoist/mygo/ui")
type State struct{lastEscapeStopAt time.Time}
func(*State)EscapeStopArmed(time.Time){}
type clock struct{}
func(clock) Now()time.Time{return time.Time{}}
func work(int){}
func check(e, other ui.Element,p *ui.Painter,k ui.TextKey,service ui.Services,s *State,c clock,ev struct{Time time.Time},now time.Time){
`
	for _, tc := range []struct {
		name, body                       string
		handles, probes, latches, clocks int
	}{
		{"direct handle", "go e.Focus()", 1, 0, 0, 0},
		{"captured handles", "go func(){e.Bounds();p.Fill(1)}()", 2, 0, 0, 0},
		{"parameter handle", "go func(el ui.Element){el.Focused()}(e)", 1, 0, 0, 0},
		{"safe worker", "id:=e.ID();go work(id);go work(e.ID());go func(){e:=ui.Element{};e.Bounds();service.Invalidate(); _=other==(ui.Element{})}()", 0, 0, 0, 0},
		{"probe assertion", "_,_=any(k).(interface{Composing()bool})", 0, 1, 0, 0},
		{"probe switch", "switch interface{}(k).(type){case interface{Composing()bool}:}", 0, 1, 0, 0},
		{"probe method", "k.Composing();e.Composing()", 0, 1, 0, 0},
		{"two frames", "slot:=ui.Local(e,\"mark\",func()bool{return false});cur:=e.Composing();previous:=*slot; gate:=previous||cur;*slot=cur;_=gate", 0, 0, 1, 0},
		{"explicit latch", "slot:=ui.Local[bool](e,\"mark\",func()bool{return false});cur:=e.Composing(); gate:=cur||*slot;*slot=cur;_=gate", 0, 0, 1, 0},
		{"write before sample", "slot:=ui.Local(e,\"mark\",func()bool{return false});cur:=e.Composing();*slot=cur;_=cur||*slot", 0, 0, 0, 0},
		{"separate paths", "slot:=ui.Local(e,\"mark\",func()bool{return false});cur:=e.Composing();if e.Focused(){_=cur||*slot}else{*slot=cur}", 0, 0, 0, 0},
		{"different editors", "slot:=ui.Local(other,\"mark\",func()bool{return false});cur:=e.Composing();_=cur||*slot;*slot=cur", 0, 0, 0, 0},
		{"event driven", "marked:=e.Composing();hadPreedit:=marked;marked=false;_=hadPreedit||marked;tracker:=struct{marked bool}{};tracker.marked=e.Composing()", 0, 0, 0, 0},
		{"wall alias", "stamp:=time.Now();alias:=stamp;s.EscapeStopArmed(alias)", 0, 0, 0, 1},
		{"conditional source", "stamp:=time.Now();if k.Composing(){stamp=c.Now()};s.EscapeStopArmed(stamp)", 0, 1, 0, 0},
		{"UI callback", "go func(){_ = func(){e.Bounds()}}()", 0, 0, 0, 0},
		{"wall offset", "stamp:=time.Now().Add(time.Second);s.EscapeStopArmed(stamp)", 0, 0, 0, 1},
		{"deadline comparisons", "time.Now().Sub(s.lastEscapeStopAt);v:=s.lastEscapeStopAt;_=time.Until(v);_=time.Since(v);v.Equal(time.Now())", 0, 0, 0, 4},
		{"UI clocks", "s.EscapeStopArmed(c.Now());s.EscapeStopArmed(ev.Time);time.Now().After(now)", 0, 0, 0, 0},
		{"public fallback", "if now.IsZero(){now=time.Now()};_=now.Sub(s.lastEscapeStopAt)", 0, 0, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, info := runtimeFixture(t, milaUIPrefix+"composer", header+tc.body+"}")
			l, c := runtimeFindings(f, info)
			if h, p := len(backgroundHandles(f, info)), keyProbes(f, info); h != tc.handles || p != tc.probes || l != tc.latches || len(c) != tc.clocks {
				t.Fatalf("got handles/probes/latches/clocks %d/%d/%d/%d, want %d/%d/%d/%d", h, p, l, len(c), tc.handles, tc.probes, tc.latches, tc.clocks)
			}
		})
	}
}
