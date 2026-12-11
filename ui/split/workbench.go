package split

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/splitcore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// WorkbenchPane identifies a local ABC presentation, not an application route.
type WorkbenchPane uint8

const (
	WorkbenchAll WorkbenchPane = iota
	WorkbenchNavigation
	WorkbenchConversation
	WorkbenchTool
)

func toCoreWorkbenchPane(p WorkbenchPane) splitcore.WorkbenchPane {
	switch p {
	case WorkbenchAll:
		return splitcore.WorkbenchAll
	case WorkbenchNavigation:
		return splitcore.WorkbenchNavigation
	case WorkbenchConversation:
		return splitcore.WorkbenchConversation
	case WorkbenchTool:
		return splitcore.WorkbenchTool
	default:
		return splitcore.WorkbenchPane(p)
	}
}

// WorkbenchLayoutOptions keeps the two user widths independent of tool/session.
// Width is the actual bounded container width. Single-pane modes retain the
// same native parents, editors and scroll states. Recovery belongs outside.
// Optional NavigationMin/Max/MaxRatio, ToolMin/Max/MaxRatio, and ConversationMin
// constrain live resizing and narrow-window compression without mutating saved
// widths. DragCollapse (default false) lets users collapse A2 or C1 by dragging
// past its collapse threshold and releasing.
// ReduceMotion disables animated A/C panel reveals in addition to the system preference.
type WorkbenchLayoutOptions struct {
	Width                        float32
	NavigationWidth, ToolWidth   *float32
	NavigationReset, ToolReset   float32
	NavigationMin, NavigationMax float32
	NavigationMaxRatio           float32
	ToolMin, ToolMax             float32
	ToolMaxRatio                 float32
	ConversationMin              float32
	DragCollapse                 bool
	NavigationCollapseThreshold  float32
	ToolCollapseThreshold        float32
	OnNavigationCollapse         func()
	OnToolCollapse               func()
	Pane                         WorkbenchPane
	NavigationClosed, ToolClosed bool
	ReduceMotion                 bool
}

type workbenchRevealKey struct{}

type workbenchRevealState struct {
	core        splitcore.RevealState
	navReveal   motion.PanelRevealState
	toolReveal  motion.PanelRevealState
	lastNavPtr  *float32
	lastToolPtr *float32
	navArmed    bool
	toolArmed   bool
}

type revealStepInput struct {
	width        float32
	pane         splitcore.WorkbenchPane
	navPtr       *float32
	toolPtr      *float32
	navFitted    float32
	toolFitted   float32
	showA, showC bool
	reduceMotion bool
	forceSnap    bool
	target       splitcore.WorkbenchAlloc
}

type revealStepOutput struct {
	step      splitcore.RevealStep
	navFrame  motion.PanelRevealFrame
	toolFrame motion.PanelRevealFrame
}

func (st *workbenchRevealState) step(c *ui.Context, root ui.Element, in revealStepInput) revealStepOutput {
	plan := st.core.Prepare(splitcore.RevealPrepareInput{
		Width:              in.width,
		Pane:               in.pane,
		NavBindingChanged:  in.navPtr != st.lastNavPtr,
		ToolBindingChanged: in.toolPtr != st.lastToolPtr,
		NavFitted:          in.navFitted,
		ToolFitted:         in.toolFitted,
		ShowA:              in.showA,
		ShowC:              in.showC,
		ReduceMotion:       motion.Reduced(c, in.reduceMotion),
		ForceSnap:          in.forceSnap,
		Target:             in.target,
	})
	navFrame := st.navReveal.Step(c, root, "wb-nav-reveal", in.showA, motion.PanelRevealStepOptions{
		Edge:         motion.PanelEdgeLeft,
		Snap:         plan.GlobalSnap,
		ReduceMotion: in.reduceMotion,
	})
	toolFrame := st.toolReveal.Step(c, root, "wb-tool-reveal", in.showC, motion.PanelRevealStepOptions{
		Edge:         motion.PanelEdgeRight,
		Snap:         plan.GlobalSnap,
		ReduceMotion: in.reduceMotion,
	})
	step := st.core.Finish(plan, splitcore.RevealFinishInput{
		NavActive:    navFrame.Active,
		NavProgress:  navFrame.Progress,
		ToolActive:   toolFrame.Active,
		ToolProgress: toolFrame.Progress,
	})
	st.lastNavPtr = in.navPtr
	st.lastToolPtr = in.toolPtr

	return revealStepOutput{
		step:      step,
		navFrame:  navFrame,
		toolFrame: toolFrame,
	}
}

