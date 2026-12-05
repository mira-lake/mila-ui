package split

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	defaultCollapseRatio float32 = 0.6
	inwardCollapseSlack  float32 = 24
	seamHitWidth         float32 = 9
	seamDragHighlightW   float32 = 2
)

type workbenchBounds struct {
	custom         bool
	navMin         float32
	navStaticMax   float32
	navCap         float32
	toolMin        float32
	toolStaticMax  float32
	toolCap        float32
	convMin        float32
	dragCollapse   bool
	navCollapseAt  float32
	toolCollapseAt float32
}

type boundedAlloc struct {
	workbenchAlloc
	aShown, cShown         float32
	aDragMin, aDragMax     float32
	cDragMin, cDragMax     float32
	navMin, navStaticMax   float32
	toolMin, toolStaticMax float32
	navIndependentFitted   float32
	toolIndependentFitted  float32
}

func sanitizePositive(v float32) float32 {
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || v <= 0 {
		return 0
	}
	return v
}

func clampFloat32(v, lo, hi float32) float32 {
	if hi < lo {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func resolveWorkbenchBounds(width, nativeMin float32, o WorkbenchLayoutOptions) workbenchBounds {
	navMinIn := sanitizePositive(o.NavigationMin)
	navMaxIn := sanitizePositive(o.NavigationMax)
	navRatio := sanitizePositive(o.NavigationMaxRatio)
	toolMinIn := sanitizePositive(o.ToolMin)
	toolMaxIn := sanitizePositive(o.ToolMax)
	toolRatio := sanitizePositive(o.ToolMaxRatio)
	convMinIn := sanitizePositive(o.ConversationMin)
	navCollapseIn := sanitizePositive(o.NavigationCollapseThreshold)
	toolCollapseIn := sanitizePositive(o.ToolCollapseThreshold)

	custom := navMinIn > 0 || navMaxIn > 0 || (navRatio > 0 && navRatio < 1) ||
		toolMinIn > 0 || toolMaxIn > 0 || (toolRatio > 0 && toolRatio < 1) ||
		convMinIn > 0 || o.DragCollapse

	navMin := max(nativeMin, navMinIn)
	toolMin := max(nativeMin, toolMinIn)
	convMin := max(nativeMin, convMinIn)

	navStaticMax := navMaxIn
	if navStaticMax > 0 {
		navStaticMax = max(navMin, navStaticMax)
	}
	navCap := width
	if navStaticMax > 0 {
		navCap = min(navCap, navStaticMax)
	}
	if navRatio > 0 && navRatio < 1 {
		navCap = min(navCap, float32(math.Floor(float64(width*navRatio))))
	}
	navCap = max(navMin, navCap)

	toolStaticMax := toolMaxIn
	if toolStaticMax > 0 {
		toolStaticMax = max(toolMin, toolStaticMax)
	}
	toolCap := width
	if toolStaticMax > 0 {
		toolCap = min(toolCap, toolStaticMax)
	}
	if toolRatio > 0 && toolRatio < 1 {
		toolCap = min(toolCap, float32(math.Floor(float64(width*toolRatio))))
	}
	toolCap = max(toolMin, toolCap)

	navCollapseAt := navCollapseIn
	if navCollapseAt <= 0 {
		navCollapseAt = float32(math.Round(float64(navMin * defaultCollapseRatio)))
	}
	navCollapseAt = min(navCollapseAt, navMin)

	toolCollapseAt := toolCollapseIn
	if toolCollapseAt <= 0 {
		toolCollapseAt = float32(math.Round(float64(toolMin * defaultCollapseRatio)))
	}
	toolCollapseAt = min(toolCollapseAt, toolMin)

	return workbenchBounds{
		custom:         custom,
		navMin:         navMin,
		navStaticMax:   navStaticMax,
		navCap:         navCap,
		toolMin:        toolMin,
		toolStaticMax:  toolStaticMax,
		toolCap:        toolCap,
		convMin:        convMin,
		dragCollapse:   o.DragCollapse,
		navCollapseAt:  navCollapseAt,
		toolCollapseAt: toolCollapseAt,
	}
}

func savedOrDefault(ptr *float32, fallback float32) float32 {
	if ptr == nil {
		return fallback
	}
	v := *ptr
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || !(v > 0) {
		return fallback
	}
	return v
}

func independentFittedWidth(ptr *float32, minBound, capBound, width float32) float32 {
	lo := min(minBound, width)
	hi := min(max(lo, capBound), width)
	return clampFloat32(savedOrDefault(ptr, lo), lo, hi)
}

func computeBoundedAlloc(width, nativeMin float32, showA, showC bool, navW, toolW *float32, b workbenchBounds) boundedAlloc {
	panes := 1
	if showA {
		panes++
	}
	if showC {
		panes++
	}
	divCount := float32(panes - 1)
	draggable := width >= float32(panes)*nativeMin+divCount
	navInd := independentFittedWidth(navW, b.navMin, b.navCap, width)
	toolInd := independentFittedWidth(toolW, b.toolMin, b.toolCap, width)

	if !draggable {
		var aw, cw float32
		if showA {
			aw = width / float32(panes)
		}
		if showC {
			cw = width / float32(panes)
		}
		bw := max(0, width-aw-cw)
		return boundedAlloc{
			workbenchAlloc: workbenchAlloc{
				aw: aw, bw: bw, cw: cw,
				draggable: false, showA: showA, showC: showC,
			},
			aShown: aw, cShown: cw,
			navMin: b.navMin, navStaticMax: b.navStaticMax,
			toolMin: b.toolMin, toolStaticMax: b.toolStaticMax,
			navIndependentFitted:  navInd,
			toolIndependentFitted: toolInd,
		}
	}

	usable := max(0, width-divCount)
	// Clamp effective minimums/caps into usable budget first so extreme finite
	// bounds (e.g. 2^100) cannot lose float32 precision during subtraction.
	effNavMin := min(b.navMin, usable)
	effNavCap := clampFloat32(b.navCap, effNavMin, usable)
	effToolMin := min(b.toolMin, usable)
	effToolCap := clampFloat32(b.toolCap, effToolMin, usable)
	effConvMin := min(b.convMin, usable)

	var aShown, cShown float32
	if showA {
		aShown = clampFloat32(savedOrDefault(navW, effNavMin), effNavMin, effNavCap)
	}
	if showC {
		cShown = clampFloat32(savedOrDefault(toolW, effToolMin), effToolMin, effToolCap)
	}

	// Protect B1's minimum width when the container shrinks without mutating
	// caller-owned saved preferences. Compress C1 first, then A2.
	if bAvail := usable - aShown - cShown; bAvail < effConvMin {
		need := effConvMin - bAvail
		if showC && cShown > effToolMin {
			give := min(need, cShown-effToolMin)
			cShown -= give
			need -= give
		}
		if need > 0 && showA && aShown > effNavMin {
			give := min(need, aShown-effNavMin)
			aShown -= give
			need -= give
		}
		if need > 0 && showC && cShown > nativeMin {
			give := min(need, cShown-nativeMin)
			cShown -= give
			need -= give
		}
		if need > 0 && showA && aShown > nativeMin {
			give := min(need, aShown-nativeMin)
			aShown -= give
			need -= give
		}
	}

	// Final safety guarantee: every visible pane stays >= nativeMin.
	if sum := aShown + cShown; sum > usable-nativeMin {
		excess := sum - max(0, usable-nativeMin)
		if showC && cShown > nativeMin {
			give := min(excess, cShown-nativeMin)
			cShown -= give
			excess -= give
		}
		if excess > 0 && showA && aShown > nativeMin {
			give := min(excess, aShown-nativeMin)
			aShown -= give
		}
	}

	var aDragMin, aDragMax, cDragMin, cDragMax float32
	if showA {
		aDragMin = min(aShown, effNavMin)
		aSpace := max(nativeMin, usable-effConvMin-cShown)
		aDragMax = max(aDragMin, min(effNavCap, aSpace))
	}
	if showC {
		cDragMin = min(cShown, effToolMin)
		cSpace := max(nativeMin, usable-effConvMin-aShown)
		cDragMax = max(cDragMin, min(effToolCap, cSpace))
	}

	var aw, aGap, cw, cGap float32
	if showA {
		aw = aShown
		aGap = 1
	}
	if showC {
		cw = cShown
		cGap = 1
	}
	bw := max(0, width-aw-aGap-cw-cGap)

	return boundedAlloc{
		workbenchAlloc: workbenchAlloc{
			aw: aw, aGap: aGap, bw: bw, cGap: cGap, cw: cw,
			draggable: true, showA: showA, showC: showC,
		},
		aShown: aShown, cShown: cShown,
		aDragMin: aDragMin, aDragMax: aDragMax,
		cDragMin: cDragMin, cDragMax: cDragMax,
		navMin: b.navMin, navStaticMax: b.navStaticMax,
		toolMin: b.toolMin, toolStaticMax: b.toolStaticMax,
		navIndependentFitted:  navInd,
		toolIndependentFitted: toolInd,
	}
}

type boundedDividersInput struct {
	showA, showC        bool
	hideNavVisual       bool
	hideToolVisual      bool
	cur                 workbenchAlloc
	bAlloc              boundedAlloc
	bounds              workbenchBounds
	navWidth, toolWidth *float32
	navReset, toolReset float32
	toolTopInset        float32
	onNavCollapse       func()
	onToolCollapse      func()
	navFocus, toolFocus *ui.Handle
}

func renderBoundedDividers(c *ui.Context, in boundedDividersInput) (navArmed, toolArmed bool) {
	navRes := renderSeamDivider(c, seamDividerOptions{
		key:               "navigation-rail",
		label:             "Navigation divider",
		visible:           in.showA && in.bAlloc.draggable,
		hideVisual:        in.hideNavVisual,
		seamX:             in.cur.aw,
		topInset:          0,
		sign:              1,
		width:             in.navWidth,
		shown:             in.bAlloc.aShown,
		reset:             in.navReset,
		dragMin:           in.bAlloc.aDragMin,
		dragMax:           in.bAlloc.aDragMax,
		minBound:          in.bAlloc.navMin,
		staticMax:         in.bAlloc.navStaticMax,
		dragCollapse:      in.bounds.dragCollapse,
		collapseThreshold: in.bounds.navCollapseAt,
		onCollapse:        in.onNavCollapse,
		focusHandle:       in.navFocus,
	})
	toolRes := renderSeamDivider(c, seamDividerOptions{
		key:               "tool-rail",
		label:             "Tool divider",
		visible:           in.showC && in.bAlloc.draggable,
		hideVisual:        in.hideToolVisual,
		seamX:             in.cur.aw + in.cur.aGap + in.cur.bw,
		topInset:          in.toolTopInset,
		sign:              -1,
		width:             in.toolWidth,
		shown:             in.bAlloc.cShown,
		reset:             in.toolReset,
		dragMin:           in.bAlloc.cDragMin,
		dragMax:           in.bAlloc.cDragMax,
		minBound:          in.bAlloc.toolMin,
		staticMax:         in.bAlloc.toolStaticMax,
		dragCollapse:      in.bounds.dragCollapse,
		collapseThreshold: in.bounds.toolCollapseAt,
		onCollapse:        in.onToolCollapse,
		focusHandle:       in.toolFocus,
	})
	return navRes.collapseArmed, toolRes.collapseArmed
}

type seamDividerState struct {
	width      *float32
	inView     bool
	disabled   bool
	generation uint64
	dragging   bool
	armed      bool
	startSaved float32
	startShown float32
	raw        float32
}

type seamDividerOptions struct {
	key               string
	label             string
	visible           bool
	hideVisual        bool
	seamX             float32 // 1-DIP seam X in parent coordinates
	topInset          float32 // Y offset where the divider begins (0 for A2, headerHeight for C1)
	sign              float32 // +1 for left pane (A2), -1 for right pane (C1)
	width             *float32
	shown             float32
	reset             float32
	dragMin           float32
	dragMax           float32
	minBound          float32
	staticMax         float32
	dragCollapse      bool
	collapseThreshold float32
	onCollapse        func()
	focusHandle       *ui.Handle
}

type seamDividerResult struct {
	dragging      bool
	collapseArmed bool
}

func commitResizeWidth(width *float32, shown, next, dragMin, dragMax float32) {
	if next != shown {
		*width = next
		return
	}
	// Do not overwrite an out-of-range saved preference when the pane is
	// clamped and the input produced zero visible width change.
	if *width >= dragMin && *width <= dragMax && next != *width {
		*width = next
	}
}

func resetTargetWidth(reset, minBound, staticMax float32) float32 {
	r := max(minBound, reset)
	if staticMax > 0 {
		r = min(r, staticMax)
	}
	return r
}

func collapseArmedForDrag(raw, startShown, collapseThreshold float32) bool {
	// Require actual inward motion relative to the drag start so outward drags
	// on an already-compressed pane can never arm collapse.
	if !(raw < startShown) {
		return false
	}
	slack := min(inwardCollapseSlack, startShown*0.35)
	effThreshold := min(collapseThreshold, startShown-slack)
	return raw < effThreshold
}

func shellSeamColor(tok theme.Tokens) ui.Color {
	if tok.Mode == theme.AppearanceLight {
		return tok.Border.Subtle
	}
	return tok.Border.Hairline
}

// renderSeamDivider mounts a flush-seam interactive splitter centered on seamX.
// It uses MyGo's native drag capture (Dragged/DragEnded/DoubleClicked) and
// keyboard shortcuts while preserving pixel-flush pane backgrounds and exact
// [dragMin, dragMax] bounds with overshoot deadband and optional drag-collapse.
func renderSeamDivider(c *ui.Context, o seamDividerOptions) seamDividerResult {
	c.Key(o.key)
	rail := ui.Box(c).Absolute().Top(o.topInset).Bottom(0).Left(o.seamX - (seamHitWidth-1)/2).Width(seamHitWidth).
		ZIndex(3).Hidden(!o.visible)
	if o.focusHandle != nil {
		rail.Bind(o.focusHandle)
	}

	st := ui.Local(rail, "seam-divider", func() seamDividerState { return seamDividerState{} })
	inView := rail.InView()
	present := o.visible && o.width != nil && !c.WindowHidden()
	active := present && !rail.IsDisabled() && !st.disabled
	lostView := st.inView && !inView
	if st.width != nil && (!active || st.width != o.width || lostView) {
		st.generation++
		st.dragging = false
		st.armed = false
	}
	st.width, st.inView = nil, inView
	if active {
		st.width = o.width
	}

	tok := theme.TokensOf(c)
	hairlineCol := shellSeamColor(tok)

	if !present {
		return seamDividerResult{}
	}

	anchor := handlepool.Local(c, rail, "seam-disabled-watch")
	rail.Bind(anchor).DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		if committed := c.Resolve(*anchor); committed.Valid() {
			st.disabled = committed.IsDisabled()
		}
	})

	if !active {
		// Still draw the static resting hairline when disabled so layout lines stay intact.
		if !o.hideVisual {
			rail.Draw(func(p *ui.Painter, r ui.Rect) {
				if r.W <= 0 || r.H <= 0 {
					return
				}
				p.Fill(ui.Rect{X: r.X + (r.W-1)/2, Y: r.Y, W: 1, H: r.H}, hairlineCol, 0)
			})
		}
		return seamDividerResult{}
	}

	accentCol := tok.Brand.Primary
	warnCol := tok.Status.Warning.Fill
	focusRing := tok.Focus.Ring
	focusHalo := tok.Focus.Halo
	focusW := tok.Focus.Width
	focusOff := tok.Focus.Offset
	keyStep := c.Theme().Space(2.5)

	rail.Children(func() {
		c.Key(st.generation)
		label := o.label
		if label == "" {
			label = "Divider"
		}
		handle := ui.Box(c).Fill().Focusable().Role(ui.RoleSplitter).Label(label).
			Cursor(ui.CursorResizeEW).FocusRing(false)

		// Keyboard adjustment (arrow keys move within [dragMin, dragMax] without collapsing).
		if handle.Shortcut(0, ui.KeyLeft) {
			next := clampFloat32(o.shown-o.sign*keyStep, o.dragMin, o.dragMax)
			commitResizeWidth(o.width, o.shown, next, o.dragMin, o.dragMax)
		}
		if handle.Shortcut(0, ui.KeyRight) {
			next := clampFloat32(o.shown+o.sign*keyStep, o.dragMin, o.dragMax)
			commitResizeWidth(o.width, o.shown, next, o.dragMin, o.dragMax)
		}

		if handle.DoubleClicked() {
			st.dragging = false
			st.armed = false
			if r := sanitizePositive(o.reset); r > 0 {
				*o.width = resetTargetWidth(r, o.minBound, o.staticMax)
			}
		} else {
			dx, _, held := handle.Dragged()
			_, _, ended := handle.DragEnded()
			canceled := handle.PressCanceled()

			switch {
			case held:
				if !st.dragging {
					st.dragging = true
					st.armed = false
					st.startSaved = *o.width
					st.startShown = o.shown
					st.raw = o.shown
				}
				if dx != 0 {
					st.raw += o.sign * dx
					next := clampFloat32(st.raw, o.dragMin, o.dragMax)
					commitResizeWidth(o.width, o.shown, next, o.dragMin, o.dragMax)
					st.armed = o.dragCollapse && o.onCollapse != nil &&
						collapseArmedForDrag(st.raw, st.startShown, o.collapseThreshold)
				}
			case ended:
				shouldCollapse := st.dragging && st.armed && o.dragCollapse && o.onCollapse != nil
				restore := st.startSaved
				st.dragging = false
				st.armed = false
				if shouldCollapse {
					*o.width = restore
					o.onCollapse()
				}
			case canceled:
				if st.dragging && st.armed {
					*o.width = st.startSaved
				}
				st.dragging = false
				st.armed = false
			default:
				st.dragging = false
				st.armed = false
			}
		}

		if o.hideVisual {
			handle.Opacity(0)
		}

		hovered := handle.Hovered()
		dragging := st.dragging
		armed := st.armed
		focusVis := handle.FocusVisible()
		handle.Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 0 {
				return
			}
			cx := r.X + (r.W-1)/2
			lineW := float32(1)
			col := hairlineCol
			switch {
			case armed:
				col = warnCol
				lineW = seamDragHighlightW
			case dragging:
				col = accentCol
				lineW = seamDragHighlightW
			case hovered:
				col = accentCol
			}
			lineX := cx
			if lineW > 1 {
				lineX = cx - (lineW-1)/2
			}
			p.Fill(ui.Rect{X: lineX, Y: r.Y, W: lineW, H: r.H}, col, 0)
			if focusVis {
				ringR := ui.Rect{X: cx - focusOff, Y: r.Y, W: 1 + 2*focusOff, H: r.H}
				if focusHalo.A > 0 {
					p.Stroke(ringR, focusHalo, 0, focusW+1)
				}
				p.Stroke(ringR, focusRing, 0, focusW)
			}
		})
	})

	return seamDividerResult{
		dragging:      st.dragging,
		collapseArmed: st.armed,
	}
}
