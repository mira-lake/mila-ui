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
	b.Draw(func(p *ui.Painter, bounds ui.Rect) {
		fraction := min(max(float32(p.Now().Sub(start))/float32(duration), 0), 1)
		p.Clip(bounds, radius, func() {
			fill := bounds
			fill.W *= fraction
			p.Fill(fill, color, 0)
		})
		if fraction < 1 {
			// A short confirmation fill needs each display refresh; a lower
			// repaint rate makes its leading edge visibly jump between steps.
			p.AnimationFrame()
		}
	})
}

// holdInput adds a deadline to native capture/focus. Menu items pass the focused
// panel as keyboardTarget, keeping the menu's roving highlight and dismissal.
func Input(c *ui.Context, b, keyboardTarget ui.Element, active bool, duration time.Duration) bool {
	g := ui.Local(b, "mila-hold", func() Gesture { return Gesture{} })
	menuKeys := keyboardTarget != b
	if menuKeys && active && !b.IsDisabled() {
		// MenuBase registers Enter/Space as shortcuts on its focused panel.
		// Consume those native deliveries before MenuBase turns them into clicks.
		for _, key := range []ui.Key{ui.KeySpace, ui.KeyEnter} {
			if keyboardTarget.Shortcut(0, key) && !c.ShortcutRepeated() && !g.blocked && g.start.IsZero() {
				g.start, g.duration, g.pointer, g.key = c.Now(), duration, false, key
			}
		}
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
	if b.IsDisabled() || !b.InView() || !active || c.WindowHidden() ||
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
	disabled := b.IsDisabled()
	begin := func(ev ui.InputEvent, pointer bool) {
		if g.blocked || disabled || !g.start.IsZero() {
			return
		}
		g.start, g.duration, g.pointer, g.key = ev.Time, duration, pointer, ev.Key
	}
	b.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 {
				begin(ev, true)
			}
		case ui.InputPointerUp:
			if g.pointer && ev.Button == 0 {
				g.cancel()
			}
		}
	})
	if active && !menuKeys {
		keyboardTarget.HandleInput(func(ev ui.InputEvent) bool {
			switch ev.Kind {
			case ui.InputKeyDown:
				if ev.Key == ui.KeyEscape {
					g.cancel()
					g.blocked = true
					return false // Native menus still dismiss on Escape.
				}
				if ev.Mods == 0 && (ev.Key == ui.KeySpace || ev.Key == ui.KeyEnter) {
					if !ev.Repeat {
						begin(ev, false)
					}
					return true
				}
			case ui.InputKeyUp:
				if ev.Key == g.key {
					g.cancel()
					return true
				}
			}
			return false
		})
	}
	return fired
}

// Start returns the active hold start timestamp on element b, or zero when idle.
func Start(b ui.Element) time.Time {
	g := ui.Local(b, "mila-hold", func() Gesture { return Gesture{} })
	return g.start
}
