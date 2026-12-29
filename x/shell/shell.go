package shell

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/splitcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/seamdivider"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Prefs stores persistent desktop workbench pane widths and collapsed states.
// Its zero value uses default widths with panes open and marshals to "{}".
type Prefs struct {
	// NavigationWidth persists the A2 navigation sidebar width in DIPs; zero uses the reset default.
	NavigationWidth float32 `json:"navigation_width,omitempty"`
	// ToolWidth persists the C1 tool pane width in DIPs; zero uses the reset default.
	ToolWidth float32 `json:"tool_width,omitempty"`
	// NavigationClosed persists whether the A2 navigation sidebar is collapsed.
	NavigationClosed bool `json:"navigation_closed,omitempty"`
	// ToolClosed persists whether the C1 tool pane is collapsed.
	ToolClosed bool `json:"tool_closed,omitempty"`
}

// Options configures the multi-region application shell layout.
// Width is the optional available content width; leave non-positive to fill the
// parent container automatically (falling back to the window width before first
// layout). Pass Prefs and OnPrefsChange to persist pane widths and collapsed
// states as a pure-value snapshot; when Prefs is non-nil, Layout reads and
// writes Prefs directly (treating zero widths as NavigationReset/ToolReset
// defaults) and invokes OnPrefsChange once on resize commit (pointer release
// after width change, double-click reset, or keyboard step) or drag-collapse.
// When Prefs is nil, retain NavigationWidth and ToolWidth on the window model
// (initialized to 280 and 340 DIPs).
//
// When Slots.TitleBar is non-nil and HideTitleBar is nil or reports false, a
// full-width top window bar (TitleBarHeight, default 34 DIP) spans above A1,
// A2, B1, and C1 so desktop window controls never collide with vertical pane
// seams on Windows, Linux, or macOS. Leave TitleBar nil on web hosts so all
// four columns start at Top=0.
//
// When Slots.ToolSwitch is non-nil and HideToolSwitch is nil or reports false,
// a right-wing header strip (HeaderHeight, default 38 DIP) spans above B1 and
// C1 while A1 (RailWidth, default 52 DIP) and A2 (Navigation) span full body
// height. Leave ToolSwitch nil when B1 and C1 render their own aligned header
// or tab bars.
//
// Optional NavigationMin/Max/MaxRatio, ToolMin/Max/MaxRatio, and ConversationMin
// constrain live divider dragging and narrow-window compression without mutating
// caller-saved widths. DragCollapse (nil defaults to false) enables dragging A2
// or C1 far past its minimum width and releasing to collapse via
// Prefs/OnPrefsChange and OnNavigationCollapse/OnToolCollapse.
// Pane selects an explicit single-region presentation for a narrow container
// (nil defaults to PaneAll). Reduced motion is read from ambient
// motion.Reduced() and scoped theme.WithReducedMotion.
type Options struct {
	// Width sets the explicit content width in DIPs; non-positive fills the parent container automatically.
	Width float32
	// TitleBarHeight overrides the full-width top TitleBar height in DIPs; non-positive defaults to 34.
	TitleBarHeight float32
	// RailWidth overrides the fixed A1 navigation rail width in DIPs; non-positive defaults to 52.
	RailWidth float32
	// HeaderHeight overrides the C2 right-wing ToolSwitch header height in DIPs; non-positive defaults to 38.
	HeaderHeight float32
	// CardsMaxWidth caps the floating B2 cards column width in DIPs; non-positive defaults to 280.
	CardsMaxWidth float32
	// CardsTopInset offsets the floating B2 cards column from the top of Conversation in DIPs; non-positive defaults to 16.
	CardsTopInset float32
	// Prefs binds persistent pane widths and collapsed flags directly when non-nil.
	Prefs *ui.Signal[Prefs]
	// OnPrefsChange runs once on resize commit (release, double-click reset, keyboard step) or drag-collapse.
	OnPrefsChange func(Prefs)
	// NavigationWidth binds the caller-owned A2 sidebar width in DIPs when Prefs is nil.
	NavigationWidth *ui.Signal[float32]
	// ToolWidth binds the caller-owned C1 tool pane width in DIPs when Prefs is nil.
	ToolWidth *ui.Signal[float32]
	// NavigationReset sets the A2 sidebar default and double-click reset width in DIPs.
	NavigationReset float32
	// ToolReset sets the C1 tool pane default and double-click reset width in DIPs.
	ToolReset float32
	// NavigationMin constrains the minimum draggable and compressed width of the A2 sidebar in DIPs.
	NavigationMin float32
	// NavigationMax constrains the maximum draggable width of the A2 sidebar in DIPs.
	NavigationMax float32
	// NavigationMaxRatio constrains the A2 sidebar width as a fraction of available width when in (0, 1).
	NavigationMaxRatio float32
	// ToolMin constrains the minimum draggable and compressed width of the C1 tool pane in DIPs.
	ToolMin float32
	// ToolMax constrains the maximum draggable width of the C1 tool pane in DIPs.
	ToolMax float32
	// ToolMaxRatio constrains the C1 tool pane width as a fraction of available width when in (0, 1).
	ToolMaxRatio float32
	// ConversationMin preserves a minimum width in DIPs for the central B1 conversation surface.
	ConversationMin float32
	// DragCollapse enables dragging A2 or C1 past its collapse threshold and releasing to collapse.
	DragCollapse prop.Bool
	// NavigationCollapseThreshold sets the drag-collapse width threshold in DIPs for the A2 sidebar.
	NavigationCollapseThreshold float32
	// ToolCollapseThreshold sets the drag-collapse width threshold in DIPs for the C1 tool pane.
	ToolCollapseThreshold float32
	// OnNavigationCollapse runs when a drag-collapse gesture collapses the A2 sidebar.
	OnNavigationCollapse func()
	// OnToolCollapse runs when a drag-collapse gesture collapses the C1 tool pane.
	OnToolCollapse func()
	// NavigationClosed reactively collapses the A2 sidebar when Prefs is nil.
	NavigationClosed prop.Bool
	// ToolClosed reactively collapses the C1 tool pane when Prefs is nil.
	ToolClosed prop.Bool
	// CardsClosed reactively hides the floating B2 cards slot over Conversation.
	CardsClosed prop.Bool
	// Pane reactively selects PaneAll (nil default) or a single-region narrow layout.
	Pane func() Pane
	// HideTitleBar optionally hides slots.TitleBar reactively (nil defaults to
	// false, showing TitleBar whenever slots.TitleBar != nil) while preserving
	// all body slot identities, focus, and undo history.
	HideTitleBar prop.Bool
	// HideToolSwitch optionally hides slots.ToolSwitch reactively (nil defaults
	// to false, showing ToolSwitch whenever slots.ToolSwitch != nil) while
	// preserving all body slot identities, focus, and undo history.
	HideToolSwitch prop.Bool
}

