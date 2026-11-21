package slider

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ElasticSliderOptions configures a segmented horizontal slider. Color defaults
// to the theme's foreground. Step follows SliderOptions' scale contract.
type ElasticSliderOptions struct {
	Label string
	Step  float64
	Color ui.Color
	// Slim uses shorter, more closely spaced bars without shrinking the hit area.
	Slim         bool
	Disabled     bool
	ReduceMotion bool
	OnChange     func()
}

var elasticSliderSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 450 * time.Millisecond, Bounce: .18}}

// ElasticSlider sets a caller-owned value using native SliderBase input, focus
// and accessibility. Its bars swell under the pointer and resist beyond either
// endpoint; this decoration never extends the actual numeric range. Key the
// original instance before calling. The returned element is the native slider.
func ElasticSlider(c *ui.Context, value *float64, lo, hi float64, o ElasticSliderOptions) ui.Element {
	checkSliderBounds(lo, hi, SliderOptions{Step: o.Step})
	// Consume the caller's key without wrapping the control, which is
	// itself the element the caller sizes and places in the parent.
	scope := ui.Box(c).Absolute().Size(1, 1).PassThrough().AccessHidden(true)
	keySliderControl(c, scope, value, o.Disabled)
	e := ui.SliderBase(c, value, lo, hi).FillWidth().MinWidth(0).Height(48).
		Step(o.Step).Label(o.Label).Disabled(o.Disabled).OnChange(o.OnChange).FocusRing(false)
	scope.AttachTo(e, ui.AnchorCenter, ui.AnchorCenter).AttachEdgeMargin(0)
	disabled := e.IsDisabled()
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion || disabled
	focused := e.FocusVisible() && !disabled
	// A captured drag remains held beyond the hit box; Pressed alone stops
	// at its edge and would lose the rubber-band feedback.
	button, heldByPointer := e.PressedButton()
	pressed := heldByPointer && button == 0
	x, _, inside := e.PointerPosition()
	// PointerPosition checks geometry. Native hover also respects which
	// control has the pointer, including while another control is pressed.
	over := inside && e.Hovered()
	width := e.LayoutBounds().W
	at := float32((*value - lo) / (hi - lo))
	if c.Direction() == ui.RightToLeft {
		at = 1 - at
	}
	pointer := at
	if width > 0 && (over || pressed) {
		pointer = x / width
	}
	pull := float32(0)
	if pressed && !reduced && width > 0 {
		outside := float64(x) - float64(max(0, min(width, x)))
		// A finite window coordinate can become infinite in local space
		// under a scale transform. The limiting stretch is still 12 DIP.
		pull = float32(math.Copysign(12*(1-48/(48+math.Abs(outside))), outside))
	}
	animate := func(key string, target float32, direct bool) float32 {
		if reduced || direct {
			return e.Jump(key, target)
		}
		return e.AnimateTo(key, target, elasticSliderSpring)
	}
	amount := float32(0)
	if pressed || over {
		amount = 1
	}
	held := float32(0)
	if pressed {
		held = 1
	}
	bloom := animate("elastic-bloom", amount, false)
	hold := animate("elastic-hold", held, false)
	pull = animate("elastic-pull", pull, pressed)
	pointer = animate("elastic-pointer", max(0, min(1, pointer)), pressed || over)
	if reduced {
		bloom, hold, pull = 0, 0, 0
	}
	tok := theme.TokensFor(c.Theme())
	active, inactive := o.Color, tok.Border.Subtle
	if tok.HighContrast {
		inactive = tok.Border.Control
	}
	if active == (ui.Color{}) {
		active = tok.Text.Primary
	}
	if disabled {
		active = tok.Disabled.Icon
	}
	fraction := float32(math.Max(0, math.Min(1, (*value-lo)/(hi-lo))))
	rtl := c.Direction() == ui.RightToLeft
	segments := 28
	restingHeight, pressHeight, waveHeight, radius := float32(30), float32(4), float32(6), float32(2)
	if o.Slim {
		segments = 48
		restingHeight, pressHeight, waveHeight, radius = 14, 2, 4, 1
	}
	count := float32(segments)
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		// Paint only: no retained Element, timer, state write or view rebuild.
		pitch := r.W / count
		gap := min(3, pitch*.28)
		for i := range segments {
			position := (float32(i) + .5) / count
			logical := i
			if rtl {
				logical = segments - 1 - i
			}
			distance := float64((position - pointer) / .12)
			height := restingHeight + pressHeight*hold + waveHeight*bloom*float32(math.Exp(-distance*distance/2))
			// Pull stretches toward the active edge while the opposite edge stays
			// anchored; spring return leaves the hit box and values untouched.
			start := r.X + float32(i)*pitch
			barWidth := pitch - gap
			if pull < 0 {
				start += pull * (1 - float32(i)/count)
				barWidth -= pull / count
			} else {
				start += pull * float32(i) / count
				barWidth += pull / count
			}
			coverage := max(0, min(1, fraction*count-float32(logical)))
			bar := ui.Rect{X: start + gap/2, Y: r.Y + (r.H-height)/2, W: barWidth, H: height}
			rounding := min(radius, barWidth/2)
			switch coverage {
			case 0:
				p.Fill(bar, inactive, rounding)
			case 1:
				p.Fill(bar, active, rounding)
			default:
				fill, empty := bar, bar
				fill.W *= coverage
				empty.W -= fill.W
				if rtl {
					fill.X += empty.W
				} else {
					empty.X += fill.W
				}
				p.Clip(bar, rounding, func() {
					p.Fill(fill, active, 0)
					p.Fill(empty, inactive, 0)
				})
			}
		}
		if focused {
			r.X += min(0, pull)
			r.W += max(pull, -pull)
			paintSliderFocus(p, r, 0, tok.Focus)
		}
	})
	return e
}
