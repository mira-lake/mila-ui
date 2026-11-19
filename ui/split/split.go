package split

import (
	"github.com/egoist/mygo/ui"
)

// SplitMode selects a local presentation without changing pane identity.
type SplitMode uint8

const (
	// SplitBoth shows two panes and a native draggable divider.
	SplitBoth SplitMode = iota
	// SplitMain shows only the main pane.
	SplitMain
	// SplitSide shows only the side pane.
	SplitSide
)

// SplitOptions describes a local horizontal split in DIPs. Width is the actual
// available content width, excluding surrounding padding. SideWidth belongs to
// the caller and is shared by all content shown in the side pane. Reset is the
// caller's double-click default. Keep Width at least 81 in SplitBoth mode; use
// explicit single-pane navigation when the container cannot usefully show both.
type SplitOptions struct {
	Width     float32
	SideWidth *float32
	Reset     float32
	Mode      SplitMode
}

type splitRailState struct {
	visible    bool
	generation uint64
}

// SplitLayout retains both keyed pane subtrees, even in single-pane modes.
// It uses MyGo Split for all divider input, focus, drawing and reset behavior.
// Callbacks run every build, including while hidden; they must not start work.
// Key before calling. Set its height (or Grow) and give Width the real available
// width. The returned container is left-to-right; native RTL puts the controlled
// first pane on the right while each content pane stays left-to-right.
// Switching to one pane ends any in-progress divider drag.
func SplitLayout(c *ui.Context, o SplitOptions, main, side func()) ui.Element {
	minPane, grip := c.Theme().Space(10), c.Theme().Space(1.5)
	gutter := grip + 2*(c.Theme().FocusRingOffset+c.Theme().FocusRingWidth)
	inset := (gutter - 1) / 2
	shown := min(max(*o.SideWidth, minPane), max(minPane, o.Width-1-minPane))
	return ui.Box(c).Direction(ui.LeftToRight).Width(o.Width).MinWidth(0).Children(func() {
		// The native rail sits behind the content. A pass-through gap leaves its
		// full hit band and focus ring visible. Keeping content outside the rail
		// wrappers lets a single pane fill the container without reparenting it.
		c.Key("rail")
		showRail := o.Mode == SplitBoth
		rail := ui.Box(c).Absolute().Top(0).Bottom(0).Left(0).Right(0).Direction(ui.RightToLeft).
			Hidden(!showRail).Disabled(!showRail)
		state := ui.Local(rail, "divider", func() splitRailState { return splitRailState{} })
		if !showRail && state.visible {
			state.generation++
		}
		state.visible = showRail
		// Omitting the native divider ends capture. A fresh key also keeps
		// prior native focus from returning when the divider is rebuilt.
		if showRail {
			rail.Children(func() {
				c.Key(state.generation)
				ui.Split(c, o.SideWidth, func() {}, func() {}).SplitReset(o.Reset).Fill()
			})
		}
		c.Key("panes")
		ui.Row(c).Fill().ZIndex(1).PassThrough().AlignItems(ui.Stretch).Children(func() {
			c.Key("main")
			m := ui.Column(c).MinWidth(0).Clip().Hidden(o.Mode == SplitSide)
			if o.Mode == SplitBoth {
				m.Width(max(0, o.Width-shown-1-inset)).Shrink(0)
			} else {
				m.Grow(1)
			}
			m.Children(main)
			c.Key("gap")
			ui.Box(c).PassThrough().Width(gutter).Shrink(0).Hidden(o.Mode != SplitBoth)
			c.Key("side")
			s := ui.Column(c).MinWidth(0).Clip().Hidden(o.Mode == SplitMain)
			if o.Mode == SplitBoth {
				s.Width(max(0, shown-inset)).Shrink(0)
			} else {
				s.Grow(1)
			}
			s.Children(side)
		})

	})
}