// WorkbenchLayout allocates stable A/B/C slots. Native Split owns divider input,
// focus, keyboard and reset when no custom bounds are specified; bounded layouts
// enforce NavigationMin/Max, ToolMin/Max, ConversationMin, and optional
// DragCollapse via flush-seam dividers. Toggling NavigationClosed or ToolClosed
// in WorkbenchAll mode animates A and C smoothly using the shared panel reveal
// motion while preserving pane identity, local state, drafts and native undo.
// Container resizes, single-pane switches, active divider edits, keyboard rail
// focus and ReduceMotion settle immediately. No routing, data, lifecycle or
// execution is owned here. Key before construction and allocate height/Grow in
// a bounded parent.
func WorkbenchLayout(c *ui.Context, o WorkbenchLayoutOptions, navigation, conversation, tool func()) ui.Element {
	viewportW, _ := c.Size()
	minPane, gutter := dividerMetrics(c.Theme())
	corePane := toCoreWorkbenchPane(o.Pane)
	navSaved, hasNav := optionalFloat32(o.NavigationWidth)
	toolSaved, hasTool := optionalFloat32(o.ToolWidth)

	plan := splitcore.PlanWorkbench(splitcore.WorkbenchInput{
		Width:            o.Width,
		ViewportWidth:    viewportW,
		MinPane:          minPane,
		Gutter:           gutter,
		Pane:             corePane,
		NavigationClosed: o.NavigationClosed,
		ToolClosed:       o.ToolClosed,
		NavSaved:         navSaved,
		HasNavSaved:      hasNav,
		ToolSaved:        toolSaved,
		HasToolSaved:     hasTool,
		Bounds: splitcore.WorkbenchBoundsInput{
			NavigationMin:               o.NavigationMin,
			NavigationMax:               o.NavigationMax,
			NavigationMaxRatio:          o.NavigationMaxRatio,
			ToolMin:                     o.ToolMin,
			ToolMax:                     o.ToolMax,
			ToolMaxRatio:                o.ToolMaxRatio,
			ConversationMin:             o.ConversationMin,
			DragCollapse:                o.DragCollapse,
			NavigationCollapseThreshold: o.NavigationCollapseThreshold,
			ToolCollapseThreshold:       o.ToolCollapseThreshold,
		},
	})

	root := ui.Box(c).Width(plan.Width).MinWidth(0)
	st := ui.Local(root, workbenchRevealKey{}, func() workbenchRevealState { return workbenchRevealState{} })
	navRailHandle := handlepool.Local(c, root, "wb-nav-rail-focus")
	toolRailHandle := handlepool.Local(c, root, "wb-tool-rail-focus")
	railFocused := (plan.ShowA && navRailHandle.FocusWithin(c)) || (plan.ShowC && toolRailHandle.FocusWithin(c))

	rev := st.step(c, root, revealStepInput{
		width:        plan.Width,
		pane:         corePane,
		navPtr:       o.NavigationWidth,
		toolPtr:      o.ToolWidth,
		navFitted:    plan.NavFitted,
		toolFitted:   plan.ToolFitted,
		showA:        plan.ShowA,
		showC:        plan.ShowC,
		reduceMotion: o.ReduceMotion,
		forceSnap:    railFocused,
		target:       plan.Target,
	})
	cur, navFrame, toolFrame := rev.step.Cur, rev.navFrame, rev.toolFrame

	tok := theme.TokensOf(c)
	dividerColor := tok.Border.Base
	if plan.Bounds.Custom {
		dividerColor = shellSeamColor(tok)
	}
	warnTint := tok.Status.Warning.Surface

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

		if plan.Bounds.Custom {
			st.navArmed, st.toolArmed = renderBoundedDividers(c, boundedDividersInput{
				showA:          plan.ShowA,
				showC:          plan.ShowC,
				hideNavVisual:  rev.step.HideNavVisual,
				hideToolVisual: rev.step.HideToolVisual,
				cur:            cur,
				bAlloc:         plan.Bounded,
				bounds:         plan.Bounds,
				navWidth:       o.NavigationWidth,
				toolWidth:      o.ToolWidth,
				navReset:       o.NavigationReset,
				toolReset:      o.ToolReset,
				toolTopInset:   0,
				onNavCollapse:  o.OnNavigationCollapse,
				onToolCollapse: o.OnToolCollapse,
				navFocus:       navRailHandle,
				toolFocus:      toolRailHandle,
			})
		} else {
			st.navArmed = false
			st.toolArmed = false
			rtl := c.Direction() == ui.RightToLeft
			c.Key("navigation-rail")
			navigationRail := ui.Box(c).Absolute().Top(0).Bottom(0).Start(0).End(plan.ToolRoom).Bind(navRailHandle).Hidden(!plan.ShowA || !plan.Target.Draggable)
			nativeDivider(c, navigationRail, "navigation-rail", rtl, plan.ShowA && plan.Target.Draggable, rev.step.HideNavVisual, o.NavigationWidth, o.NavigationReset, minPane, plan.Width-plan.ToolRoom, nil)

			c.Key("tool-rail")
			toolRail := ui.Box(c).Absolute().Top(0).Bottom(0).Start(plan.Left).End(0).Bind(toolRailHandle).Hidden(!plan.ShowC || !plan.Target.Draggable)
			nativeDivider(c, toolRail, "tool-rail", !rtl, plan.ShowC && plan.Target.Draggable, rev.step.HideToolVisual, o.ToolWidth, o.ToolReset, minPane, plan.Width-plan.Left, nil)
		}

		c.Key("slots")
		ui.Row(c).Fill().AlignItems(ui.Stretch).PassThrough().ZIndex(1).Children(func() {
			renderWorkbenchSidePane(c, "A", o.Pane == WorkbenchNavigation, plan.All, cur.AW, rev.step.ABodyW, navFrame, true, st.navArmed, warnTint, navigation)
			renderWorkbenchGap(c, "A-gap", plan.All, cur.AGap, rev.step.HideNavVisual, navFrame, dividerColor)

			c.Key("B")
			b := ui.Column(c).MinWidth(0).Clip().Hidden(o.Pane != WorkbenchAll && o.Pane != WorkbenchConversation)
			if plan.All {
				b.Width(max(0, cur.BW)).Shrink(0)
			} else {
				b.Grow(1)
			}
			b.Children(conversation)

			renderWorkbenchGap(c, "C-gap", plan.All, cur.CGap, rev.step.HideToolVisual, toolFrame, dividerColor)
			renderWorkbenchSidePane(c, "C", o.Pane == WorkbenchTool, plan.All, cur.CW, rev.step.CBodyW, toolFrame, false, st.toolArmed, warnTint, tool)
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
		col = dividerColor.Alpha(frame.Opacity)
	}
	gap.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 || col.A == 0 {
			return
		}
		p.Fill(ui.Rect{X: r.X + (r.W-1)/2, Y: r.Y, W: 1, H: r.H}, col, 0)
	})
}

