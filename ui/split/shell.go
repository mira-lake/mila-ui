package split

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/splitcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
)

// ShellLayoutPrefs stores persistent desktop workbench pane widths and
// collapsed states. Its zero value uses default widths with panes open and
// marshals to "{}".
type ShellLayoutPrefs struct {
	NavigationWidth  float32 `json:"navigation_width,omitempty"`
	ToolWidth        float32 `json:"tool_width,omitempty"`
	NavigationClosed bool    `json:"navigation_closed,omitempty"`
	ToolClosed       bool    `json:"tool_closed,omitempty"`
}

// ShellLayoutOptions configures the multi-region application shell layout.
// Width is the actual available content width. Pass Prefs and OnPrefsChange to
// persist pane widths and collapsed states as a pure-value snapshot; when Prefs
// is non-nil, ShellLayout reads and writes Prefs directly (treating zero widths
// as NavigationReset/ToolReset defaults) and invokes OnPrefsChange once on
// resize commit (pointer release after width change, double-click reset, or
// keyboard step) or drag-collapse. When Prefs is nil, retain NavigationWidth
// and ToolWidth on the window model (initialized to 280 and 340 DIPs).
//
// When ShellLayoutSlots.TitleBar is non-nil (and ShowTitleBarFunc is nil or
// returns true), a full-width top window bar (TitleBarHeight, default 34 DIP)
// spans above A1, A2, B1, and C1 so desktop window controls never collide with
// vertical pane seams on Windows, Linux, or macOS. Leave TitleBar nil on web
// hosts so all four columns start at Top=0.
//
// When ShellLayoutSlots.ToolSwitch is non-nil (and ShowToolSwitchFunc is nil or
// returns true), a right-wing header strip (HeaderHeight, default 38 DIP) spans
// above B1 and C1 while A1 (RailWidth, default 52 DIP) and A2 (Navigation) span
// full body height. Leave ToolSwitch nil when B1 and C1 render their own
// aligned header or tab bars.
//
// Optional NavigationMin/Max/MaxRatio, ToolMin/Max/MaxRatio, and ConversationMin
// constrain live divider dragging and narrow-window compression without mutating
// caller-saved widths. DragCollapse (default false) enables dragging A2 or C1 far
// past its minimum width and releasing to collapse via Prefs/OnPrefsChange and
// OnNavigationCollapse/OnToolCollapse.
// Pane selects an explicit single-region presentation for a narrow container.
// ReduceMotion disables animated A2/C1 panel reveals in addition to the system preference.
type ShellLayoutOptions struct {
	Width                        float32
	WidthFunc                    func() float32
	TitleBarHeight               float32
	TitleBarHeightFunc           func() float32
	RailWidth                    float32
	RailWidthFunc                func() float32
	HeaderHeight                 float32
	HeaderHeightFunc             func() float32
	CardsMaxWidth                float32
	CardsMaxWidthFunc            func() float32
	CardsTopInset                float32
	CardsTopInsetFunc            func() float32
	Prefs                        *ui.Signal[ShellLayoutPrefs]
	PrefsFunc                    func() *ui.Signal[ShellLayoutPrefs]
	OnPrefsChange                func(ShellLayoutPrefs)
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
	NavigationClosed, ToolClosed bool
	NavigationClosedFunc         func() bool
	ToolClosedFunc               func() bool
	CardsClosed                  bool
	CardsClosedFunc              func() bool
	Pane                         WorkbenchPane
	PaneFunc                     func() WorkbenchPane
	ReduceMotion                 bool
	ReduceMotionFunc             func() bool
	// ShowTitleBarFunc optionally toggles slots.TitleBar reactively while
	// preserving all body slot identities, focus, and undo history.
	ShowTitleBarFunc func() bool
	// ShowToolSwitchFunc optionally toggles slots.ToolSwitch reactively while
	// preserving all body slot identities, focus, and undo history.
	ShowToolSwitchFunc func() bool
}

