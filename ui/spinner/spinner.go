package spinner

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Size selects the loading indicator's diameter in device-independent pixels.
// Zero and unsupported values use Medium.
type Size uint8

const (
	// XSmall is a 12-DIP loading indicator.
	XSmall Size = 12
	// Small is a 16-DIP loading indicator.
	Small Size = 16
	// Medium is the default 20-DIP loading indicator.
	Medium Size = 20
	// Large is a 24-DIP loading indicator.
	Large Size = 24
	// XLarge is a 32-DIP loading indicator.
	XLarge Size = 32
)

// Variant selects the indeterminate loading indicator's visual appearance.
// Zero and unsupported values use Arc.
type Variant uint8

const (
	// Arc renders the default thin arc with a crisp head and trailing glow.
	Arc Variant = iota
	// DotMatrix renders a fixed 3x3 grid of circular dots whose luminance
	// sweeps diagonally across the matrix.
	DotMatrix
)

// Options configures one indeterminate loading indicator. Color defaults to the
// theme's muted text; pass the surrounding text color to match a status row.
// Variant selects Arc (default) or DotMatrix. HideTrack removes the faint
// full-circle track on Arc. ReduceMotion or the system preference slows the Arc
// orbit and holds DotMatrix as a static matrix without scheduling frames.
// Label defaults to the library's localized Loading label. AccessHidden on the
// returned element omits redundant semantics beside an existing status label.
type Options struct {
	Size                    Size
	Variant                 Variant
	Color                   ui.Color
	Label                   string
	HideTrack, ReduceMotion bool
}

// Spinner renders an indeterminate loading indicator in a fixed square slot.
// It uses native paint scheduling, not timers, goroutines or view rebuilds.
// Offscreen elements do not paint; hidden or inactive windows stop scheduling.
// The returned progress role is indeterminate and never announces a percentage.
func Spinner(c *ui.Context, o Options) ui.Element {
	diameter := float32(o.Size)
	switch o.Size {
	case XSmall, Small, Medium, Large, XLarge:
	default:
		diameter = float32(Medium)
	}
	tok := theme.TokensFor(c.Theme())
	ink := o.Color
	if ink == (ui.Color{}) {
		ink = tok.Text.Muted
	}
	track := tok.Border.Hairline
	if o.HideTrack {
		track = ui.Transparent
	}
	label := o.Label
	if label == "" {
		label = i18n.Text(c, "spinnerLoading", nil)
	}
	variant := o.Variant
	if variant != DotMatrix {
		variant = Arc
	}
	paused := c.WindowHidden() || !c.WindowActive()
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	return ui.Box(c).Size(diameter, diameter).Shrink(0).Role(ui.RoleProgress).Range(0, 1, -1).Label(label).
		Draw(func(p *ui.Painter, r ui.Rect) {
			// MyGo allows an extra paint margin around element bounds.
			// The spinner has no ink outside its box that needs a frame.
			visible := p.Visible()
			if max(r.X, visible.X) >= min(r.X+r.W, visible.X+visible.W) ||
				max(r.Y, visible.Y) >= min(r.Y+r.H, visible.Y+visible.H) {
				return
			}
			if variant == DotMatrix {
				phase := 0.4
				if !paused && !reduced {
					const period = 1100 * time.Millisecond
					now := p.Now()
					phase = float64(now.UnixNano()%int64(period)) / float64(period)
					p.AnimationFrameRate(30)
				}
				paintDotMatrix(p, r, ink, phase)
				return
			}
			head := -math.Pi / 2
			if !paused {
				now := p.Now()
				period := 1200 * time.Millisecond
				if reduced {
					const step = 100 * time.Millisecond
					period = 6 * time.Second
					// Other animations can repaint this window before After.
					// Use the same phase until the next clock step.
					sample := now.Truncate(step)
					p.After(sample.Add(step).Sub(now))
					now = sample
				} else {
					p.AnimationFrameRate(60)
				}
				head += float64(now.UnixNano()%int64(period)) / float64(period) * 2 * math.Pi
			}
			paint(p, r, ink, track, head)
		})
}

func paintDotMatrix(p *ui.Painter, r ui.Rect, ink ui.Color, phase float64) {
	diameter := min(r.W, r.H)
	if diameter <= 0 {
		return
	}
	grid := diameter * .75
	dot := grid * .235
	gap := (grid - 3*dot) / 2
	pitch := dot + gap
	startX := r.X + (r.W-grid)/2
	startY := r.Y + (r.H-grid)/2
	radius := dot / 2
	for row := range 3 {
		for col := range 3 {
			// Five diagonal bands (row+col = 0..4) sweep smoothly from
			// top-left to bottom-right while every dot center stays fixed.
			local := phase - float64(row+col)/5.0
			local -= math.Floor(local)
			wave := 0.5 * (1 + math.Cos(2*math.Pi*local))
			// Smoothstep sharpens crest-to-trough contrast cleanly at 16 DIP.
			pulse := float32(wave * wave * (3 - 2*wave))
			alpha := float32(.22) + .78*pulse
			x := startX + float32(col)*pitch
			y := startY + float32(row)*pitch
			p.Fill(ui.Rect{X: x, Y: y, W: dot, H: dot}, ink.Alpha(alpha), radius)
		}
	}
}

func paint(p *ui.Painter, r ui.Rect, ink, track ui.Color, head float64) {
	diameter := min(r.W, r.H)
	stroke := max(1.1, diameter*.075)
	radius := float64((diameter - stroke*3.4) / 2)
	cx, cy := float64(r.X+r.W/2), float64(r.Y+r.H/2)
	if track.A != 0 {
		inset := stroke * 1.2
		circle := ui.Rect{X: float32(cx) - diameter/2 + inset, Y: float32(cy) - diameter/2 + inset, W: diameter - 2*inset, H: diameter - 2*inset}
		p.Stroke(circle, track, circle.W/2, stroke)
	}
	coreWidth, outerWidth := stroke, stroke*3.4
	if diameter == float32(XSmall) {
		// Give the smallest arc a clearer core without enlarging its halo.
		coreWidth, outerWidth = 1.3, 3.5
	}
	// Short straight segments retain native round caps and support a smoothly
	// fading tail without shader, bitmap or per-frame resource creation.
	const pieces = 32
	const sweep = 1.35 * math.Pi
	for _, layer := range [...]struct {
		width, alpha float32
		lag          float64
	}{
		{outerWidth, .045, .18},
		{stroke * 2, .15, .09},
		{coreWidth, 1, 0},
	} {
		for i := range pieces {
			t := float64(i+1) / pieces
			a := head - layer.lag - sweep*(1-float64(i)/pieces)
			b := head - layer.lag - sweep*(1-t)
			points := [2][2]float32{
				{float32(cx + radius*math.Cos(a)), float32(cy + radius*math.Sin(a))},
				{float32(cx + radius*math.Cos(b)), float32(cy + radius*math.Sin(b))},
			}
			p.StrokePolyline(points[:], layer.width, ink.Alpha(layer.alpha*float32(t*t)))
		}
	}
}
