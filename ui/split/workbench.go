package split

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/splitcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
	WidthFunc                    func() float32
	NavigationWidth, ToolWidth   *ui.Signal[float32]
	NavigationWidthFunc          func() *ui.Signal[float32]
	ToolWidthFunc                func() *ui.Signal[float32]
	NavigationReset, ToolReset   float32
	NavigationResetFunc          func() float32
	ToolResetFunc                func() float32
	NavigationMin, NavigationMax float32
	NavigationMaxRatio           float32
	ToolMin, ToolMax             float32
	ToolMaxRatio                 float32
	ConversationMin              float32
	DragCollapse                 bool
	DragCollapseFunc             func() bool
	NavigationCollapseThreshold  float32
	ToolCollapseThreshold        float32
	OnNavigationCollapse         func()
	OnToolCollapse               func()
	Pane                         WorkbenchPane
	PaneFunc                     func() WorkbenchPane
	NavigationClosed, ToolClosed bool
	NavigationClosedFunc         func() bool
	ToolClosedFunc               func() bool
	ReduceMotion                 bool
	ReduceMotionFunc             func() bool
}

type workbenchSnapKey struct {
	width      float32
	pane       splitcore.WorkbenchPane
	navID      any
	toolID     any
	navFitted  float32
	toolFitted float32
}

type workbenchRevealCoord struct {
	core     splitcore.RevealState
	lastNav  any
	lastTool any
	hasStep  bool
	lastStep splitcore.RevealStep
}

