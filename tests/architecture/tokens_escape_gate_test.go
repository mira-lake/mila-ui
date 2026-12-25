package architecture_test

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"path"
	"slices"
	"strings"
	"testing"
)

const (
	themeStylePath            = "github.com/egoist/mygo/style"
	ruleEscapingTokensCapture = "escaping_tokens_capture"
)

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

type tokenUseKind uint8

const (
	tokenUseUnrelated tokenUseKind = iota
	tokenUseOverwrite
	tokenUseEquality
	tokenUseEscape
)

func selectionTraversesTokenSnapshot(sel *types.Selection) bool {
	if sel == nil || len(sel.Index()) <= 1 {
		return false
	}
	cur := sel.Recv()
	for _, fieldIdx := range sel.Index()[:len(sel.Index())-1] {
		u := types.Unalias(cur)
		if ptr, ok := u.(*types.Pointer); ok {
			u = types.Unalias(ptr.Elem())
		}
		st, ok := u.Underlying().(*types.Struct)
		if !ok || fieldIdx < 0 || fieldIdx >= st.NumFields() {
			return false
		}
		cur = st.Field(fieldIdx).Type()
		if tokenSnapshot(cur) {
			return true
		}
	}
	return false
}

func classifyTokenCaptureUse(f productionFile, v *types.Var, id *ast.Ident, parents []ast.Node) tokenUseKind {
	var cur ast.Expr = id
	curType := v.Type()
	parentIdx := len(parents) - 1

	// When the captured variable is a container rather than *theme.Tokens itself,
	// follow struct field selections to filter out accesses to unrelated fields
	// while retaining whole-value escapes (method receivers, args, returns) and
	// any path reaching a token snapshot.
	if !tokenSnapshot(curType) {
		for parentIdx >= 0 {
			switch p := parents[parentIdx].(type) {
			case *ast.ParenExpr:
				cur = p
				parentIdx--
				continue
			case *ast.StarExpr:
				cur = p
				if t := f.info.TypeOf(p); t != nil {
					curType = t
				}
				parentIdx--
				continue
			case *ast.SelectorExpr:
				if p.X != cur {
					goto doneFields
				}
				sel := f.info.Selections[p]
				if sel == nil || sel.Kind() != types.FieldVal {
					goto doneFields
				}
				if selectionTraversesTokenSnapshot(sel) {
					return tokenUseEscape
				}
				cur = p
				if t := f.info.TypeOf(p); t != nil {
					curType = t
				}
				parentIdx--
				if tokenSnapshot(curType) {
					return tokenUseEscape
				}
				continue
			}
			break
		}
	doneFields:
		if !capturesTokens(curType) {
			return tokenUseUnrelated
		}
	}

	// Skip enclosing parentheses around the direct variable reference when
	// classifying dynamic deduplication cache comparisons and overwrites.
	expr := cur
	idx := parentIdx
	for idx >= 0 {
		if p, ok := parents[idx].(*ast.ParenExpr); ok {
			expr = p
			idx--
			continue
		}
		break
	}
	if cur == id && idx >= 0 {
		switch p := parents[idx].(type) {
		case *ast.AssignStmt:
			if p.Tok == token.ASSIGN && slices.Contains(p.Lhs, expr) {
				return tokenUseOverwrite
			}
		case *ast.BinaryExpr:
			if (p.Op == token.EQL || p.Op == token.NEQ) && (p.X == expr || p.Y == expr) {
				return tokenUseEquality
			}
		}
	}
	return tokenUseEscape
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
	type varUseSummary struct {
		firstHit  *ast.Ident
		hasEscape bool
		hasEq     bool
		hasWrite  bool
	}
	var hits []*ast.Ident
	for _, lit := range callbacks {
		order := []*types.Var{}
		byVar := map[*types.Var]*varUseSummary{}
		ast.PreorderStack(lit.Body, nil, func(n ast.Node, parents []ast.Node) bool {
			if nested, ok := n.(*ast.FuncLit); ok && retained[nested] {
				return false
			}
			id, ok := n.(*ast.Ident)
			if !ok {
				return true
			}
			v, ok := f.info.Uses[id].(*types.Var)
			if !ok || v.IsField() || v.Pkg() == nil || v.Parent() == v.Pkg().Scope() || v.Pos() >= lit.Pos() && v.Pos() < lit.End() {
				return true
			}
			if !capturesTokens(v.Type()) {
				return true
			}
			kind := classifyTokenCaptureUse(f, v, id, parents)
			if kind == tokenUseUnrelated {
				return true
			}
			sum := byVar[v]
			if sum == nil {
				sum = &varUseSummary{}
				byVar[v] = sum
				order = append(order, v)
			}
			switch kind {
			case tokenUseEscape:
				sum.hasEscape = true
				if sum.firstHit == nil {
					sum.firstHit = id
				}
			case tokenUseEquality:
				sum.hasEq = true
				if sum.firstHit == nil {
					sum.firstHit = id
				}
			case tokenUseOverwrite:
				sum.hasWrite = true
			}
			return true
		})
		for _, v := range order {
			sum := byVar[v]
			if sum.hasEscape || (sum.hasEq && !sum.hasWrite) {
				hits = append(hits, sum.firstHit)
			}
		}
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
	return capturesTokensSeen(t, map[types.Type]bool{})
}

func capturesTokensSeen(t types.Type, seen map[types.Type]bool) bool {
	if t == nil {
		return false
	}
	if tokenSnapshot(t) {
		return true
	}
	u := types.Unalias(t)
	if seen[u] {
		return false
	}
	seen[u] = true
	if ptr, ok := u.(*types.Pointer); ok {
		return capturesTokensSeen(ptr.Elem(), seen)
	}
	const reactive = "github.com/egoist/mygo/internal/reactive"
	if namedType(u, reactive, "Signal") || namedType(u, reactive, "Memo") {
		return false
	}
	if st, ok := u.Underlying().(*types.Struct); ok {
		for field := range st.Fields() {
			if capturesTokensSeen(field.Type(), seen) {
				return true
			}
		}
	}
	return false
}

func TestNoEscapingTokensCapture(t *testing.T) {
	fset := productionFileSet(t)
	files := productionFiles(t)
	counts := map[string]int{}
	details := map[string][]string{}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		f := files[name]
		if f.info == nil || !(isPublicRelPath(name) || strings.HasPrefix(name, "internal/uishared/") || applicationPackage(name)) {
			continue
		}
		pkg := path.Dir(name)
		for _, id := range retainedTokenUses(f) {
			counts[pkg]++
			details[pkg] = append(details[pkg], fmt.Sprintf("%s %s", posLabel(fset, name, id.Pos()), id.Name))
		}
	}
	checkCountRatchet(t, ruleEscapingTokensCapture, counts, details)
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

func TestRetainedTokenNestedAndPointerFixtures(t *testing.T) {
	f := appearanceFixture(t, `import (
 sdk "github.com/egoist/mygo/ui"
 s "github.com/egoist/mygo/style"
 th "github.com/mira-lake/mila-ui/ui/theme"
)
 type leaf struct { tok *th.Tokens }
 type outer struct { inner *leaf }
 type cycle struct { next *cycle; ink s.Color }
 type leafAlias = *leaf
 type reactiveBox struct { sig *sdk.Signal[*th.Tokens]; memo *sdk.Memo[*leaf] }
 func check(e sdk.Element, p *leaf, nested outer, alias leafAlias, safe *cycle, box *reactiveBox) {
  e.OnClick(func() {
   _ = p
   _ = nested
   _ = alias
   _ = safe
   _ = box
  })
 }`)
	var names []string
	for _, id := range retainedTokenUses(f) {
		names = append(names, id.Name)
	}
	if got, want := strings.Join(names, ","), "p,nested,alias"; got != want {
		t.Fatalf("captures = %s, want %s", got, want)
	}
}

func TestRetainedTokenFieldPathAndDedupFixtures(t *testing.T) {
	f := appearanceFixture(t, `import (
 sdk "github.com/egoist/mygo/ui"
 s "github.com/egoist/mygo/style"
 th "github.com/mira-lake/mila-ui/ui/theme"
)
 type holder struct {
  cachedTok *th.Tokens
  count int
  ink s.Color
 }
 func (h *holder) touch() {}
 type emb struct { th.Tokens; label string }
 func check(e sdk.Element, reader sdk.Reader[*th.Tokens], h *holder, em emb) {
  sdk.OnCleanup(func() {
   h.count = 0
   h.ink = s.Color{}
  })
  e.Draw(func(*sdk.Painter, sdk.Rect) {
   h.touch()
  })
  e.OnClick(func() {
   _ = h.cachedTok.Text.Primary
  })
  e.DrawOver(func(*sdk.Painter, sdk.Rect) {
   _ = em.label
  })
  e.OnChange(func() {
   _ = em.Text.Primary
  })
  lastTok := reader.Peek()
  sdk.Watch(reader.Get, func(next, _ *th.Tokens) {
   if next == lastTok {
    return
   }
   lastTok = next
   _ = next.Text.Primary
  })
  staleTok := reader.Peek()
  sdk.Watch(reader.Get, func(next, _ *th.Tokens) {
   if next == staleTok {
    return
   }
   _ = next.Text.Primary
  })
  leakyTok := reader.Peek()
  sdk.Watch(reader.Get, func(next, _ *th.Tokens) {
   if next == leakyTok {
    return
   }
   leakyTok = next
   _ = leakyTok.Text.Primary
  })
 }`)
	var names []string
	for _, id := range retainedTokenUses(f) {
		names = append(names, id.Name)
	}
	if got, want := strings.Join(names, ","), "h,h,em,staleTok,leakyTok"; got != want {
		t.Fatalf("captures = %s, want %s", got, want)
	}
}