// ShellLayoutSlots supplies region callbacks without transferring application state
// or routing to the layout. Nil slots are empty. Body slots (NavigationRail,
// Navigation, Conversation, Cards, Tool) retain their keyed parents across
// visibility and TitleBar toggles and stay mounted while hidden; TitleBar and
// ToolSwitch mount only while active. Callbacks must not start external work.
type ShellLayoutSlots struct {
	TitleBar       func() // Optional full-width top window/system bar above A1, A2, B1, and C1. Leave nil on web hosts.
	NavigationRail func() // A1: fixed navigation rail beneath TitleBar (full height when TitleBar is nil).
	Navigation     func() // A2: resizable project/session sidebar beneath TitleBar.
	Conversation   func() // B1: main workspace / conversation surface beneath TitleBar (and ToolSwitch when supplied).
	Cards          func() // B2: floating cards over Conversation, inset by CardsTopInset (default 16 DIP) from top and 16 DIP from right, capped at CardsMaxWidth (default 280 DIP) and 90% width / 80% height.
	Tool           func() // C1: resizable right tool pane beneath TitleBar (and ToolSwitch when supplied).
	ToolSwitch     func() // C2: optional right-wing header strip spanning B1 and C1; leave nil when B1 and C1 own their own headers.
}

// ShellLayout renders the canonical multi-region application shell: an optional
// full-width TitleBar above a four-column body of fixed A1 rail, resizable A2
// sidebar, flexible B1 workspace (with floating B2 cards), and resizable C1
// tool pane, plus an optional right-wing C2 header strip.
// Key before construction when reordering siblings and give the returned element
// a bounded height/Grow. The layout owns no business content, routing,
// persistence or process lifetime.
func ShellLayout(o ShellLayoutOptions, slots ShellLayoutSlots) ui.Element {
	c := ui.Current()
	sizeReader := c.Size()
	reducedReader := mount.LiveReduced(o.ReduceMotion, o.ReduceMotionFunc)

	readPane := func() WorkbenchPane {
		if o.PaneFunc != nil {
			return o.PaneFunc()
		}
		return o.Pane
	}
	readHasTitleBar := func() bool {
		if slots.TitleBar == nil {
			return false
		}
		if o.ShowTitleBarFunc != nil {
			return o.ShowTitleBarFunc()
		}
		return true
	}
	readHasHeader := func() bool {
		if slots.ToolSwitch == nil {
			return false
		}
		if o.ShowToolSwitchFunc != nil {
			return o.ShowToolSwitchFunc()
		}
		return true
	}

	root := ui.Column().Style(
		s.MinWidth(0),
		s.MinHeight(0),
		s.Overflow(s.Clip),
	)
	tokens := paintutil.ObserveTheme(root)
	rtlSig := mount.WatchRTL(c, root)

	type shellLayoutFrame struct {
		plan        splitcore.ShellPlan
		pane        WorkbenchPane
		corePane    splitcore.WorkbenchPane
		prefsSig    *ui.Signal[ShellLayoutPrefs]
		navBinding  widthBinding
		toolBinding widthBinding
		navClosed   bool
		toolClosed  bool
		cardsClosed bool
		hasTitleBar bool
		hasHeader   bool
		keyStep     float32
	}

	layoutMemo := ui.NewMemoFunc(func() *shellLayoutFrame {
		viewportW := sizeReader.Get().Width
		minPane, _, _, keyStep := dividerMetrics(c.Theme())
		pane := readPane()
		corePane := toCoreWorkbenchPane(pane)
		prefsSig := readers.Resolve(o.Prefs, o.PrefsFunc)

		var navBinding, toolBinding widthBinding
		var navSaved, toolSaved float32
		var hasNav, hasTool bool
		var navClosed, toolClosed bool

		if prefsSig != nil {
			p := prefsSig.Get()
			navBinding = prefsNavWidthBinding(prefsSig)
			toolBinding = prefsToolWidthBinding(prefsSig)
			navSaved, hasNav = p.NavigationWidth, true
			toolSaved, hasTool = p.ToolWidth, true
			navClosed, toolClosed = p.NavigationClosed, p.ToolClosed
		} else {
			navSig := readers.Resolve(o.NavigationWidth, o.NavigationWidthFunc)
			toolSig := readers.Resolve(o.ToolWidth, o.ToolWidthFunc)
			navBinding = signalWidthBinding(navSig)
			toolBinding = signalWidthBinding(toolSig)
			if navSig != nil {
				navSaved, hasNav = navSig.Get(), true
			}
			if toolSig != nil {
				toolSaved, hasTool = toolSig.Get(), true
			}
			navClosed = readers.Resolve(o.NavigationClosed, o.NavigationClosedFunc)
			toolClosed = readers.Resolve(o.ToolClosed, o.ToolClosedFunc)
		}

		hasTitleBar := readHasTitleBar()
		hasHeader := readHasHeader()

		plan := splitcore.PlanShell(splitcore.ShellInput{
			Width:           readers.Resolve(o.Width, o.WidthFunc),
			ViewportWidth:   viewportW,
			TitleBarHeight:  readers.Resolve(o.TitleBarHeight, o.TitleBarHeightFunc),
			RailWidth:       readers.Resolve(o.RailWidth, o.RailWidthFunc),
			HeaderHeight:    readers.Resolve(o.HeaderHeight, o.HeaderHeightFunc),
			CardsMaxWidth:   readers.Resolve(o.CardsMaxWidth, o.CardsMaxWidthFunc),
			CardsTopInset:   readers.Resolve(o.CardsTopInset, o.CardsTopInsetFunc),
			NavigationReset: readers.Resolve(o.NavigationReset, o.NavigationResetFunc),
			ToolReset:       readers.Resolve(o.ToolReset, o.ToolResetFunc),
			HasTitleBar:     hasTitleBar,
			HasHeader:       hasHeader,
			RTL:             rtlSig.Get(),
			HasPrefs:        prefsSig != nil,
			Pane:            corePane,
			NavClosed:       navClosed,
			ToolClosed:      toolClosed,
			MinPane:         minPane,
			NavSaved:        navSaved,
			HasNavSaved:     hasNav,
			ToolSaved:       toolSaved,
			HasToolSaved:    hasTool,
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
		return &shellLayoutFrame{
			plan:        plan,
			pane:        pane,
			corePane:    corePane,
			prefsSig:    prefsSig,
			navBinding:  navBinding,
			toolBinding: toolBinding,
			navClosed:   navClosed,
			toolClosed:  toolClosed,
			cardsClosed: readers.Resolve(o.CardsClosed, o.CardsClosedFunc),
			hasTitleBar: hasTitleBar,
			hasHeader:   hasHeader,
			keyStep:     keyStep,
		}
	}, nil)

	root.Style(s.Dynamic(func() s.Attr {
		return s.Width(layoutMemo.Get().plan.Width)
	}))

	notifyPrefs := func(overrideNavClosed, overrideToolClosed *bool) {
		if o.OnPrefsChange == nil {
			return
		}
		lf := layoutMemo.Peek()
		if lf.prefsSig != nil {
			o.OnPrefsChange(lf.prefsSig.Peek())
			return
		}
		var snap ShellLayoutPrefs
		if lf.navBinding.valid() {
			snap.NavigationWidth = lf.navBinding.peek()
		}
		if lf.toolBinding.valid() {
			snap.ToolWidth = lf.toolBinding.peek()
		}
		snap.NavigationClosed = lf.navClosed
		snap.ToolClosed = lf.toolClosed
		if overrideNavClosed != nil {
			snap.NavigationClosed = *overrideNavClosed
		}
		if overrideToolClosed != nil {
			snap.ToolClosed = *overrideToolClosed
		}
		o.OnPrefsChange(snap)
	}

	onNavCollapse := func() {
		lf := layoutMemo.Peek()
		if !lf.plan.ShowA || !lf.plan.Bounded.Alloc.Draggable || !lf.plan.Bounds.DragCollapse {
			return
		}
		if lf.prefsSig != nil {
			p := lf.prefsSig.Peek()
			p.NavigationClosed = true
			lf.prefsSig.Set(p)
		}
		if o.OnNavigationCollapse != nil {
			o.OnNavigationCollapse()
		}
		closed := true
		notifyPrefs(&closed, nil)
	}
	onToolCollapse := func() {
		lf := layoutMemo.Peek()
		if !lf.plan.ShowC || !lf.plan.Bounded.Alloc.Draggable || !lf.plan.Bounds.DragCollapse {
			return
		}
		if lf.prefsSig != nil {
			p := lf.prefsSig.Peek()
			p.ToolClosed = true
			lf.prefsSig.Set(p)
		}
		if o.OnToolCollapse != nil {
			o.OnToolCollapse()
		}
		closed := true
		notifyPrefs(nil, &closed)
	}
	var onNavCommit, onToolCommit func(float32)
	if o.OnPrefsChange != nil {
		onNavCommit = func(float32) { notifyPrefs(nil, nil) }
		onToolCommit = func(float32) { notifyPrefs(nil, nil) }
	}

	return root.Children(func() {
		ui.Show(func() bool { return layoutMemo.Get().hasTitleBar }, func() {
			ui.Row().
				Key("titlebar").
				Style(
					s.Width(s.Fill),
					s.Shrink(0),
					s.MinWidth(0),
					s.Overflow(s.Clip),
					s.Align(s.Stretch),
					s.BorderWidth(0, 0, 1, 0),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(
							s.Height(layoutMemo.Get().plan.TitleBarHeight),
							s.BorderColor(shellSeamColor(*tok)),
						)
					}),
				).
				Children(func() {
					if slots.TitleBar != nil {
						slots.TitleBar()
					}
				})
		})

		ui.Row().
			Key("shell-body").
			Style(
				s.Width(s.Fill),
				s.Grow(1),
				s.MinWidth(0),
				s.MinHeight(0),
				s.Align(s.Stretch),
			).
			Children(func() {
				a1 := ui.Column().
					Key("A1").
					Style(
						s.Shrink(0),
						s.MinWidth(0),
						s.Overflow(s.Clip),
						s.Dynamic(func() s.Attr {
							p := layoutMemo.Get().plan
							tok := tokens.Get()
							return s.Of(
								s.Width(p.RailWidth),
								s.BorderWidth(0, p.A1BorderRight, 0, p.A1BorderLeft),
								s.BorderColor(shellSeamColor(*tok)),
							)
						}),
					)
				if slots.NavigationRail != nil {
					a1.Children(slots.NavigationRail)
				}

				wsRoot := ui.Box().
					Key("workspace").
					Style(
						s.Shrink(0),
						s.MinWidth(0),
						s.MinHeight(0),
						s.Dynamic(func() s.Attr {
							return s.Width(layoutMemo.Get().plan.WorkspaceWidth)
						}),
					)

				navOpenMemo := ui.NewMemo(func() bool { return layoutMemo.Get().plan.ShowA })
				toolOpenMemo := ui.NewMemo(func() bool { return layoutMemo.Get().plan.ShowC })

				navRailSig := ui.NewSignal(ui.Element{}).OwnedWrite()
				toolRailSig := ui.NewSignal(ui.Element{}).OwnedWrite()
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

				navReveal := motion.NewPanelReveal(wsRoot, navOpenMemo, motion.PanelRevealStepOptions{
					Edge:             motion.PanelEdgeLeft,
					ReduceMotionFunc: readRevealReduced,
				})
				toolReveal := motion.NewPanelReveal(wsRoot, toolOpenMemo, motion.PanelRevealStepOptions{
					Edge:             motion.PanelEdgeRight,
					ReduceMotionFunc: readRevealReduced,
				})
				navReveal.WatchDisabled(wsRoot)
				toolReveal.WatchDisabled(wsRoot)

				snapInit := false
				readers.WatchSnapshot(func() workbenchSnapKey {
					lf := layoutMemo.Get()
					return workbenchSnapKey{
						width:      lf.plan.WorkspaceWidth,
						pane:       lf.corePane,
						navID:      lf.navBinding.id,
						toolID:     lf.toolBinding.id,
						navFitted:  lf.plan.Bounded.NavIndependentFitted,
						toolFitted: lf.plan.Bounded.ToolIndependentFitted,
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
					plan := coord.core.Prepare(splitcore.RevealPrepareInput{
						Width:              lf.plan.WorkspaceWidth,
						Pane:               lf.corePane,
						NavBindingChanged:  lf.navBinding.id != coord.lastNav,
						ToolBindingChanged: lf.toolBinding.id != coord.lastTool,
						NavFitted:          lf.plan.Bounded.NavIndependentFitted,
						ToolFitted:         lf.plan.Bounded.ToolIndependentFitted,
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
					coord.lastNav = lf.navBinding.id
					coord.lastTool = lf.toolBinding.id
					coord.hasStep = true
					coord.lastStep = step
					return &step
				}, func(a, b *splitcore.RevealStep) bool { return *a == *b })

				placeMemo := ui.NewMemoFunc(func() *splitcore.ShellPlacement {
					lf := layoutMemo.Get()
					value := splitcore.PlanShellPlacement(stepMemo.Get().Cur, lf.plan.HeaderHeight, lf.corePane)
					return &value
				}, func(a, b *splitcore.ShellPlacement) bool { return *a == *b })

				wsRoot.Children(func() {
					var navRailEl, toolRailEl ui.Element
					navArmed, toolArmed := renderBoundedDividers(wsRoot, func() boundedDividersFrame {
						lf := layoutMemo.Get()
						step := stepMemo.Get()
						var navCol, toolCol func()
						if lf.prefsSig != nil || o.OnNavigationCollapse != nil || o.OnPrefsChange != nil {
							navCol = onNavCollapse
						}
						if lf.prefsSig != nil || o.OnToolCollapse != nil || o.OnPrefsChange != nil {
							toolCol = onToolCollapse
						}
						return boundedDividersFrame{
							showA:          lf.plan.ShowA,
							showC:          lf.plan.ShowC,
							hideNavVisual:  step.HideNavVisual,
							hideToolVisual: step.HideToolVisual,
							cur:            step.Cur,
							bAlloc:         lf.plan.Bounded,
							bounds:         lf.plan.Bounds,
							navBinding:     lf.navBinding,
							toolBinding:    lf.toolBinding,
							navReset:       lf.plan.NavReset,
							toolReset:      lf.plan.ToolReset,
							navDefault:     lf.plan.NavDefault,
							toolDefault:    lf.plan.ToolDefault,
							toolTopInset:   lf.plan.HeaderHeight,
							keyStep:        lf.keyStep,
							onNavCollapse:  navCol,
							onToolCollapse: toolCol,
							onNavCommit:    onNavCommit,
							onToolCommit:   onToolCommit,
						}
					}, &navRailEl, &toolRailEl)
					navRailSig.Set(navRailEl)
					toolRailSig.Set(toolRailEl)

					// Optional C2 header strip stays reachable above B1|C1 in
					// WorkbenchAll mode (or spanning workspace in single-pane modes).
					ui.Show(func() bool { return layoutMemo.Get().hasHeader }, func() {
						ui.Row().
							Key("C2").
							Style(
								s.Position(s.Absolute),
								s.Top(0),
								s.InsetEnd(0),
								s.MinWidth(0),
								s.Overflow(s.Clip),
								s.ZIndex(2),
								s.Align(s.Center),
								s.BorderWidth(0, 0, 1, 0),
								s.Dynamic(func() s.Attr {
									p := layoutMemo.Get().plan
									pl := placeMemo.Get()
									tok := tokens.Get()
									return s.Of(
										s.InsetStart(pl.C2Start),
										s.Height(p.HeaderHeight),
										s.BorderColor(shellSeamColor(*tok)),
									)
								}),
							).
							Children(func() {
								if slots.ToolSwitch != nil {
									slots.ToolSwitch()
								}
							})
					})

					// A2 spans full body height (Top=0) in WorkbenchAll and drops
					// beneath C2 (Top=headerHeight) in single-pane WorkbenchNavigation.
					ui.Row().
						Key("nav-host").
						Style(
							s.Position(s.Absolute),
							s.Bottom(0),
							s.InsetStart(0),
							s.Align(s.Stretch),
							s.ZIndex(1),
							s.Dynamic(func() s.Attr {
								lf := layoutMemo.Get()
								pl := placeMemo.Get()
								if lf.plan.All {
									return s.Of(s.Top(pl.NavTop), s.Width(pl.NavHostWidth))
								}
								return s.Of(s.Top(pl.NavTop), s.InsetEnd(0))
							}),
						).
						Hidden(func() bool {
							lf := layoutMemo.Get()
							return !lf.plan.All && placeMemo.Get().HideNavHost
						}).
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
										CollapseArmed:   navArmed.Get(),
									})
								},
								slots.Navigation,
							)
							renderWorkbenchGap(
								"A-gap",
								tokens,
								func() bool { return true },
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
						})

					// B1 (+B2 floating) and C1 sit beneath the optional header strip.
					ui.Row().
						Key("BC").
						Style(
							s.Position(s.Absolute),
							s.Bottom(0),
							s.InsetEnd(0),
							s.MinWidth(0),
							s.MinHeight(0),
							s.Align(s.Stretch),
							s.ZIndex(1),
							s.Dynamic(func() s.Attr {
								pl := placeMemo.Get()
								return s.Of(s.Top(pl.BCTop), s.InsetStart(pl.C2Start))
							}),
						).
						Hidden(func() bool {
							return placeMemo.Get().HideBC
						}).
						Children(func() {
							ui.Column().
								Key("B").
								Style(
									s.MinWidth(0),
									s.Overflow(s.Clip),
									s.Dynamic(func() s.Attr {
										lf := layoutMemo.Get()
										if lf.plan.All {
											return s.Of(s.Width(placeMemo.Get().BWidth), s.Shrink(0))
										}
										return s.Grow(1)
									}),
								).
								Hidden(func() bool {
									return placeMemo.Get().HideB
								}).
								Children(func() {
									renderShellConversation(
										func() shellCardsFrame {
											lf := layoutMemo.Get()
											pl := placeMemo.Get()
											bW := lf.plan.WorkspaceWidth
											if lf.plan.All {
												bW = pl.BWidth
											}
											return shellCardsFrame{
												closed:   lf.cardsClosed,
												maxWidth: lf.plan.CardsMaxWidth,
												topInset: lf.plan.CardsTopInset,
												bWidth:   bW,
											}
										},
										slots,
									)
								})

							renderWorkbenchGap(
								"C-gap",
								tokens,
								func() bool { return true },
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
										CollapseArmed:   toolArmed.Get(),
									})
								},
								slots.Tool,
							)
						})
				})

				ui.Watch(railFocusedMemo.Get, func(focused, _ bool) {
					if focused {
						navReveal.Snap()
						toolReveal.Snap()
					}
				})
			})
	})
}

