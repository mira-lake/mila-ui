package spinner

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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
// active theme's muted text when nil or zero; pass a getter returning the
// surrounding text color to match a status row. HideTrack removes the faint
// full-circle track. Scoped reduced-motion settings (theme.WithReducedMotion,
// motion.Adopt, and system preferences) slow the orbit into discrete steps
// instead of implying that work has stopped. Label defaults to the library's
// localized Loading label when nil or empty. Chain AccessHidden(true) on the
// returned element beside an existing status label.
type Options struct {
	// Size selects the loading circle's diameter in DIPs; zero defaults to Medium.
	Size Size
	// Color returns the active arc color; nil or zero defaults to the theme's muted text color.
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

	if o.Label == nil {
		box.Label(func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "spinnerLoading", nil)
		})
	} else {
		box.Label(func() string {
			if v := o.Label(); v != "" {
				return v
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "spinnerLoading", nil)
		})
	}

	alive := true
	var (
		stepCancel  func()
		stepFPS     float32
		stepReduced bool
		canvas      ui.Element
	)
	cancelStep := func() {
		if stepCancel != nil {
			stepCancel()
			stepCancel = nil
		}
	}
	repaint := func() {
		stepCancel = nil
		if alive && canvas.Valid() {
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

	box.Children(func() {
		canvas = ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).AccessHidden(true)
	})
	paintutil.RepaintOnWindowState(canvas)
	// A clipped or hidden canvas may not receive Draw at all.
	inView := canvas.InView(ui.InViewOptions{})
	ui.Watch(func() bool {
		return inView.Get() && c.WindowActive().Get() && !c.WindowHidden().Get()
	}, func(visible, _ bool) {
		if !visible {
			cancelStep()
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
		if alive && !disabled && paintutil.PaintActive(c, r, p.Visible()) {
			scheduleStep(p, isReduced)
			// ArcHead holds the reduced phase even when a faster peer repaints.
			head = spinnerpaint.ArcHead(p.Now(), isReduced)
		} else {
			cancelStep()
		}
		spinnerpaint.PaintArc(p, r, ink, track, head)
	})

	return box
}
