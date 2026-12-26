package spinner

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/spinnerpaint"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Size selects the loading circle's diameter in device-independent pixels.
// Zero and unsupported values use Medium.
type Size uint8

const (
	// XSmall is a 12-DIP loading circle.
	XSmall Size = 12
	// Small is a 16-DIP loading circle.
	Small Size = 16
	// Medium is the default 20-DIP loading circle.
	Medium Size = 20
	// Large is a 24-DIP loading circle.
	Large Size = 24
	// XLarge is a 32-DIP loading circle.
	XLarge Size = 32
)

// Options configures one indeterminate loading circle. Color defaults to the
// active theme's muted text when nil or unset; pass a getter returning the
// surrounding text color to match a status row. HideTrack removes the faint
// full-circle track. Scoped reduced-motion settings (theme.WithReducedMotion,
// motion.Adopt, and system preferences) slow the orbit into discrete steps
// instead of implying that work has stopped. Label defaults to the library's
// localized Loading label when nil or empty. Chain AccessHidden(true) on the
// returned element beside an existing status label.
type Options struct {
	// Size selects the loading circle's diameter in DIPs; zero defaults to Medium.
	Size Size
	// Color returns the active arc color; nil or !Color.IsSet() uses muted text.
	// Use style.RGB or style.RGBA to set a color, or style.Transparent to pause the arc.
	Color func() s.Color
	// Label supplies the accessible name for the indeterminate progress role; empty defaults to localized "Loading".
	Label prop.Text
	// HideTrack omits the faint background circle behind the orbiting arc when true.
	HideTrack bool
}

func resolveSize(sz Size) float32 {
	switch sz {
	case XSmall, Small, Medium, Large, XLarge:
		return float32(sz)
	default:
		return float32(Medium)
	}
}

// Spinner renders a thin arc with a crisp head. Dark appearances add two
// trailing glow layers. It uses pure paint-time scheduling without goroutines,
// layout passes, or view rebuilds. Offscreen, hidden, disabled, or inactive
// indicators stop scheduling frames automatically. The returned progress role
// is indeterminate and never announces a percentage. The spinner paints on an
// internal child so callers may chain Draw or DrawOver on the returned element
// without replacing the spinner graphic.
func Spinner(o Options) ui.Element {
	c := ui.Current()
	diameter := resolveSize(o.Size)
	tokens := theme.TokensOf()
	reduced := motion.Reduced()
	pace := motion.PaceOf(motion.CadenceAmbient)

	box := ui.Box().Style(
		s.Width(diameter),
		s.Height(diameter),
		s.NoShrink(true),
	).Role(ui.RoleProgress).Range(0, 1, -1)

	box.Label(func() string {
		if v := prop.ReadText(o.Label); v != "" {
			return v
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "spinnerLoading", nil)
	})

	var canvas ui.Element
	box.Children(func() {
		canvas = ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).AccessHidden(true)
	})
	gate := overlay.TrackAvailability(canvas, nil, nil)
	alive := true
	var (
		stepCancel  func()
		stepFPS     float32
		stepReduced bool
	)
	cancelStep := func() {
		if stepCancel != nil {
			stepCancel()
			stepCancel = nil
		}
	}
	const positions = 8
	var stepIndex int
	repaint := func() {
		stepCancel = nil
		if a := gate.Peek(); alive && a.InView && !a.Hidden && !a.Inactive && !a.Disabled {
			stepIndex = (stepIndex + 1) % positions
			canvas.Repaint()
		}
	}
	scheduleStep := func(p *ui.Painter, isReduced bool) {
		fps := pace.Peek().EffectiveFPS(p.Accelerated())
		if stepCancel != nil && stepFPS == fps && stepReduced == isReduced {
			return
		}
		cancelStep()
		stepFPS, stepReduced = fps, isReduced
		const step = spinnerpaint.ArcReducedStep
		if isReduced && (fps <= 0 || float64(fps) >= 1/step.Seconds()) {
			now := p.Now()
			stepCancel = c.After(now.Truncate(step).Add(step).Sub(now), repaint)
			return
		}
		if fps <= 0 {
			p.AnimationFrame()
			return
		}
		stepCancel = c.After(motion.BoundedFrameDelay(fps, 0), repaint)
	}

	ui.OnCleanup(func() {
		alive = false
		cancelStep()
	})

	// A clipped or hidden canvas may not receive Draw at all.
	ui.Watch(func() bool {
		a := gate.Get()
		return a.InView && !a.Inactive && !a.Hidden
	}, func(visible, prev bool) {
		if !visible {
			cancelStep()
		}
		if visible != prev {
			canvas.Repaint()
		}
	})

	var curColor s.Color
	initialized := false
	ui.Effect(func() {
		_ = tokens.Get()
		_ = c.Theme()
		_ = reduced.Get()
		_ = pace.Get()
		if o.Color != nil {
			curColor = o.Color()
		} else {
			curColor = s.Color{}
		}
		if initialized && canvas.Valid() {
			canvas.Repaint()
		}
		initialized = true
	})

	canvas.Draw(func(p *ui.Painter, r ui.Rect) {
		disabled := p.Disabled()
		// MyGo allows an extra paint margin around element bounds.
		// The spinner has no ink outside its box that needs a frame.
		if !paintutil.VisibleOverlap(r, p.Visible()) {
			cancelStep()
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		ink := curColor
		if !ink.IsSet() {
			ink = tok.Text.Muted
		} else if t := p.Theme(); t != nil {
			ink = t.Resolve(ink)
		}
		track := tok.Border.Hairline
		if o.HideTrack {
			track = s.Transparent
		}
		head := -math.Pi / 2
		isReduced := reduced.Peek() || p.ReduceMotion()
		if a := gate.Peek(); alive && ink.A != 0 && !disabled && !a.Hidden && !a.Inactive {
			scheduleStep(p, isReduced)
			// ArcHead holds the reduced phase even when a faster peer repaints.
			period := spinnerpaint.ArcPeriod
			if isReduced {
				period = spinnerpaint.ArcReducedPeriod
			}
			// At very low rates a timer can span an entire revolution.
			// Advance only on our own ticks, even if a sibling repaints.
			if stepFPS > 0 && float64(stepFPS)*period.Seconds() < positions {
				head += 2 * math.Pi * float64(stepIndex) / positions
			} else {
				head = spinnerpaint.ArcHead(p.Now(), isReduced)
			}
		} else {
			cancelStep()
		}
		spinnerpaint.PaintArc(p, r, ink, track, head)
	})

	return box
}
