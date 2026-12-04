package split

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ShellLayoutOptions configures the multi-region application shell layout. Width is the
// actual available content width. Retain both width values on the window model;
// initialize them to 220 and 320 DIPs. Only native divider input changes them.
// Pane selects an explicit single-region presentation for a narrow container.
// ReduceMotion disables animated A2/C1 panel reveals in addition to the system preference.
type ShellLayoutOptions struct {
	Width                        float32
	NavigationWidth, ToolWidth   *float32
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
	Cards          func() // Cards float over Conversation, capped at 224 DIP and 90% of its width, and 80% of its height.
	Tool           func() // C1: resizable business surface.
	ToolSwitch     func() // C2: top-right controls, visible even when C1 is closed.
}

// ShellLayout renders a multi-region application shell: fixed A1, resizable A2/C1,
// flexible B1, floating B2 and an always-reachable C2 slot. It composes native
// Split through WorkbenchLayout; no divider event implementation is added.
// Call after Context.Key and give the returned element a bounded height/Grow.
// The layout owns no business content, routing, persistence or process lifetime.
func ShellLayout(c *ui.Context, o ShellLayoutOptions, slots ShellLayoutSlots) ui.Element {
	const railWidth, headerHeight = float32(52), float32(44)
	width := boundedWidth(c, o.Width)
	rail := min(railWidth, width)
	workspace := width - rail
	edge := theme.TokensOf(c).Border.Hairline
	return ui.Row(c).Width(width).MinWidth(0).Direction(ui.LeftToRight).AlignItems(ui.Stretch).Children(func() {
		c.Key("A1")
		ui.Column(c).Width(rail).Shrink(0).MinWidth(0).Clip().
			BorderWidth(0, min(1, rail), 0, 0).BorderColor(edge).Children(func() {
			if slots.NavigationRail != nil {
				slots.NavigationRail()
			}
		})
		c.Key("workspace")
		ui.Column(c).Width(width - rail).Shrink(0).MinWidth(0).MinHeight(0).Children(func() {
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
				Width: workspace, NavigationWidth: o.NavigationWidth, ToolWidth: o.ToolWidth,
				NavigationReset: 220, ToolReset: 320, Pane: o.Pane,
				NavigationClosed: o.NavigationClosed, ToolClosed: o.ToolClosed,
				ReduceMotion: o.ReduceMotion,
			}, func() {
				if slots.Navigation != nil {
					slots.Navigation()
				}
			}, func() {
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
						MaxHeightPercent(80).MinHeight(0).ZIndex(2).PassThrough().Hidden(o.CardsClosed).Children(func() {
						c.Key("B2")
						ui.Column(c).Absolute().Left(0).Right(16).Margin(0, 0, 0, ui.Auto).
							MaxWidth(224).MaxWidthPercent(90).MaxHeightPercent(100).MinWidth(0).MinHeight(0).Children(func() {
							if slots.Cards != nil {
								slots.Cards()
							}
						})
					})
				})
			}, func() {
				if slots.Tool != nil {
					slots.Tool()
				}
			}).Grow(1).MinHeight(0)
		})
	})
}
