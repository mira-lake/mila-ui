package architecture_test

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"testing"
)

// Resolve explicit SDK types and local bindings without loading a second build variant.
func syntaxSDKType(expr ast.Expr, imports map[string]string, name string, depth int) bool {
	if depth > 16 {
		return false
	}
	expr = ast.Unparen(expr)
	if syntaxImportMember(expr, imports, mygoUIImportPath) == name {
		return true
	}
	switch v := expr.(type) {
	case *ast.StarExpr:
		return syntaxSDKType(v.X, imports, name, depth+1)
	case *ast.UnaryExpr:
		return v.Op == token.AND && syntaxSDKType(v.X, imports, name, depth+1)
	case *ast.CompositeLit:
		return syntaxSDKType(v.Type, imports, name, depth+1)
	case *ast.SelectorExpr:
		if field := syntaxStructField(v); field != nil {
			return syntaxSDKType(field.Type, imports, name, depth+1)
		}
	case *ast.CallExpr:
		member := syntaxImportMember(v.Fun, imports, mygoUIImportPath)
		if name == "FrameLoop" && member == "OnFrame" {
			return true
		}
		if name == "Color" && (member == "Hex" || member == "RGB" || member == "RGBA") {
			return true
		}
		if name == "Element" {
			switch member {
			case "Box", "Row", "Column", "Text", "Button", "ButtonBase", "Icon", "Scroll", "Stack", "Spacer", "Fragment":
				return true
			}
			if sel, ok := ast.Unparen(v.Fun).(*ast.SelectorExpr); ok {
				if sel.Sel.Name == "Resolve" && syntaxSDKType(sel.X, imports, "Context", depth+1) {
					return true
				}
				if syntaxSDKType(sel.X, imports, "Element", depth+1) {
					return true
				}
			}
		}
		if name == "Context" {
			if member == "Current" {
				return true
			}
			if sel, ok := ast.Unparen(v.Fun).(*ast.SelectorExpr); ok && sel.Sel.Name == "Key" && syntaxSDKType(sel.X, imports, "Context", depth+1) {
				return true
			}
		}
		if syntaxSDKType(v.Fun, imports, name, depth+1) {
			return true
		}
		if name == "Preferences" {
			if sel := gateSelector(v.Fun, "Preferences"); sel != nil {
				return syntaxSDKType(sel.X, imports, "Context", depth+1) || syntaxSDKType(sel.X, imports, "Painter", depth+1)
			}
		}
	case *ast.Ident:
		if v.Obj == nil {
			return false
		}
		switch d := v.Obj.Decl.(type) {
		case *ast.TypeSpec:
			return d.Assign.IsValid() && syntaxSDKType(d.Type, imports, name, depth+1)
		case *ast.Field:
			return syntaxSDKType(d.Type, imports, name, depth+1)
		case *ast.ValueSpec:
			if d.Type != nil {
				return syntaxSDKType(d.Type, imports, name, depth+1)
			}
			for i, id := range d.Names {
				if id.Obj == v.Obj && i < len(d.Values) {
					return syntaxSDKType(d.Values[i], imports, name, depth+1)
				}
			}
		case *ast.AssignStmt:
			for i, lhs := range d.Lhs {
				if id, ok := lhs.(*ast.Ident); ok && id.Obj == v.Obj && i < len(d.Rhs) {
					return syntaxSDKType(d.Rhs[i], imports, name, depth+1)
				}
			}
		}
	}
	return false
}

