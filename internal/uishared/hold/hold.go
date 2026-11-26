package hold

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	DefaultRetractBase  = 210 * time.Millisecond
	DefaultRetractExtra = 90 * time.Millisecond
)

type Gesture struct {
	start       time.Time
	duration    time.Duration
	key         ui.Key
	pointer     bool
	blocked     bool
	interrupted bool
}

func (g *Gesture) cancel() { g.start = time.Time{} }

func (g *Gesture) begin(at time.Time, duration time.Duration, key ui.Key) {
	g.start, g.duration, g.key = at, duration, key
	g.pointer, g.interrupted = key == ui.KeyUnknown, false
}

func localGesture(b ui.Element) *Gesture {
	return ui.Local(b, "mila-hold", func() Gesture { return Gesture{} })
}

// Cancel discards the current hold and requires a fresh press after release.
func Cancel(b ui.Element) {
	g := localGesture(b)
	g.cancel()
	g.blocked, g.interrupted = true, true
}

func scaledRetractDuration(from float32, base, extra time.Duration) time.Duration {
	f := min(max(from, 0), 1)
	return base + time.Duration(float32(extra)*f)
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

// RetractTracker manages the active -> damped retract -> idle lifecycle shared
// by HoldButton, Menu hold items, and UndoButton cancel drain.
type RetractTracker struct {
	active       bool
	start        time.Time
	duration     time.Duration
	retractStart time.Time
	retractDur   time.Duration
	retractFrom  float32
}

// TrackActive records an active progression window and cancels any prior retract.
func (r *RetractTracker) TrackActive(start time.Time, duration time.Duration) {
	r.active = true
	r.start = start
	r.duration = duration
	r.retractStart = time.Time{}
}

// Clear resets both active and retracting state immediately.
func (r *RetractTracker) Clear() {
	r.active = false
	r.retractStart = time.Time{}
}

// Sync transitions a previously active progression into a proportional damped
// retract when allow is true and cancelImmediate is false, or clears active
// retracting state once it completes or is disallowed. It returns true while a
// retract animation should continue painting.
func (r *RetractTracker) Sync(now time.Time, allow, cancelImmediate bool, baseDur, extraDur time.Duration) bool {
	if cancelImmediate || !allow {
		r.Clear()
		return false
	}
	if r.active {
		r.active = false
		if r.duration > 0 {
			if reached := min(max(float32(now.Sub(r.start))/float32(r.duration), 0), 1); reached > 0.01 {
				r.retractStart = now
				r.retractFrom = reached
				r.retractDur = scaledRetractDuration(reached, baseDur, extraDur)
			}
		}
	} else if !r.retractStart.IsZero() && now.Sub(r.retractStart) >= r.retractDur {
		r.retractStart = time.Time{}
	}
	return !r.retractStart.IsZero()
}

// RetractTiming returns the current retract window snapshot for paint closures.
func (r *RetractTracker) RetractTiming() (start time.Time, dur time.Duration, from float32) {
	return r.retractStart, r.retractDur, r.retractFrom
}

// Smoothstep evaluates the C1 cubic smoothstep polynomial on [0, 1].
func Smoothstep(u float32) float32 {
	x := min(max(u, 0), 1)
	return x * x * (3 - 2*x)
}

// PaintFill paints a continuous subpixel left-to-right hold fill inside bounds
// clipped to radius. When feathered is true:
//   - with an explicit leading edge, the edge fades smoothly into and out of
//     the row boundaries and carries a tight 2-stop optical trailing sheen
//     directly behind it (preserving >= 3:1 edge contrast across the active
//     middle span with zero scene.Stops growth);
//   - without a leading edge, the wash itself advances with a 4-stop C1
//     smoothstep feathered wave front in a single gradient op (zero hard cut).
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
		// continuous 4-stop C1 smoothstep gradient when motion is enabled so
		// there is no harsh vertical cut or subpixel seam. Both GPU and CPU
		// renderers clamp t <= stops[0].At to stops[0].Color.
		if (!showEdge || edge.A == 0) && feathered && fill.A > 0 && f < 1 {
			feather := min(max(bounds.W*0.09, 6), 14)
			totalW := bounds.W + feather
			dx := -totalW * (1 - f)
			pStop := feather / totalW
			stops := [4]ui.GradientStop{
				{At: 1 - pStop, Color: fill},
				{At: 1 - (2.0/3.0)*pStop, Color: scaleAlpha(fill, Smoothstep(2.0/3.0))},
				{At: 1 - (1.0/3.0)*pStop, Color: scaleAlpha(fill, Smoothstep(1.0/3.0))},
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
							// Use a 2-stop From/To linear gradient (PaintLinear)
							// so Danger holds append zero entries to scene.Stops
							// during retained repaintParts() frames.
							p.FillGradient(
								ui.Rect{X: edgeX - sheenW, Y: bounds.Y, W: sheenW + overlap, H: bounds.H},
								ui.LinearGradient{
									From:  ui.Transparent,
									To:    scaleAlpha(edge, 0.16*sheenEnv),
									Angle: 90,
								},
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

func smoothstepRange(lo, hi, v float32) float32 {
	if hi <= lo {
		if v >= hi {
			return 1
		}
		return 0
	}
	return Smoothstep((v - lo) / (hi - lo))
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
	g := localGesture(b)
	menuKeys := keyboardTarget != b
	disabled := b.IsDisabled()
	button, pressed := b.PressedButton()
	pointerDown := pressed && button == 0
	// A disabled frame masks pointer capture. Check it again before accepting
	// a shortcut on the rebound button, until a fresh down starts a gesture.
	if g.interrupted && pointerDown {
		g.blocked = true
	}
	if !disabled && (!menuKeys || active) {
		// Claim the action keys at the button's focus scope so a host shortcut
		// cannot fire during the hold. Menu items consume the panel's shortcuts
		// before MenuBase turns them into clicks.
		for _, key := range []ui.Key{ui.KeySpace, ui.KeyEnter} {
			if keyboardTarget.Shortcut(0, key) && active && !c.ShortcutRepeated() && !g.blocked && g.start.IsZero() {
				g.begin(c.Now(), duration, key)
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
	keyDown := g.key != ui.KeyUnknown && c.KeyDown(g.key)
	if g.blocked && !pointerDown && !keyDown {
		g.blocked = g.interrupted && (c.KeyDown(ui.KeySpace) || c.KeyDown(ui.KeyEnter))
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
				g.begin(ev.Time, duration, ui.KeyUnknown)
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
	return localGesture(b).start
}