func renderWorkbenchSidePane(c *ui.Context, key string, singlePane, all bool, slotWidth, bodyWidth float32, frame motion.PanelRevealFrame, isLeft, collapseArmed bool, armedTint ui.Color, contentFn func()) {
	c.Key(key)
	plan := splitcore.PlanSidePane(splitcore.SidePaneInput{
		SinglePane:      singlePane,
		All:             all,
		FrameVisible:    frame.Visible,
		FrameActive:     frame.Active,
		NeedsLayerFlush: frame.NeedsLayerFlush(),
		SlotWidth:       slotWidth,
		BodyWidth:       bodyWidth,
		IsLeft:          isLeft,
		CollapseArmed:   collapseArmed,
	})
	slot := ui.Box(c).MinWidth(0)

	switch plan.Mode {
	case splitcore.SidePaneSingle:
		slot.Grow(1).Clip()
	case splitcore.SidePaneLayerFlush:
		// Zero-width unclipped slot allows the 1x1 transparent layer to run
		// MyGo's dropGroupLayer cleanup on this paint pass without allocating
		// any flow space.
		slot.Width(0).Shrink(0)
	case splitcore.SidePaneHidden:
		slot.Hidden(true).Clip()
	case splitcore.SidePaneRevealing, splitcore.SidePaneSettled:
		slot.Width(plan.SlotWidth).Shrink(0).Clip()
	}

	slot.Children(func() {
		c.Key("layer")
		layer := ui.Box(c).MinWidth(0).MinHeight(0)
		switch plan.Mode {
		case splitcore.SidePaneLayerFlush:
			layer.Absolute().Top(0).Size(1, 1).PassThrough().IgnoreInput(true).Disabled(true).DimDisabled(false).AccessHidden(true)
			if plan.AnchorEnd {
				layer.End(0)
			} else {
				layer.Start(0)
			}
			layer.Draw(func(_ *ui.Painter, _ ui.Rect) {
				frame.MarkLayerFlushed()
			})
		case splitcore.SidePaneRevealing:
			layer.Absolute().Top(0).Bottom(0).Width(plan.BodyWidth)
			if plan.AnchorEnd {
				layer.End(0)
			} else {
				layer.Start(0)
			}
			frame.ApplyContent(layer)
		default:
			layer.Fill()
		}

		layer.Children(func() {
			c.Key("content")
			content := ui.Column(c).Fill().MinWidth(0).MinHeight(0)
			if plan.HideContent {
				content.Hidden(true)
			}
			if plan.ShowArmedTint {
				content.DrawOver(func(p *ui.Painter, r ui.Rect) {
					if r.W > 0 && r.H > 0 {
						p.Fill(r, armedTint, 0)
					}
				})
			}
			content.Children(contentFn)
		})
	})
}