// Owners are scoped to a declaration, operation and count. The policy layer
// owns system preferences and the SDK rate timer. Paint-time vetoes also
// sample the desktop setting when a drawing can outlive its last binding.
var motionOwners = map[string]int{
	"ui/motion/policy.go (*windowReducedReader).Get Preferences.ReduceMotion":  1,
	"ui/motion/policy.go (*windowReducedReader).Peek Preferences.ReduceMotion": 1,
	"ui/motion/policy.go RequestFrame AnimationFrameRate":                      1,
	"ui/motion/policy.go RequestFrame AnimationFrame":                          1,

	"internal/uishared/hold/hold.go PaintProgress Painter.ReduceMotion":        1,
	"internal/uishared/hold/hold.go PaintFill Painter.ReduceMotion":            1,
	"ui/backdrop/hexagon.go paintExitingGrid Painter.ReduceMotion":             1,
	"ui/backdrop/hexagon.go paintActiveTrail Painter.ReduceMotion":             1,
	"ui/card/tool_call_activity.go mountBusyStatusArc Painter.ReduceMotion":    1,
	"ui/checklist/todo.go TodoRail Painter.ReduceMotion":                       1,
	"ui/gauge/gauge.go Gauge Painter.ReduceMotion":                             1,
	"ui/icons/morph.go Morph Painter.ReduceMotion":                             1,
	"ui/menu/hold.go bindHoldMenuItem Painter.ReduceMotion":                    1,
	"ui/meter/context_ring.go buildContextRing Painter.ReduceMotion":           1,
	"ui/meter/view.go mountUsageTrack Painter.ReduceMotion":                    1,
	"ui/meter/window_grid.go mountContextWindowGrid Painter.ReduceMotion":      1,
	"ui/motion/shimmer.go TextShimmer Painter.ReduceMotion":                    1,
	"ui/progressring/ring.go Ring Painter.ReduceMotion":                        1,
	"ui/recorder/anchor.go recorderAnchor Painter.ReduceMotion":                1,
	"ui/recorder/inplace.go inPlaceRecorder Painter.ReduceMotion":              1,
	"ui/recorder/inplace_paint.go mountInPlaceGlyphs Painter.ReduceMotion":     1,
	"ui/recorder/waveform.go waveform Painter.ReduceMotion":                    1,
	"ui/scrollprogress/bar.go Bar Painter.ReduceMotion":                        1,
	"ui/scrollprogress/ring.go Ring Painter.ReduceMotion":                      1,
	"ui/skeleton/appearance.go (*placeholderPaint).frame Painter.ReduceMotion": 1,
	"ui/spinner/spinner.go Spinner Painter.ReduceMotion":                       1,
	"ui/spoiler/text.go Text Painter.ReduceMotion":                             3,
	"ui/status/bar.go Bar Painter.ReduceMotion":                                1,
	"ui/status/indicator.go SymbolWith Painter.ReduceMotion":                   1,
	"ui/status/marker.go TaskMarker Painter.ReduceMotion":                      1,
	"ui/status/session.go SessionStatusDot Painter.ReduceMotion":               1,
	"ui/tabs/indicator.go (*tabsState).attachIndicator Painter.ReduceMotion":   1,
	"ui/tabs/plucked.go attachPluckedCanvas Painter.ReduceMotion":              1,
	"ui/taskcard/sent.go mountDispatchTrace Painter.ReduceMotion":              1,
	"ui/working/motion.go bindPaint Painter.ReduceMotion":                      1,

	// These pacers use a cancellable deadline at positive rates. Only
	// display-paced draws may directly request the next paint.
	"internal/uishared/paintutil/repaint.go (*RepaintTimer).Request AnimationFrame at zero delay": 1,
	"ui/card/reactive.go (*framePacer).Request AnimationFrame":                                    1,
	"ui/chart/motion.go (*plotMotion).next RepaintNext":                                           1,
	"ui/checklist/todo.go TodoRail AnimationFrame":                                                1,
	"ui/heatmap/heatmap.go (*heatmapController).scheduleWaveFrame AnimationFrame":                 1,
	"ui/meter/reactive.go (*framePacer).Request AnimationFrame":                                   1,
	"ui/progressring/ring.go Ring AnimationFrame":                                                 1,
	"ui/quotapool/motion.go (*paintClock).request AnimationFrame":                                 1,
	"ui/recorder/reactive.go (*paintPacer).request AnimationFrame":                                1,
	"ui/slider/reactive.go (*ambientPacer).request AnimationFrame":                                1,
	"ui/spinner/spinner.go Spinner AnimationFrame":                                                1,
	"ui/table/valuebar.go ValueBarCell AnimationFrame":                                            1,
	"ui/working/motion.go bindPaint AnimationFrame at zero delay":                                 1,

	// Layout confirmation, anchor retirement and pending input feedback.
	"internal/uishared/overlay/timing.go (*HoverDwell).ConfirmAnchorWith OnFrame": 2,
	"internal/uishared/overlay/watch.go WatchAnchorWith OnFrame":                  1,
	"ui/dropzone/interaction.go (*dropzoneView).queuePendingFeedback OnFrame":     1,
	"ui/editabletext/editor.go Text OnFrame":                                      1,
	"ui/filetree/view.go FileTree OnFrame":                                        1,
	"ui/floatingpanel/panel.go mountPanelState OnFrame":                           1,
	"ui/inlineedit/view.go (*documentView).mount OnFrame":                         1,
	"ui/markdowneditor/overlays.go (*view).overlays OnFrame":                      1,
	"ui/menubar/menubar.go mountMenuBar OnFrame":                                  1,
	"ui/quotapool/rail_popover.go (*railItem).popover OnFrame":                    1,
	"ui/surface/surface.go PopoverWith OnFrame":                                   1,

	// Pre-layout updates while disabled-state probes, scroll or motion run.
	"ui/card/reactive.go (*syncDisableWatcher).Start OnFrame":            1,
	"ui/codeblock/codeblock.go mountBlockBody OnFrame":                   1,
	"ui/composer/orchestration.go renderOrchestrationRail OnFrame":       1,
	"ui/markdown/focus_rail.go (*focusRailState).syncGeometry OnFrame":   1,
	"ui/meter/reactive.go (*syncDisableWatcher).Start OnFrame":           1,
	"ui/notificationcenter/counter.go renderMotion OnFrame":              1,
	"ui/notificationcenter/reveal.go (*inbox).trackReveal OnFrame":       1,
	"ui/reorderlist/reorderlist.go renderList OnFrame":                   2,
	"ui/sidebar/workspace_reorder.go (*workspaceView).bindDrag OnFrame":  1,
	"ui/sidebar/workspace_virtual.go (*workspaceView).bindModel OnFrame": 1,
	"ui/slider/bubble.go (*sliderBubbleController).startVelLoop OnFrame": 1,
	"ui/table/valuebar_entrance.go ValueBarEntranceProgress OnFrame":     1,
	"ui/tableofcontents/navigation.go Navigation OnFrame":                1,
	"ui/terrain/stage.go (*terrainMotion).stage OnFrame":                 1,
	"ui/threadpanel/launch_canvas.go LaunchCanvas OnFrame":               1,
	"ui/working/motion.go bindPaint OnFrame":                             1,

	// A restart has its own caller and must retain a matching Stop.
	"ui/card/reactive.go (*syncDisableWatcher).Start FrameLoop.Start":                         1,
	"ui/meter/reactive.go (*syncDisableWatcher).Start FrameLoop.Start":                        1,
	"ui/notificationcenter/counter.go renderMotion FrameLoop.Start":                           1,
	"ui/notificationcenter/row.go (*inbox).renderRow FrameLoop.Start":                         1,
	"ui/reorderlist/pose.go (*listController).launchSettleAnimationsDeferred FrameLoop.Start": 1,
	"ui/reorderlist/reorderlist.go (*listController).revealRow FrameLoop.Start":               1,
	"ui/sidebar/workspace_reorder.go (*workspaceView).moveDrag FrameLoop.Start":               1,
	"ui/sidebar/workspace_virtual.go (*workspaceView).bindModel FrameLoop.Start":              1,
	"ui/slider/bubble.go (*sliderBubbleController).startVelLoop FrameLoop.Start":              1,
	"ui/tableofcontents/navigation.go Navigation FrameLoop.Start":                             5,
	"ui/terrain/stage.go (*terrainMotion).stage FrameLoop.Start":                              1,
	"ui/threadpanel/launch_canvas.go LaunchCanvas FrameLoop.Start":                            1,
	"ui/working/motion.go bindPaint FrameLoop.Start":                                          1,
}

