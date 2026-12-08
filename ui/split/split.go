package split

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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
// caller's double-click default. OnWidthCommit fires once when the user
// finishes resizing the divider (pointer drag release after width changes,
// double-click reset, or keyboard step), never continuously during drag frames.
// Keep Width at least 81 in SplitBoth mode; use explicit single-pane navigation
// when the container cannot usefully show both.
type Options struct {
	Width         float32
	SideWidth     *float32
	Reset         float32
	Mode          SplitMode
	OnWidthCommit func(width float32)
}

type dividerState struct {
	width        *float32
	inView       bool
	disabled     bool
	generation   uint64
	dragging     bool
	dragChanged  bool
	dragCanceled bool
	dragStart    float32
	overshoot    float32
}

func (st *dividerState) rollbackActiveDrag() {
	if st.dragging && st.width != nil {
		*st.width = st.dragStart
	}
	st.dragging = false
	st.dragChanged = false
	st.overshoot = 0
}

// Close restores the drag-start width if the divider unmounts mid-drag.
func (st *dividerState) Close() error {
	st.rollbackActiveDrag()
	st.width = nil
	return nil
}

func splitDividerLabel(c *ui.Context) string {
	if c == nil || c.Locale() == "" {
		return "Divider"
	}
	return i18n.Text(c, "splitDivider", nil)
}

