package architecture_test

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
	"strings"
	"testing"
)

const rtlStylePath = "github.com/egoist/mygo/style"

var physicalPositionBudgets = map[string]int{
	// Canvas shadows and their hit targets use the same window coordinates.
	"ui/actioncluster/cluster_layout.go:(*clusterLayout).triggerCircle": 1,
	"ui/actioncluster/cluster_layout.go:(*clusterLayout).itemCircle":    1,
	"ui/actioncluster/cluster_layout.go:(*clusterLayout).shortcutBadge": 1,

	"ui/chart/line.go:trendChart":                                   1, // Threshold label.
	"x/composer/inline_pills.go:renderInlineRefHoverTooltip":        1, // Inline reference bounds.
	"ui/diffviewer/hunk_actions.go:(*viewer).hunkBar":               1, // Native gutter coordinates.
	"ui/heatmap/readout.go:renderHeatmapReadout":                    1, // Active canvas cell.
	"ui/heatmap/grid.go:renderHeatmapGrid":                          1, // Month labels on physical columns.
	"ui/imageviewer/flight.go:(*viewerController).mountFlightLayer": 1, // Flying image bounds.
	"ui/markdowneditor/overlays.go:(*view).overlays":                1, // Native caret in window coordinates.
	"ui/motion/panel_reveal.go:appendOverlayAnchorAttrs":            2, // Physical overlay reveal edge.
	"ui/motion/panel_reveal.go:buildPushPanelReveal":                4, // Physical push edge and its probe.
	"x/quotapool/windows.go:(*detail).window":                       1, // Tick on a measured progress track.
	"ui/recorder/anchor.go:recorderAnchor":                          4, // Physical slide anchor and centered glyphs.
	"ui/recorder/recorder.go:stripRecorder":                         6, // Slide direction from physical window bounds.
	"ui/scrollprogress/bar.go:anchorBarEdge":                        2, // Explicit physical bar position.
	"ui/slider/bubble.go:newSliderBubbleController":                 1, // Physical thumb position.
	"ui/terrain/stage.go:(*terrainMotion).stage":                    1, // Projected terrain coordinates.
}
var localeFormatBudgets = map[string]int{}

func gateValue(f productionFile, e ast.Expr) constant.Value {
	if f.info != nil {
		return f.info.Types[e].Value
	}
	return syntaxGateConstant(e, f.importNames(), -1, 0)
}

func argNumber(f productionFile, e ast.Expr, n int64) bool {
	v := gateValue(f, e)
	return v != nil && (v.Kind() == constant.Int || v.Kind() == constant.Float) && constant.Compare(v, token.EQL, constant.MakeInt64(n))
}

func samePosition(f productionFile, a, b ast.Expr) bool {
	x, y := gateValue(f, a), gateValue(f, b)
	if x != nil && y != nil {
		return constant.Compare(x, token.EQL, y)
	}
	if a, ok := ast.Unparen(a).(*ast.Ident); ok {
		return gateBinding(f, a) != nil && gateBinding(f, a) == gateBinding(f, b)
	}
	// ExprString elides function bodies, including distinct reactive offsets.
	for n := range ast.Preorder(a) {
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
	}
	return types.ExprString(a) == types.ExprString(b)
}

// Follow explicitly instantiated attributes and local function bindings.
func positionMember(f productionFile, e ast.Expr) string {
	for range 16 {
		e = ast.Unparen(e)
		if idx, ok := e.(*ast.IndexExpr); ok {
			e = idx.X
			continue
		}
		if id, ok := e.(*ast.Ident); ok && id.Obj != nil {
			e = syntaxBindingValue(id)
			if e == nil {
				break
			}
			continue
		}
		if f.info != nil {
			if sel, ok := e.(*ast.SelectorExpr); ok && f.info.Selections[sel] != nil {
				return ""
			}
		}
		return gateMember(f, e, rtlStylePath)
	}
	return ""
}

func windowMethod(f productionFile, s *ast.SelectorExpr) bool {
	if sdkMethod(f, s, "Context") {
		return true
	}
	if f.info != nil {
		return false
	}
	x := s.X
	for range 16 {
		switch v := ast.Unparen(x).(type) {
		case *ast.CallExpr:
			return gateMember(f, v.Fun, mygoUIImportPath) == "Current"
		case *ast.Ident:
			x = syntaxBindingValue(v)
		default:
			return false
		}
	}
	return false
}

