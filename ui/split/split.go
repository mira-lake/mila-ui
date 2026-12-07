package split

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/seamdivider"
	"github.com/mira-lake/mila-ui/ui/theme"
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

// Options describes a local horizontal split in DIPs. Width is the actual
// available content width, excluding surrounding padding. SideWidth belongs to
// the caller and is shared by all content shown in the side pane. Reset is the
// caller's double-click default. Keep Width at least 81 in SplitBoth mode; use
// explicit single-pane navigation when the container cannot usefully show both.
type Options struct {
	Width     float32
	SideWidth *float32
	Reset     float32
	Mode      SplitMode
}

type dividerState struct {
	width      *float32
	inView     bool
	disabled   bool
	generation uint64
}

// nativeDivider owns only the lifetime of the native divider. Pane contents
// stay under their existing parents when the divider loses its input owner.
// When hideVisual is true, the native Split draws at opacity 0 while rail
// keeps its opacity-1 disabled watcher and keyboard focusability.
func nativeDivider(c *ui.Context, rail ui.Element, railKey string, rtl, visible, hideVisual bool, width *float32, reset, minPane, room float32) {
	state := ui.Local(rail, "divider", func() dividerState { return dividerState{} })
	inView := rail.InView()
	present := visible && width != nil && !c.WindowHidden()
	active := present && !rail.IsDisabled() && !state.disabled
	lostView := state.inView && !inView
	if state.width != nil && (!active || state.width != width || lostView) {
		// Omitting the old identity ends native capture and prevents its
		// keyboard focus from returning. InView also observes committed hiding
		// of an ancestor, whose Children still execute in MyGo.
		state.generation++
	}
	state.width, state.inView = nil, inView
	if active {
		state.width = width
	}
	if !present {
		return
	}
	anchor := handlepool.Local(c, rail, "divider-rail")
	rail.Bind(anchor).DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		// The host may disable a parent after constructing its children.
		if committed := c.Resolve(*anchor); committed.Valid() {
			state.disabled = committed.IsDisabled()
		}
	})
	if math.IsNaN(float64(reset)) || math.IsInf(float64(reset), 0) {
		reset = minPane
	}
	tok := theme.TokensOf(c)
	seamCol := seamdivider.SeamColor(tok)
	hoverCol := seamdivider.HoverColor(tok)
	shown := fittedWidth(width, minPane, room)
	rail.Children(func() {
		c.Key(seamdivider.DividerKey(railKey, state.generation))
		var sp ui.Element
		if *width >= minPane && *width <= room {
			sp = ui.Split(c, width, emptyPane, emptyPane).SplitReset(reset).Fill()
		} else {
			// Keep invalid or oversized preferences out of native flex arithmetic.
			// Only a native user edit can replace the caller's saved value.
			size := shown
			if *width > room {
				// Stay just outside the visible range so resetting to the shown
				// width still delivers a change, even while compressed.
				size = math.Nextafter32(size, math.MaxFloat32)
				if size == reset {
					size = math.Nextafter32(size, math.MaxFloat32)
				}
			}
			sp = ui.Split(c, &size, emptyPane, emptyPane).SplitReset(reset).Fill().OnChange(func() { *width = size })
		}
		if hideVisual {
			sp.Opacity(0)
		} else {
			activeLine := rail.Hovered() || rail.Pressed() || sp.Hovered() || sp.Pressed()
			sp.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if r.W <= 0 || r.H <= 0 {
					return
				}
				x := r.X + shown
				if rtl {
					x = r.X + r.W - shown - 1
				}
				col := seamCol
				if activeLine {
					col = hoverCol
				}
				p.Fill(ui.Rect{X: x, Y: r.Y, W: 1, H: r.H}, col, 0)
			})
		}
	})
}

func emptyPane() {}

func dividerMetrics(t *ui.Theme) (minPane, gutter float32) {
	minPane = t.Space(10)
	gutter = min(2*minPane+1, t.Space(1.5)+2*(t.FocusRingOffset+t.FocusRingWidth))
	return minPane, gutter
}

func fittedWidth(width *float32, minPane, room float32) float32 {
	if width == nil || !(*width >= minPane) {
		return minPane
	}
	return min(*width, max(minPane, room-1-minPane))
}

func boundedWidth(c *ui.Context, width float32) float32 {
	switch {
	case !(width > 0):
		return 0
	case width+1 == width:
		// The layout needs to distinguish a one-DIP divider. Use the
		// viewport if the proposed width has lost that precision.
		w, _ := c.Size()
		return w
	default:
		return width
	}
}

// SplitLayout retains both keyed pane subtrees, even in single-pane modes.
// It uses MyGo Split for all divider input, focus, drawing and reset behavior.
// Callbacks run every build, including while hidden; they must not start work.
// Key before calling. Set its height (or Grow) and give Width the real available
// width. The returned container is left-to-right; native RTL puts the controlled
// first pane on the right while each content pane stays left-to-right.
// Switching to one pane ends any in-progress divider drag.
func SplitLayout(c *ui.Context, o Options, main, side func()) ui.Element {
	width := boundedWidth(c, o.Width)
	minPane, gutter := dividerMetrics(c.Theme())
	showRail := o.Mode == SplitBoth && width >= 2*minPane+1
	mainWidth, sideWidth := width/2, width-width/2
	if showRail {
		inset := (gutter - 1) / 2
		shown := fittedWidth(o.SideWidth, minPane, width)
		mainWidth, sideWidth = max(0, width-shown-1-inset), max(0, shown-inset)
	}
	return ui.Box(c).Direction(ui.LeftToRight).Width(width).MinWidth(0).Children(func() {
		// The native rail sits behind the content. A pass-through gap leaves its
		// full hit band and focus ring visible. Keeping content outside the rail
		// wrappers lets a single pane fill the container without reparenting it.
		c.Key("rail")
		rail := ui.Box(c).Absolute().Top(0).Bottom(0).Left(0).Right(0).Direction(ui.RightToLeft).
			Hidden(!showRail)
		nativeDivider(c, rail, "split", true, showRail, false, o.SideWidth, o.Reset, minPane, width)
		c.Key("panes")
		ui.Row(c).Fill().ZIndex(1).PassThrough().AlignItems(ui.Stretch).Children(func() {
			c.Key("main")
			m := ui.Column(c).MinWidth(0).Clip().Hidden(o.Mode == SplitSide)
			if o.Mode == SplitBoth {
				m.Width(mainWidth).Shrink(0)
			} else {
				m.Grow(1)
			}
			m.Children(main)
			c.Key("gap")
			ui.Box(c).PassThrough().Width(gutter).Shrink(0).Hidden(!showRail)
			c.Key("side")
			s := ui.Column(c).MinWidth(0).Clip().Hidden(o.Mode == SplitMain)
			if o.Mode == SplitBoth {
				s.Width(sideWidth).Shrink(0)
			} else {
				s.Grow(1)
			}
			s.Children(side)
		})
	})
}