// Slots supplies region callbacks without transferring application state or
// routing to the layout. Nil slots are empty. Body slots (NavigationRail,
// Navigation, Conversation, Cards, Tool) retain their keyed parents across
// visibility and TitleBar toggles and stay mounted while hidden; TitleBar and
// ToolSwitch mount only while active. Callbacks must not start external work.
type Slots struct {
	// TitleBar renders an optional full-width top window/system bar above A1, A2, B1, and C1; leave nil on web hosts.
	TitleBar func()
	// NavigationRail renders the fixed A1 navigation rail beneath TitleBar (full height when TitleBar is nil).
	NavigationRail func()
	// Navigation renders the resizable A2 project/session sidebar beneath TitleBar.
	Navigation func()
	// Conversation renders the main B1 workspace or conversation surface beneath TitleBar and ToolSwitch.
	Conversation func()
	// Cards renders floating B2 cards over Conversation, inset from top and right and capped by CardsMaxWidth.
	Cards func()
	// Tool renders the resizable C1 right tool pane beneath TitleBar and ToolSwitch.
	Tool func()
	// ToolSwitch renders an optional C2 right-wing header strip spanning B1 and C1; leave nil when B1 and C1 own their own headers.
	ToolSwitch func()
}

// Layout renders the canonical multi-region application shell: an optional
// full-width TitleBar above a four-column body of fixed A1 rail, resizable A2
// sidebar, flexible B1 workspace (with floating B2 cards), and resizable C1
// tool pane, plus an optional right-wing C2 header strip.
// Key before construction when reordering siblings and give the returned element
// a bounded height/Grow. The layout owns no business content, routing,
// persistence or process lifetime.
func Layout(o Options, slots Slots) ui.Element {
	c := ui.Current()
	sizeReader := c.Size()
	reducedReader := motion.Reduced()

	readPane := func() Pane {
		if o.Pane != nil {
			return o.Pane()
		}
		return PaneAll
	}
	readHasTitleBar := func() bool {
		return slots.TitleBar != nil && !prop.ReadBool(o.HideTitleBar)
	}
	readHasHeader := func() bool {
		return slots.ToolSwitch != nil && !prop.ReadBool(o.HideToolSwitch)
	}

	root := ui.Column().Style(
		s.MinWidth(0),
		s.MinHeight(0),
		s.Overflow(s.Clip),
	)
	tokens := paintutil.ObserveTheme(root)
	rtlSig := mount.WatchRTL(c, root)

	// When Prefs is supplied, bridge its NavigationWidth and ToolWidth fields to
	// two mount-local float32 signals consumed by seamdivider.Render. Field-level
	// change tracking preserves sibling host writes and prevents stale rollbacks
	// from clobbering newer external updates to o.Prefs.
	var navWidthSig, toolWidthSig *ui.Signal[float32]
	var syncNavToPrefs, syncToolToPrefs func(float32)
	if o.Prefs != nil {
		initPrefs := o.Prefs.Peek()
		navWidthSig = ui.NewSignal(initPrefs.NavigationWidth).OwnedWrite()
		toolWidthSig = ui.NewSignal(initPrefs.ToolWidth).OwnedWrite()
		lastNav := initPrefs.NavigationWidth
		lastTool := initPrefs.ToolWidth
		syncing := false

		syncNavToPrefs = func(v float32) {
			if syncing || sameFloat32Bits(v, lastNav) {
				return
			}
			p := o.Prefs.Peek()
			if !sameFloat32Bits(p.NavigationWidth, lastNav) {
				lastNav = p.NavigationWidth
				return
			}
			syncing = true
			p.NavigationWidth = v
			lastNav = v
			o.Prefs.Set(p)
			syncing = false
		}
		syncToolToPrefs = func(v float32) {
			if syncing || sameFloat32Bits(v, lastTool) {
				return
			}
			p := o.Prefs.Peek()
			if !sameFloat32Bits(p.ToolWidth, lastTool) {
				lastTool = p.ToolWidth
				return
			}
			syncing = true
			p.ToolWidth = v
			lastTool = v
			o.Prefs.Set(p)
			syncing = false
		}

		ui.Watch(o.Prefs.Get, func(p, _ Prefs) {
			if syncing {
				return
			}
			syncing = true
			if !sameFloat32Bits(p.NavigationWidth, lastNav) {
				lastNav = p.NavigationWidth
				if !sameFloat32Bits(navWidthSig.Peek(), p.NavigationWidth) {
					navWidthSig.Set(p.NavigationWidth)
				}
			}
			if !sameFloat32Bits(p.ToolWidth, lastTool) {
				lastTool = p.ToolWidth
				if !sameFloat32Bits(toolWidthSig.Peek(), p.ToolWidth) {
					toolWidthSig.Set(p.ToolWidth)
				}
			}
			syncing = false
		})
		ui.Watch(navWidthSig.Get, func(v, _ float32) {
			syncNavToPrefs(v)
		})
		ui.Watch(toolWidthSig.Get, func(v, _ float32) {
			syncToolToPrefs(v)
		})
		ui.OnCleanup(func() {
			syncNavToPrefs(navWidthSig.Peek())
			syncToolToPrefs(toolWidthSig.Peek())
		})
	} else {
		navWidthSig = o.NavigationWidth
		toolWidthSig = o.ToolWidth
	}

	type shellLayoutFrame struct {
		plan        splitcore.ShellPlan
		minPane     float32
		pane        Pane
		corePane    splitcore.WorkbenchPane
		navClosed   bool
		toolClosed  bool
		cardsClosed bool
		hasTitleBar bool
		hasHeader   bool
		fillRoot    bool
	}

	widthTrack := seamdivider.NewWidthTracker(c)
	widthTrack.Attach(root)
	layoutMemo := ui.NewMemoFunc(func() *shellLayoutFrame {
		viewportW := sizeReader.Get().Width
		minPane := minPaneWidth(tokens.Get().Native)
		pane := readPane()
		corePane := toCorePane(pane)

		var navSaved, toolSaved float32
		var hasNav, hasTool bool
		var navClosed, toolClosed bool

		if o.Prefs != nil {
			p := o.Prefs.Get()
			navSaved, hasNav = p.NavigationWidth, true
			toolSaved, hasTool = p.ToolWidth, true
			navClosed, toolClosed = p.NavigationClosed, p.ToolClosed
		} else {
			if o.NavigationWidth != nil {
				navSaved, hasNav = o.NavigationWidth.Get(), true
			}
			if o.ToolWidth != nil {
				toolSaved, hasTool = o.ToolWidth.Get(), true
			}
			navClosed = prop.ReadBool(o.NavigationClosed)
			toolClosed = prop.ReadBool(o.ToolClosed)
		}

		hasTitleBar := readHasTitleBar()
		hasHeader := readHasHeader()
		width, fillRoot := widthTrack.Resolve(o.Width, root, viewportW)

		plan := splitcore.PlanShell(splitcore.ShellInput{
			Width:           width,
			ViewportWidth:   viewportW,
			TitleBarHeight:  o.TitleBarHeight,
			RailWidth:       o.RailWidth,
			HeaderHeight:    o.HeaderHeight,
			CardsMaxWidth:   o.CardsMaxWidth,
			CardsTopInset:   o.CardsTopInset,
			NavigationReset: o.NavigationReset,
			ToolReset:       o.ToolReset,
			HasTitleBar:     hasTitleBar,
			HasHeader:       hasHeader,
			RTL:             rtlSig.Get(),
			HasPrefs:        o.Prefs != nil,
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
				DragCollapse:                prop.ReadBool(o.DragCollapse),
				NavigationCollapseThreshold: o.NavigationCollapseThreshold,
				ToolCollapseThreshold:       o.ToolCollapseThreshold,
			},
		})
		return &shellLayoutFrame{
			plan:        plan,
			minPane:     minPane,
			pane:        pane,
			corePane:    corePane,
			navClosed:   navClosed,
			toolClosed:  toolClosed,
			cardsClosed: prop.ReadBool(o.CardsClosed),
			hasTitleBar: hasTitleBar,
			hasHeader:   hasHeader,
			fillRoot:    fillRoot,
		}
	}, func(a, b *shellLayoutFrame) bool { return *a == *b })

	root.Style(s.Dynamic(func() s.Attr {
		lf := layoutMemo.Get()
		if lf.fillRoot {
			return s.Width(s.Fill)
		}
		return s.Width(lf.plan.Width)
	}))

	notifyPrefs := func(overrideNavClosed, overrideToolClosed *bool) {
		if o.OnPrefsChange == nil {
			return
		}
		if o.Prefs != nil {
			o.OnPrefsChange(o.Prefs.Peek())
			return
		}
		lf := layoutMemo.Peek()
		var snap Prefs
		if o.NavigationWidth != nil {
			snap.NavigationWidth = o.NavigationWidth.Peek()
		}
		if o.ToolWidth != nil {
			snap.ToolWidth = o.ToolWidth.Peek()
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
		if o.Prefs != nil {
			syncNavToPrefs(navWidthSig.Peek())
			p := o.Prefs.Peek()
			p.NavigationClosed = true
			o.Prefs.Set(p)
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
		if o.Prefs != nil {
			syncToolToPrefs(toolWidthSig.Peek())
			p := o.Prefs.Peek()
			p.ToolClosed = true
			o.Prefs.Set(p)
		}
		if o.OnToolCollapse != nil {
			o.OnToolCollapse()
		}
		closed := true
		notifyPrefs(nil, &closed)
	}
	var onNavCommit, onToolCommit func(float32)
	if o.Prefs != nil || o.OnPrefsChange != nil {
		onNavCommit = func(w float32) {
			if syncNavToPrefs != nil {
				syncNavToPrefs(w)
			}
			notifyPrefs(nil, nil)
		}
		onToolCommit = func(w float32) {
			if syncToolToPrefs != nil {
				syncToolToPrefs(w)
			}
			notifyPrefs(nil, nil)
		}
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
							s.BorderColor(shellSeamColor(tok)),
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
								s.BorderColor(shellSeamColor(tok)),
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

				// Single panes show their content without claiming a split width or divider.
				navOpenMemo := ui.NewMemo(func() bool {
					lf := layoutMemo.Get()
					return lf.plan.ShowA || lf.pane == PaneNavigation
				})
				toolOpenMemo := ui.NewMemo(func() bool {
					lf := layoutMemo.Get()
					return lf.plan.ShowC || lf.pane == PaneTool
				})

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
				var navReveal, toolReveal *motion.PanelRevealController
				theme.WithReducedMotion(railFocusedMemo, func() {
					navReveal = motion.NewPanelReveal(wsRoot, navOpenMemo, motion.PanelRevealStepOptions{
						Edge: motion.PanelEdgeLeft,
					})
					toolReveal = motion.NewPanelReveal(wsRoot, toolOpenMemo, motion.PanelRevealStepOptions{
						Edge: motion.PanelEdgeRight,
					})
				})
				navReveal.WatchDisabled(wsRoot)
				toolReveal.WatchDisabled(wsRoot)

				type snapKey struct {
					widthBits      uint32
					minPane        float32
					pane           splitcore.WorkbenchPane
					navFittedBits  uint32
					toolFittedBits uint32
				}
				snapInit := false
				var nextSnap, lastSnap snapKey
				readers.Watch(func() bool {
					lf := layoutMemo.Get()
					nextSnap = snapKey{
						widthBits:      math.Float32bits(lf.plan.WorkspaceWidth),
						minPane:        lf.minPane,
						pane:           lf.corePane,
						navFittedBits:  math.Float32bits(lf.plan.Bounded.NavIndependentFitted),
						toolFittedBits: math.Float32bits(lf.plan.Bounded.ToolIndependentFitted),
					}
					return nextSnap == lastSnap
				}, func() {
					lastSnap = nextSnap
					if !snapInit {
						snapInit = true
						return
					}
					navReveal.Snap()
					toolReveal.Snap()
				})

				coord := &workbenchRevealCoord{}
				stepVersion := readers.VersionMemo(func() bool {
					lf := layoutMemo.Get()
					navF := navReveal.Frame().Get()
					toolF := toolReveal.Frame().Get()
					if coord.hasStep && (navF.Open != navOpenMemo.Get() || toolF.Open != toolOpenMemo.Get()) {
						return false
					}
					plan := coord.core.Prepare(splitcore.RevealPrepareInput{
						Width:        lf.plan.WorkspaceWidth,
						Pane:         lf.corePane,
						NavFitted:    lf.plan.Bounded.NavIndependentFitted,
						ToolFitted:   lf.plan.Bounded.ToolIndependentFitted,
						ShowA:        lf.plan.ShowA,
						ShowC:        lf.plan.ShowC,
						ReduceMotion: reducedReader.Get(),
						ForceSnap:    railFocusedMemo.Get(),
						Target:       lf.plan.Bounded.Alloc,
					})
					step := coord.core.Finish(plan, splitcore.RevealFinishInput{
						NavActive:    navF.Active,
						NavProgress:  navF.Progress,
						ToolActive:   toolF.Active,
						ToolProgress: toolF.Progress,
					})
					changed := !coord.hasStep || step != coord.lastStep
					coord.hasStep = true
					coord.lastStep = step
					return changed
				})
				readStep := func() splitcore.RevealStep {
					stepVersion.Get()
					return coord.lastStep
				}

				var placement splitcore.ShellPlacement
				placeVersion := readers.VersionMemo(func() bool {
					lf := layoutMemo.Get()
					next := splitcore.PlanShellPlacement(readStep().Cur, lf.plan.HeaderHeight, lf.corePane)
					changed := next != placement
					placement = next
					return changed
				})
				readPlacement := func() splitcore.ShellPlacement {
					placeVersion.Get()
					return placement
				}

				wsRoot.Children(func() {
					var navRailEl, toolRailEl ui.Element
					var navCol, toolCol func()
					if o.Prefs != nil || o.OnNavigationCollapse != nil || o.OnPrefsChange != nil {
						navCol = onNavCollapse
					}
					if o.Prefs != nil || o.OnToolCollapse != nil || o.OnPrefsChange != nil {
						toolCol = onToolCollapse
					}

					navLabel := ui.NewMemo(i18n.Live(c, "splitNavigationDivider"))
					navArmed := seamdivider.Render(seamdivider.Options{
						Key: "navigation-rail",
						Ref: &navRailEl,
						Read: func() seamdivider.Spec {
							lf := layoutMemo.Get()
							step := readStep()
							navSeamX, _ := step.Cur.SeamPositions()
							return seamdivider.Spec{
								Label:             navLabel.Get(),
								Visible:           lf.plan.ShowA && lf.plan.Bounded.Alloc.Draggable && step.Cur.AGap > 0,
								HideVisual:        step.HideNavVisual,
								SeamX:             navSeamX,
								TopInset:          0,
								Sign:              1,
								Width:             navWidthSig,
								Shown:             lf.plan.Bounded.Alloc.AW,
								Reset:             lf.plan.NavReset,
								DefaultWidth:      lf.plan.NavDefault,
								DragMin:           lf.plan.Bounded.ADragMin,
								DragMax:           lf.plan.Bounded.ADragMax,
								MinBound:          lf.plan.Bounds.NavMin,
								StaticMax:         lf.plan.Bounds.NavStaticMax,
								DragCollapse:      lf.plan.Bounds.DragCollapse,
								CollapseThreshold: lf.plan.Bounds.NavCollapseAt,
								OnCollapse:        navCol,
								OnCommit:          onNavCommit,
							}
						},
					})

					toolLabel := ui.NewMemo(i18n.Live(c, "splitToolDivider"))
					toolArmed := seamdivider.Render(seamdivider.Options{
						Key: "tool-rail",
						Ref: &toolRailEl,
						Read: func() seamdivider.Spec {
							lf := layoutMemo.Get()
							step := readStep()
							_, toolSeamX := step.Cur.SeamPositions()
							return seamdivider.Spec{
								Label:             toolLabel.Get(),
								Visible:           lf.plan.ShowC && lf.plan.Bounded.Alloc.Draggable && step.Cur.CGap > 0,
								HideVisual:        step.HideToolVisual,
								SeamX:             toolSeamX,
								TopInset:          lf.plan.HeaderHeight,
								Sign:              -1,
								Width:             toolWidthSig,
								Shown:             lf.plan.Bounded.Alloc.CW,
								Reset:             lf.plan.ToolReset,
								DefaultWidth:      lf.plan.ToolDefault,
								DragMin:           lf.plan.Bounded.CDragMin,
								DragMax:           lf.plan.Bounded.CDragMax,
								MinBound:          lf.plan.Bounds.ToolMin,
								StaticMax:         lf.plan.Bounds.ToolStaticMax,
								DragCollapse:      lf.plan.Bounds.DragCollapse,
								CollapseThreshold: lf.plan.Bounds.ToolCollapseAt,
								OnCollapse:        toolCol,
								OnCommit:          onToolCommit,
							}
						},
					})

					navRailSig.Set(navRailEl)
					toolRailSig.Set(toolRailEl)

					// Optional C2 header strip stays reachable above B1|C1 in
					// PaneAll mode (or spanning workspace in single-pane modes).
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
									pl := readPlacement()
									tok := tokens.Get()
									return s.Of(
										s.InsetStart(pl.C2Start),
										s.Height(p.HeaderHeight),
										s.BorderColor(shellSeamColor(tok)),
									)
								}),
							).
							Children(func() {
								if slots.ToolSwitch != nil {
									slots.ToolSwitch()
								}
							})
					})

					// A2 spans full body height (Top=0) in PaneAll and drops
					// beneath C2 (Top=headerHeight) in single-pane PaneNavigation.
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
								pl := readPlacement()
								if lf.plan.All {
									return s.Of(s.Top(pl.NavTop), s.Width(pl.NavHostWidth))
								}
								return s.Of(s.Top(pl.NavTop), s.InsetEnd(0))
							}),
						).
						Hidden(func() bool {
							lf := layoutMemo.Get()
							return !lf.plan.All && readPlacement().HideNavHost
						}).
						Children(func() {
							renderWorkbenchSidePane(
								"A",
								tokens,
								navReveal,
								func() splitcore.SidePanePlan {
									lf := layoutMemo.Get()
									step := readStep()
									frame := navReveal.Frame().Get()
									return splitcore.PlanSidePane(splitcore.SidePaneInput{
										SinglePane:      lf.pane == PaneNavigation,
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
								func() workbenchGapFrame {
									lf := layoutMemo.Get()
									step := readStep()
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
								pl := readPlacement()
								return s.Of(s.Top(pl.BCTop), s.InsetStart(pl.C2Start))
							}),
						).
						Hidden(func() bool {
							return readPlacement().HideBC
						}).
						Children(func() {
							ui.Column().
								Key("B").Disabled(func() bool { return readPlacement().HideB }).
								Style(
									s.MinWidth(0),
									s.Overflow(s.Clip),
									s.Dynamic(func() s.Attr {
										lf := layoutMemo.Get()
										if lf.plan.All {
											return s.Of(s.Width(readPlacement().BWidth), s.Shrink(0))
										}
										return s.Grow(1)
									}),
								).
								Hidden(func() bool {
									return readPlacement().HideB
								}).
								Children(func() {
									renderShellConversation(
										func() shellCardsFrame {
											lf := layoutMemo.Get()
											pl := readPlacement()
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
								func() workbenchGapFrame {
									lf := layoutMemo.Get()
									step := readStep()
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
								func() splitcore.SidePanePlan {
									lf := layoutMemo.Get()
									step := readStep()
									frame := toolReveal.Frame().Get()
									return splitcore.PlanSidePane(splitcore.SidePaneInput{
										SinglePane:      lf.pane == PaneTool,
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

func renderShellConversation(readCards func() shellCardsFrame, slots Slots) {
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
						// Clip at the height cap, leaving room above the cards for shadows.
						inset := readCards().topInset
						return s.Of(s.Top(inset), s.ClipInset(s.Inset{Top: -inset}))
					}),
				).
				PassThrough(true).
				Hidden(func() bool {
					return readCards().closed
				}).
				Children(func() {
					b2 := ui.Column().
						Key("B2").Disabled(func() bool { return readCards().closed }).
						Style(
							s.Position(s.Absolute),
							s.InsetStart(0),
							s.InsetEnd(16),
							s.MarginStart(s.AutoMargin),
							s.MaxHeight(s.Percent(100)),
							s.MinWidth(0),
							s.MinHeight(0),
							s.Dynamic(func() s.Attr {
								cf := readCards()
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