func hiddenPosition(f productionFile, parents []ast.Node) bool {
	for i := len(parents) - 1; i >= 0; i-- {
		switch n := parents[i].(type) {
		case *ast.ParenExpr, *ast.SelectorExpr:
		case *ast.CallExpr:
			sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
			if !ok || !sdkMethod(f, sel, "Element") {
				return false
			}
			if sel.Sel.Name == "AccessHidden" && len(n.Args) == 1 {
				v := gateValue(f, n.Args[0])
				return v != nil && v.Kind() == constant.Bool && constant.BoolVal(v)
			}
		default:
			return false
		}
	}
	return false
}

// Only credit a shared probe style when every reference reaches a hidden
// element. A helper may forward its parameter directly to that element.
func hiddenStyleBindings(files map[string]productionFile) map[types.Object]bool {
	type uses struct {
		count, hidden int
		params        []types.Object
	}
	refs := map[types.Object]*uses{}
	for _, f := range files {
		if f.info == nil {
			continue
		}
		ast.PreorderStack(f.file, nil, func(n ast.Node, parents []ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok || len(parents) == 0 {
				return true
			}
			obj, ok := f.info.Uses[id].(*types.Var)
			if !ok || obj.Exported() || !namedType(obj.Type(), sdkRuntimePath+"/internal/styleattr", "Attr") {
				return true
			}
			if refs[obj] == nil {
				refs[obj] = &uses{}
			}
			u := refs[obj]
			u.count++
			call, ok := parents[len(parents)-1].(*ast.CallExpr)
			if !ok {
				return true
			}
			if gateSelector(call.Fun, "Style") != nil && hiddenPosition(f, parents) {
				u.hidden++
			} else if fn, ok := calledObject(call.Fun, f.info).(*types.Func); ok && !fn.Signature().Variadic() {
				params := fn.Signature().Params()
				for i, arg := range call.Args {
					if arg == id && i < params.Len() {
						u.params = append(u.params, params.At(i))
					}
				}
			}
			return true
		})
	}
	hidden := map[types.Object]bool{}
	for obj, u := range refs {
		count := u.hidden
		for _, param := range u.params {
			if p := refs[param]; p != nil && p.count == p.hidden {
				count++
			}
		}
		hidden[obj] = count == u.count
	}
	return hidden
}

func centeredPosition(f productionFile, attr *ast.CallExpr) bool {
	switch positionMember(f, attr.Fun) {
	case "TranslatePercent":
		return len(attr.Args) == 2 && argNumber(f, attr.Args[0], -50)
	case "Pose":
		if len(attr.Args) != 1 {
			return false
		}
		if lit, ok := ast.Unparen(attr.Args[0]).(*ast.CompositeLit); ok {
			for _, field := range lit.Elts {
				if kv, ok := field.(*ast.KeyValueExpr); ok && types.ExprString(kv.Key) == "XPercent" && argNumber(f, kv.Value, -50) {
					return true
				}
			}
		}
	}
	return false
}

