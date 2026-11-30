package split

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/ui/motion"
)

// WorkbenchPane identifies a local ABC presentation, not an application route.
type WorkbenchPane uint8

const (
	WorkbenchAll WorkbenchPane = iota
	WorkbenchNavigation
	WorkbenchConversation
	WorkbenchTool
)

// WorkbenchLayoutOptions keeps the two user widths independent of tool/session.
// Width is the actual bounded container width. Single-pane modes retain the
// same native parents, editors and scroll states. Recovery belongs outside.
// ReduceMotion disables animated A/C panel reveals in addition to the system preference.
type WorkbenchLayoutOptions struct {
	Width                        float32
	NavigationWidth, ToolWidth   *float32
	NavigationReset, ToolReset   float32
	Pane                         WorkbenchPane
	NavigationClosed, ToolClosed bool
	ReduceMotion                 bool
}

type workbenchAlloc struct {
	aw, aGap, bw, cGap, cw float32
	draggable              bool
	showA, showC           bool
}

func computeWorkbenchAlloc(width, minPane, gutter float32, showA, showC bool, navW, toolW *float32) (alloc workbenchAlloc, toolRoom, left float32) {
	inset := (gutter - 1) / 2
	panes := 1
	if showA {
		panes++
	}
	if showC {
		panes++
	}
	// Below the minimum native drag range, share the room among the same
	// pane subtrees without gutters. Saved widths take over when room returns.
	draggable := width >= float32(panes)*minPane+float32(panes-1)
	aw, aGap, bw, cGap, cw := float32(0), float32(0), width, float32(0), float32(0)
	if draggable {
		if showC {
			toolRoom = minPane + 1
		}
		if showA {
			shown := fittedWidth(navW, minPane, width-toolRoom)
			left = shown + 1
			aw = max(0, shown-inset)
			aGap = gutter
			bw -= left + inset
		}
		if showC {
			shown := fittedWidth(toolW, minPane, width-left)
			cw = max(0, shown-inset)
			cGap = gutter
			bw -= shown + 1 + inset
		}
	} else {
		if showA {
			aw = width / float32(panes)
		}
		if showC {
			cw = width / float32(panes)
		}
		bw = width - aw - cw
	}
	bw = max(0, bw)
	return workbenchAlloc{
		aw:        aw,
		aGap:      aGap,
		bw:        bw,
		cGap:      cGap,
		cw:        cw,
		draggable: draggable,
		showA:     showA,
		showC:     showC,
	}, toolRoom, left
}

func lerpFloat32(a, b, t float32) float32 {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	return a + (b-a)*t
}

func lerpWorkbenchAlloc(from, to workbenchAlloc, t float32) workbenchAlloc {
	aw := lerpFloat32(from.aw, to.aw, t)
	aGap := lerpFloat32(from.aGap, to.aGap, t)
	cGap := lerpFloat32(from.cGap, to.cGap, t)
	cw := lerpFloat32(from.cw, to.cw, t)
	bw := lerpFloat32(from.bw, to.bw, t)
	return workbenchAlloc{
		aw:        aw,
		aGap:      aGap,
		bw:        max(0, bw),
		cGap:      cGap,
		cw:        cw,
		draggable: to.draggable,
		showA:     to.showA,
		showC:     to.showC,
	}
}

func revealFraction(p, from, to float32) float32 {
	span := to - from
	if span > -1e-4 && span < 1e-4 {
		return 1
	}
	u := (p - from) / span
	if u <= 0 {
		return 0
	}
	if u >= 1 {
		return 1
	}
	return u
}

type workbenchRevealKey struct{}

type workbenchRevealState struct {
	initialized bool
	navReveal   motion.PanelRevealState
	toolReveal  motion.PanelRevealState

	lastWidth      float32
	lastPane       WorkbenchPane
	lastNavPtr     *float32
	lastToolPtr    *float32
	lastNavFitted  float32
	lastToolFitted float32
	lastShowA      bool
	lastShowC      bool
	lastNavP       float32
	lastToolP      float32

	fromAlloc workbenchAlloc
	toAlloc   workbenchAlloc
	shown     workbenchAlloc
	lerpFromA float32
	lerpToA   float32
	lerpFromC float32
	lerpToC   float32
	dualAnim  bool
	aBodyW    float32
	cBodyW    float32
}