type shellCardsFrame struct {
	closed   bool
	maxWidth float32
	topInset float32
	bWidth   float32
}

func renderShellConversation(readCards func() shellCardsFrame, slots ShellLayoutSlots) {
	cardsMemo := ui.NewMemoFunc(func() *shellCardsFrame {
		v := readCards()
		return &v
	}, func(a, b *shellCardsFrame) bool { return *a == *b })
	ui.Box().
		Key("conversation-surface").
		Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip)).
		Children(func() {
			b1 := ui.Column().
				Key("B1").
				Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0))
			if slots.Conversation != nil {
				b1.Children(slots.Conversation)
			}

			// The floating host caps the usable height after the inset.
			// Empty space around the cards still reaches B1.
			ui.Box().
				Key("cards-layer").
				Style(
					s.Position(s.Absolute),
					s.Bottom(0),
					s.Left(0),
					s.Right(0),
					s.MaxHeight(s.Percent(80)),
					s.MinHeight(0),
					s.ZIndex(2),
					s.Dynamic(func() s.Attr {
						return s.Top(cardsMemo.Get().topInset)
					}),
				).
				PassThrough(true).
				Hidden(func() bool {
					return cardsMemo.Get().closed
				}).
				Children(func() {
					b2 := ui.Column().
						Key("B2").
						Style(
							s.Position(s.Absolute),
							s.InsetStart(0),
							s.InsetEnd(16),
							s.MarginStart(s.AutoMargin),
							s.MaxHeight(s.Percent(100)),
							s.MinWidth(0),
							s.MinHeight(0),
							s.Dynamic(func() s.Attr {
								cf := cardsMemo.Get()
								effMaxW := cf.maxWidth
								if pct := cf.bWidth * 0.9; pct >= 0 && pct < effMaxW {
									effMaxW = pct
								}
								return s.MaxWidth(effMaxW)
							}),
						)
					if slots.Cards != nil {
						b2.Children(slots.Cards)
					}
				})
		})
}
