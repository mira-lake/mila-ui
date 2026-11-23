package hold

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	retractBaseDuration  = 210 * time.Millisecond
	retractExtraDuration = 90 * time.Millisecond
)

type Gesture struct {
	start    time.Time
	duration time.Duration
	key      ui.Key
	pointer  bool
	blocked  bool
}

func (g *Gesture) cancel() { g.start = time.Time{} }

// RetractDuration scales early-release retract time gently with the reached
// hold fraction (210ms..300ms) so shallow holds recover crisply and deeper
// holds glide back with damped inertia.
func RetractDuration(from float32) time.Duration {
	f := min(max(from, 0), 1)
	return retractBaseDuration + time.Duration(float32(retractExtraDuration)*f)
}

// RetractSample evaluates the damped retract progress, fill opacity, and
// leading-edge opacity at normalized elapsed time t in [0, 1].
func RetractSample(from, t float32) (fraction, fillFade, edgeFade float32) {
	u := min(max(t, 0), 1)
	rem := 1 - u
	fraction = min(max(from, 0), 1) * rem * rem * (0.45 + 0.55*rem)
	fillFade = 1 - u*u
	edgeFade = rem * rem
	return fraction, fillFade, edgeFade
}

// PaintFill paints a continuous subpixel left-to-right hold fill inside bounds
// clipped to radius. When feathered is true:
//   - with an explicit leading edge, the edge fades smoothly into and out of
//     the row boundaries and carries a tight optical trailing sheen directly
//     behind it (while preserving exact interior wash colors and >= 3:1 edge
//     contrast across the active middle span);
//   - without a leading edge, the wash itself advances with a C1 smoothstep
//     feathered wave front in a single gradient op (zero hard vertical cut).
func PaintFill(p *ui.Painter, bounds ui.Rect, radius, fraction float32, fill, edge, edgeBack ui.Color, showEdge, feathered bool) {
	if fraction <= 0 || bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	f := min(max(fraction, 0), 1)
	p.Clip(bounds, radius, func() {
		if f >= 1 && !showEdge {
			if fill.A > 0 {
				p.Fill(bounds, fill, 0)
			}
			return
		}
		// Edge-less holds (e.g. Neutral/Primary HoldButton) use a single
		// continuous C1 smoothstep gradient when motion is enabled so there
		// is no harsh vertical cut or subpixel seam.
		if (!showEdge || edge.A == 0) && feathered && fill.A > 0 && f < 1 {
			feather := min(max(bounds.W*0.09, 6), 14)
			totalW := bounds.W + feather
			dx := -totalW * (1 - f)
			pStop := feather / totalW
			stops := [6]ui.GradientStop{
				{At: 0, Color: fill},
				{At: 1 - pStop, Color: fill},
				{At: 1 - 0.75*pStop, Color: scaleAlpha(fill, smoothstep(0.75))},
				{At: 1 - 0.50*pStop, Color: scaleAlpha(fill, smoothstep(0.50))},
				{At: 1 - 0.25*pStop, Color: scaleAlpha(fill, smoothstep(0.25))},
				{At: 1, Color: ui.Transparent},
			}
			p.Transform(ui.Translation(dx, 0), 0, 0, func() {
				p.FillGradient(
					ui.Rect{X: bounds.X, Y: bounds.Y, W: totalW, H: bounds.H},
					ui.LinearGradient{Angle: 90, Stops: stops[:]},
					0,
				)
			})
			return
		}

		const edgeWidth = float32(2)
		edgeEnv := float32(1)
		if feathered && showEdge {
			edgeEnv = smoothstepRange(0, 0.04, f) * smoothstepRange(0, 0.06, 1-f)
		}
		paintedEdge := scaleAlpha(edge, edgeEnv)
		paintedBack := scaleAlpha(edgeBack, edgeEnv)

		dx := -bounds.W * (1 - f)
		// Translate the full-width wash, tight trailing sheen, and leading edge
		// together by continuous floating-point dx so GPU/CPU OpFill applies
		// exact subpixel antialiasing without Painter.snap integer stepping
		// or 1px fill/edge seam shimmer.
		p.Transform(ui.Translation(dx, 0), 0, 0, func() {
			if fill.A > 0 {
				fillRect := bounds
				if showEdge && paintedEdge.A == 255 && fillRect.W > 1 {
					fillRect.W -= 1
				}
				p.Fill(fillRect, fill, 0)
			}
			if showEdge && paintedEdge.A > 0 {
				edgeX := bounds.X + bounds.W - edgeWidth
				if feathered && fill.A > 0 && edgeBack.A == 0 {
					if sheenW := min(bounds.W*0.035, 8); sheenW >= 3 {
						sheenEnv := edgeEnv * min(f/0.10, 1)
						if sheenEnv > 0 {
							overlap := float32(0)
							if paintedEdge.A == 255 {
								overlap = 0.5
							}
							stops := [3]ui.GradientStop{
								{At: 0, Color: ui.Transparent},
								{At: 0.55, Color: scaleAlpha(edge, 0.06*sheenEnv)},
								{At: 1, Color: scaleAlpha(edge, 0.20*sheenEnv)},
							}
							p.FillGradient(
								ui.Rect{X: edgeX - sheenW, Y: bounds.Y, W: sheenW + overlap, H: bounds.H},
								ui.LinearGradient{Angle: 90, Stops: stops[:]},
								0,
							)
						}
					}
				}
				if paintedBack.A > 0 {
					if bounds.W*f > edgeWidth {
						p.Fill(ui.Rect{X: edgeX - edgeWidth, Y: bounds.Y, W: edgeWidth, H: bounds.H}, paintedBack, 0)
					} else {
						p.Fill(ui.Rect{X: bounds.X + bounds.W, Y: bounds.Y, W: edgeWidth, H: bounds.H}, paintedBack, 0)
					}
				}
				p.Fill(ui.Rect{X: edgeX, Y: bounds.Y, W: edgeWidth, H: bounds.H}, paintedEdge, 0)
			}
		})
	})
}

func smoothstep(u float32) float32 {
	x := min(max(u, 0), 1)
	return x * x * (3 - 2*x)
}

func smoothstepRange(lo, hi, v float32) float32 {
	if hi <= lo {
		if v >= hi {
			return 1
		}
		return 0
	}
	return smoothstep((v - lo) / (hi - lo))
}

func scaleAlpha(c ui.Color, factor float32) ui.Color {
	if factor <= 0 || c.A == 0 {
		return ui.Color{R: c.R, G: c.G, B: c.B, A: 0}
	}
	if factor >= 1 {
		return c
	}
	a := uint8(min(max(math.Round(float64(c.A)*float64(factor)), 0), 255))
	return ui.Color{R: c.R, G: c.G, B: c.B, A: a}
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