// Keep sibling attributes together. In particular, two branches of a
// Dynamic binding may return different placements for the same element.
func symmetricPosition(f productionFile, call *ast.CallExpr, parents []ast.Node, hidden map[types.Object]bool) bool {
	var attrs []ast.Expr
	i := len(parents) - 1
	for i >= 0 {
		if _, ok := parents[i].(*ast.ParenExpr); !ok {
			break
		}
		i--
	}
	if i < 0 {
		return false
	}
	switch group := parents[i].(type) {
	case *ast.CompositeLit:
		if _, ok := group.Type.(*ast.ArrayType); !ok {
			return false
		}
		attrs = group.Elts
	case *ast.CallExpr:
		sel := gateSelector(group.Fun, "Style")
		if sel == nil && gateSelector(group.Fun, "BaseStyle") == nil && positionMember(f, group.Fun) != "Of" && types.ExprString(group.Fun) != "append" {
			return false
		}
		attrs = group.Args
	default:
		return false
	}
	var left, right, width, height ast.Expr
	for _, arg := range attrs {
		attr, ok := ast.Unparen(arg).(*ast.CallExpr)
		if !ok || len(attr.Args) == 0 {
			continue
		}
		v := attr.Args[0]
		switch positionMember(f, attr.Fun) {
		case "Left":
			if left != nil {
				return false
			}
			left = v
		case "Right":
			if right != nil {
				return false
			}
			right = v
		case "Width":
			width = v
		case "Height":
			height = v
		case "Size":
			width, height = v, v
			if len(attr.Args) == 2 {
				height = attr.Args[1]
			}
		}
		if centeredPosition(f, attr) {
			return true
		}
	}
	// A returning Dynamic attribute shares the transform of its enclosing
	// Style call, but a nested element in a builder does not.
	if i >= 5 && left != nil && right == nil {
		ret, _ := parents[i-1].(*ast.ReturnStmt)
		lit, _ := parents[i-3].(*ast.FuncLit)
		dyn, _ := parents[i-4].(*ast.CallExpr)
		outer, _ := parents[i-5].(*ast.CallExpr)
		if ret != nil && lit != nil && dyn != nil && positionMember(f, dyn.Fun) == "Dynamic" && outer != nil && gateSelector(outer.Fun, "Style") != nil {
			for _, arg := range outer.Args {
				if attr, ok := ast.Unparen(arg).(*ast.CallExpr); ok && centeredPosition(f, attr) {
					return true
				}
			}
		}
	}
	if left != nil && right != nil {
		// Auto clears the opposite inset when a binding switches sides.
		return samePosition(f, left, right) || positionMember(f, call.Args[0]) == "Auto"
	}
	if left == nil || !argNumber(f, left, 0) || width == nil {
		return false
	}
	if positionMember(f, width) == "Fill" {
		return true
	}
	if pct, ok := ast.Unparen(width).(*ast.CallExpr); ok && positionMember(f, pct.Fun) == "Percent" && len(pct.Args) == 1 && argNumber(f, pct.Args[0], 100) {
		return true
	}
	small := func(e ast.Expr) bool { return e != nil && (argNumber(f, e, 0) || argNumber(f, e, 1)) }
	if !small(width) || !small(height) {
		return false
	}
	if f.info != nil && i > 0 {
		if spec, ok := parents[i-1].(*ast.ValueSpec); ok && len(spec.Names) == 1 && hidden[f.info.Defs[spec.Names[0]]] {
			return true
		}
	}
	return hiddenPosition(f, parents[:i+1])
}

// A direction read cannot establish which inset it affects. Logical edges
// use InsetStart and InsetEnd. Count physical coordinates even when their
// values come from a memo or the enclosing function also handles RTL.
func physicalPositions(f productionFile, d ast.Decl, hidden map[types.Object]bool) int {
	total := 0
	ast.PreorderStack(d, nil, func(n ast.Node, parents []ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok || len(c.Args) != 1 {
			return true
		}
		switch positionMember(f, c.Fun) {
		case "Left", "Right":
			if !symmetricPosition(f, c, parents, hidden) {
				total++
			}
		}
		return true
	})
	return total
}

func TestRTLPhysicalPositioning(t *testing.T) {
	actual := map[string]int{}
	files := publicGateFiles(t)
	hidden := hiddenStyleBindings(files)
	for name, f := range files {
		declarationNodes(f.file, func(symbol string, d ast.Decl) {
			if n := physicalPositions(f, d, hidden); n > 0 {
				actual[name+":"+symbol] += n
			}
		})
	}
	checkGateBudget(t, actual, physicalPositionBudgets)
}

func localeProblems(f productionFile, d ast.Decl) (literal, branch int) {
	// Record bindings in source order so a later unrelated assignment does
	// not retroactively change the source of an earlier use.
	type localeAssignment struct {
		pos    token.Pos
		source bool
	}
	sources := map[any][]localeAssignment{}
	var locale func(ast.Expr) bool
	locale = func(e ast.Expr) bool {
		switch e := ast.Unparen(e).(type) {
		case *ast.Ident:
			assignments := sources[gateBinding(f, e)]
			for i := len(assignments) - 1; i >= 0; i-- {
				if assignments[i].pos < e.Pos() {
					return assignments[i].source
				}
			}
		case *ast.CallExpr:
			if s := gateSelector(e.Fun, "Locale"); s != nil && windowMethod(f, s) {
				return true
			}
			if len(e.Args) == 1 && gateMember(f, e.Fun, mygoUIImportPath) == "Untrack" {
				if sel := gateSelector(e.Args[0], "Locale"); sel != nil && windowMethod(f, sel) {
					return true
				}
			}
			if len(e.Args) == 1 {
				switch gateMember(f, e.Fun, "strings") {
				case "TrimSpace", "ToLower", "ToUpper":
					return locale(e.Args[0])
				}
			}
		}
		return false
	}
	gatePairs(d, func(lhs, rhs ast.Expr) {
		if key := gateBinding(f, lhs); key != nil {
			sources[key] = append(sources[key], localeAssignment{rhs.End(), locale(rhs)})
		}
	})
	language := func(e ast.Expr) bool {
		v := gateValue(f, e)
		if v == nil || v.Kind() != constant.String {
			return false
		}
		switch strings.ToLower(constant.StringVal(v)) {
		case "en", "en-", "zh":
			return true
		}
		return false
	}

	for n := range ast.Preorder(d) {
		switch e := n.(type) {
		case *ast.BasicLit:
			if e.Kind == token.STRING {
				if s, err := strconv.Unquote(e.Value); err == nil && s == "zh-Hans" {
					literal++
				}
			}
		case *ast.BinaryExpr:
			if (e.Op == token.EQL || e.Op == token.NEQ) && (locale(e.X) && language(e.Y) || locale(e.Y) && language(e.X)) {
				branch++
			}
		case *ast.CallExpr:
			if len(e.Args) != 2 {
				continue
			}
			switch gateMember(f, e.Fun, "strings") {
			case "HasPrefix":
				if locale(e.Args[0]) && language(e.Args[1]) {
					branch++
				}
			case "EqualFold":
				if locale(e.Args[0]) && language(e.Args[1]) || locale(e.Args[1]) && language(e.Args[0]) {
					branch++
				}
			}
		case *ast.SwitchStmt:
			if !locale(e.Tag) {
				continue
			}
			for _, clause := range e.Body.List {
				for _, test := range clause.(*ast.CaseClause).List {
					if language(test) {
						branch++
					}
				}
			}
		}
	}
	return literal, branch
}

