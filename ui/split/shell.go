package split

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/ui/theme"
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
// When ShellLayoutSlots.TitleBar is non-nil, a full-width top window bar
// (TitleBarHeight, default 34 DIP) spans above A1, A2, B1, and C1 so desktop
// window controls never collide with vertical pane seams on Windows, Linux, or
// macOS. Leave TitleBar nil on web hosts so all four columns start at Top=0.
//
// When ShellLayoutSlots.ToolSwitch is non-nil, a right-wing header strip
// (HeaderHeight, default 38 DIP) spans above B1 and C1 while A1 (RailWidth,
// default 52 DIP) and A2 (Navigation) span full body height. Leave ToolSwitch
// nil when B1 and C1 render their own aligned header or tab bars.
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
	TitleBarHeight               float32
	RailWidth                    float32
	HeaderHeight                 float32
	CardsMaxWidth                float32
	CardsTopInset                float32
	Prefs                        *ShellLayoutPrefs
	OnPrefsChange                func(ShellLayoutPrefs)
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
	NavigationClosed, ToolClosed bool
	CardsClosed                  bool
	Pane                         WorkbenchPane
	ReduceMotion                 bool
}

// ShellLayoutSlots supplies region callbacks without transferring application state
// or routing to the layout. Nil slots are empty. Body slots (NavigationRail,
// Navigation, Conversation, Cards, Tool) retain their keyed parents across
// visibility and TitleBar toggles and build even when hidden; TitleBar and
// ToolSwitch mount only while non-nil. Callbacks must not start external work.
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
// Call after Context.Key and give the returned element a bounded height/Grow.
// The layout owns no business content, routing, persistence or process lifetime.
func ShellLayout(c *ui.Context, o ShellLayoutOptions, slots ShellLayoutSlots) ui.Element {
	railWidth := sanitizePositive(o.RailWidth)
	if railWidth == 0 {
		railWidth = 52
	}
	width := boundedWidth(c, o.Width)
	rail := min(railWidth, width)
	workspace := width - rail

	hasTitleBar := slots.TitleBar != nil
	titleBarHeight := float32(0)
	if hasTitleBar {
		titleBarHeight = sanitizePositive(o.TitleBarHeight)
		if titleBarHeight == 0 {
			titleBarHeight = 34
		}
	}

	hasHeader := slots.ToolSwitch != nil
	headerHeight := float32(0)
	if hasHeader {
		headerHeight = sanitizePositive(o.HeaderHeight)
		if headerHeight == 0 {
			headerHeight = 38
		}
	}
	cardsMaxW := sanitizePositive(o.CardsMaxWidth)
	if cardsMaxW == 0 {
		cardsMaxW = 280
	}
	cardsTopInset := sanitizePositive(o.CardsTopInset)
	if cardsTopInset == 0 {
		cardsTopInset = 16
	}
	navReset := sanitizePositive(o.NavigationReset)
	if navReset == 0 {
		navReset = 280
	}
	toolReset := sanitizePositive(o.ToolReset)
	if toolReset == 0 {
		toolReset = 340
	}

	minPane, _ := dividerMetrics(c.Theme())
	navWidthPtr, toolWidthPtr := o.NavigationWidth, o.ToolWidth
	navClosed, toolClosed := o.NavigationClosed, o.ToolClosed
	var navDefault, toolDefault float32
	if o.Prefs != nil {
		navWidthPtr = &o.Prefs.NavigationWidth
		toolWidthPtr = &o.Prefs.ToolWidth
		navClosed = o.Prefs.NavigationClosed
		toolClosed = o.Prefs.ToolClosed
		navDefault = navReset
		toolDefault = toolReset
	}

	all := o.Pane == WorkbenchAll
	showA, showC := !navClosed && all, !toolClosed && all

	bounds := resolveWorkbenchBounds(workspace, minPane, WorkbenchLayoutOptions{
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
	})
	bAlloc := computeBoundedAlloc(workspace, minPane, showA, showC, navWidthPtr, toolWidthPtr, navDefault, toolDefault, bounds)
	target := bAlloc.workbenchAlloc

	notifyPrefs := func() {
		if o.OnPrefsChange == nil {
			return
		}
		if o.Prefs != nil {
			o.OnPrefsChange(*o.Prefs)
			return
		}
		var snap ShellLayoutPrefs
		if navWidthPtr != nil {
			snap.NavigationWidth = *navWidthPtr
		}
		if toolWidthPtr != nil {
			snap.ToolWidth = *toolWidthPtr
		}
		snap.NavigationClosed = navClosed
		snap.ToolClosed = toolClosed
		o.OnPrefsChange(snap)
	}
	var onNavCollapse func()
	if o.Prefs != nil || o.OnNavigationCollapse != nil || o.OnPrefsChange != nil {
		onNavCollapse = func() {
			navClosed = true
			if o.Prefs != nil {
				o.Prefs.NavigationClosed = true
			}
			if o.OnNavigationCollapse != nil {
				o.OnNavigationCollapse()
			}
			notifyPrefs()
		}
	}
	var onToolCollapse func()
	if o.Prefs != nil || o.OnToolCollapse != nil || o.OnPrefsChange != nil {
		onToolCollapse = func() {
			toolClosed = true
			if o.Prefs != nil {
				o.Prefs.ToolClosed = true
			}
			if o.OnToolCollapse != nil {
				o.OnToolCollapse()
			}
			notifyPrefs()
		}
	}
	var onNavCommit, onToolCommit func(float32)
	if o.OnPrefsChange != nil {
		onNavCommit = func(float32) { notifyPrefs() }
		onToolCommit = func(float32) { notifyPrefs() }
	}

	tok := theme.TokensOf(c)
	edge := shellSeamColor(tok)
	warnTint := tok.Status.Warning.Surface

	return ui.Column(c).Width(width).MinWidth(0).MinHeight(0).Clip().Children(func() {
		if hasTitleBar {
			c.Key("titlebar")
			ui.Row(c).FillWidth().Height(titleBarHeight).Shrink(0).MinWidth(0).Clip().
				AlignItems(ui.Stretch).
				BorderWidth(0, 0, 1, 0).BorderColor(edge).Children(func() {
				slots.TitleBar()
			})
		}

		c.Key("shell-body")
		ui.Row(c).FillWidth().Grow(1).MinWidth(0).MinHeight(0).AlignItems(ui.Stretch).Children(func() {
			c.Key("A1")
			a1BorderRight, a1BorderLeft := min(1, rail), float32(0)
			if c.Direction() == ui.RightToLeft {
				a1BorderRight, a1BorderLeft = 0, min(1, rail)
			}
			ui.Column(c).Width(rail).Shrink(0).MinWidth(0).Clip().
				BorderWidth(0, a1BorderRight, 0, a1BorderLeft).BorderColor(edge).Children(func() {
				if slots.NavigationRail != nil {
					slots.NavigationRail()
				}
			})

			c.Key("workspace")
			wsRoot := ui.Box(c).Width(workspace).Shrink(0).MinWidth(0).MinHeight(0)
			st := ui.Local(wsRoot, workbenchRevealKey{}, func() workbenchRevealState { return workbenchRevealState{} })
			navRailHandle := handlepool.Local(c, wsRoot, "rw-nav-rail-focus")
			toolRailHandle := handlepool.Local(c, wsRoot, "rw-tool-rail-focus")
			railFocused := (showA && navRailHandle.FocusWithin(c)) || (showC && toolRailHandle.FocusWithin(c))

			step := st.step(c, wsRoot, revealStepInput{
				width:        workspace,
				pane:         o.Pane,
				navPtr:       navWidthPtr,
				toolPtr:      toolWidthPtr,
				navFitted:    bAlloc.navIndependentFitted,
				toolFitted:   bAlloc.toolIndependentFitted,
				showA:        showA,
				showC:        showC,
				reduceMotion: o.ReduceMotion,
				forceSnap:    railFocused,
				target:       target,
			})
			cur, navFrame, toolFrame, anyAnim := step.cur, step.navFrame, step.toolFrame, step.anyAnim
			hideNavVisual := navFrame.Active || (anyAnim && (cur.aGap != target.aGap || cur.aw != target.aw))
			hideToolVisual := toolFrame.Active || (anyAnim && (cur.cGap != target.cGap || cur.cw != target.cw))

			c2Left := cur.aw + cur.aGap
			aTop := float32(0)
			if !all {
				c2Left = 0
				aTop = headerHeight
			}

			wsRoot.Children(func() {
				if navFrame.NeedsDisabledWatch() {
					c.Key("rw-nav-disabled-watch")
					probe := ui.Box(c).Absolute().Top(0).Left(0).Size(1, 1).PassThrough().IgnoreInput(true).AccessHidden(true)
					st.navReveal.WatchDisabled(c, probe)
				}
				if toolFrame.NeedsDisabledWatch() {
					c.Key("rw-tool-disabled-watch")
					probe := ui.Box(c).Absolute().Top(0).Left(0).Size(1, 1).PassThrough().IgnoreInput(true).AccessHidden(true)
					st.toolReveal.WatchDisabled(c, probe)
				}

				st.navArmed, st.toolArmed = renderBoundedDividers(c, boundedDividersInput{
					showA:          showA,
					showC:          showC,
					hideNavVisual:  hideNavVisual,
					hideToolVisual: hideToolVisual,
					cur:            cur,
					bAlloc:         bAlloc,
					bounds:         bounds,
					navWidth:       navWidthPtr,
					toolWidth:      toolWidthPtr,
					navReset:       navReset,
					toolReset:      toolReset,
					navDefault:     navDefault,
					toolDefault:    toolDefault,
					toolTopInset:   headerHeight,
					onNavCollapse:  onNavCollapse,
					onToolCollapse: onToolCollapse,
					onNavCommit:    onNavCommit,
					onToolCommit:   onToolCommit,
					navFocus:       navRailHandle,
					toolFocus:      toolRailHandle,
				})

				// Optional C2 header strip stays reachable above B1|C1 in
				// WorkbenchAll mode (or spanning workspace in single-pane modes).
				if hasHeader {
					c.Key("C2")
					ui.Row(c).Absolute().Top(0).Start(c2Left).End(0).Height(headerHeight).
						MinWidth(0).Clip().ZIndex(2).AlignItems(ui.Center).
						BorderWidth(0, 0, 1, 0).BorderColor(edge).Children(func() {
						slots.ToolSwitch()
					})
				}

				// A2 spans full body height (Top=0) in WorkbenchAll and drops
				// beneath C2 (Top=headerHeight) in single-pane WorkbenchNavigation.
				c.Key("nav-host")
				navHost := ui.Row(c).Absolute().Top(aTop).Bottom(0).Start(0).AlignItems(ui.Stretch).ZIndex(1)
				if all {
					navHost.Width(cur.aw + cur.aGap)
				} else {
					navHost.End(0).Hidden(o.Pane != WorkbenchNavigation)
				}
				navHost.Children(func() {
					renderWorkbenchSidePane(c, "A", o.Pane == WorkbenchNavigation, all, cur.aw, st.aBodyW, navFrame, true, st.navArmed, warnTint, func() {
						if slots.Navigation != nil {
							slots.Navigation()
						}
					})
					renderWorkbenchGap(c, "A-gap", all, cur.aGap, hideNavVisual, navFrame, edge)
				})

				// B1 (+B2 floating) and C1 sit beneath the optional header strip.
				c.Key("BC")
				ui.Row(c).Absolute().Top(headerHeight).Bottom(0).Start(c2Left).End(0).
					MinWidth(0).MinHeight(0).AlignItems(ui.Stretch).ZIndex(1).
					Hidden(o.Pane == WorkbenchNavigation).Children(func() {
					c.Key("B")
					b := ui.Column(c).MinWidth(0).Clip().Hidden(o.Pane != WorkbenchAll && o.Pane != WorkbenchConversation)
					if all {
						b.Width(max(0, cur.bw)).Shrink(0)
					} else {
						b.Grow(1)
					}
					b.Children(func() {
						renderShellConversation(c, o.CardsClosed, cardsMaxW, cardsTopInset, slots)
					})

					renderWorkbenchGap(c, "C-gap", all, cur.cGap, hideToolVisual, toolFrame, edge)
					renderWorkbenchSidePane(c, "C", o.Pane == WorkbenchTool, all, cur.cw, st.cBodyW, toolFrame, false, st.toolArmed, warnTint, func() {
						if slots.Tool != nil {
							slots.Tool()
						}
					})
				})
			})
		})
	})
}

func renderShellConversation(c *ui.Context, cardsClosed bool, cardsMaxW, cardsTopInset float32, slots ShellLayoutSlots) {
	c.Key("conversation-surface")
	ui.Box(c).Fill().MinWidth(0).MinHeight(0).Clip().Children(func() {
		c.Key("B1")
		ui.Column(c).Fill().MinWidth(0).MinHeight(0).Children(func() {
			if slots.Conversation != nil {
				slots.Conversation()
			}
		})
		// The floating host caps the usable height after the inset.
		// Empty space around the cards still reaches B1.
		c.Key("cards-layer")
		ui.Box(c).Absolute().Top(cardsTopInset).Bottom(0).Left(0).Right(0).
			MaxHeightPercent(80).MinHeight(0).ZIndex(2).PassThrough().Hidden(cardsClosed).Children(func() {
			c.Key("B2")
			ui.Column(c).Absolute().Start(0).End(16).MarginStart(ui.Auto).
				MaxWidth(cardsMaxW).MaxWidthPercent(90).MaxHeightPercent(100).MinWidth(0).MinHeight(0).Children(func() {
				if slots.Cards != nil {
					slots.Cards()
				}
			})
		})
	})
}