// WorkbenchLayout allocates stable A/B/C slots. Native dividers own input,
// focus, keyboard and reset when no custom bounds are specified; bounded layouts
// enforce NavigationMin/Max, ToolMin/Max, ConversationMin, and optional
// DragCollapse via flush-seam dividers. Toggling NavigationClosed or ToolClosed
// in WorkbenchAll mode animates A and C smoothly using the shared panel reveal
// motion while preserving pane identity, local state, drafts and native undo.
// Container resizes, single-pane switches, active divider edits, keyboard rail
// focus and ReduceMotion settle immediately. No routing, data, lifecycle or
// execution is owned here. Key before construction when reordering siblings and
// give the returned element a bounded height/Grow.
func WorkbenchLayout(o WorkbenchLayoutOptions, navigation, conversation, tool func()) ui.Element {
	c := ui.Current()
	sizeReader := c.Size()
	reducedReader := mount.LiveReduced(o.ReduceMotion, o.ReduceMotionFunc)

	readPane := func() WorkbenchPane {
		if o.PaneFunc != nil {
			return o.PaneFunc()
		}
		return o.Pane
	}

	type wbLayoutFrame struct {
		plan     splitcore.WorkbenchPlan
		pane     WorkbenchPane
		corePane splitcore.WorkbenchPane
		navSig   *ui.Signal[float32]
		toolSig  *ui.Signal[float32]
		navVal   float32
		toolVal  float32
		navReset float32
		toolRst  float32
		minPane  float32
		grip     float32
		keyStep  float32
	}

	layoutMemo := ui.NewMemoFunc(func() *wbLayoutFrame {
		viewportW := sizeReader.Get().Width
		minPane, gutter, grip, keyStep := dividerMetrics(c.Theme())
		pane := readPane()
		corePane := toCoreWorkbenchPane(pane)
		navSig := readers.Resolve(o.NavigationWidth, o.NavigationWidthFunc)
		toolSig := readers.Resolve(o.ToolWidth, o.ToolWidthFunc)
		var navSaved, toolSaved float32
		hasNav, hasTool := navSig != nil, toolSig != nil
		if hasNav {
			navSaved = navSig.Get()
		}
		if hasTool {
			toolSaved = toolSig.Get()
		}
		plan := splitcore.PlanWorkbench(splitcore.WorkbenchInput{
			Width:            readers.Resolve(o.Width, o.WidthFunc),
			ViewportWidth:    viewportW,
			MinPane:          minPane,
			Gutter:           gutter,
			Pane:             corePane,
			NavigationClosed: readers.Resolve(o.NavigationClosed, o.NavigationClosedFunc),
			ToolClosed:       readers.Resolve(o.ToolClosed, o.ToolClosedFunc),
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
				DragCollapse:                readers.Resolve(o.DragCollapse, o.DragCollapseFunc),
				NavigationCollapseThreshold: o.NavigationCollapseThreshold,
				ToolCollapseThreshold:       o.ToolCollapseThreshold,
			},
		})
		return &wbLayoutFrame{
			plan:     plan,
			pane:     pane,
			corePane: corePane,
			navSig:   navSig,
			toolSig:  toolSig,
			navVal:   navSaved,
			toolVal:  toolSaved,
			navReset: readers.Resolve(o.NavigationReset, o.NavigationResetFunc),
			toolRst:  readers.Resolve(o.ToolReset, o.ToolResetFunc),
			minPane:  minPane,
			grip:     grip,
			keyStep:  keyStep,
		}
	}, nil)

	root := ui.Box().Style(
		s.MinWidth(0),
		s.Dynamic(func() s.Attr {
			return s.Width(layoutMemo.Get().plan.Width)
		}),
	)
	tokens := paintutil.ObserveTheme(root)
	rtlSig := mount.WatchRTL(c, root)

	navOpenMemo := ui.NewMemo(func() bool { return layoutMemo.Get().plan.ShowA })
	toolOpenMemo := ui.NewMemo(func() bool { return layoutMemo.Get().plan.ShowC })
	customBoundsMemo := ui.NewMemo(func() bool { return layoutMemo.Get().plan.Bounds.Custom })

	navRailSig := ui.NewSignal(ui.Element{}).OwnedWrite()
	toolRailSig := ui.NewSignal(ui.Element{}).OwnedWrite()
	navArmedSig := ui.NewSignal[*ui.Signal[bool]](nil).OwnedWrite()
	toolArmedSig := ui.NewSignal[*ui.Signal[bool]](nil).OwnedWrite()

	railFocusedMemo := ui.NewMemo(func() bool {
		navEl := navRailSig.Get()
		toolEl := toolRailSig.Get()
		navF := navEl.Valid() && navEl.FocusWithin()
		toolF := toolEl.Valid() && toolEl.FocusWithin()
		p := layoutMemo.Get().plan
		return (p.ShowA && navF) || (p.ShowC && toolF)
	})

	readRevealReduced := func() bool {
		if o.ReduceMotionFunc != nil {
			return o.ReduceMotionFunc() || railFocusedMemo.Get()
		}
		return o.ReduceMotion || railFocusedMemo.Get()
	}

	navReveal := motion.NewPanelReveal(root, navOpenMemo, motion.PanelRevealStepOptions{
		Edge:             motion.PanelEdgeLeft,
		ReduceMotionFunc: readRevealReduced,
	})
	toolReveal := motion.NewPanelReveal(root, toolOpenMemo, motion.PanelRevealStepOptions{
		Edge:             motion.PanelEdgeRight,
		ReduceMotionFunc: readRevealReduced,
	})
	navReveal.WatchDisabled(root)
	toolReveal.WatchDisabled(root)

	// Snap active reveals synchronously on structural changes (resize, pane switch,
	// binding swap, or live divider edit) before child layout bindings sample them.
	snapInit := false
	readers.WatchSnapshot(func() workbenchSnapKey {
		lf := layoutMemo.Get()
		var navID, toolID any
		if lf.navSig != nil {
			navID = lf.navSig
		}
		if lf.toolSig != nil {
			toolID = lf.toolSig
		}
		return workbenchSnapKey{
			width:      lf.plan.Width,
			pane:       lf.corePane,
			navID:      navID,
			toolID:     toolID,
			navFitted:  lf.plan.NavFitted,
			toolFitted: lf.plan.ToolFitted,
		}
	}, func(_, _ workbenchSnapKey) {
		if !snapInit {
			snapInit = true
			return
		}
		navReveal.Snap()
		toolReveal.Snap()
	})

	coord := &workbenchRevealCoord{}
	stepMemo := ui.NewMemoFunc(func() *splitcore.RevealStep {
		lf := layoutMemo.Get()
		navF := navReveal.Frame().Get()
		toolF := toolReveal.Frame().Get()
		if coord.hasStep && (navF.Open != lf.plan.ShowA || toolF.Open != lf.plan.ShowC) {
			value := coord.lastStep
			return &value
		}
		var navID, toolID any
		if lf.navSig != nil {
			navID = lf.navSig
		}
		if lf.toolSig != nil {
			toolID = lf.toolSig
		}
		plan := coord.core.Prepare(splitcore.RevealPrepareInput{
			Width:              lf.plan.Width,
			Pane:               lf.corePane,
			NavBindingChanged:  navID != coord.lastNav,
			ToolBindingChanged: toolID != coord.lastTool,
			NavFitted:          lf.plan.NavFitted,
			ToolFitted:         lf.plan.ToolFitted,
			ShowA:              lf.plan.ShowA,
			ShowC:              lf.plan.ShowC,
			ReduceMotion:       reducedReader.Get(),
			ForceSnap:          railFocusedMemo.Get(),
			Target:             lf.plan.Target,
		})
		step := coord.core.Finish(plan, splitcore.RevealFinishInput{
			NavActive:    navF.Active,
			NavProgress:  navF.Progress,
			ToolActive:   toolF.Active,
			ToolProgress: toolF.Progress,
		})
		coord.lastNav = navID
		coord.lastTool = toolID
		coord.hasStep = true
		coord.lastStep = step
		return &step
	}, func(a, b *splitcore.RevealStep) bool { return *a == *b })

	readNavArmed := func() bool {
		if sig := navArmedSig.Get(); sig != nil {
			return sig.Get()
		}
		return false
	}
	readToolArmed := func() bool {
		if sig := toolArmedSig.Get(); sig != nil {
			return sig.Get()
		}
		return false
	}

	root.Children(func() {
		ui.DynamicOn(customBoundsMemo.Get, func(custom bool) {
			if custom {
				var navEl, toolEl ui.Element
				na, ta := renderBoundedDividers(root, func() boundedDividersFrame {
					lf := layoutMemo.Get()
					step := stepMemo.Get()
					return boundedDividersFrame{
						showA:          lf.plan.ShowA,
						showC:          lf.plan.ShowC,
						hideNavVisual:  step.HideNavVisual,
						hideToolVisual: step.HideToolVisual,
						cur:            step.Cur,
						bAlloc:         lf.plan.Bounded,
						bounds:         lf.plan.Bounds,
						navBinding:     signalWidthBinding(lf.navSig),
						toolBinding:    signalWidthBinding(lf.toolSig),
						navReset:       lf.navReset,
						toolReset:      lf.toolRst,
						toolTopInset:   0,
						keyStep:        lf.keyStep,
						onNavCollapse:  o.OnNavigationCollapse,
						onToolCollapse: o.OnToolCollapse,
					}
				}, &navEl, &toolEl)
				navRailSig.Set(navEl)
				toolRailSig.Set(toolEl)
				navArmedSig.Set(na)
				toolArmedSig.Set(ta)
				return
			}

			var navEl, toolEl ui.Element
			navigationRail := ui.Box().
				Key("navigation-rail").
				Ref(&navEl).
				Style(
					s.Position(s.Absolute),
					s.Top(0),
					s.Bottom(0),
					s.InsetStart(0),
					s.Dynamic(func() s.Attr {
						return s.InsetEnd(layoutMemo.Get().plan.ToolRoom)
					}),
				).
				Hidden(func() bool {
					p := layoutMemo.Get().plan
					return !p.ShowA || !p.Target.Draggable
				})
			nativeDivider(navigationRail, "navigation-rail", func() nativeDividerSpec {
				lf := layoutMemo.Get()
				step := stepMemo.Get()
				return nativeDividerSpec{
					rtl:        rtlSig.Get(),
					visible:    lf.plan.ShowA && lf.plan.Target.Draggable,
					hideVisual: step.HideNavVisual,
					widthSig:   lf.navSig,
					saved:      lf.navVal,
					reset:      lf.navReset,
					minPane:    lf.minPane,
					room:       lf.plan.Width - lf.plan.ToolRoom,
					grip:       lf.grip,
					keyStep:    lf.keyStep,
				}
			})

			toolRail := ui.Box().
				Key("tool-rail").
				Ref(&toolEl).
				Style(
					s.Position(s.Absolute),
					s.Top(0),
					s.Bottom(0),
					s.InsetEnd(0),
					s.Dynamic(func() s.Attr {
						return s.InsetStart(layoutMemo.Get().plan.Left)
					}),
				).
				Hidden(func() bool {
					p := layoutMemo.Get().plan
					return !p.ShowC || !p.Target.Draggable
				})
			nativeDivider(toolRail, "tool-rail", func() nativeDividerSpec {
				lf := layoutMemo.Get()
				step := stepMemo.Get()
				return nativeDividerSpec{
					rtl:        !rtlSig.Get(),
					visible:    lf.plan.ShowC && lf.plan.Target.Draggable,
					hideVisual: step.HideToolVisual,
					widthSig:   lf.toolSig,
					saved:      lf.toolVal,
					reset:      lf.toolRst,
					minPane:    lf.minPane,
					room:       lf.plan.Width - lf.plan.Left,
					grip:       lf.grip,
					keyStep:    lf.keyStep,
				}
			})
			navRailSig.Set(navEl)
			toolRailSig.Set(toolEl)
			navArmedSig.Set(nil)
			toolArmedSig.Set(nil)
		})

		ui.Row().
			Key("slots").
			Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch), s.ZIndex(1)).
			PassThrough(true).
			Children(func() {
				renderWorkbenchSidePane(
					"A",
					tokens,
					navReveal,
					true,
					func() splitcore.SidePanePlan {
						lf := layoutMemo.Get()
						step := stepMemo.Get()
						frame := navReveal.Frame().Get()
						return splitcore.PlanSidePane(splitcore.SidePaneInput{
							SinglePane:      lf.pane == WorkbenchNavigation,
							All:             lf.plan.All,
							FrameVisible:    frame.Visible,
							FrameActive:     frame.Active,
							NeedsLayerFlush: false,
							SlotWidth:       step.Cur.AW,
							BodyWidth:       step.ABodyW,
							IsLeft:          true,
							CollapseArmed:   readNavArmed(),
						})
					},
					navigation,
				)

				renderWorkbenchGap(
					"A-gap",
					tokens,
					customBoundsMemo.Get,
					func() workbenchGapFrame {
						lf := layoutMemo.Get()
						step := stepMemo.Get()
						return workbenchGapFrame{
							all:     lf.plan.All,
							width:   step.Cur.AGap,
							sliding: step.HideNavVisual,
							frame:   navReveal.Frame().Get(),
						}
					},
				)

				b := ui.Column().
					Key("B").
					Style(
						s.MinWidth(0),
						s.Overflow(s.Clip),
						s.Dynamic(func() s.Attr {
							lf := layoutMemo.Get()
							if lf.plan.All {
								return s.Of(s.Width(max(0, stepMemo.Get().Cur.BW)), s.Shrink(0))
							}
							return s.Grow(1)
						}),
					).
					Hidden(func() bool {
						pane := layoutMemo.Get().pane
						return pane != WorkbenchAll && pane != WorkbenchConversation
					})
				if conversation != nil {
					b.Children(conversation)
				}

				renderWorkbenchGap(
					"C-gap",
					tokens,
					customBoundsMemo.Get,
					func() workbenchGapFrame {
						lf := layoutMemo.Get()
						step := stepMemo.Get()
						return workbenchGapFrame{
							all:     lf.plan.All,
							width:   step.Cur.CGap,
							sliding: step.HideToolVisual,
							frame:   toolReveal.Frame().Get(),
						}
					},
				)

				renderWorkbenchSidePane(
					"C",
					tokens,
					toolReveal,
					false,
					func() splitcore.SidePanePlan {
						lf := layoutMemo.Get()
						step := stepMemo.Get()
						frame := toolReveal.Frame().Get()
						return splitcore.PlanSidePane(splitcore.SidePaneInput{
							SinglePane:      lf.pane == WorkbenchTool,
							All:             lf.plan.All,
							FrameVisible:    frame.Visible,
							FrameActive:     frame.Active,
							NeedsLayerFlush: false,
							SlotWidth:       step.Cur.CW,
							BodyWidth:       step.CBodyW,
							IsLeft:          false,
							CollapseArmed:   readToolArmed(),
						})
					},
					tool,
				)
			})
	})

	// Focusing either divider rail via keyboard snaps in-flight reveals immediately.
	ui.Watch(railFocusedMemo.Get, func(focused, _ bool) {
		if focused {
			navReveal.Snap()
			toolReveal.Snap()
		}
	})

	return root
}

