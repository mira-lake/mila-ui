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
	// OnChange reports each native value change, including pointer previews.
	OnChange func()
	// OnCommit reports a changed value once on primary pointer release, or
	// immediately after a keyboard or accessibility edit. When supplied,
	// canceling or retiring the control discards an unfinished pointer preview.
	OnCommit func()
}

var (
	elasticWaveFollow = ui.Animation{Spring: ui.SpringOptions{Duration: 220 * time.Millisecond, Bounce: .06, Precision: .005}}
	elasticWaveRest   = ui.Animation{Spring: ui.SpringOptions{Duration: 320 * time.Millisecond, Bounce: 0, Precision: .005}}
	elasticWaveTravel = ui.Animation{Spring: ui.SpringOptions{Duration: 120 * time.Millisecond, Bounce: 0, Precision: .001}}
	elasticPullSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 420 * time.Millisecond, Bounce: .18, Precision: .05}}
)

func elasticQuietColor(tok *theme.Tokens) ui.Color {
	if tok.HighContrast {
		return tok.Border.Control
	}
	switch tok.Mode {
	case theme.AppearanceBlack:
		return tok.Border.Subtle.Mix(tok.Border.Control, .50)
	default:
		return tok.Border.Control
	}
}

// ElasticSlider sets a caller-owned value using native SliderBase input, focus
// and accessibility. A taller indicator marks the value between filled and
// unfilled ticks. The ticks swell under the pointer and stretch at the ends
// of the track while the value stays within its range. Key the original
// instance before calling. The returned element is the native slider.
func ElasticSlider(c *ui.Context, value *float64, lo, hi float64, o ElasticSliderOptions) ui.Element {
	checkSliderBounds(lo, hi, Options{Step: o.Step})
	// Consume the caller's key without wrapping the control, which is
	// itself the element the caller sizes and places in the parent.
	scope := ui.Box(c).Absolute().Size(1, 1).PassThrough().AccessHidden(true)
	cut := keySliderControl(c, scope, value, o.Disabled)
	e := ui.SliderBase(c, value, lo, hi).FillWidth().MinWidth(0).Height(48).
		Step(o.Step).Label(o.Label).Disabled(o.Disabled).FocusRing(false)
	scope.AttachTo(e, ui.AnchorCenter, ui.AnchorCenter).AttachEdgeMargin(0)
	disabled := e.IsDisabled()
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion || disabled
	focused := e.FocusVisible() && !disabled
	// A captured drag remains held beyond the hit box; Pressed alone stops
	// at its edge and would lose the rubber-band feedback.
	button, heldByPointer := e.PressedButton()
	pressed := heldByPointer && button == 0
	bindElasticCommit(c, scope, e, value, pressed, cut, o)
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
	lastPointer := ui.Local(e, "elastic-last-pointer", func() float32 { return at })
	followPointer := over || pressed
	waveTarget := *lastPointer
	if width > 0 && followPointer {
		waveTarget = max(0, min(1, x/width))
	}
	pull := float32(0)
	if pressed && !reduced && width > 0 {
		outside := float64(x) - float64(max(0, min(width, x)))
		// A finite window coordinate can become infinite in local space
		// under a scale transform. The limiting stretch is still 12 DIP.
		pull = float32(math.Copysign(12*(1-48/(48+math.Abs(outside))), outside))
	}
	waveAnim := elasticWaveRest
	if followPointer {
		waveAnim = elasticWaveFollow
	}
	animate := func(key string, target float32, direct bool, anim ui.Animation) float32 {
		if reduced || direct {
			return e.Jump(key, target)
		}
		return e.AnimateTo(key, target, anim)
	}
	amount := float32(0)
	if followPointer {
		amount = 1
	}
	held := float32(0)
	if pressed {
		held = 1
	}
	bloom := animate("elastic-bloom", amount, false, waveAnim)
	hold := animate("elastic-hold", held, false, waveAnim)
	pull = animate("elastic-pull", pull, pressed, elasticPullSpring)
	if reduced {
		bloom, hold, pull = 0, 0, 0
	}
	// Fade from the wave's last painted position when the pointer leaves.
	if bloom <= .001 && !followPointer {
		waveTarget = at
	}
	// A fully faded wave can start directly at the pointer. Only the wave
	// follows a spring. The value marker is drawn at the current value.
	pointer := max(0, min(1, animate("elastic-wave-position", waveTarget, !followPointer || bloom <= .001, elasticWaveTravel)))
	*lastPointer = pointer

	tok := theme.TokensFor(c.Theme())
	quietInk := elasticQuietColor(&tok)
	neighborInk := quietInk.Mix(tok.Text.Primary, .34)
	active := o.Color
	if active == (ui.Color{}) {
		active = tok.Text.Primary
	}
	filledBase := quietInk.Mix(active, .88)
	if disabled {
		active = tok.Disabled.Icon
		// Derive the disabled ramp monotonically from canvas toward Disabled.Icon
		// so empty neighbors never appear brighter than filled ticks on any theme.
		quietInk = tok.Surface.Canvas.Mix(active, .38)
		neighborInk = quietInk.Mix(active, .28)
		filledBase = quietInk.Mix(active, .72)
	}

	segments := 40
	emptyH, filledH, cursorBoost := float32(11), float32(17), float32(11)
	peakH, markerH, pressBoost := float32(34), float32(43), float32(3)
	maxBarW, minBarW, widthRatio, minPitch := float32(3.2), float32(1.5), float32(.38), float32(3.2)
	cursorSigma2, hoverSigma2 := 4.2, 10.5
	if o.Slim {
		segments = 56
		emptyH, filledH, cursorBoost = 9, 14, 8
		peakH, markerH, pressBoost = 26, 37, 2
		maxBarW, minBarW, widthRatio, minPitch = 2.2, 1, .36, 2.8
		cursorSigma2, hoverSigma2 = 5.2, 17.0
	}

	e.Draw(func(p *ui.Painter, r ui.Rect) {
		// Paint only: no retained Element, timer, state write or view rebuild.
		drawSegments := segments
		if r.W > 0 && r.W < float32(segments)*minPitch {
			drawSegments = max(6, int(r.W/minPitch))
		}
		count := float32(drawSegments)
		restPitch := r.W / count
		barW := min(maxBarW, max(minBarW, restPitch*widthRatio))
		if maxAllowed := restPitch - 1; maxAllowed > 0 && barW > maxAllowed {
			barW = max(1, maxAllowed)
		}
		// Share the stretch between the value indicator and the tick grid.
		trackX := r.X + min(0, pull)
		trackW := r.W + max(pull, -pull)
		pitch := trackW / count
		markerW := min(r.W, barW+.8)
		markerX := trackX + max(markerW/2, min(trackW-markerW/2, at*trackW))
		midY := r.Y + float32(math.Floor(float64(r.H/2)))
		densityScale := float64(drawSegments) / float64(segments)
		scaledCursorSigma2 := max(1.0, cursorSigma2*densityScale*densityScale)
		scaledHoverSigma2 := max(1.5, hoverSigma2*densityScale*densityScale)
		cursorIdx := at*count - .5
		pointerIdx := pointer * float32(drawSegments-1)
		snapCenter := pull == 0 && pitch >= barW+1.5

		for i := range drawSegments {
			cx := trackX + (float32(i)+.5)*pitch
			if snapCenter {
				cx = float32(math.Round(float64(cx)))
			}
			// Keep the grid fixed as the value moves between ticks. Narrow
			// the nearby ticks continuously to leave space around the marker.
			gap := max(cx-markerX, markerX-cx) - markerW/2 - 1
			tickW := min(barW, 2*gap)
			if tickW <= 0 {
				continue
			}
			cDist := float64(float32(i) - cursorIdx)
			restCrest := float32(math.Exp(-cDist * cDist / scaledCursorSigma2))
			hDist := float64(float32(i) - pointerIdx)
			hoverWave := bloom * float32(math.Exp(-hDist*hDist/scaledHoverSigma2))
			glow := float32(math.Pow(float64(max(0, min(1, hoverWave))), 1.3))

			baseH := emptyH
			ink := quietInk.Mix(neighborInk, min(1, .3*restCrest+glow))
			if (cx < markerX) != rtl {
				baseH = filledH
				ink = filledBase.Mix(active, restCrest*.75).Mix(active, glow)
			}
			restH := baseH + cursorBoost*restCrest
			targetH := restH + (peakH-restH)*hoverWave + pressBoost*hold
			bar := ui.Rect{
				X: cx - tickW/2,
				Y: midY - targetH/2,
				W: tickW,
				H: targetH,
			}
			p.Fill(bar, ink, tickW/2)
		}
		valueH := markerH + pressBoost*hold
		p.Fill(ui.Rect{X: markerX - markerW/2, Y: midY - valueH/2, W: markerW, H: valueH}, active, markerW/2)
		if focused {
			r.X, r.W = trackX, trackW
			paintSliderFocus(p, r, 0, tok.Focus)
		}
	})
	return e
}
