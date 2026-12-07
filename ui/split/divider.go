package split

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	inwardCollapseSlack float32 = 24
	seamHitWidth        float32 = 9
	seamDragHighlightW  float32 = 2
)

type splitDividerState struct {
	width      *float32
	inView     bool
	disabled   bool
	generation uint64
	dragging   bool
	armed      bool
	startSaved float32
	startShown float32
	raw        float32
}

type splitDividerOptions struct {
	Key               string
	Label             string
	Visible           bool
	HideVisual        bool
	SeamX             float32
	TopInset          float32
	Sign              float32
	Width             *float32
	Shown             float32
	Reset             float32
	DragMin           float32
	DragMax           float32
	MinBound          float32
	StaticMax         float32
	DragCollapse      bool
	CollapseThreshold float32
	OnCollapse        func()
	FocusHandle       *ui.Handle
}

func shellSeamColor(tok theme.Tokens) ui.Color {
	if tok.Mode == theme.AppearanceLight {
		return tok.Border.Subtle
	}
	return tok.Border.Hairline
}

// splitDividerHoverColor unifies divider hover and drag highlight across all
// split variants and appearances: primary accent blue in Light & Dark, bright
// hairline in Pure Black OLED.
func splitDividerHoverColor(tok theme.Tokens) ui.Color {
	if tok.Mode == theme.AppearanceBlack {
		return tok.Border.Strong
	}
	return tok.Action.Primary
}

func splitDividerKey(railKey string, generation uint64) string {
	if railKey == "" {
		railKey = "split"
	}
	if generation == 0 {
		return railKey + "-divider"
	}
	return fmt.Sprintf("%s-divider-%d", railKey, generation)
}

func commitResizeWidth(width *float32, shown, next, dragMin, dragMax float32) {
	if next != shown {
		*width = next
		return
	}
	// Do not overwrite an out-of-range saved preference when the pane is
	// clamped and the input produced zero visible width change.
	if *width >= dragMin && *width <= dragMax && next != *width {
		*width = next
	}
}

func resetTargetWidth(reset, minBound, staticMax float32) float32 {
	r := max(minBound, reset)
	if staticMax > 0 {
		r = min(r, staticMax)
	}
	return r
}

func collapseArmedForDrag(raw, startShown, collapseThreshold float32) bool {
	if !(raw < startShown) {
		return false
	}
	slack := min(inwardCollapseSlack, startShown*0.35)
	effThreshold := min(collapseThreshold, startShown-slack)
	return raw < effThreshold
}

func renderSplitDivider(c *ui.Context, o splitDividerOptions) bool {
	c.Key(o.Key)
	rail := ui.Box(c).Absolute().Top(o.TopInset).Bottom(0).Left(o.SeamX - (seamHitWidth-1)/2).Width(seamHitWidth).
		ZIndex(3).Hidden(!o.Visible)
	if o.FocusHandle != nil {
		rail.Bind(o.FocusHandle)
	}

	st := ui.Local(rail, "seam-divider", func() splitDividerState { return splitDividerState{} })
	inView := rail.InView()
	present := o.Visible && o.Width != nil && !c.WindowHidden()
	active := present && !rail.IsDisabled() && !st.disabled
	lostView := st.inView && !inView
	if st.width != nil && (!active || st.width != o.Width || lostView) {
		st.generation++
		st.dragging = false
		st.armed = false
	}
	st.width, st.inView = nil, inView
	if active {
		st.width = o.Width
	}

	if !present {
		return false
	}

	tok := theme.TokensOf(c)
	hairlineCol := shellSeamColor(tok)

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

	hoverCol := splitDividerHoverColor(tok)
	warnCol := tok.Status.Warning.Fill
	focusRing := tok.Focus.Ring
	focusHalo := tok.Focus.Halo
	focusW := tok.Focus.Width
	focusOff := tok.Focus.Offset
	keyStep := c.Theme().Space(2.5)

	rail.Children(func() {
		c.Key(splitDividerKey(o.Key, st.generation))
		label := o.Label
		if label == "" {
			label = i18n.Text(c, "splitDivider", nil)
		}
		handle := ui.Box(c).Fill().Focusable().Role(ui.RoleSplitter).Label(label).
			Cursor(ui.CursorResizeEW).FocusRing(false)

		if handle.Shortcut(0, ui.KeyLeft) {
			next := clampFloat32(o.Shown-o.Sign*keyStep, o.DragMin, o.DragMax)
			commitResizeWidth(o.Width, o.Shown, next, o.DragMin, o.DragMax)
		}
		if handle.Shortcut(0, ui.KeyRight) {
			next := clampFloat32(o.Shown+o.Sign*keyStep, o.DragMin, o.DragMax)
			commitResizeWidth(o.Width, o.Shown, next, o.DragMin, o.DragMax)
		}

		if handle.DoubleClicked() {
			st.dragging = false
			st.armed = false
			if r := sanitizePositive(o.Reset); r > 0 {
				*o.Width = resetTargetWidth(r, o.MinBound, o.StaticMax)
			}
		} else {
			dx, _, held := handle.Dragged()
			_, _, ended := handle.DragEnded()
			canceled := handle.PressCanceled()

			switch {
			case held:
				if !st.dragging {
					st.dragging = true
					st.armed = false
					st.startSaved = *o.Width
					st.startShown = o.Shown
					st.raw = o.Shown
				}
				if dx != 0 {
					st.raw += o.Sign * dx
					next := clampFloat32(st.raw, o.DragMin, o.DragMax)
					commitResizeWidth(o.Width, o.Shown, next, o.DragMin, o.DragMax)
					st.armed = o.DragCollapse && o.OnCollapse != nil &&
						collapseArmedForDrag(st.raw, st.startShown, o.CollapseThreshold)
				}
			case ended:
				shouldCollapse := st.dragging && st.armed && o.DragCollapse && o.OnCollapse != nil
				restore := st.startSaved
				st.dragging = false
				st.armed = false
				if shouldCollapse {
					*o.Width = restore
					o.OnCollapse()
				}
			case canceled:
				if st.dragging && st.armed {
					*o.Width = st.startSaved
				}
				st.dragging = false
				st.armed = false
			default:
				st.dragging = false
				st.armed = false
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
				col = hoverCol
				lineW = seamDragHighlightW
			case hovered:
				col = hoverCol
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