// Match the SDK object, including method values and expressions. A local
// control can have methods or option fields with the same names.
func motionOperation(f productionFile, node ast.Node) string {
	switch s := node.(type) {
	case *ast.Ident:
		if s.Name == "OnFrame" && gateMember(f, s, mygoUIImportPath) == "OnFrame" {
			return "OnFrame"
		}
	case *ast.SelectorExpr:
		switch s.Sel.Name {
		case "AnimationFrame", "AnimationFrameRate", "RepaintNext", "RepaintAfter":
			if sdkMethod(f, s, "Painter") {
				return s.Sel.Name
			}
		case "Start":
			if sdkMethod(f, s, "FrameLoop") {
				return "FrameLoop.Start"
			}
		case "After":
			if sdkMethod(f, s, "Context") {
				return "After"
			}
		case "OnFrame":
			if gateMember(f, s, mygoUIImportPath) == "OnFrame" {
				return "OnFrame"
			}
		case "ReduceMotion":
			if sdkMethod(f, s, "Painter") {
				return "Painter.ReduceMotion"
			}
			if f.info != nil && sdkType(f.info.TypeOf(s.X), "Preferences") ||
				f.info == nil && syntaxSDKType(s.X, f.importNames(), "Preferences", 0) {
				return "Preferences.ReduceMotion"
			}
		}
	}
	return ""
}

