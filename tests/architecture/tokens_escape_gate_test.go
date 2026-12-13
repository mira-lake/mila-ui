package architecture_test

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"testing"
)

const themeStylePath = "github.com/egoist/mygo/style"

// Follow local aliases of registrations and callback literals. Leave arbitrary
// function calls alone: a factory's arguments run before registration.
func themeBinding(expr ast.Expr) ast.Expr {
	for range 16 {
		switch x := ast.Unparen(expr).(type) {
		case *ast.Ident:
			value := syntaxBindingValue(x)
			if value == nil {
				return x
			}
			expr = value
		case *ast.IndexExpr:
			expr = x.X
		case *ast.IndexListExpr:
			expr = x.X
		default:
			return x
		}
	}
	return expr
}

// Resolve callback values at each use. A straight-line overwrite replaces
// the previous value. A conditional write leaves both paths possible.
func themeCallbackBindings(f productionFile, root ast.Node) (map[ast.Expr][]ast.Expr, map[ast.Expr]bool) {
	values := map[any][]ast.Expr{}
	uses := map[ast.Expr][]ast.Expr{}
	defs := map[ast.Expr]bool{}
	type assignment struct {
		key     any
		sources []ast.Expr
	}
	var pending []assignment
	ast.PreorderStack(root, nil, func(n ast.Node, parents []ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if current, known := values[gateBinding(f, id)]; known {
				uses[id] = current
			}
			return true
		}
		pending = pending[:0]
		gatePairsAt(n, func(lhs, rhs ast.Expr) {
			key := gateBinding(f, lhs)
			if key == nil {
				return
			}
			rhs = ast.Unparen(rhs)
			var sources []ast.Expr
			if _, ok := rhs.(*ast.FuncLit); ok || gateSelector(rhs, "Theme") != nil {
				sources = []ast.Expr{rhs}
			} else if copy, ok := values[gateBinding(f, rhs)]; ok {
				sources = copy
				defs[rhs] = true
			} else if _, tracked := values[key]; !tracked {
				return
			}
			pending = append(pending, assignment{key, sources})
			defs[ast.Unparen(lhs)] = true
		})
		for _, a := range pending {
			next := a.sources
			if old := values[a.key]; len(old) > 0 && conditionalThemeWrite(a.key, parents) {
				next = slices.Clone(old)
				for _, src := range a.sources {
					if !slices.Contains(next, src) {
						next = append(next, src)
					}
				}
			}
			values[a.key] = next
		}
		return true
	})
	return uses, defs
}

func conditionalThemeWrite(key any, parents []ast.Node) bool {
	obj, ok := key.(interface{ Pos() token.Pos })
	if !ok {
		return true
	}
	for i := len(parents) - 1; i >= 0; i-- {
		switch parents[i].(type) {
		case *ast.BlockStmt, *ast.CaseClause, *ast.CommClause, *ast.ForStmt, *ast.IfStmt:
			return obj.Pos() < parents[i].Pos()
		}
	}
	return false
}

type themeCallbackKind int

const (
	immediateThemeCall themeCallbackKind = iota
	liveThemeCallback
	deferredThemeBuild
)

