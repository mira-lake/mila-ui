// Package seamdivider provides a flush-seam interactive vertical splitter for
// workbench and inspector panes.
package seamdivider

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	inwardCollapseSlack float32 = 24
	seamHitWidth        float32 = 9
	seamDragHighlightW  float32 = 2
)

type seamDividerState struct {
	width        *float32
	inView       bool
	disabled     bool
	generation   uint64
	dragging     bool
	dragChanged  bool
	dragCanceled bool
	armed        bool
	startSaved   float32
	startShown   float32
	raw          float32
}

func (st *seamDividerState) rollbackActiveDrag() {
	if st.dragging && st.width != nil {
		*st.width = st.startSaved
	}
	st.dragging = false
	st.dragChanged = false
	st.armed = false
}

// Close restores the drag-start width if the divider unmounts mid-drag.
func (st *seamDividerState) Close() error {
	st.rollbackActiveDrag()
	st.width = nil
	return nil
}

// Options configures a flush-seam interactive vertical splitter centered on
// SeamX in parent coordinates.
type Options struct {
	Key               string
	Label             string
	Visible           bool
	HideVisual        bool
	Physical          bool    // Pin SeamX, Sign, and Left/Right keys to physical left-to-right coordinates even in RTL.
	SeamX             float32 // 1-DIP seam X in parent coordinates
	TopInset          float32 // Y offset where the divider begins (0 for full height)
	Sign              float32 // +1 for left pane, -1 for right pane
	Width             *float32
	Shown             float32
	Reset             float32
	DefaultWidth      float32 // Optional fallback width when *Width <= 0 (avoids no-op reset commits).
	DragMin           float32
	DragMax           float32
	MinBound          float32
	StaticMax         float32
	DragCollapse      bool
	CollapseThreshold float32
	OnCollapse        func()
	OnCommit          func(width float32) // Fires once on completed resize when width changes.
	FocusHandle       *ui.Handle
	HoverColor        ui.Color // Optional override; zero uses HoverColor(tok).
}

func sanitizePositive(v float32) float32 {
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || v <= 0 {
		return 0
	}
	return v
}