func motionUses(node ast.Node, f productionFile) (frame, reduced int) {
	for e := range referenceExpressions(node) {
		switch motionOperation(f, e) {
		case "", "After":
		case "Preferences.ReduceMotion", "Painter.ReduceMotion":
			reduced++
		default:
			frame++
		}
	}
	return
}

// A frame callback has to be able to return false. Returns from helpers
// nested inside the callback cannot stop it.
func frameCanRest(f productionFile, body *ast.BlockStmt) bool {
	if body == nil {
		return false
	}
	rest := false
	ast.Inspect(body, func(n ast.Node) bool {
		switch s := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			if len(s.Results) == 1 {
				v := gateValue(f, s.Results[0])
				rest = rest || v == nil || v.Kind() != constant.Bool || !constant.BoolVal(v)
			}
		}
		return !rest
	})
	return rest
}

// Check the zero-rate branch of the local pacer. The shared timer receives
// an already resolved rate, and a drawing may first convert it to a delay.
func frameGuard(f productionFile, parents []ast.Node) string {
	for i := len(parents) - 2; i >= 0; i-- {
		switch s := parents[i].(type) {
		case *ast.FuncLit:
			return " without pace guard"
		case *ast.IfStmt:
			cmp, ok := ast.Unparen(s.Cond).(*ast.BinaryExpr)
			if !ok || !argNumber(f, cmp.Y, 0) {
				continue
			}
			zero := (cmp.Op == token.LEQ || cmp.Op == token.EQL) && parents[i+1] == s.Body ||
				cmp.Op == token.GTR && parents[i+1] == s.Else
			id, ok := ast.Unparen(cmp.X).(*ast.Ident)
			if !zero || !ok || id.Obj == nil {
				continue
			}
			if call, ok := syntaxBindingValue(id).(*ast.CallExpr); ok {
				sel := gateSelector(call.Fun, "EffectiveFPS")
				if sel != nil && (f.info == nil || methodOn(f.info, sel, milaUIPrefix+"motion", "FramePace")) {
					return ""
				}
				continue
			}
			switch decl := id.Obj.Decl.(type) {
			case *ast.Field:
				if gateMember(f, decl.Type, "time") == "Duration" {
					return " at zero delay"
				}
				if typ, ok := ast.Unparen(decl.Type).(*ast.Ident); ok && typ.Name == "float32" {
					return " at supplied rate"
				}
			case *ast.ValueSpec:
				if decl.Type != nil && gateMember(f, decl.Type, "time") == "Duration" {
					return " at zero delay"
				}
			}
		}
	}
	return " without pace guard"
}

type motionIndex struct {
	bodies    map[types.Object]*ast.BlockStmt
	receivers map[any]any
	written   map[any]bool
	ranges    map[motionSlot][]any
	calls     map[motionSlot][]motionCall
	cancels   motionReferences
	stops     motionReferences
}