// A deferred branch can retain an outer snapshot, but its body still builds
// once per mount. Children and Untrack execute synchronously in the caller.
func themeCallback(f productionFile, call *ast.CallExpr, arg int) themeCallbackKind {
	fn := themeBinding(call.Fun)
	if gateMember(f, fn, themeStylePath) != "" {
		return liveThemeCallback
	}
	switch gateMember(f, fn, milaThemeImportPath) {
	case "Style", "Color":
		return liveThemeCallback
	}
	switch member := stateSDKMember(f, fn); member {
	case "NewMemo", "NewMemoFunc", "Effect", "Watch", "WatchFunc", "OnCleanup", "OnFrame",
		"Text", "Themed", "Dynamic":
		return liveThemeCallback
	case "Show", "DynamicOn", "For", "List", "GridView", "Table", "Tree", "TreeBase", "OutlineTable":
		// Show with a bool and For with a slice build synchronously. A
		// virtual list retains its row builder even for a fixed slice.
		switch gateUnderlying(f, call.Args[0]).(type) {
		case *types.Basic:
			if member == "Show" {
				return immediateThemeCall
			}
		case *types.Slice:
			if member == "For" {
				return immediateThemeCall
			}
		}
		if arg == 0 {
			return liveThemeCallback
		}
		return deferredThemeBuild
	}
	sel, ok := fn.(*ast.SelectorExpr)
	if !ok {
		return immediateThemeCall
	}
	name := sel.Sel.Name
	if (name == "Post" || name == "After") && themeContextMethod(f, nil, sel) {
		return liveThemeCallback
	}
	if eventField(name) {
		if sdkMethod(f, sel, "TextInputElement") || sdkMethod(f, sel, "TextAreaElement") || sdkMethod(f, sel, "OneTimeCodeElement") {
			return liveThemeCallback
		}
	}
	if sdkMethod(f, sel, "Element") {
		if eventField(name) {
			return liveThemeCallback
		}
		switch name {
		case "Draw", "DrawOver", "ObserveInput", "HitTest", "Measure", "CopyData", "DragFrom", "DragDataFrom",
			"Access", "AccessChildren", "OverlayShortcut", "MaterialFunc", "Disabled", "Hidden", "Label",
			"Checked", "Selected", "Description", "Tooltip", "Invalid", "PassThrough", "IgnoreInput", "AccessHidden":
			return liveThemeCallback
		}
	}
	return immediateThemeCall
}

