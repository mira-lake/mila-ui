package split

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ShellHeaderPlacement selects where the shell's top header strip (ToolSwitch / C2)
// is anchored relative to the left navigation rail (A1) and sidebar (A2).
type ShellHeaderPlacement uint8

const (
	// ShellHeaderWorkspace places the top header strip across A2, B1, and C1
	// while A1 spans the full window height (default).
	ShellHeaderWorkspace ShellHeaderPlacement = iota
	// ShellHeaderRightWing lets both A1 and A2 span the full window height while
	// the top header strip spans only the right wing (B1 and C1).
	ShellHeaderRightWing
)

// ShellLayoutOptions configures the multi-region application shell layout. Width is the
// actual available content width. Retain both width values on the window model;
// initialize them to 220 and 320 DIPs (or 260 and 340 DIPs with ShellHeaderRightWing).
// Optional NavigationMin/Max/MaxRatio, ToolMin/Max/MaxRatio, and ConversationMin
// constrain live divider dragging and narrow-window compression without mutating
// caller-saved widths. DragCollapse (default false) enables dragging A2 or C1 far
// past its minimum width and releasing to trigger OnNavigationCollapse/OnToolCollapse.
// Pane selects an explicit single-region presentation for a narrow container.
// ReduceMotion disables animated A2/C1 panel reveals in addition to the system preference.
type ShellLayoutOptions struct {
	Width                        float32
	RailWidth                    float32
	HeaderHeight                 float32
	HeaderPlacement              ShellHeaderPlacement
	CardsMaxWidth                float32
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
// or routing to the layout. Nil slots are empty. All slots retain their keyed
// parents and build even when hidden; callbacks must not start external work.
type ShellLayoutSlots struct {
	NavigationRail func() // A1: fixed navigation rail.
	Navigation     func() // A2: resizable project/session navigation.
	Conversation   func() // B1: the conversation surface.
	Cards          func() // Cards float over Conversation, capped at CardsMaxWidth (default 224 or 280 DIP) and 90% of its width, and 80% of its height.
	Tool           func() // C1: resizable business surface.
	ToolSwitch     func() // C2: top-right controls (or full right-wing header strip in ShellHeaderRightWing), visible even when C1 is closed.
}

// ShellLayout renders a multi-region application shell: fixed A1, resizable A2/C1,
// flexible B1, floating B2 and an always-reachable C2 slot.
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
	edge := theme.TokensOf(c).Border.Hairline

	if o.HeaderPlacement == ShellHeaderRightWing {
		return renderRightWingShell(c, o, slots, width, rail, workspace, shellSeamColor(theme.TokensOf(c)))
	}

	headerHeight := sanitizePositive(o.HeaderHeight)
	if headerHeight == 0 {
		headerHeight = 44
	}
	cardsMaxW := sanitizePositive(o.CardsMaxWidth)
	if cardsMaxW == 0 {
		cardsMaxW = 224
	}
	navReset := sanitizePositive(o.NavigationReset)
	if navReset == 0 {
		navReset = 220
	}
	toolReset := sanitizePositive(o.ToolReset)
	if toolReset == 0 {
		toolReset = 320
	}

	return ui.Row(c).Width(width).MinWidth(0).Direction(ui.LeftToRight).AlignItems(ui.Stretch).Children(func() {
		c.Key("A1")
		ui.Column(c).Width(rail).Shrink(0).MinWidth(0).Clip().
			BorderWidth(0, min(1, rail), 0, 0).BorderColor(edge).Children(func() {
			if slots.NavigationRail != nil {
				slots.NavigationRail()
			}
		})
		c.Key("workspace")
		ui.Column(c).Width(workspace).Shrink(0).MinWidth(0).MinHeight(0).Children(func() {
			c.Key("C2")
			ui.Row(c).FillWidth().Height(headerHeight).Shrink(0).MinWidth(0).Clip().
				Padding(0, min(8, workspace/2)).AlignItems(ui.Center).Justify(ui.End).
				BorderWidth(0, 0, 1, 0).BorderColor(edge).Children(func() {
				if slots.ToolSwitch != nil {
					slots.ToolSwitch()
				}
			})
			c.Key("ABC")
			WorkbenchLayout(c, WorkbenchLayoutOptions{
				Width:                       workspace,
				NavigationWidth:             o.NavigationWidth,
				ToolWidth:                   o.ToolWidth,
				NavigationReset:             navReset,
				ToolReset:                   toolReset,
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
				OnNavigationCollapse:        o.OnNavigationCollapse,
				OnToolCollapse:              o.OnToolCollapse,
				Pane:                        o.Pane,
				NavigationClosed:            o.NavigationClosed,
				ToolClosed:                  o.ToolClosed,
				ReduceMotion:                o.ReduceMotion,
			}, func() {
				if slots.Navigation != nil {
					slots.Navigation()
				}
			}, func() {
				renderShellConversation(c, o.CardsClosed, cardsMaxW, slots)
			}, func() {
				if slots.Tool != nil {
					slots.Tool()
				}
			}).Grow(1).MinHeight(0)
		})
	})
}

func renderShellConversation(c *ui.Context, cardsClosed bool, cardsMaxW float32, slots ShellLayoutSlots) {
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
		ui.Box(c).Absolute().Top(16).Bottom(0).Left(0).Right(0).
			MaxHeightPercent(80).MinHeight(0).ZIndex(2).PassThrough().Hidden(cardsClosed).Children(func() {
			c.Key("B2")
			ui.Column(c).Absolute().Left(0).Right(16).Margin(0, 0, 0, ui.Auto).
				MaxWidth(cardsMaxW).MaxWidthPercent(90).MaxHeightPercent(100).MinWidth(0).MinHeight(0).Children(func() {
				if slots.Cards != nil {
					slots.Cards()
				}
			})
		})
	})
}

