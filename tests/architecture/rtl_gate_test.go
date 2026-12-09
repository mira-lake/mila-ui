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

var physicalPositionBudgets = map[string]int{
	"ui/recorder/recorder.go:Recorder":                                 8, // Follows the slide direction selected from physical window bounds.
	"ui/actioncluster/cluster.go:buildLiquidOverlay":                   2, // Positions canvas layers in the overlay viewport.
	"ui/actioncluster/cluster.go:buildOverlayItems":                    3, // Positions native hit targets at measured canvas centers.
	"ui/chart/threshold.go:placeThresholds":                            1, // Places the label on the chart stage.
	"ui/composer/inline_pills.go:renderInlineRefHoverTooltip":          1, // Follows the measured inline reference bounds.
	"ui/composer/queue_preview_panel.go:renderOrchHoverPreviewOverlay": 1, // Tracks the preview anchor in overlay coordinates.
	"ui/diffviewer/hunk_actions.go:diffStickyHunkBar":                  1, // Aligns to native diff gutter coordinates.
	"ui/heatmap/heatmap.go:(*heatmapMotion).renderReadout":             1, // Anchors to the active canvas cell.
	"ui/heatmap/heatmap.go:renderHeatmapMonths":                        1, // Aligns labels to physical grid columns.
	"ui/imageviewer/viewer.go:renderViewerFlightLayer":                 1, // Matches the physical bounds of the flying image.
	"ui/markdowneditor/overlays.go:renderOverlays":                     1, // Follows the native caret in window coordinates.
	"ui/motion/panel.go:anchorEdgeFlushBox":                            3, // Uses the physical panel reveal edge.
	"ui/motion/panel.go:anchorOverlayEdge":                             2, // Uses the physical panel reveal edge.
	"ui/motion/panel.go:anchorPushLayer":                               2, // Uses the physical panel reveal edge.
	"ui/quotapool/card.go:renderWindowRow":                             1, // Positions a tick on the measured progress track.
	"ui/quotapool/rail_popover.go:renderRailPopover":                   1, // Places the clamped popover in viewport coordinates.
	"ui/recorder/anchor.go:recorderAnchor":                             2, // Centers square glyphs in a physical glyph box.
	"ui/scrollprogress/bar.go:anchorBarEdge":                           2, // Follows the explicit physical bar position.
	"ui/slider/bubble.go:renderSliderBubble":                           1, // Follows the physical slider thumb.
	"ui/terrain/terrain.go:terrainStage":                               3, // Places labels at projected terrain coordinates.
}
var localeFormatBudgets = map[string]int{}

type elementCall struct {
	node *ast.CallExpr
	name string
	recv ast.Expr
	args []ast.Expr
}

func fluentElementCall(f productionFile, c *ast.CallExpr) (elementCall, bool) {
	s, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if !ok || !sdkMethod(f, s, "Element") {
		return elementCall{}, false
	}
	e := elementCall{c, s.Sel.Name, s.X, c.Args}
	if sdkMethodExpression(f, s, "Element") {
		if len(c.Args) == 0 {
			return elementCall{}, false
		}
		e.recv, e.args = c.Args[0], c.Args[1:]
	}
	return e, true
}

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
	return types.ExprString(a) == types.ExprString(b)
}

func chainHas(f productionFile, chain []elementCall, name string, match func([]ast.Expr) bool) bool {
	for _, e := range chain {
		if e.name == name && match(e.args) {
			return true
		}
	}
	return false
}