type workbenchGapFrame struct {
	all     bool
	width   float32
	sliding bool
	frame   motion.PanelRevealFrame
}

func renderWorkbenchGap(
	key string,
	tokens ui.Reader[*theme.Tokens],
	readUseShellSeam func() bool,
	readGap func() workbenchGapFrame,
) {
	gapMemo := ui.NewMemoFunc(func() *workbenchGapFrame {
		g := readGap()
		return &g
	}, func(a, b *workbenchGapFrame) bool { return *a == *b })
	gap := ui.Box().
		Key(key).
		Style(
			s.Shrink(0),
			s.Dynamic(func() s.Attr {
				return s.Width(gapMemo.Get().width)
			}),
		).
		PassThrough(func() bool {
			return !gapMemo.Get().sliding
		}).
		Hidden(func() bool {
			g := gapMemo.Get()
			return !(g.all && g.width > 0)
		})

	gap.Draw(func(p *ui.Painter, r ui.Rect) {
		g := gapMemo.Peek()
		if !g.sliding || !(g.all && g.width > 0) || r.W <= 0 || r.H <= 0 {
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		baseCol := tok.Border.Base
		if readUseShellSeam != nil && ui.Untrack(readUseShellSeam) {
			baseCol = shellSeamColor(*tok)
		}
		col := paintutil.Color(p.Theme(), baseCol)
		if g.frame.Active && g.frame.Opacity < 1 {
			col = col.Alpha(g.frame.Opacity)
		}
		if col.A == 0 {
			return
		}
		p.Fill(ui.Rect{X: r.X + (r.W-1)/2, Y: r.Y, W: 1, H: r.H}, col, 0)
	})

	type gapPaintKey struct {
		sliding bool
		opacity float32
		tok     *theme.Tokens
	}
	initDone := false
	readers.WatchSnapshot(func() gapPaintKey {
		g := gapMemo.Get()
		return gapPaintKey{
			sliding: g.sliding,
			opacity: g.frame.Opacity,
			tok:     tokens.Get(),
		}
	}, func(next, prev gapPaintKey) {
		if initDone && (next.sliding || prev.sliding) && gap.Valid() {
			gap.Repaint()
		}
		initDone = true
	})
}

func renderWorkbenchSidePane(
	key string,
	tokens ui.Reader[*theme.Tokens],
	ctrl *motion.PanelRevealController,
	isLeft bool,
	readPlan func() splitcore.SidePanePlan,
	contentFn func(),
) {
	_ = isLeft
	panePlanMemo := ui.NewMemoFunc(func() *splitcore.SidePanePlan {
		v := readPlan()
		return &v
	}, func(a, b *splitcore.SidePanePlan) bool { return *a == *b })

	slot := ui.Box().
		Key(key).
		Style(
			s.MinWidth(0),
			s.Overflow(s.Clip),
			s.Dynamic(func() s.Attr {
				p := panePlanMemo.Get()
				switch p.Mode {
				case splitcore.SidePaneSingle:
					return s.Grow(1)
				case splitcore.SidePaneRevealing, splitcore.SidePaneSettled:
					return s.Of(s.Width(p.SlotWidth), s.Shrink(0))
				default:
					return s.Of()
				}
			}),
		).
		Hidden(func() bool {
			return panePlanMemo.Get().Mode == splitcore.SidePaneHidden
		})

	slot.Children(func() {
		layer := ui.Box().
			Key("layer").
			Style(
				s.MinWidth(0),
				s.MinHeight(0),
				s.Dynamic(func() s.Attr {
					p := panePlanMemo.Get()
					if p.Mode == splitcore.SidePaneRevealing {
						anchor := s.InsetStart(0)
						if p.AnchorEnd {
							anchor = s.InsetEnd(0)
						}
						return s.Of(
							s.Position(s.Absolute),
							s.Top(0),
							s.Bottom(0),
							s.Width(p.BodyWidth),
							anchor,
						)
					}
					return s.Of(s.Width(s.Fill), s.Height(s.Fill))
				}),
			)
		ctrl.ApplyContent(layer)

		layer.Children(func() {
			content := ui.Column().
				Key("content").
				Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).
				Hidden(func() bool {
					return panePlanMemo.Get().HideContent
				})
			if contentFn != nil {
				content.Children(contentFn)
			}

			ui.Box().
				Key("armed-tint").
				Style(
					s.Position(s.Absolute),
					s.Insets(0),
					s.ZIndex(2),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						if tok == nil {
							tok = theme.TokensPtrFor(nil)
						}
						return s.Background(tok.Status.Warning.Surface)
					}),
				).
				PassThrough(true).
				IgnoreInput(true).
				AccessHidden(true).
				Hidden(func() bool {
					return !panePlanMemo.Get().ShowArmedTint
				})
		})
	})
}
