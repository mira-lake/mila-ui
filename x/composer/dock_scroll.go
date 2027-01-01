package composer

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Ignore subpixel drift at an otherwise aligned chip boundary.
const dockTolerance = 0.25

func bindDockClip(scroll, track ui.Element, pos *ui.ScrollState, chips []ui.Element) {
	for _, chip := range chips {
		chip.Style(s.MaxWidth(func() float32 {
			width := scroll.Size().Get().Width
			if width <= 0 {
				return 144
			}
			return min(144, max(1, width-2))
		}))
	}
	track.Style(s.ClipInset(func() s.Inset {
		pos.X()
		scroll.Size().Get()
		track.Size().Get()
		view, bounds := scroll.Bounds(), track.Bounds()
		var clip s.Inset
		for _, chip := range chips {
			r := chip.Bounds()
			if r.W > view.W+dockTolerance {
				continue
			}
			if r.X < view.X-dockTolerance && r.X+r.W > view.X {
				clip.Left = r.X + r.W - bounds.X
			}
			if r.X < view.X+view.W && r.X+r.W > view.X+view.W+dockTolerance {
				clip.Right = bounds.X + bounds.W - r.X
			}
		}
		return clip
	}))
}

func dockChipStart(view, chip ui.Rect, rtl bool) float32 {
	if rtl {
		return view.X + view.W - chip.X - chip.W
	}
	return chip.X - view.X
}

// A narrow viewport can straddle two chips without showing either. In
// that case finish the step on the next complete item in the scroll direction.
func bindDockScroll(scroll ui.Element, pos *ui.ScrollState, dir ui.Reader[ui.Direction], chips []ui.Element) {
	scroll.OnScroll(func(ev ui.ScrollEvent) bool {
		if ev.DX == 0 || ev.DY != 0 || ev.Mods != 0 {
			return false
		}
		rtl := dir.Peek() == ui.RightToLeft
		dx := ev.DX
		if rtl {
			dx = -dx
		}
		x, limit := ui.Untrack(pos.X), ui.Untrack(pos.MaxX)
		if dx > 0 && x >= limit || dx < 0 && x <= 0 {
			return false
		}
		if x+dx >= limit || x+dx <= 0 {
			// Clamp at layout time, after the overflow cue has taken its space.
			pos.ScrollTo(x+dx, 0)
			return true
		}
		view := scroll.Bounds()
		for _, chip := range chips {
			r := chip.Bounds()
			start := dockChipStart(view, r, rtl)
			if r.W > view.W+dockTolerance || start >= dx-dockTolerance && start+r.W <= dx+view.W+dockTolerance {
				return false
			}
		}
		// Search from the destination side so a step into a gap finds the
		// nearest item in that direction, even if neither edge is visible.
		for i := range chips {
			if dx < 0 {
				i = len(chips) - 1 - i
			}
			r := chips[i].Bounds()
			start := dockChipStart(view, r, rtl)
			if dx > 0 && start > dx {
				pos.ScrollTo(x+start, 0)
				return true
			}
			if dx < 0 && start < dx {
				pos.ScrollTo(x+start+r.W-view.W, 0)
				return true
			}
		}
		return false
	})
}

func renderDockOverflowCue(state *State, o resolvedOptions, dir ui.Reader[ui.Direction], tok theme.Tokens, scroll ui.Element, chips []ui.Element, hidden int) {
	tip := composerText("composerDockScrollMore", nil)
	if hidden > 0 {
		tip = composerText("composerDockOverflow", map[string]any{"count": hidden})
	}

	style := button.Style{Size: button.Compact, Variant: button.Neutral}
	var btn ui.Element
	if hidden > 0 {
		btn = button.Button(fmt.Sprintf("+%d", hidden), button.Options{Style: style}).Label(tip).Tooltip(tip)
	} else {
		style.IconOnly = true
		btn = button.Button(tip, button.Options{
			Icon:     func() *ui.SVG { return forwardChevron(dir.Get()) },
			Style:    style,
			Progress: true,
		})
	}
	btn.Disabled(o.disabled).Style(s.MinWidth(26)).KeepFocus()
	if o.disabled {
		return
	}
	ink := tok.Text.Muted
	btn.Style(s.Cursor(s.CursorPointer))
	btn.Style(s.Hover(s.Background(neutralFace(tok, tok.Surface.Hover)), s.BorderWidth(1), s.BorderColor(tok.Border.Strong), s.TextColor(tok.Text.Primary)))
	oledControl(tok, btn, true, false)
	btn.Style(s.TextColor(ink))
	mount.BindGuardedClick(btn, func() bool {
		return state.canInteract != nil && state.canInteract()
	}, func() {
		pos := state.tray.dockScroll
		if pos.X() >= pos.MaxX() {
			pos.ScrollTo(0, 0)
			return
		}
		// Align the first clipped chip with the leading edge. Only a chip
		// wider than the viewport needs to be read in multiple steps.
		view := scroll.Bounds()
		rtl := dir.Peek() == ui.RightToLeft
		for _, chip := range chips {
			r := chip.Bounds()
			start := dockChipStart(view, r, rtl)
			if start+r.W <= view.W+dockTolerance {
				continue
			}
			step := start
			if step <= 0 || r.W > view.W+dockTolerance {
				step = max(float32(1), view.W)
			}
			pos.ScrollTo(pos.X()+step, 0)
			return
		}
		pos.ScrollTo(0, 0)
	})
}

func bindDockEdges(scroll ui.Element, pos *ui.ScrollState, tokens ui.Reader[*theme.Tokens], dir ui.Reader[ui.Direction]) {
	ui.Effect(func() {
		width := scroll.Size().Get().Width
		maskDockEdges(scroll, pos, width, tokens.Get().Text.Primary, dir.Get())
	})
}

func maskDockEdges(scroll ui.Element, pos *ui.ScrollState, width float32, ink s.Color, direction ui.Direction) {
	if width < 36 || pos.MaxX() <= 2 {
		scroll.Mask()
		return
	}
	// A chip cut by the viewport fades out over most of a glyph run rather
	// than ending on a hard sliver of clipped text.
	fade := min(float32(0.3), 26/width)
	angle := float32(90)
	if direction == ui.RightToLeft {
		angle = 270
	}
	paintutil.ScrollEdgeMask(scroll, ink, pos.X(), pos.MaxX(), fade, 1-fade, angle)
}