func TestNoHardcodedLocaleBranches(t *testing.T) {
	actual := map[string]int{}
	for name, f := range publicGateFiles(t) {
		declarationNodes(f.file, func(symbol string, d ast.Decl) {
			literals, branches := localeProblems(f, d)
			key := name + ":" + symbol
			if literals > 0 {
				t.Errorf("%s hardcodes a default locale", key)
			}
			if branches > 0 {
				actual[key] += branches
			}
		})
	}
	checkGateBudget(t, actual, localeFormatBudgets)
}

func TestRTLAndLocaleFixtures(t *testing.T) {
	fixtureTracks(t, `import (sdk "github.com/egoist/mygo/ui"; . "github.com/egoist/mygo/ui"; s "github.com/egoist/mygo/style"; str "strings")
 type custom struct{}
 func (custom) Left(int){}
 func rtlLayout(e sdk.Element, rtl bool){e.Style(s.Left(42))}
 func f(c *sdk.Context,e sdk.Element,x float32){
  sdk.Box().Style(s.Left(0),s.Width(s.Percent(100)))
  e.Style(s.Left(x),s.Right(x))
  e.Style(s.Left(0),s.Size(1,1)).IgnoreInput(true).AccessHidden(true)
  e.Style(s.Left(x),s.TranslatePercent(-50,0))
  e.Style(s.Right(x))
  e.Style(s.Left(0),s.Size(1,1))
  custom{}.Left(1)
  _=sdk.Untrack(c.Locale)=="zh"
  _=c.Locale()=="en"
  _=str.HasPrefix(c.Locale(),"en")
  _=str.HasPrefix("text","en")
  loc:=c.Locale()
  _=loc=="en"
  _=str.HasPrefix(str.ToLower(loc),"zh")
  prefix:=str.TrimSpace(str.ToUpper(loc))
  _=str.HasPrefix(prefix,"EN-")
  loc="text"
  _=loc=="en"
  local:=struct{RightToLeft bool}{RightToLeft:true}
  _=local.RightToLeft
  _="zh-Hans"
 }
 func dotMirrored(e Element){_=RightToLeft;e.Style(s.Left(2))}
 func unrelated(c *sdk.Context,e sdk.Element){_=c.Direction();e.Style(s.Left(2))}
 func window(e Element){c:=sdk.Current();_=c.Direction();e.Style(s.Left(2));_=c.Locale()=="zh"}
 func active(e Element){_=sdk.Current().Direction();e.Style(s.Right(1));_=sdk.Current().Locale()=="en"}

 `, func(t *testing.T, f productionFile) {
		positions, literals, branches := 0, 0, 0
		declarationNodes(f.file, func(_ string, d ast.Decl) {
			positions += physicalPositions(f, d, nil)
			l, b := localeProblems(f, d)
			literals += l
			branches += b
		})
		if positions != 7 || literals != 1 || branches != 8 {
			t.Errorf("positions, literals, branches = %d, %d, %d", positions, literals, branches)
		}
	})
}

