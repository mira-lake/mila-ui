package split

import (
	"github.com/egoist/mygo/ui"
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
type WorkbenchLayoutOptions struct {
	Width                        float32
	NavigationWidth, ToolWidth   *float32
	NavigationReset, ToolReset   float32
	Pane                         WorkbenchPane
	NavigationClosed, ToolClosed bool
}

// WorkbenchLayout allocates stable A/B/C slots. Native Split owns divider input,
// focus, keyboard and reset. No routing, data, lifecycle or execution is owned here.
// Key before construction and allocate height/Grow in a bounded parent.
func WorkbenchLayout(c *ui.Context, o WorkbenchLayoutOptions, navigation, conversation, tool func()) ui.Element {
	width := boundedWidth(c, o.Width)
	minPane, gutter := dividerMetrics(c.Theme())
	inset := (gutter - 1) / 2
	all := o.Pane == WorkbenchAll
	showA, showC := !o.NavigationClosed && all, !o.ToolClosed && all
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
	toolRoom, left := float32(0), float32(0)
	aw, bw, cw := float32(0), width, float32(0)
	if draggable {
		if showC {
			toolRoom = minPane + 1
		}
		if showA {
			shown := fittedWidth(o.NavigationWidth, minPane, width-toolRoom)
			left = shown + 1
			aw, bw = max(0, shown-inset), bw-left-inset
		}
		if showC {
			shown := fittedWidth(o.ToolWidth, minPane, width-left)
			cw, bw = max(0, shown-inset), bw-shown-1-inset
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
	return ui.Box(c).Direction(ui.LeftToRight).Width(width).MinWidth(0).Children(func() {
		c.Key("navigation-rail")
		navigationRail := ui.Box(c).Absolute().Top(0).Bottom(0).Left(0).Right(toolRoom).Hidden(!showA || !draggable)
		nativeDivider(c, navigationRail, showA && draggable, o.NavigationWidth, o.NavigationReset, minPane, width-toolRoom)
		c.Key("tool-rail")
		toolRail := ui.Box(c).Absolute().Top(0).Bottom(0).Left(left).Right(0).Direction(ui.RightToLeft).Hidden(!showC || !draggable)
		nativeDivider(c, toolRail, showC && draggable, o.ToolWidth, o.ToolReset, minPane, width-left)
		c.Key("slots")
		ui.Row(c).Fill().AlignItems(ui.Stretch).PassThrough().ZIndex(1).Children(func() {
			c.Key("A")
			a := ui.Column(c).MinWidth(0).Clip().Hidden(!showA && o.Pane != WorkbenchNavigation)
			if showA {
				a.Width(aw).Shrink(0)
			} else {
				a.Grow(1)
			}
			a.Children(navigation)
			c.Key("A-gap")
			ui.Box(c).Width(gutter).Shrink(0).PassThrough().Hidden(!showA || !draggable)
			c.Key("B")
			b := ui.Column(c).MinWidth(0).Clip().Hidden(o.Pane != WorkbenchAll && o.Pane != WorkbenchConversation)
			if all {
				b.Width(max(0, bw)).Shrink(0)
			} else {
				b.Grow(1)
			}
			b.Children(conversation)
			c.Key("C-gap")
			ui.Box(c).Width(gutter).Shrink(0).PassThrough().Hidden(!showC || !draggable)
			c.Key("C")
			p := ui.Column(c).MinWidth(0).Clip().Hidden(!showC && o.Pane != WorkbenchTool)
			if showC {
				p.Width(cw).Shrink(0)
			} else {
				p.Grow(1)
			}
			p.Children(tool)
		})
	})
}