// A timer can be acquired and cancelled in different methods. Match the
// storage binding so a different field named cancel cannot satisfy it.
func indexMotion(files map[string]productionFile) motionIndex {
	index := motionIndex{
		bodies:    map[types.Object]*ast.BlockStmt{},
		receivers: map[any]any{},
		written:   map[any]bool{},
		ranges:    map[motionSlot][]any{},
		calls:     map[motionSlot][]motionCall{},
		cancels:   motionReferences{},
		stops:     motionReferences{},
	}
	for _, f := range files {
		for n := range ast.Preorder(f.file) {
			switch s := n.(type) {
			case *ast.FuncDecl:
				index.receiver(f, s)
				if f.info != nil {
					index.bodies[f.info.Defs[s.Name]] = s.Body
				}
			case *ast.AssignStmt:
				if s.Tok == token.ASSIGN {
					for _, lhs := range s.Lhs {
						if id := gateBinding(f, lhs); id != nil {
							index.written[id] = true
						}
					}
				}
			case *ast.RangeStmt:
				if key, item := index.slot(f, s.X), gateBinding(f, s.Value); key.root != nil && item != nil && s.Tok == token.DEFINE {
					index.ranges[key] = append(index.ranges[key], item)
				}
			case *ast.CallExpr:
				var owner ast.Expr
				switch {
				case len(s.Args) == 0:
					if stop := gateSelector(s.Fun, "Stop"); stop != nil && sdkMethod(f, stop, "FrameLoop") {
						if key := index.slot(f, stop.X); key.root != nil {
							index.stops[key] = append(index.stops[key], stop.Pos())
						}
					}
					owner = s.Fun
				case len(s.Args) == 1 && gateMember(f, s.Fun, mygoUIImportPath) == "OnCleanup":
					owner = s.Args[0]
				}
				index.recordCancel(f, owner)
			}
		}
	}
	return index
}

func (index motionIndex) ownsTimer(f productionFile, call *ast.CallExpr, parents []ast.Node) bool {
	parent := parents[len(parents)-1]
	var target ast.Expr
	switch s := parent.(type) {
	case *ast.CallExpr:
		return gateMember(f, s.Fun, mygoUIImportPath) == "OnCleanup"
	case *ast.AssignStmt:
		for i, rhs := range s.Rhs {
			if ast.Unparen(rhs) == call && i < len(s.Lhs) {
				target = s.Lhs[i]
			}
		}
	case *ast.ValueSpec:
		for i, value := range s.Values {
			if ast.Unparen(value) == call && i < len(s.Names) {
				target = s.Names[i]
			}
		}
	}
	return target != nil && index.owns(f, target, parents, index.cancels)
}

func (index motionIndex) frameBody(f productionFile, expr ast.Expr) *ast.BlockStmt {
	switch cb := ast.Unparen(expr).(type) {
	case *ast.FuncLit:
		return cb.Body
	case *ast.Ident:
		if fn, ok := syntaxBindingValue(cb).(*ast.FuncLit); ok {
			return fn.Body
		}
		if cb.Obj != nil {
			if decl, ok := cb.Obj.Decl.(*ast.FuncDecl); ok {
				return decl.Body
			}
		}
	}
	if f.info != nil {
		return index.bodies[calledObject(expr, f.info)]
	}
	return nil
}

func motionParents(stack []ast.Node) []ast.Node {
	for len(stack) > 1 {
		if _, ok := stack[len(stack)-1].(*ast.ParenExpr); !ok {
			break
		}
		stack = stack[:len(stack)-1]
	}
	return stack
}

func (index motionIndex) operation(f productionFile, n ast.Node, parents []ast.Node) string {
	op := motionOperation(f, n)
	if op == "" || op == "Preferences.ReduceMotion" {
		return op
	}
	if sel, ok := parents[len(parents)-1].(*ast.SelectorExpr); ok && n == sel.Sel {
		return ""
	}
	parents = motionParents(parents)
	call, ok := parents[len(parents)-1].(*ast.CallExpr)
	if !ok || ast.Unparen(call.Fun) != n {
		return op + " reference"
	}
	switch op {
	case "After":
		enclosing := motionParents(parents[:len(parents)-1])
		if index.ownsTimer(f, call, enclosing) {
			return ""
		}
		return op + " without cancellation"
	case "FrameLoop.Start":
		if !index.owns(f, n.(*ast.SelectorExpr).X, parents, index.stops) {
			return op + " without Stop"
		}
	case "OnFrame":
		if len(call.Args) != 1 || !frameCanRest(f, index.frameBody(f, call.Args[0])) {
			return op + " without stop condition"
		}
	case "AnimationFrame", "RepaintNext":
		return op + frameGuard(f, parents)
	}
	return op
}