func TestRTLAttributeFixtures(t *testing.T) {
	fixtureTracks(t, `import (u "github.com/egoist/mygo/ui"; . "github.com/egoist/mygo/style")
 type local struct{}
 func(local) Direction() bool { return true }
 func safe(e u.Element) {
  e.Style(Left(0),Width(Fill))
  e.Style(Left(0),Width(1),Height(1)).PassThrough(true).AccessHidden(true)
  e.Style(InsetStart(3),InsetEnd(4))
  e.Style(Dynamic(func() Attr{return Of(Left(50))}),Pose(Transform{XPercent:-50}))
  e.Style(Of(Left(1),Right(1)))
  _=[]Attr{Left(3),Right(3)}
 }
 func fixed(e u.Element){
  _=local{}.Direction()
  e.Style(Direction(Horizontal),Right(2))
  l:=Left[float32]
  e.Style(l(2))
  e.Style(Left(0),Width(1),Height(1)).AccessHidden(false)
  e.Style(Left(3),Right(Auto))
 }
 func offsets(e u.Element){
  e.Style(Left(func()Length{return Px(2)}),Right(func()Length{return Px(4)}))
 }
 func branches(e u.Element, flag bool){
  e.Style(Dynamic(func()Attr{if flag{return Left(1)};return Right(1)}))
 }
 `, func(t *testing.T, f productionFile) {
		want := map[string]int{"safe": 0, "fixed": 4, "offsets": 2, "branches": 2}
		declarationNodes(f.file, func(symbol string, d ast.Decl) {
			if got := physicalPositions(f, d, nil); got != want[symbol] {
				t.Errorf("%s physical positions = %d, want %d", symbol, got, want[symbol])
			}
		})
	})
}

func TestRTLSharedProbeStyles(t *testing.T) {
	files := packageFixture(t, `import s "github.com/egoist/mygo/style"
 var hidden=s.Of(s.Left(0),s.Size(1))
 var forwarded=s.Of(s.Left(0),s.Size(0))
 var mixed=s.Of(s.Left(0),s.Size(1))
 var unused=s.Of(s.Left(0),s.Size(1))
 var wide=s.Of(s.Left(0),s.Size(8))
 `, `import ("github.com/egoist/mygo/ui";s "github.com/egoist/mygo/style")
 func mount(a s.Attr){ui.Box().Style(a).AccessHidden(true)}
 func render(){ui.Box().Style(hidden).AccessHidden(true); mount(forwarded);mount(mixed);ui.Box().Style(mixed);mount(wide)}`)
	hidden := hiddenStyleBindings(map[string]productionFile{"style": files[0], "view": files[1]})
	want := map[string]int{"mixed": 1, "unused": 1, "wide": 1}
	declarationNodes(files[0].file, func(symbol string, d ast.Decl) {
		if got := physicalPositions(files[0], d, hidden); got != want[symbol] {
			t.Errorf("%s physical positions = %d, want %d", symbol, got, want[symbol])
		}
	})
}

func TestRTLReactiveCoordinates(t *testing.T) {
	fixtureTracks(t, `import (u "github.com/egoist/mygo/ui";s "github.com/egoist/mygo/style")
 type spec struct{rtl bool}
 type geometry struct{x, y float32}
 func fixed(rtl bool) geometry {return geometry{x:5}}
 func measure(rtl bool) geometry {if rtl{return geometry{8,1}};return geometry{2,1}}
 func positions(input spec,e u.Element) {
  g:=u.NewMemo(func()geometry{return measure(input.rtl)})
  e.Style(s.Left(g.Get().y))
  e.Style(s.Left(measure(false).x))
  e.Style(s.Left(fixed(input.rtl).x))
  e.Style(s.Left(5))
 }
 func unrelated(r u.Reader[bool],e u.Element){
  e.Style(s.Dynamic(func()s.Attr{rtl:=r.Get();if rtl{return s.Left(4)};return s.Right(4)}))
  e.Style(s.Left(5))
 }
 func unequal(c *u.Context) s.Attr{
  if c.Direction()==u.RightToLeft{return s.Left(4)}
  return s.Right(5)
 }
 func mirrored(r u.Reader[bool])s.Attr{
  if r.Get(){return s.InsetStart(4)}
  return s.InsetEnd(4)
 }
 `, func(t *testing.T, f productionFile) {
		want := map[string]int{"positions": 4, "unrelated": 3, "unequal": 2}
		declarationNodes(f.file, func(symbol string, d ast.Decl) {
			if got := physicalPositions(f, d, nil); got != want[symbol] {
				t.Errorf("%s physical positions = %d, want %d", symbol, got, want[symbol])
			}
		})
	})
}
