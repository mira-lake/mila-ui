package split

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/splitcore"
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

func toCoreSplitMode(m SplitMode) splitcore.SplitMode {
	switch m {
	case SplitBoth:
		return splitcore.SplitBoth
	case SplitMain:
		return splitcore.SplitMain
	case SplitSide:
		return splitcore.SplitSide
	default:
		return splitcore.SplitMode(m)
	}
}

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
	core  splitcore.DividerState
	width *float32
}

// Close restores the drag-start width if the divider unmounts mid-drag.
func (st *dividerState) Close() error {
	if val, ok := st.core.CancelDrag(); ok && st.width != nil {
		*st.width = val
	}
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
	active := present && !rail.IsDisabled() && !state.core.Disabled()
	bindingChanged := state.width != nil && state.width != width
	if rollbackVal, ok := state.core.Sync(inView, active, bindingChanged); ok && state.width != nil {
		*state.width = rollbackVal
	}
	state.width = nil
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
			state.core.SetDisabled(committed.IsDisabled())
		}
	})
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
	geom := splitcore.ComputeDividerGeometry(*width, true, reset, minPane, room, grip, rtl)

	if !active {
		if !hideVisual {
			lineX := geom.LineX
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
		c.Key(seamdivider.DividerKey(railKey, state.core.Generation()))
		ui.Box(c).Fill().Direction(ui.LeftToRight).PassThrough().Children(func() {
			div := ui.Box(c.Key("line")).Absolute().Top(0).Bottom(0).Left(geom.LineX).Width(1).
				Focusable().Role(ui.RoleSplitter).Label(splitDividerLabel(c)).FocusRing(false).Bind(divHandle)
			handle := ui.Box(c.Key("handle")).Absolute().Top(0).Bottom(0).Left(geom.HandleLeft).Width(geom.Grip).
				Cursor(ui.CursorResizeEW)

			applyKey := func(action splitcore.DividerKeyAction) {
				if next, changed := state.core.StepKey(action, *width, minPane, keyStep, geom); changed {
					*width = next
					if onCommit != nil {
						onCommit(next)
					}
				}
			}
			if div.Shortcut(0, ui.KeyLeft) {
				applyKey(splitcore.DividerKeyLeft)
			}
			if div.Shortcut(0, ui.KeyRight) {
				applyKey(splitcore.DividerKeyRight)
			}
			if div.Shortcut(0, ui.KeyHome) {
				applyKey(splitcore.DividerKeyHome)
			}
			if div.Shortcut(0, ui.KeyEnd) {
				applyKey(splitcore.DividerKeyEnd)
			}
			if div.Shortcut(0, ui.KeyEnter) {
				applyKey(splitcore.DividerKeyEnter)
			}

			escCanceled := false
			if state.core.Dragging() && (div.Shortcut(0, ui.KeyEscape) || handle.Shortcut(0, ui.KeyEscape)) {
				if rollbackVal, ok := state.core.CancelByEscape(); ok {
					*width = rollbackVal
				}
				escCanceled = true
			}

			if handle.DoubleClicked() {
				div.Focus(ui.FocusOptions{PreventScroll: true})
				next, shouldWrite, shouldCommit := state.core.DoubleClickReset(*width, minPane, geom.Reset)
				if shouldWrite {
					*width = next
				}
				if shouldCommit && onCommit != nil {
					onCommit(next)
				}
			} else if !escCanceled {
				dx, _, held := handle.Dragged()
				_, _, ended := handle.DragEnded()
				res := state.core.StepPointer(splitcore.DividerPointerInput{
					Held:     held,
					Ended:    ended,
					Canceled: handle.PressCanceled(),
					DX:       dx,
					Current:  *width,
					Geometry: geom,
					MinPane:  minPane,
				})
				if res.Focus {
					div.Focus(ui.FocusOptions{PreventScroll: true})
				}
				if res.WriteWidth {
					*width = res.NextWidth
				}
				if res.Commit && onCommit != nil {
					onCommit(res.CommitWidth)
				}
			}

			if hideVisual {
				handle.Opacity(0)
				div.Opacity(0)
				return
			}

			activeLine := rail.Hovered() || rail.Pressed() || div.Hovered() || handle.Hovered() || handle.Pressed() || state.core.Dragging()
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
	return splitcore.DividerMetrics(t.Space(10), t.Space(1.5), t.FocusRingOffset, t.FocusRingWidth)
}

// SplitLayout retains both keyed pane subtrees, even in single-pane modes.
// Callbacks run every build, including while hidden; they must not start work.
// Key before calling. Set its height (or Grow) and give Width the real available
// width. The returned container is left-to-right; the controlled side pane sits
// on the right while each content pane stays left-to-right.
// Switching to one pane ends any in-progress divider drag.
func SplitLayout(c *ui.Context, o Options, main, side func()) ui.Element {
	viewportW, _ := c.Size()
	minPane, gutter := dividerMetrics(c.Theme())
	sideSaved, hasSide := optionalFloat32(o.SideWidth)
	plan := splitcore.ComputeSplitLayout(splitcore.SplitInput{
		Width:         o.Width,
		ViewportWidth: viewportW,
		MinPane:       minPane,
		Gutter:        gutter,
		Mode:          toCoreSplitMode(o.Mode),
		SideWidth:     sideSaved,
		HasSideWidth:  hasSide,
	})
	return ui.Box(c).Direction(ui.LeftToRight).Width(plan.Width).MinWidth(0).Children(func() {
		// The rail sits behind the content. A pass-through gap leaves its
		// full hit band and focus ring visible. Keeping content outside the rail
		// wrappers lets a single pane fill the container without reparenting it.
		c.Key("rail")
		rail := ui.Box(c).Absolute().Top(0).Bottom(0).Left(0).Right(0).Direction(ui.RightToLeft).
			Hidden(!plan.ShowRail)
		nativeDivider(c, rail, "split", true, plan.ShowRail, false, o.SideWidth, o.Reset, minPane, plan.Width, o.OnWidthCommit)
		c.Key("panes")
		ui.Row(c).Fill().ZIndex(1).PassThrough().AlignItems(ui.Stretch).Children(func() {
			c.Key("main")
			m := ui.Column(c).MinWidth(0).Clip().Hidden(plan.HideMain)
			if plan.FixedPanes {
				m.Width(plan.MainWidth).Shrink(0)
			} else {
				m.Grow(1)
			}
			m.Children(main)
			c.Key("gap")
			ui.Box(c).PassThrough().Width(plan.Gutter).Shrink(0).Hidden(!plan.ShowRail)
			c.Key("side")
			s := ui.Column(c).MinWidth(0).Clip().Hidden(plan.HideSide)
			if plan.FixedPanes {
				s.Width(plan.SideWidth).Shrink(0)
			} else {
				s.Grow(1)
			}
			s.Children(side)
		})
	})
}