func renderRightWingShell(c *ui.Context, o ShellLayoutOptions, slots ShellLayoutSlots, width, rail, workspace float32, edge ui.Color) ui.Element {
	headerHeight := sanitizePositive(o.HeaderHeight)
	if headerHeight == 0 {
		headerHeight = 38
	}
	cardsMaxW := sanitizePositive(o.CardsMaxWidth)
	if cardsMaxW == 0 {
		cardsMaxW = 280
	}
	navReset := sanitizePositive(o.NavigationReset)
	if navReset == 0 {
		navReset = 260
	}
	toolReset := sanitizePositive(o.ToolReset)
	if toolReset == 0 {
		toolReset = 340
	}

	minPane, _ := dividerMetrics(c.Theme())
	all := o.Pane == WorkbenchAll
	showA, showC := !o.NavigationClosed && all, !o.ToolClosed && all

	wbOpts := WorkbenchLayoutOptions{
		Width:                       workspace,
		NavigationWidth:             o.NavigationWidth,
		ToolWidth:                   o.ToolWidth,
		NavigationReset:             navReset,
		ToolReset:                   toolReset,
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
		OnNavigationCollapse:        o.OnNavigationCollapse,
		OnToolCollapse:              o.OnToolCollapse,
		Pane:                        o.Pane,
		NavigationClosed:            o.NavigationClosed,
		ToolClosed:                  o.ToolClosed,
		ReduceMotion:                o.ReduceMotion,
	}
	bounds := resolveWorkbenchBounds(workspace, minPane, wbOpts)
	bAlloc := computeBoundedAlloc(workspace, minPane, showA, showC, o.NavigationWidth, o.ToolWidth, bounds)
	target := bAlloc.workbenchAlloc

	tok := theme.TokensOf(c)
	warnTint := tok.Status.Warning.Surface

	return ui.Row(c).Width(width).MinWidth(0).Direction(ui.LeftToRight).AlignItems(ui.Stretch).Children(func() {
		c.Key("A1")
		ui.Column(c).Width(rail).Shrink(0).MinWidth(0).Clip().
			BorderWidth(0, min(1, rail), 0, 0).BorderColor(edge).Children(func() {
			if slots.NavigationRail != nil {
				slots.NavigationRail()
			}
		})

		c.Key("workspace")
		wsRoot := ui.Box(c).Width(workspace).Shrink(0).MinWidth(0).MinHeight(0).Direction(ui.LeftToRight)
		st := ui.Local(wsRoot, workbenchRevealKey{}, func() workbenchRevealState { return workbenchRevealState{} })
		navRailHandle := handlepool.Local(c, wsRoot, "rw-nav-rail-focus")
		toolRailHandle := handlepool.Local(c, wsRoot, "rw-tool-rail-focus")
		railFocused := (showA && navRailHandle.FocusWithin(c)) || (showC && toolRailHandle.FocusWithin(c))

		step := st.step(c, wsRoot, revealStepInput{
			width:        workspace,
			pane:         o.Pane,
			navPtr:       o.NavigationWidth,
			toolPtr:      o.ToolWidth,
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
				navWidth:       o.NavigationWidth,
				toolWidth:      o.ToolWidth,
				navReset:       navReset,
				toolReset:      toolReset,
				toolTopInset:   headerHeight,
				onNavCollapse:  o.OnNavigationCollapse,
				onToolCollapse: o.OnToolCollapse,
				navFocus:       navRailHandle,
				toolFocus:      toolRailHandle,
			})

			// C2 header strip always stays reachable at the top (above B1|C1 in
			// WorkbenchAll mode, or spanning workspace above the active pane in
			// single-pane modes) without reparenting any slot.
			c.Key("C2")
			ui.Row(c).Absolute().Top(0).Left(c2Left).Right(0).Height(headerHeight).
				MinWidth(0).Clip().ZIndex(2).AlignItems(ui.Center).
				BorderWidth(0, 0, 1, 0).BorderColor(edge).Children(func() {
				if slots.ToolSwitch != nil {
					slots.ToolSwitch()
				}
			})

			// A2 spans full height (Top=0) in WorkbenchAll and drops cleanly
			// beneath C2 (Top=headerHeight) in single-pane WorkbenchNavigation.
			c.Key("nav-host")
			navHost := ui.Row(c).Absolute().Top(aTop).Bottom(0).Left(0).AlignItems(ui.Stretch).ZIndex(1)
			if all {
				navHost.Width(cur.aw + cur.aGap)
			} else {
				navHost.Right(0).Hidden(o.Pane != WorkbenchNavigation)
			}
			navHost.Children(func() {
				renderWorkbenchSidePane(c, "A", o.Pane == WorkbenchNavigation, all, cur.aw, st.aBodyW, navFrame, true, st.navArmed, warnTint, func() {
					if slots.Navigation != nil {
						slots.Navigation()
					}
				})
				renderWorkbenchGap(c, "A-gap", all, cur.aGap, hideNavVisual, navFrame, edge)
			})

			// B1 (+B2 floating) and C1 sit beneath the header strip.
			c.Key("BC")
			ui.Row(c).Absolute().Top(headerHeight).Bottom(0).Left(c2Left).Right(0).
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
					renderShellConversation(c, o.CardsClosed, cardsMaxW, slots)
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
}
