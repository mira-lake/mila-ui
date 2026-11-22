package hold

import (
	"time"

	"github.com/egoist/mygo/ui"
)

type Gesture struct {
	start    time.Time
	duration time.Duration
	key      ui.Key
	pointer  bool
	blocked  bool
}

func (g *Gesture) cancel() { g.start = time.Time{} }

func Fill(b ui.Element, start time.Time, duration time.Duration, radius float32, color ui.Color) {
	FillWithDualEdge(b, start, duration, radius, color, ui.Color{}, ui.Color{})
}

// FillWithEdge paints a left-to-right full-height hold fill clipped to radius.
// When edge is non-transparent, a crisp leading edge marks the advancing front
// while progress is strictly between 0 and 1.
func FillWithEdge(b ui.Element, start time.Time, duration time.Duration, radius float32, color, edge ui.Color) {
	FillWithDualEdge(b, start, duration, radius, color, edge, ui.Color{})
}

// FillWithDualEdge extends FillWithEdge with an optional contrasting backing
// stripe (edgeBack) paired beside edge so the advancing progress mark stays
// >= 3:1 visible over arbitrary unknown backdrops behind translucent panels.
func FillWithDualEdge(b ui.Element, start time.Time, duration time.Duration, radius float32, color, edge, edgeBack ui.Color) {
	b.Draw(func(p *ui.Painter, bounds ui.Rect) {
		fraction := min(max(float32(p.Now().Sub(start))/float32(duration), 0), 1)
		p.Clip(bounds, radius, func() {
			fill := bounds
			fill.W *= fraction
			if color.A > 0 {
				p.Fill(fill, color, 0)
			}
			if edge.A > 0 && fill.W > 0 && fraction < 1 {
				const edgeWidth = float32(2)
				w := min(edgeWidth, fill.W)
				edgeX := fill.X + fill.W - w
				if edgeBack.A > 0 {
					if edgeX > fill.X {
						bw := min(edgeWidth, edgeX-fill.X)
						p.Fill(ui.Rect{X: edgeX - bw, Y: bounds.Y, W: bw, H: bounds.H}, edgeBack, 0)
					} else if right := bounds.X + bounds.W - (edgeX + w); right > 0 {
						bw := min(edgeWidth, right)
						p.Fill(ui.Rect{X: edgeX + w, Y: bounds.Y, W: bw, H: bounds.H}, edgeBack, 0)
					}
				}
				p.Fill(ui.Rect{X: edgeX, Y: bounds.Y, W: w, H: bounds.H}, edge, 0)
			}
		})
		if fraction < 1 {
			// A short confirmation fill needs each display refresh; a lower
			// repaint rate makes its leading edge visibly jump between steps.
			p.AnimationFrame()
		}
	})
}

// Input adds a deadline to native capture/focus. Menu items pass the focused
// panel as keyboardTarget, keeping the menu's roving highlight and dismissal.
func Input(c *ui.Context, b, keyboardTarget ui.Element, active bool, duration time.Duration) bool {
	g := ui.Local(b, "mila-hold", func() Gesture { return Gesture{} })
	menuKeys := keyboardTarget != b
	disabled := b.IsDisabled()
	if !disabled && (!menuKeys || active) {
		// Claim the action keys at the button's focus scope so a host shortcut
		// cannot fire during the hold. Menu items consume the panel's shortcuts
		// before MenuBase turns them into clicks.
		for _, key := range []ui.Key{ui.KeySpace, ui.KeyEnter} {
			if keyboardTarget.Shortcut(0, key) && active && !c.ShortcutRepeated() && !g.blocked && g.start.IsZero() {
				g.start, g.duration, g.pointer, g.key = c.Now(), duration, false, key
			}
		}
	}
	if menuKeys && active && !disabled {
		keyboardTarget.ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputKeyDown && (ev.Mods != 0 || (ev.Key != ui.KeySpace && ev.Key != ui.KeyEnter)) {
				g.cancel()
				g.blocked = true
			}
		})
	}
	pointerDown := false
	if button, ok := b.PressedButton(); ok {
		pointerDown = button == 0
	}
	keyDown := g.key != ui.KeyUnknown && c.KeyDown(g.key)
	if !pointerDown && !keyDown {
		g.blocked = false
	}
	if disabled || !b.InView() || !active || c.WindowHidden() ||
		(g.pointer && !b.Pressed()) || (!g.pointer && !keyDown) || g.duration != duration {
		g.cancel()
	}
	fired := false
	if !g.start.IsZero() {
		remaining := duration - c.Now().Sub(g.start)
		if remaining <= 0 {
			g.cancel()
			g.blocked, fired = true, true
		} else {
			c.After(remaining)
		}
	}
	b.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 && !g.blocked && !disabled && g.start.IsZero() {
				g.start, g.duration, g.pointer, g.key = ev.Time, duration, true, ui.KeyUnknown
			}
		case ui.InputPointerUp:
			if g.pointer && ev.Button == 0 {
				g.cancel()
			}
		case ui.InputKeyDown:
			if !menuKeys && ev.Key == ui.KeyEscape {
				// Observe Escape even when a host shortcut owns it.
				g.cancel()
				g.blocked = true
			}
		case ui.InputKeyUp:
			if !menuKeys && !g.pointer && ev.Key == g.key {
				g.cancel()
			}
		}
	})
	return fired
}

// Start returns the active hold start timestamp on element b, or zero when idle.
func Start(b ui.Element) time.Time {
	g := ui.Local(b, "mila-hold", func() Gesture { return Gesture{} })
	return g.start
}