func clampFloat32(v, lo, hi float32) float32 {
	if hi < lo {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func commitResizeWidth(width *float32, shown, next, dragMin, dragMax float32) bool {
	if next != shown {
		*width = next
		return true
	}
	// Do not overwrite an out-of-range saved preference when the pane is
	// clamped and the input produced zero visible width change.
	if *width >= dragMin && *width <= dragMax && next != *width {
		*width = next
		return true
	}
	return false
}

func resetTargetWidth(reset, minBound, staticMax float32) float32 {
	r := max(minBound, reset)
	if staticMax > 0 {
		r = min(r, staticMax)
	}
	return r
}

func collapseArmedForDrag(raw, startShown, collapseThreshold float32) bool {
	// Require actual inward motion relative to the drag start so outward drags
	// on an already-compressed pane can never arm collapse.
	if !(raw < startShown) {
		return false
	}
	slack := min(inwardCollapseSlack, startShown*0.35)
	effThreshold := min(collapseThreshold, startShown-slack)
	return raw < effThreshold
}

// SeamColor returns the resting 1-DIP hairline color for flush pane seams in
// the active theme appearance.
func SeamColor(tok theme.Tokens) ui.Color {
	if tok.Mode == theme.AppearanceLight {
		return tok.Border.Subtle
	}
	return tok.Border.Hairline
}

// HoverColor returns the unified splitter hover and drag highlight color:
// primary accent in Light & Dark, bright hairline in Pure Black OLED.
func HoverColor(tok theme.Tokens) ui.Color {
	if tok.Mode == theme.AppearanceBlack {
		return tok.Border.Strong
	}
	return tok.Action.Primary
}

// DividerKey builds a stable, unique string element key for a splitter handle.
func DividerKey(railKey string, generation uint64) string {
	if railKey == "" {
		railKey = "split"
	}
	if generation == 0 {
		return railKey + "-divider"
	}
	return fmt.Sprintf("%s-divider-%d", railKey, generation)
}

// Render mounts a flush-seam interactive splitter centered on o.SeamX.
// It uses MyGo's native drag capture (Dragged/DragEnded/DoubleClicked) and
// keyboard shortcuts while preserving pixel-flush pane backgrounds and exact
// [DragMin, DragMax] bounds with overshoot deadband and optional drag-collapse.
// It reports whether drag-collapse is currently armed.
func Render(c *ui.Context, o Options) bool {
	c.Key(o.Key)
	rail := ui.Box(c).Absolute().Top(o.TopInset).Bottom(0).Width(seamHitWidth).
		ZIndex(3).Hidden(!o.Visible)
	seamOffset := o.SeamX - (seamHitWidth-1)/2
	if o.Physical {
		rail.Left(seamOffset)
	} else {
		rail.Start(seamOffset)
	}
	if o.FocusHandle != nil {
		rail.Bind(o.FocusHandle)
	}

	st := ui.Local(rail, "seam-divider", func() seamDividerState { return seamDividerState{} })
	inView := rail.InView()
	present := o.Visible && o.Width != nil && !c.WindowHidden()
	active := present && !rail.IsDisabled() && !st.disabled
	lostView := st.inView && !inView
	if st.width != nil && (!active || st.width != o.Width || lostView) {
		st.rollbackActiveDrag()
		st.generation++
		st.dragCanceled = false
	}
	st.width, st.inView = nil, inView
	if active {
		st.width = o.Width
	}

	if !present {
		return false
	}

	tok := theme.TokensOf(c)
	hairlineCol := SeamColor(tok)

	var watch paintutil.DisabledWatch
	if o.FocusHandle != nil {
		watch = paintutil.WatchDisabledHandle(c, o.FocusHandle)
	} else {
		watch = paintutil.BindDisabledWatch(c, rail)
	}
	rail.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		watch.Sample(c, &st.disabled)
	})

	if !active {
		// Still draw the static resting hairline when disabled so layout lines stay intact.
		if !o.HideVisual {
			rail.Draw(func(p *ui.Painter, r ui.Rect) {
				if r.W <= 0 || r.H <= 0 {
					return
				}
				p.Fill(ui.Rect{X: r.X + (r.W-1)/2, Y: r.Y, W: 1, H: r.H}, hairlineCol, 0)
			})
		}
		return false
	}

	accentCol := o.HoverColor
	if accentCol.A == 0 {
		accentCol = HoverColor(tok)
	}
	warnCol := tok.Status.Warning.Fill
	focusRing := tok.Focus.Ring
	focusHalo := tok.Focus.Halo
	focusW := tok.Focus.Width
	focusOff := tok.Focus.Offset
	keyStep := c.Theme().Space(2.5)

	applyReset := func() {
		r := sanitizePositive(o.Reset)
		if r <= 0 {
			return
		}
		target := resetTargetWidth(r, o.MinBound, o.StaticMax)
		effectiveCurrent := *o.Width
		if sanitizePositive(effectiveCurrent) == 0 {
			if o.DefaultWidth > 0 {
				effectiveCurrent = resetTargetWidth(o.DefaultWidth, o.MinBound, o.StaticMax)
			} else {
				effectiveCurrent = o.Shown
			}
		}
		if effectiveCurrent != target {
			*o.Width = target
			if o.OnCommit != nil {
				o.OnCommit(target)
			}
		}
	}

	rail.Children(func() {
		c.Key(DividerKey(o.Key, st.generation))
		label := o.Label
		if label == "" {
			label = "Divider"
		}
		handle := ui.Box(c).Fill().Focusable().Role(ui.RoleSplitter).Label(label).
			Cursor(ui.CursorResizeEW).FocusRing(false)

		sign := o.Sign
		if !o.Physical && c.Direction() == ui.RightToLeft {
			sign = -sign
		}

		// Keyboard adjustment (arrow/Home/End keys move within [DragMin, DragMax] without collapsing).
		if handle.Shortcut(0, ui.KeyLeft) {
			next := clampFloat32(o.Shown-sign*keyStep, o.DragMin, o.DragMax)
			if commitResizeWidth(o.Width, o.Shown, next, o.DragMin, o.DragMax) && o.OnCommit != nil {
				o.OnCommit(*o.Width)
			}
		}
		if handle.Shortcut(0, ui.KeyRight) {
			next := clampFloat32(o.Shown+sign*keyStep, o.DragMin, o.DragMax)
			if commitResizeWidth(o.Width, o.Shown, next, o.DragMin, o.DragMax) && o.OnCommit != nil {
				o.OnCommit(*o.Width)
			}
		}
		if handle.Shortcut(0, ui.KeyHome) {
			if commitResizeWidth(o.Width, o.Shown, o.DragMin, o.DragMin, o.DragMax) && o.OnCommit != nil {
				o.OnCommit(*o.Width)
			}
		}
		if handle.Shortcut(0, ui.KeyEnd) {
			if commitResizeWidth(o.Width, o.Shown, o.DragMax, o.DragMin, o.DragMax) && o.OnCommit != nil {
				o.OnCommit(*o.Width)
			}
		}
		if handle.Shortcut(0, ui.KeyEnter) {
			applyReset()
		}

		escCanceled := false
		if st.dragging && handle.Shortcut(0, ui.KeyEscape) {
			st.rollbackActiveDrag()
			st.dragCanceled = true
			escCanceled = true
		}

		if handle.DoubleClicked() {
			st.rollbackActiveDrag()
			st.dragCanceled = false
			applyReset()
		} else if !escCanceled {
			dx, _, held := handle.Dragged()
			_, _, ended := handle.DragEnded()
			canceled := handle.PressCanceled()

			if st.dragCanceled {
				if !held {
					st.dragCanceled = false
				}
			} else {
				switch {
				case held:
					if !st.dragging {
						st.dragging = true
						st.dragChanged = false
						st.armed = false
						st.startSaved = *o.Width
						st.startShown = o.Shown
						st.raw = o.Shown
					}
					if dx != 0 {
						st.raw += sign * dx
						next := clampFloat32(st.raw, o.DragMin, o.DragMax)
						if commitResizeWidth(o.Width, o.Shown, next, o.DragMin, o.DragMax) {
							st.dragChanged = true
						}
						st.armed = o.DragCollapse && o.OnCollapse != nil &&
							collapseArmedForDrag(st.raw, st.startShown, o.CollapseThreshold)
					}
				case ended:
					wasDragging := st.dragging
					dragChanged := st.dragChanged
					shouldCollapse := st.dragging && st.armed && o.DragCollapse && o.OnCollapse != nil
					restore := st.startSaved
					startShown := st.startShown
					st.dragging = false
					st.dragChanged = false
					st.armed = false
					if shouldCollapse {
						*o.Width = restore
						o.OnCollapse()
					} else if wasDragging && dragChanged {
						effectiveStart := restore
						if sanitizePositive(effectiveStart) == 0 {
							effectiveStart = startShown
						}
						if *o.Width == effectiveStart {
							*o.Width = restore
						} else if o.OnCommit != nil {
							o.OnCommit(*o.Width)
						}
					}
				case canceled:
					st.rollbackActiveDrag()
				default:
					st.rollbackActiveDrag()
				}
			}
		}

		if o.HideVisual {
			handle.Opacity(0)
		}

		hovered := handle.Hovered()
		dragging := st.dragging
		armed := st.armed
		focusVis := handle.FocusVisible()
		handle.Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 0 {
				return
			}
			cx := r.X + (r.W-1)/2
			lineW := float32(1)
			col := hairlineCol
			switch {
			case armed:
				col = warnCol
				lineW = seamDragHighlightW
			case dragging:
				col = accentCol
				lineW = seamDragHighlightW
			case hovered:
				col = accentCol
			}
			lineX := cx
			if lineW > 1 {
				lineX = cx - (lineW-1)/2
			}
			p.Fill(ui.Rect{X: lineX, Y: r.Y, W: lineW, H: r.H}, col, 0)
			if focusVis {
				ringR := ui.Rect{X: cx - focusOff, Y: r.Y, W: 1 + 2*focusOff, H: r.H}
				if focusHalo.A > 0 {
					p.Stroke(ringR, focusHalo, 0, focusW+1)
				}
				p.Stroke(ringR, focusRing, 0, focusW)
			}
		})
	})

	return st.armed
}