func motionSites(files map[string]productionFile) map[string]int {
	index := indexMotion(files)
	sites := map[string]int{}
	for path, f := range files {
		declarationNodes(f.file, func(symbol string, d ast.Decl) {
			ast.PreorderStack(d, nil, func(n ast.Node, parents []ast.Node) bool {
				if op := index.operation(f, n, parents); op != "" {
					sites[path+" "+symbol+" "+op]++
				}
				return true
			})
		})
	}
	return sites
}

func TestMotionOwnership(t *testing.T) {
	checkGateBudget(t, motionSites(productionFiles(t)), motionOwners)
}

func TestMotionOwnershipPaint(t *testing.T) {
	fixtureTracks(t, `import (
        "time"
        sdk "github.com/egoist/mygo/ui"
        m "github.com/mira-lake/mila-ui/ui/motion"
    )
    type other struct{ ReduceMotion bool }
    func (other) RepaintNext() {}
    func (other) RepaintAfter(int) {}
    func (other) OnFrame() {}
    func draw(p *sdk.Painter, pace m.FramePace, x other, delay time.Duration) {
        if delay <= 0 { p.AnimationFrame() }
        if delay > 0 { p.AnimationFrame() }
        alias := p
        _ = alias.AnimationFrameRate
        _ = (*sdk.Painter).AnimationFrame
        (*sdk.Painter).RepaintNext(p)
        alias.RepaintAfter(1)
        if fps := pace.EffectiveFPS(p.Accelerated()); fps <= 0 { p.AnimationFrame() }
        if fps := pace.EffectiveFPS(p.Accelerated()); fps > 0 { p.AnimationFrame() }
        if fake := 0; fake <= 0 { p.RepaintNext() }
        m.RequestFrame(p, pace)
        prefs := sdk.Current().Preferences()
        _ = prefs.ReduceMotion
        _ = p.Preferences().ReduceMotion
        _ = alias.ReduceMotion()
        _ = x.ReduceMotion
        x.RepaintNext()
        x.RepaintAfter(1)
        x.OnFrame()
    }
    `, func(t *testing.T, f productionFile) {
		if frames, reduced := motionUses(f.file, f); frames != 9 || reduced != 3 {
			t.Errorf("frame and policy references = %d and %d, want 9 and 3", frames, reduced)
		}
		got := motionSites(map[string]productionFile{"sample": f})
		checkGateBudget(t, got, map[string]int{
			"sample draw AnimationFrameRate reference":      1,
			"sample draw AnimationFrame reference":          1,
			"sample draw RepaintAfter":                      1,
			"sample draw RepaintNext without pace guard":    2,
			"sample draw AnimationFrame":                    1,
			"sample draw AnimationFrame at zero delay":      1,
			"sample draw AnimationFrame without pace guard": 2,
			"sample draw Preferences.ReduceMotion":          2,
			"sample draw Painter.ReduceMotion":              1,
		})
	})
}

func TestMotionOwnershipIdle(t *testing.T) {
	fixtureTracks(t, `import . "github.com/egoist/mygo/ui"
    type state struct{cancel, stale func()}
    type other struct{}
    func (other) After() {}
    func schedule(s *state, x other, active bool, orphan *FrameLoop) {
        c := Current()
        OnCleanup(c.After(1, func(){}))
        cancel := c.After(1, func(){})
        OnCleanup(cancel)
        s.cancel = c.After(1, func(){})
        stop := s.cancel
        s.cancel = nil
        stop()
        c.After(1, func(){})
        _ = Current().After(1, func(){})
        s.stale = c.After(1, func(){})
        _ = c.After
        x.After()
        OnFrame(func(Frame) bool { return false })
        tick := func(Frame) bool { return active }
        loop := OnFrame(tick)
        loop.Start()
        loop.Stop()
        orphan.Start()
        OnFrame(func(Frame) bool {
            _ = func() bool { return false }
            return true
        })
        _ = OnFrame
    }
    `, func(t *testing.T, f productionFile) {
		if frames, reduced := motionUses(f.file, f); frames != 6 || reduced != 0 {
			t.Errorf("frame and policy references = %d and %d, want 6 and 0", frames, reduced)
		}
		checkGateBudget(t, motionSites(map[string]productionFile{"sample": f}), map[string]int{
			"sample schedule After without cancellation":     3,
			"sample schedule After reference":                1,
			"sample schedule FrameLoop.Start":                1,
			"sample schedule FrameLoop.Start without Stop":   1,
			"sample schedule OnFrame":                        2,
			"sample schedule OnFrame reference":              1,
			"sample schedule OnFrame without stop condition": 1,
		})
	})
}

