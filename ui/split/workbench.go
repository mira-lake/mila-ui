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

type workbenchDividerState struct {
	visible    bool
	generation uint64
}

func workbenchDivider(c *ui.Context, rail ui.Element, visible bool, width *float32, reset float32) {
	state := ui.Local(rail, "divider", func() workbenchDividerState { return workbenchDividerState{} })
	if !visible && state.visible {
		state.generation++
	}
	state.visible = visible
	if !visible {
		// MyGo ends the press on an omitted element. Give the next
		// divider a fresh identity so old focus cannot return with it.
		return
	}
	rail.Children(func() {
		c.Key(state.generation)
		ui.Split(c, width, func() {}, func() {}).SplitReset(reset).Fill()
	})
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
	// Give the navigation split the same room as its displayed rail so
	// its divider leaves space for the tool split when both are visible.
	toolRoom := float32(0)
	if showC {
		toolRoom = minPane + 1
	}
	aw := float32(0)
	if showA {
		aw = min(max(*o.NavigationWidth, minPane), max(minPane, o.Width-toolRoom-1-minPane))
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
		c.Key("navigation-rail")
		navigationRail := ui.Box(c).Absolute().Top(0).Bottom(0).Left(0).Right(toolRoom).Hidden(!showA)
		workbenchDivider(c, navigationRail, showA, o.NavigationWidth, o.NavigationReset)
		left := float32(0)
		if showA {
			left = aw + 1
		}
		c.Key("tool-rail")
		toolRail := ui.Box(c).Absolute().Top(0).Bottom(0).Left(left).Right(0).Direction(ui.RightToLeft).Hidden(!showC)
		workbenchDivider(c, toolRail, showC, o.ToolWidth, o.ToolReset)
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
