package slider

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ElasticSliderOptions configures a segmented horizontal slider. Color defaults
// to the theme's foreground. Step follows Options' scale contract.
type ElasticSliderOptions struct {
	Label string
	Step  float64
	Color ui.Color
	// Slim uses finer, more closely spaced ticks without shrinking the hit area.
	Slim         bool
	Disabled     bool
	ReduceMotion bool
	OnChange     func()
}

var (
	elasticWaveFollow = ui.Animation{Spring: ui.SpringOptions{Duration: 190 * time.Millisecond, Bounce: .06, Precision: .005}}
	elasticWaveRest   = ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0, Precision: .005}}
	elasticPullSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 420 * time.Millisecond, Bounce: .18, Precision: .05}}
)

func elasticQuietColor(tok *theme.Tokens) ui.Color {
	if tok.HighContrast {
		return tok.Border.Control
	}
	switch tok.Mode {
	case theme.AppearanceBlack:
		return tok.Border.Hairline.Mix(tok.Border.Subtle, .55)
	default:
		return tok.Border.Base.Mix(tok.Border.Control, .42)
	}
}

// ElasticSlider sets a caller-owned value using native SliderBase input, focus
// and accessibility. Its fine ticks taper around the active value at rest,
// swell and brighten under the pointer along a sculpted wave, and resist beyond
// either endpoint; this decoration never extends the actual numeric range. Key
// the original instance before calling. The returned element is the native slider.
func ElasticSlider(c *ui.Context, value *float64, lo, hi float64, o ElasticSliderOptions) ui.Element {
	checkSliderBounds(lo, hi, Options{Step: o.Step})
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
	fraction := float32(math.Max(0, math.Min(1, (*value-lo)/(hi-lo))))
	rtl := c.Direction() == ui.RightToLeft
	at := fraction
	if rtl {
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
	waveAnim := elasticWaveRest
	if over || pressed {
		waveAnim = elasticWaveFollow
	}
	animate := func(key string, target float32, direct bool, anim ui.Animation) float32 {
		if reduced || direct {
			return e.Jump(key, target)
		}
		return e.AnimateTo(key, target, anim)
	}
	amount := float32(0)
	if pressed || over {
		amount = 1
	}
	held := float32(0)
	if pressed {
		held = 1
	}
	bloom := animate("elastic-bloom", amount, false, waveAnim)
	hold := animate("elastic-hold", held, false, waveAnim)
	pull = animate("elastic-pull", pull, pressed, elasticPullSpring)
	pointer = animate("elastic-pointer", max(0, min(1, pointer)), pressed || over, elasticWaveRest)
	if reduced {
		bloom, hold, pull = 0, 0, 0
	}

	tok := theme.TokensFor(c.Theme())
	quietInk := elasticQuietColor(&tok)
	neighborInk := quietInk.Mix(tok.Text.Muted, .45)
	customColor := o.Color != (ui.Color{})
	active := o.Color
	if !customColor {
		active = tok.Text.Primary
	}
	filledBase := quietInk.Mix(active, .68)
	if customColor {
		filledBase = quietInk.Mix(active, .78)
	}
	if disabled {
		active = tok.Disabled.Icon
		filledBase = quietInk.Mix(active, .58)
	}

	segments := 28
	emptyH, filledH, cursorBoost := float32(10), float32(16), float32(12)
	peakH, pressBoost := float32(34), float32(3)
	maxBarW, minBarW, widthRatio := float32(3.5), float32(1.5), float32(.36)
	cursorSigma2, hoverSigma2 := 2.4, 5.5
	if o.Slim {
		segments = 48
		emptyH, filledH, cursorBoost = 6, 10, 10
		peakH, pressBoost = 26, 2
		maxBarW, minBarW, widthRatio = 2, 1, .30
		cursorSigma2, hoverSigma2 = 3.2, 12.0
	}
	count := float32(segments)
	cursorIdx := at * float32(segments-1)
	pointerIdx := pointer * float32(segments-1)

	e.Draw(func(p *ui.Painter, r ui.Rect) {
		// Paint only: no retained Element, timer, state write or view rebuild.
		pitch := r.W / count
		barW := min(maxBarW, max(minBarW, pitch*widthRatio))
		rounding := barW / 2
		midY := r.Y + float32(math.Floor(float64(r.H/2)))
		for i := range segments {
			logical := i
			if rtl {
				logical = segments - 1 - i
			}
			coverage := max(0, min(1, fraction*count-float32(logical)))
			cDist := float64(float32(i) - cursorIdx)
			restCrest := float32(math.Exp(-cDist * cDist / cursorSigma2))
			hDist := float64(float32(i) - pointerIdx)
			hoverWave := bloom * float32(math.Exp(-hDist*hDist/hoverSigma2))

			baseH := emptyH + (filledH-emptyH)*coverage
			restH := baseH + cursorBoost*restCrest
			targetH := restH + (peakH-restH)*hoverWave + pressBoost*hold

			var ink ui.Color
			if coverage > 0 {
				ink = quietInk.Mix(filledBase, coverage)
				ink = ink.Mix(active, min(1, restCrest*.95))
			} else if fraction > 0 {
				ink = quietInk.Mix(neighborInk, restCrest)
			} else {
				ink = quietInk.Mix(neighborInk, restCrest*.8)
			}
			if hoverWave > 0 && !disabled {
				glow := float32(math.Pow(float64(hoverWave), 1.3))
				if coverage > 0 {
					ink = ink.Mix(active, glow)
				} else {
					ink = ink.Mix(active, glow*.75)
				}
			}

			// Pull stretches toward the active edge while the opposite edge stays
			// anchored; spring return leaves the hit box and values untouched.
			cellStart := r.X + float32(i)*pitch
			if pull < 0 {
				cellStart += pull * (1 - float32(i)/count)
			} else {
				cellStart += pull * float32(i) / count
			}
			cellW := pitch
			if pull < 0 {
				cellW -= pull / count
			} else {
				cellW += pull / count
			}
			cx := cellStart + cellW/2
			if pull == 0 {
				cx = float32(math.Round(float64(cx)))
			}
			bar := ui.Rect{
				X: cx - barW/2,
				Y: midY - targetH/2,
				W: barW,
				H: targetH,
			}
			p.Fill(bar, ink, rounding)
		}
		if focused {
			r.X += min(0, pull)
			r.W += max(pull, -pull)
			paintSliderFocus(p, r, 0, tok.Focus)
		}
	})
	return e
}