// nativeDivider owns only the lifetime of the split divider. Pane contents
// stay under their existing parents when the divider loses its input owner.
// When hideVisual is true, the visual seam is suppressed while the rail keeps
// its disabled watcher and keyboard focusability.
func nativeDivider(c *ui.Context, rail ui.Element, railKey string, rtl, visible, hideVisual bool, width *float32, reset, minPane, room float32, onCommit func(float32)) {
	state := ui.Local(rail, "divider", func() dividerState { return dividerState{} })
	inView := rail.InView()
	present := visible && width != nil && !c.WindowHidden()
	active := present && !rail.IsDisabled() && !state.disabled
	lostView := state.inView && !inView
	if state.width != nil && (!active || state.width != width || lostView) {
		// Restore any uncommitted drag on the retiring target before omitting
		// the old identity to end native capture and clear keyboard focus.
		state.rollbackActiveDrag()
		state.generation++
		state.dragCanceled = false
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
	focusRing := tok.Focus.Ring
	focusHalo := tok.Focus.Halo
	focusW := tok.Focus.Width
	focusOff := tok.Focus.Offset

	t := c.Theme()
	grip := t.Space(1.5)
	keyStep := t.Space(2.5)
	maxShown := max(minPane, room-1-minPane)
	shown := fittedWidth(width, minPane, room)
	fit := func(v float32) float32 {
		return max(minPane, min(v, maxShown))
	}
	sign := float32(1)
	lineX := shown
	if rtl {
		sign = -1
		lineX = room - shown - 1
	}

	if !active {
		if !hideVisual {
			rail.Draw(func(p *ui.Painter, r ui.Rect) {
				if r.W <= 0 || r.H <= 0 {
					return
				}
				p.Fill(ui.Rect{X: r.X + lineX, Y: r.Y, W: 1, H: r.H}, seamCol, 0)
			})
		}
		return
	}

	divHandle := handlepool.Local(c, rail, "divider-focus")
	rail.Children(func() {
		c.Key(seamdivider.DividerKey(railKey, state.generation))
		ui.Box(c).Fill().Direction(ui.LeftToRight).PassThrough().Children(func() {
			div := ui.Box(c.Key("line")).Absolute().Top(0).Bottom(0).Left(lineX).Width(1).
				Focusable().Role(ui.RoleSplitter).Label(splitDividerLabel(c)).FocusRing(false).Bind(divHandle)
			handle := ui.Box(c.Key("handle")).Absolute().Top(0).Bottom(0).Left(lineX - (grip-1)/2).Width(grip).
				Cursor(ui.CursorResizeEW)

			commitImmediate := func(next float32) {
				before := *width
				if before != next {
					*width = next
					if onCommit != nil {
						onCommit(next)
					}
				}
			}

			if div.Shortcut(0, ui.KeyLeft) {
				commitImmediate(fit(shown - sign*keyStep))
			}
			if div.Shortcut(0, ui.KeyRight) {
				commitImmediate(fit(shown + sign*keyStep))
			}
			if div.Shortcut(0, ui.KeyHome) {
				commitImmediate(minPane)
			}
			if div.Shortcut(0, ui.KeyEnd) {
				commitImmediate(maxShown)
			}
			if div.Shortcut(0, ui.KeyEnter) {
				commitImmediate(max(reset, minPane))
			}

			escCanceled := false
			if state.dragging && (div.Shortcut(0, ui.KeyEscape) || handle.Shortcut(0, ui.KeyEscape)) {
				state.rollbackActiveDrag()
				state.dragCanceled = true
				escCanceled = true
			}

			if handle.DoubleClicked() {
				state.rollbackActiveDrag()
				state.dragCanceled = false
				div.Focus(ui.FocusOptions{PreventScroll: true})
				commitImmediate(max(reset, minPane))
			} else if !escCanceled {
				dx, _, held := handle.Dragged()
				_, _, ended := handle.DragEnded()
				canceled := handle.PressCanceled()

				if state.dragCanceled {
					if !held {
						state.dragCanceled = false
					}
				} else {
					switch {
					case held:
						div.Focus(ui.FocusOptions{PreventScroll: true})
						if !state.dragging {
							state.dragging = true
							state.dragChanged = false
							state.dragStart = *width
							state.overshoot = 0
						}
						if dx != 0 {
							want := shown + sign*dx + state.overshoot
							clamped := fit(want)
							state.overshoot = want - clamped
							if *width != clamped {
								*width = clamped
								state.dragChanged = true
							}
						}
					case ended:
						wasDragging := state.dragging
						dragChanged := state.dragChanged
						start := state.dragStart
						state.dragging = false
						state.dragChanged = false
						state.overshoot = 0
						if wasDragging && dragChanged && *width != start && onCommit != nil {
							onCommit(*width)
						}
					case canceled:
						state.rollbackActiveDrag()
					default:
						state.rollbackActiveDrag()
					}
				}
			}

			if hideVisual {
				handle.Opacity(0)
				div.Opacity(0)
				return
			}

			activeLine := rail.Hovered() || rail.Pressed() || div.Hovered() || handle.Hovered() || handle.Pressed() || state.dragging
			focusVis := div.FocusVisible()
			handle.Draw(func(p *ui.Painter, r ui.Rect) {
				if r.W <= 0 || r.H <= 0 {
					return
				}
				cx := r.X + (r.W-1)/2
				col := seamCol
				if activeLine {
					col = hoverCol
				}
				p.Fill(ui.Rect{X: cx, Y: r.Y, W: 1, H: r.H}, col, 0)
				if focusVis {
					ringR := ui.Rect{X: cx - focusOff, Y: r.Y, W: 1 + 2*focusOff, H: r.H}
					if focusHalo.A > 0 {
						p.Stroke(ringR, focusHalo, 0, focusW+1)
					}
					p.Stroke(ringR, focusRing, 0, focusW)
				}
			})
		})
	})
}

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
// Callbacks run every build, including while hidden; they must not start work.
// Key before calling. Set its height (or Grow) and give Width the real available
// width. The returned container is left-to-right; the controlled side pane sits
// on the right while each content pane stays left-to-right.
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
		// The rail sits behind the content. A pass-through gap leaves its
		// full hit band and focus ring visible. Keeping content outside the rail
		// wrappers lets a single pane fill the container without reparenting it.
		c.Key("rail")
		rail := ui.Box(c).Absolute().Top(0).Bottom(0).Left(0).Right(0).Direction(ui.RightToLeft).
			Hidden(!showRail)
		nativeDivider(c, rail, "split", true, showRail, false, o.SideWidth, o.Reset, minPane, width, o.OnWidthCommit)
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