// WorkbenchLayout allocates stable A/B/C slots. Native Split owns divider input,
// focus, keyboard and reset. Toggling NavigationClosed or ToolClosed in
// WorkbenchAll mode animates A and C smoothly using the shared panel reveal
// motion while preserving pane identity, local state, drafts and native undo.
// Container resizes, single-pane switches, active divider edits, keyboard rail
// focus and ReduceMotion settle immediately. No routing, data, lifecycle or
// execution is owned here. Key before construction and allocate height/Grow in
// a bounded parent.
func WorkbenchLayout(c *ui.Context, o WorkbenchLayoutOptions, navigation, conversation, tool func()) ui.Element {
	width := boundedWidth(c, o.Width)
	minPane, gutter := dividerMetrics(c.Theme())
	all := o.Pane == WorkbenchAll
	showA, showC := !o.NavigationClosed && all, !o.ToolClosed && all
	target, toolRoom, left := computeWorkbenchAlloc(width, minPane, gutter, showA, showC, o.NavigationWidth, o.ToolWidth)

	root := ui.Box(c).Direction(ui.LeftToRight).Width(width).MinWidth(0)
	st := ui.Local(root, workbenchRevealKey{}, func() workbenchRevealState { return workbenchRevealState{} })
	navRailHandle := handlepool.Local(c, root, "wb-nav-rail-focus")
	toolRailHandle := handlepool.Local(c, root, "wb-tool-rail-focus")

	navFitted := fittedWidth(o.NavigationWidth, minPane, width)
	toolFitted := fittedWidth(o.ToolWidth, minPane, width)

	globalSnap := !st.initialized ||
		width != st.lastWidth ||
		o.Pane != st.lastPane ||
		o.ReduceMotion ||
		c.Preferences().ReduceMotion
	navEdited := o.NavigationWidth != st.lastNavPtr || (st.initialized && navFitted != st.lastNavFitted)
	toolEdited := o.ToolWidth != st.lastToolPtr || (st.initialized && toolFitted != st.lastToolFitted)
	if navEdited || toolEdited {
		globalSnap = true
	}
	if (showA && navRailHandle.FocusWithin(c)) || (showC && toolRailHandle.FocusWithin(c)) {
		globalSnap = true
	}

	prevShown := st.shown
	prevShowA, prevShowC := st.lastShowA, st.lastShowC
	prevNavP, prevToolP := st.lastNavP, st.lastToolP
	toggledA := st.initialized && showA != prevShowA
	toggledC := st.initialized && showC != prevShowC

	navFrame := st.navReveal.Step(c, root, "wb-nav-reveal", showA, motion.PanelRevealStepOptions{
		Edge:         motion.PanelEdgeLeft,
		Snap:         globalSnap,
		ReduceMotion: o.ReduceMotion,
	})
	toolFrame := st.toolReveal.Step(c, root, "wb-tool-reveal", showC, motion.PanelRevealStepOptions{
		Edge:         motion.PanelEdgeRight,
		Snap:         globalSnap,
		ReduceMotion: o.ReduceMotion,
	})

	cur := target
	anyAnim := navFrame.Active || toolFrame.Active
	if !anyAnim {
		st.fromAlloc = target
		st.toAlloc = target
		st.shown = target
		st.dualAnim = false
		st.aBodyW = target.aw
		st.cBodyW = target.cw
	} else {
		if toggledA || toggledC {
			if showA && target.aw > 0 {
				st.aBodyW = target.aw
			} else if st.aBodyW <= 0 {
				st.aBodyW = prevShown.aw
			}
			if showC && target.cw > 0 {
				st.cBodyW = target.cw
			} else if st.cBodyW <= 0 {
				st.cBodyW = prevShown.cw
			}
			st.fromAlloc = prevShown
			st.toAlloc = target
			st.lerpFromA = prevNavP
			if showA {
				st.lerpToA = 1
			} else {
				st.lerpToA = 0
			}
			st.lerpFromC = prevToolP
			if showC {
				st.lerpToC = 1
			} else {
				st.lerpToC = 0
			}
			st.dualAnim = (toggledA && toggledC) || (toggledA && toolFrame.Active) || (toggledC && navFrame.Active)
		}

		if st.dualAnim {
			// Keep A and C on independent progress fractions until both sides
			// settle so a shorter close (150ms) stays at zero while the other
			// side finishes a longer open (220ms).
			uA := revealFraction(navFrame.Progress, st.lerpFromA, st.lerpToA)
			uC := revealFraction(toolFrame.Progress, st.lerpFromC, st.lerpToC)
			aw := lerpFloat32(st.fromAlloc.aw, st.toAlloc.aw, uA)
			aGap := lerpFloat32(st.fromAlloc.aGap, st.toAlloc.aGap, uA)
			cw := lerpFloat32(st.fromAlloc.cw, st.toAlloc.cw, uC)
			cGap := lerpFloat32(st.fromAlloc.cGap, st.toAlloc.cGap, uC)
			if sum := aw + aGap + cw + cGap; sum > width && sum > 0 {
				scale := width / sum
				aw *= scale
				aGap *= scale
				cw *= scale
				cGap *= scale
			}
			cur = workbenchAlloc{
				aw:        aw,
				aGap:      aGap,
				bw:        max(0, width-aw-aGap-cw-cGap),
				cGap:      cGap,
				cw:        cw,
				draggable: st.toAlloc.draggable,
				showA:     st.toAlloc.showA,
				showC:     st.toAlloc.showC,
			}
		} else if navFrame.Active {
			u := revealFraction(navFrame.Progress, st.lerpFromA, st.lerpToA)
			cur = lerpWorkbenchAlloc(st.fromAlloc, st.toAlloc, u)
		} else {
			u := revealFraction(toolFrame.Progress, st.lerpFromC, st.lerpToC)
			cur = lerpWorkbenchAlloc(st.fromAlloc, st.toAlloc, u)
		}
		st.shown = cur
	}

	st.initialized = true
	st.lastWidth = width
	st.lastPane = o.Pane
	st.lastNavPtr = o.NavigationWidth
	st.lastToolPtr = o.ToolWidth
	st.lastNavFitted = navFitted
	st.lastToolFitted = toolFitted
	st.lastShowA = showA
	st.lastShowC = showC
	st.lastNavP = navFrame.Progress
	st.lastToolP = toolFrame.Progress

	hideNavVisual := navFrame.Active || (anyAnim && (cur.aGap != target.aGap || cur.aw != target.aw))
	hideToolVisual := toolFrame.Active || (anyAnim && (cur.cGap != target.cGap || cur.cw != target.cw))
	dividerColor := c.Theme().Border

	return root.Children(func() {
		if navFrame.NeedsDisabledWatch() {
			c.Key("wb-nav-disabled-watch")
			probe := ui.Box(c).Absolute().Top(0).Left(0).Size(1, 1).PassThrough().IgnoreInput(true).AccessHidden(true)
			st.navReveal.WatchDisabled(c, probe)
		}
		if toolFrame.NeedsDisabledWatch() {
			c.Key("wb-tool-disabled-watch")
			probe := ui.Box(c).Absolute().Top(0).Left(0).Size(1, 1).PassThrough().IgnoreInput(true).AccessHidden(true)
			st.toolReveal.WatchDisabled(c, probe)
		}

		c.Key("navigation-rail")
		navigationRail := ui.Box(c).Absolute().Top(0).Bottom(0).Left(0).Right(toolRoom).Bind(navRailHandle).Hidden(!showA || !target.draggable)
		nativeDivider(c, navigationRail, showA && target.draggable, hideNavVisual, o.NavigationWidth, o.NavigationReset, minPane, width-toolRoom)

		c.Key("tool-rail")
		toolRail := ui.Box(c).Absolute().Top(0).Bottom(0).Left(left).Right(0).Direction(ui.RightToLeft).Bind(toolRailHandle).Hidden(!showC || !target.draggable)
		nativeDivider(c, toolRail, showC && target.draggable, hideToolVisual, o.ToolWidth, o.ToolReset, minPane, width-left)

		c.Key("slots")
		ui.Row(c).Fill().AlignItems(ui.Stretch).PassThrough().ZIndex(1).Children(func() {
			renderWorkbenchSidePane(c, "A", o.Pane == WorkbenchNavigation, all, cur.aw, st.aBodyW, navFrame, true, navigation)
			renderWorkbenchGap(c, "A-gap", all, cur.aGap, hideNavVisual, navFrame, dividerColor)

			c.Key("B")
			b := ui.Column(c).MinWidth(0).Clip().Hidden(o.Pane != WorkbenchAll && o.Pane != WorkbenchConversation)
			if all {
				b.Width(max(0, cur.bw)).Shrink(0)
			} else {
				b.Grow(1)
			}
			b.Children(conversation)

			renderWorkbenchGap(c, "C-gap", all, cur.cGap, hideToolVisual, toolFrame, dividerColor)
			renderWorkbenchSidePane(c, "C", o.Pane == WorkbenchTool, all, cur.cw, st.cBodyW, toolFrame, false, tool)
		})
	})
}

