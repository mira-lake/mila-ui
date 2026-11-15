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
	minPane := c.Theme().Space(10)
	gutter := c.Theme().Space(1.5) + 2*(c.Theme().FocusRingOffset+c.Theme().FocusRingWidth)
	inset := (gutter - 1) / 2
	all := o.Pane == WorkbenchAll
	showA := !o.NavigationClosed && all
	showC := !o.ToolClosed && all
	aw := float32(0)
	if showA {
		aw = min(max(*o.NavigationWidth, minPane), max(minPane, o.Width-1-minPane))
	}
	remaining := o.Width
	if showA {
		remaining -= aw + 1
	}
	cw := float32(0)
	if showC {
		cw = min(max(*o.ToolWidth, minPane), max(minPane, remaining-1-minPane))
	}
	return ui.Box(c).Direction(ui.LeftToRight).Width(o.Width).MinWidth(0).Children(func() {
		// Hidden retains native capture state. Disable hidden rails as well
		// so a held drag cannot change saved widths while they are absent.
		c.Key("navigation-rail")
		ui.Box(c).Absolute().Top(0).Bottom(0).Left(0).Right(0).Hidden(!showA).Disabled(!showA).Children(func() {
			ui.Split(c, o.NavigationWidth, func() {}, func() {}).SplitReset(o.NavigationReset).Fill()
		})
		c.Key("tool-rail")
		left := float32(0)
		if showA {
			left = aw + 1
		}
		ui.Box(c).Absolute().Top(0).Bottom(0).Left(left).Right(0).Direction(ui.RightToLeft).Hidden(!showC).Disabled(!showC).Children(func() {
			ui.Split(c, o.ToolWidth, func() {}, func() {}).SplitReset(o.ToolReset).Fill()
		})
		c.Key("slots")
		ui.Row(c).Fill().AlignItems(ui.Stretch).PassThrough().ZIndex(1).Children(func() {
			c.Key("A")
			a := ui.Column(c).MinWidth(0).Clip().Hidden(!showA && o.Pane != WorkbenchNavigation)
			if showA {
				a.Width(max(0, aw-inset)).Shrink(0)
			} else {
				a.Grow(1)
			}
			a.Children(navigation)
			c.Key("A-gap")
			ui.Box(c).Width(gutter).Shrink(0).PassThrough().Hidden(!showA)
			c.Key("B")
			b := ui.Column(c).MinWidth(0).Clip().Hidden(o.Pane != WorkbenchAll && o.Pane != WorkbenchConversation)
			if all {
				bw := o.Width
				if showA {
					bw -= aw + 1 + inset
				}
				if showC {
					bw -= cw + 1 + inset
				}
				b.Width(max(0, bw)).Shrink(0)
			} else {
				b.Grow(1)
			}
			b.Children(conversation)
			c.Key("C-gap")
			ui.Box(c).Width(gutter).Shrink(0).PassThrough().Hidden(!showC)
			c.Key("C")
			p := ui.Column(c).MinWidth(0).Clip().Hidden(!showC && o.Pane != WorkbenchTool)
			if showC {
				p.Width(max(0, cw-inset)).Shrink(0)
			} else {
				p.Grow(1)
			}
			p.Children(tool)
		})
	})
}
