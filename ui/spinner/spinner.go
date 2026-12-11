package spinner

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/spinnerpaint"
	"github.com/mira-lake/mila-ui/ui/motion"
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

// Options configures one indeterminate loading circle. Color (or ColorFunc)
// defaults to the active theme's muted text; pass the surrounding text color
// to match a status row. HideTrack (or HideTrackFunc) removes the faint
// full-circle track. ReduceMotion (or ReduceMotionFunc) and the window/system
// preference slow the orbit into discrete steps instead of implying that work
// has stopped. Label (or LabelFunc) defaults to the library's localized Loading
// label. Chain AccessHidden(true) on the returned element beside an existing
// status label.
type Options struct {
	Size             Size
	Color            s.Color
	ColorFunc        func() s.Color
	Label            string
	LabelFunc        func() string
	HideTrack        bool
	HideTrackFunc    func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
}

func resolveSize(sz Size) float32 {
	switch sz {
	case XSmall, Small, Medium, Large, XLarge:
		return float32(sz)
	default:
		return float32(Medium)
	}
}

func combineReduce(local bool, fn func() bool) ui.Reader[bool] {
	if local {
		return motion.Reduced(true)
	}
	if fn != nil {
		return motion.Reduced(fn)
	}
	return motion.Reduced(false)
}

func resolvePaintTokens(tok *theme.Tokens, native *ui.Theme) *theme.Tokens {
	if native != nil && (tok == nil || tok.Native == nil || *native != *tok.Native) {
		return theme.TokensPtrFor(native)
	}
	return tok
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
	reduced := combineReduce(o.ReduceMotion, o.ReduceMotionFunc)
	pace := motion.PaceOf(motion.CadenceAmbient)

	box := ui.Box().Style(
		s.Width(diameter),
		s.Height(diameter),
		s.NoShrink(true),
	).Role(ui.RoleProgress).Range(0, 1, -1)

	switch {
	case o.LabelFunc != nil:
		labelFn := o.LabelFunc
		box.Label(func() string {
			if v := labelFn(); v != "" {
				return v
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "spinnerLoading", nil)
		})
	case o.Label != "":
		box.Label(o.Label)
	default:
		box.Label(func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "spinnerLoading", nil)
		})
	}

	alive := true
	var (
		stepCancel func()
		stepAt     time.Time
		canvas     ui.Element
	)
	cancelStep := func() {
		if stepCancel != nil {
			stepCancel()
			stepCancel = nil
			stepAt = time.Time{}
		}
	}
	scheduleStep := func(now time.Time, delay time.Duration) {
		if delay <= 0 {
			delay = spinnerpaint.ArcReducedStep
		}
		at := now.Add(delay)
		if stepCancel != nil && !at.Before(stepAt) {
			return
		}
		cancelStep()
		stepAt = at
		stepCancel = c.After(delay, func() {
			stepCancel = nil
			stepAt = time.Time{}
			if alive && canvas.Valid() {
				canvas.Repaint()
			}
		})
	}

	ui.OnCleanup(func() {
		alive = false
		cancelStep()
	})

	box.Children(func() {
		canvas = ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).AccessHidden(true)
	})
	paintutil.RepaintOnWindowState(canvas)

	curColor := o.Color
	curHideTrack := o.HideTrack
	initialized := false
	ui.Effect(func() {
		_ = tokens.Get()
		_ = c.Theme()
		_ = reduced.Get()
		_ = pace.Get()
		if o.ColorFunc != nil {
			curColor = o.ColorFunc()
		}
		if o.HideTrackFunc != nil {
			curHideTrack = o.HideTrackFunc()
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
		tok := resolvePaintTokens(tokens.Peek(), p.Theme())
		ink := curColor
		if !ink.IsSet() {
			ink = tok.Text.Muted
		} else if t := p.Theme(); t != nil {
			ink = t.Resolve(ink)
		}
		track := tok.Border.Hairline
		if curHideTrack {
			track = s.Transparent
		}
		head := -math.Pi / 2
		isReduced := reduced.Peek() || p.ReduceMotion()
		if !disabled && paintutil.PaintActive(c, r, p.Visible()) {
			now := p.Now()
			curPace := pace.Peek()
			if isReduced {
				const step = spinnerpaint.ArcReducedStep
				// Other animations can repaint this window before the next step.
				// Keep the same phase until the next discrete step boundary.
				sample := now.Truncate(step)
				delay := sample.Add(step).Sub(now)
				if fps := curPace.EffectiveFPS(p.Accelerated()); fps > 0 && float64(fps) < 1/step.Seconds() {
					if paced := float64(time.Second) / float64(fps); paced < 1<<63 {
						delay = time.Duration(paced)
					}
				}
				scheduleStep(now, delay)
				now = sample
			} else {
				cancelStep()
				motion.RequestFrame(p, curPace)
			}
			head = spinnerpaint.ArcHead(now, isReduced)
		} else {
			cancelStep()
		}
		spinnerpaint.PaintArc(p, r, ink, track, head)
	})

	return box
}