func renderWorkbenchGap(c *ui.Context, key string, all bool, gapWidth float32, sliding bool, frame motion.PanelRevealFrame, dividerColor ui.Color) {
	c.Key(key)
	visible := all && gapWidth > 0
	gap := ui.Box(c).Width(gapWidth).Shrink(0).Hidden(!visible)
	if !sliding {
		gap.PassThrough()
		return
	}
	if !visible {
		return
	}
	col := dividerColor
	if frame.Active && frame.Opacity < 1 {
		col = dividerColor.Alpha(float32(dividerColor.A) / 255 * frame.Opacity)
	}
	gap.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 || col.A == 0 {
			return
		}
		p.Fill(ui.Rect{X: r.X + (r.W-1)/2, Y: r.Y, W: 1, H: r.H}, col, 0)
	})
}

func renderWorkbenchSidePane(c *ui.Context, key string, singlePane, all bool, slotWidth, bodyWidth float32, frame motion.PanelRevealFrame, isLeft bool, contentFn func()) {
	c.Key(key)
	flushing := !singlePane && frame.NeedsLayerFlush()
	visible := singlePane || (all && frame.Visible)
	slot := ui.Box(c).MinWidth(0)

	switch {
	case singlePane:
		slot.Grow(1).Clip()
	case !visible && flushing:
		// Zero-width unclipped slot allows the 1x1 transparent layer to run
		// MyGo's dropGroupLayer cleanup on this paint pass without allocating
		// any flow space.
		slot.Width(0).Shrink(0)
	case !visible:
		slot.Hidden(true).Clip()
	default:
		slot.Width(slotWidth).Shrink(0).Clip()
	}

	slot.Children(func() {
		c.Key("layer")
		layer := ui.Box(c).MinWidth(0).MinHeight(0)
		switch {
		case singlePane:
			layer.Fill()
		case !visible && flushing:
			layer.Absolute().Top(0).Size(1, 1).PassThrough().IgnoreInput(true).Disabled(true).DimDisabled(false).AccessHidden(true)
			if isLeft {
				layer.Left(0)
			} else {
				layer.Right(0)
			}
			layer.Draw(func(_ *ui.Painter, _ ui.Rect) {
				frame.MarkLayerFlushed()
			})
		case !visible:
			layer.Fill()
		case frame.Active && bodyWidth > 0:
			layer.Absolute().Top(0).Bottom(0).Width(bodyWidth)
			if isLeft {
				layer.Right(0)
			} else {
				layer.Left(0)
			}
			frame.ApplyContent(layer)
		default:
			layer.Fill()
		}

		layer.Children(func() {
			c.Key("content")
			content := ui.Column(c).Fill().MinWidth(0).MinHeight(0)
			if !visible && flushing {
				content.Hidden(true)
			}
			content.Children(contentFn)
		})
	})
}