func TestMotionOwnershipDistinctHandles(t *testing.T) {
	fixtureTracks(t, `import . "github.com/egoist/mygo/ui"
 type holder struct { stop func(); loop *FrameLoop }
 func separate(a,b *holder) {
  a.stop = Current().After(1,func(){})
  b.stop()
  a.loop.Start()
  b.loop.Stop()
 }
 func overwritten(c *Context, other *FrameLoop) {
  cancel := c.After(1,func(){})
  cancel = func(){}
  cancel()
  loop := OnFrame(func(Frame) bool{return false})
  loop.Start()
  loop = other
  loop.Stop()
 }
 func twice(c *Context) {
  cancel := c.After(1,func(){})
  cancel = c.After(2,func(){})
  cancel()
 }
 func registered(c *Context) {
  cancel := c.After(1,func(){})
  OnCleanup(cancel)
  cancel = c.After(2,func(){})
 }
 func delayed(c *Context) {
  var cancel func()
  OnCleanup(func(){ if cancel != nil { cancel() } })
  cancel = c.After(1,func(){})
 }
 func guarded(a *holder) {
  if a.stop != nil { a.stop() }
  a.stop = Current().After(1,func(){})
 }
 func stale(a *holder) {
  a.stop()
  a.stop = Current().After(1,func(){})
  a.loop.Stop()
  a.loop.Start()
 }
 func copied(a *holder) {
  a.stop = Current().After(1,func(){})
  stop := a.stop
  stop = func(){}
  stop()
 }
 func retained(a *holder) {
  a.stop = Current().After(1,func(){})
  stop := a.stop
  a.stop = nil
  stop()
  a.loop.Start()
  a.loop.Stop()
 }
 `, func(t *testing.T, f productionFile) {
		checkGateBudget(t, motionSites(map[string]productionFile{"sample": f}), map[string]int{
			"sample separate After without cancellation":      1,
			"sample separate FrameLoop.Start without Stop":    1,
			"sample overwritten After without cancellation":   1,
			"sample overwritten FrameLoop.Start without Stop": 1,
			"sample overwritten OnFrame":                      1,
			"sample twice After without cancellation":         1,
			"sample registered After without cancellation":    1,
			"sample guarded After without cancellation":       1,
			"sample stale After without cancellation":         1,
			"sample stale FrameLoop.Start without Stop":       1,
			"sample copied After without cancellation":        1,
			"sample retained FrameLoop.Start":                 1,
		})
	})
}

func TestMotionOwnershipTransferredHandles(t *testing.T) {
	f := appearanceFixture(t, `import . "github.com/egoist/mygo/ui"
 type request struct{ cancel func() }
 func (r *request) release(){ r.cancel() }
 func call(a,b *request) {
  a.cancel=Current().After(1,func(){})
  b.release()
 }
 func clean(a *request) {
  a.cancel=Current().After(1,func(){})
  OnCleanup(a.release)
 }
 type requests struct{pending, other map[string]*request}
 func (r *requests) start() {
  a,b:=&request{},&request{}
  r.pending["pending"]=a
  r.other["other"]=b
  a.cancel=Current().After(1,func(){})
  a.cancel=Current().After(3,func(){})
  b.cancel=Current().After(2,func(){})
 }
 func (r *requests) stop(){for _,item:=range r.pending{item.cancel()}}
 `)
	checkGateBudget(t, motionSites(map[string]productionFile{"sample": f}), map[string]int{
		"sample call After without cancellation":              1,
		"sample (*requests).start After without cancellation": 2,
	})
}