func symmetricChain(f productionFile, chain []elementCall) bool {
	left, right := []ast.Expr{}, []ast.Expr{}
	for _, e := range chain {
		if len(e.args) != 1 {
			continue
		}
		switch e.name {
		case "Left":
			left = append(left, e.args[0])
		case "Right":
			right = append(right, e.args[0])
		}
	}
	if len(left) == 1 && len(right) == 1 && samePosition(f, left[0], right[0]) {
		return true
	}
	if chainHas(f, chain, "TranslatePercent", func(args []ast.Expr) bool { return len(args) == 2 && argNumber(f, args[0], -50) }) {
		return true
	}
	if len(right) > 0 || len(left) != 1 || !argNumber(f, left[0], 0) {
		return false
	}
	if chainHas(f, chain, "WidthPercent", func(args []ast.Expr) bool { return len(args) == 1 && argNumber(f, args[0], 100) }) {
		return true
	}
	return chainHas(f, chain, "Size", func(args []ast.Expr) bool {
		return len(args) == 2 && argNumber(f, args[0], 1) && (argNumber(f, args[1], 0) || argNumber(f, args[1], 1))
	}) &&
		chainHas(f, chain, "AccessHidden", func(args []ast.Expr) bool {
			if len(args) != 1 {
				return false
			}
			v := gateValue(f, args[0])
			return v != nil && v.Kind() == constant.Bool && constant.BoolVal(v)
		})
}

func directionHandled(f productionFile, d ast.Decl) bool {
	if fn, ok := d.(*ast.FuncDecl); ok {
		for _, field := range fn.Type.Params.List {
			for _, id := range field.Names {
				if id.Name == "rtl" && boolField(f, field.Type) {
					return true
				}
			}
		}
	}
	for e := range referenceExpressions(d) {
		if gateMember(f, e, mygoUIImportPath) == "RightToLeft" {
			return true
		}
		if sel, ok := e.(*ast.SelectorExpr); ok && sel.Sel.Name == "Direction" && sdkMethod(f, sel, "Context") {
			return true
		}
	}

	return false
}

func physicalPositions(f productionFile, d ast.Decl) int {
	if directionHandled(f, d) {
		return 0
	}
	calls := map[*ast.CallExpr]elementCall{}
	inner := map[*ast.CallExpr]bool{}
	for n := range ast.Preorder(d) {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			continue
		}
		if e, ok := fluentElementCall(f, c); ok {
			calls[c] = e
			if prev, ok := ast.Unparen(e.recv).(*ast.CallExpr); ok {
				inner[prev] = true
			}
		}
	}
	total := 0
	for c, e := range calls {
		if inner[c] {
			continue
		}
		var chain []elementCall
		for {
			chain = append(chain, e)
			prev, _ := ast.Unparen(e.recv).(*ast.CallExpr)
			next, ok := calls[prev]
			if !ok {
				break
			}
			e = next
		}
		if symmetricChain(f, chain) {
			continue
		}
		for _, e := range chain {
			if e.name == "Left" || e.name == "Right" {
				total++
			}
		}
	}
	return total
}

func TestRTLPhysicalPositioning(t *testing.T) {
	actual := map[string]int{}
	for name, f := range uiGateFiles(t) {
		declarationNodes(f.file, func(symbol string, d ast.Decl) {
			if n := physicalPositions(f, d); n > 0 {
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
			if s := gateSelector(e.Fun, "Locale"); s != nil && sdkMethod(f, s, "Context") {
				return true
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
	for name, f := range uiGateFiles(t) {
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
	fixtureTracks(t, `import (sdk "github.com/egoist/mygo/ui"; . "github.com/egoist/mygo/ui"; str "strings")
 type custom struct{}
 func (custom) Left(int){}
 func rtlLayout(e sdk.Element, rtl bool){e.Left(42)}
 func f(c *sdk.Context,e sdk.Element,x float32){
  sdk.Box(c).Left(0).WidthPercent(100)
  e.Left(x).Right(x)
  e.Left(0).Size(1,1).IgnoreInput(true).AccessHidden(true)
  e.Left(x).TranslatePercent(-50,0)
  e.Right(x)
  e.Left(0).Size(1,1)
  custom{}.Left(1)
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
 func dotMirrored(e Element){_=RightToLeft;e.Left(2)}
 func mirrored(c *sdk.Context,e sdk.Element){_=c.Direction();e.Left(2)}
 `, func(t *testing.T, f productionFile) {
		positions, literals, branches := 0, 0, 0
		declarationNodes(f.file, func(_ string, d ast.Decl) {
			positions += physicalPositions(f, d)
			l, b := localeProblems(f, d)
			literals += l
			branches += b
		})
		if positions != 2 || literals != 1 || branches != 5 {
			t.Errorf("positions, literals, branches = %d, %d, %d", positions, literals, branches)
		}
	})
}