// Inspect directly registered closures. Tokens hidden behind interfaces or
// nested aggregates require separate analysis.
func retainedTokenUses(f productionFile) []*ast.Ident {
	var callbacks []*ast.FuncLit
	retained := map[*ast.FuncLit]bool{}
	locals, _ := themeCallbackBindings(f, f.file)
	for n := range ast.Preorder(f.file) {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			continue
		}
		for i, arg := range call.Args {
			values, known := locals[ast.Unparen(arg)]
			if !known {
				lit, ok := themeBinding(arg).(*ast.FuncLit)
				if !ok {
					continue
				}
				values = []ast.Expr{lit}
			}
			if themeCallback(f, call, i) == immediateThemeCall {
				continue
			}
			for _, value := range values {
				if lit, ok := value.(*ast.FuncLit); ok && !retained[lit] {
					callbacks = append(callbacks, lit)
					retained[lit] = true
				}
			}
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

func tokenSnapshot(t types.Type) bool {
	if ptr, ok := types.Unalias(t).(*types.Pointer); ok {
		return namedType(ptr.Elem(), milaThemeImportPath, "Tokens")
	}
	return namedType(t, milaThemeImportPath, "Tokens")
}

func capturesTokens(t types.Type) bool {
	if tokenSnapshot(t) {
		return true
	}
	if st, ok := t.Underlying().(*types.Struct); ok {
		for field := range st.Fields() {
			if tokenSnapshot(field.Type()) {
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
	f := appearanceFixture(t, `import (sdk "github.com/egoist/mygo/ui"; s "github.com/egoist/mygo/style"; th "github.com/mira-lake/mila-ui/ui/theme")
 func check(e sdk.Element,tok th.Tokens,ptr *th.Tokens){
 type builder struct{th.Tokens}; b:=builder{tok}
 type flatStyle struct{ink s.Color}; style:=flatStyle{tok.Text.Primary}
 color:=tok.Text.Primary
 e.Children(func(){_=tok;e.Draw(func(*sdk.Painter,sdk.Rect){_=tok})})
 e.DrawOver(func(*sdk.Painter,sdk.Rect){_=&tok})
 e.OnClick(func(){_=b;_=b;e.Draw(func(*sdk.Painter,sdk.Rect){_=tok;_=tok})})
 e.OnChange(func(){_=ptr})
 sdk.TextInput(sdk.NewSignal("")).OnSubmit(func(){_=style;_=color;var tok th.Tokens;_=tok})
 }`)
	var names []string
	for _, id := range retainedTokenUses(f) {
		names = append(names, id.Name)
	}
	if strings.Join(names, ",") != "tok,tok,b,tok,ptr" {
		t.Fatal(names)
	}
}

func TestRetainedTokenBindings(t *testing.T) {
	f := appearanceFixture(t, `import (
 m "github.com/mira-lake/mila-ui/internal/uishared/mount"
 sdk "github.com/egoist/mygo/ui"
 s "github.com/egoist/mygo/style"
 th "github.com/mira-lake/mila-ui/ui/theme"
 )
 type other struct{}
 func (other) OnClick(func()) {}
 type snapshot = *th.Tokens
 func check(e sdk.Element, in *sdk.TextInputElement, param snapshot) {
  reader := th.TokensOf()
  mounted := reader.Peek()
  value := *mounted
  box := struct{ T snapshot }{mounted}
  e.Children(func(){ _=param })
  _=sdk.Untrack(func() snapshot { return param })
  other{}.OnClick(func(){ _=param })
  e.Draw(func(p *sdk.Painter, r sdk.Rect){
   now := th.TokensPtrFor(p.Theme())
   _=now; _=reader.Peek()
  })
  e.Style(s.Dynamic(func() s.Attr {
   return s.Font(reader.Get().Typography.MonoFont)
  }))
  e.Style(s.TextColor(func() s.Color {return mounted.Text.Primary}))
  sdk.NewMemo[s.Color](func() s.Color {return value.Text.Primary})
  sdk.Watch(reader.Get, func(local, _ snapshot){_=local; _=box})
  sdk.OnCleanup(func(){_=param})
  in.OnSubmit(func(){_=mounted})
  e.ObserveInput(func(sdk.InputEvent){_=value})
  sdk.Show(sdk.NewSignal(true), func(){_=param})
  sdk.Show(true, func(){_=value})
  sdk.For([]int{1}, func(i int)int{_=value;return i}, func(int){_=param})
  sdk.For(func()[]int{return []int{1}}, func(i int)int{_=mounted;return i}, func(int){_=reader.Peek()})
  sdk.List([]int{1}, func(i int)int{_=box;return i}, func(int,sdk.ListRow){_=param})
  m.Session[int](func()(int,bool){_=value;return 1,true},func(int){_=param})
  paint:=func(*sdk.Painter,sdk.Rect){_=value}
  draw:=e.Draw
  draw(paint)
  var later func()
  later = func(){_=mounted}
  indirect:=later
  sdk.Current().Post(indirect)
  sdk.Effect(func(){
   current:=reader.Get()
   e.OnClick(func(){_=current;_=current})
  })
 }`)
	var names []string
	for _, id := range retainedTokenUses(f) {
		names = append(names, id.Name)
	}
	if got, want := strings.Join(names, ","), "mounted,value,box,param,mounted,value,param,mounted,box,param,value,param,value,mounted,current"; got != want {
		t.Errorf("captures = %s, want %s", got, want)
	}
}

func TestRetainedTokenCallbackReassignment(t *testing.T) {
	for _, test := range []struct {
		body string
		want int
	}{
		{"later(); later=func(){}; indirect:=later; c.Post(indirect)", 0},
		{"indirect:=later; later=func(){}; c.Post(indirect)", 1},
		{"later(); later=func(){}; c.Post(later)", 0},
		{"c.Post(later); later=func(){}", 1},
		{"if cond {later=func(){}}; indirect:=later; c.Post(indirect)", 1},
		{"if cond {later=func(){}}; later=func(){}; c.Post(later)", 0},
	} {
		t.Run(test.body, func(t *testing.T) {
			f := appearanceFixture(t, `import (sdk "github.com/egoist/mygo/ui"; th "github.com/mira-lake/mila-ui/ui/theme")
 func check(c *sdk.Context,mounted *th.Tokens,cond bool) {
  var later func()
  later=func(){_=mounted}
  `+test.body+"\n}")
			if got := len(retainedTokenUses(f)); got != test.want {
				t.Fatalf("retained captures = %d, want %d", got, test.want)
			}
		})
	}
}
