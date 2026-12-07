package spinner

import (
	"math"
	"time"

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

// Options configures one indeterminate loading circle. Color defaults to the
// theme's muted text; pass the surrounding text color to match a status row.
// HideTrack removes the faint full-circle track. ReduceMotion or the system
// preference slows the orbit instead of implying that the work has stopped.
// Label defaults to the library's localized Loading label. AccessHidden on the
// returned element omits redundant semantics beside an existing status label.
type Options struct {
	Size                    Size
	Color                   ui.Color
	Label                   string
	HideTrack, ReduceMotion bool
}

// Spinner renders a thin arc with a crisp head. Dark appearances add two trailing glow layers.
// It uses native paint scheduling, not timers, goroutines or view rebuilds.
// Offscreen elements do not paint; hidden or inactive windows stop the orbit.
// The returned progress role is indeterminate and never announces a percentage.
func Spinner(c *ui.Context, o Options) ui.Element {
	diameter := float32(o.Size)
	switch o.Size {
	case XSmall, Small, Medium, Large, XLarge:
	default:
		diameter = float32(Medium)
	}
	tok := theme.TokensOf(c)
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
	reduced := motion.Reduced(c, o.ReduceMotion)
	pace := motion.PaceOf(c, motion.CadenceAmbient)
	box := ui.Box(c).Size(diameter, diameter).Shrink(0).Role(ui.RoleProgress).Range(0, 1, -1).Label(label)
	watch := paintutil.BindDisabledWatch(c, box)
	lastDisabled := ui.Local(box, "spinner-disabled", func() bool { return false })
	return box.Draw(func(p *ui.Painter, r ui.Rect) {
		// MyGo allows an extra paint margin around element bounds.
		// The spinner has no ink outside its box that needs a frame.
		if !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		head := -math.Pi / 2
		disabled, _ := watch.Sample(c, lastDisabled)
		if !disabled && paintutil.PaintActive(c, r, p.Visible()) {
			now := p.Now()
			if reduced {
				const step = spinnerpaint.ArcReducedStep
				// Other animations can repaint this window before After.
				// Use the same phase until the next clock step.
				sample := now.Truncate(step)
				if fps := pace.EffectiveFPS(p.Accelerated()); fps > 0 && float64(fps) < 1/step.Seconds() {
					if delay := float64(time.Second) / float64(fps); delay < 1<<63 {
						p.After(time.Duration(delay))
					}
				} else {
					p.After(sample.Add(step).Sub(now))
				}
				now = sample
			} else {
				motion.RequestFrame(p, pace)
			}
			head = spinnerpaint.ArcHead(now, reduced)
		}
		spinnerpaint.PaintArc(p, r, ink, track, head)
	})
}
