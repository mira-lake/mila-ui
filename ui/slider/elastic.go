package slider

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ElasticSliderOptions configures a segmented horizontal slider. Color defaults
// to the theme's foreground. Step follows Options' scale contract.
type ElasticSliderOptions struct {
	Label string
	Step  float64
	Color ui.Color
	// Slim uses finer, more closely spaced ticks without shrinking the hit area.
	Slim bool
	// Segments overrides the tick count when positive (clamped to 12..64).
	// Zero selects the default density for standard (48) or Slim (56) mode.
	// Narrow layouts reduce drawn density automatically to keep gaps distinct.
	Segments     int
	Disabled     bool
	ReduceMotion bool
	// OnChange reports each native value change, including pointer previews.
	OnChange func()
	// OnCommit reports a changed value once on primary pointer release, or
	// immediately after a keyboard or accessibility edit. When supplied,
	// canceling or retiring the control discards an unfinished pointer preview.
	OnCommit func()
	// OnCancel reports when an active pointer drag preview is aborted before
	// commit (via pointer cancel, disabling, hiding, bound-pointer replacement,
	// or unmount). It never fires on normal commit or when the value did not
	// change from drag start.
	OnCancel func()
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
		return tok.Border.Subtle.Mix(tok.Border.Control, .50)
	default:
		return tok.Border.Control
	}
}

type elasticPalette struct {
	quietInk      ui.Color
	neighborInk   ui.Color
	filledBase    ui.Color
	active        ui.Color
	waveHighlight ui.Color
}

func resolveElasticPalette(tok theme.Tokens, custom ui.Color, disabled bool) elasticPalette {
	quietInk := elasticQuietColor(&tok)
	neighborInk := quietInk.Mix(tok.Text.Primary, .30)
	customColor := custom != (ui.Color{})
	active := custom
	if !customColor {
		active = tok.Text.Primary
	}
	// Keep filled ticks unmistakably distinct from quiet unfilled ticks while
	// leaving luminous headroom for the value indicator and hover wave crest.
	filledBase := quietInk.Mix(active, .82)
	if customColor {
		filledBase = quietInk.Mix(active, .86)
	}
	// Unfilled ticks catch a neutral specular highlight under the pointer so
	// the wave stays lively without leaking custom accent hue past the marker.
	waveHighlight := tok.Text.Primary
	if disabled {
		active = tok.Disabled.Icon
		// Derive the disabled ramp monotonically from canvas toward Disabled.Icon
		// so empty neighbors never appear brighter than filled ticks on any theme.
		quietInk = tok.Surface.Canvas.Mix(active, .38)
		neighborInk = quietInk.Mix(active, .28)
		filledBase = quietInk.Mix(active, .72)
		waveHighlight = active
	}
	return elasticPalette{
		quietInk:      quietInk,
		neighborInk:   neighborInk,
		filledBase:    filledBase,
		active:        active,
		waveHighlight: waveHighlight,
	}
}

// ElasticSlider sets a caller-owned value using native SliderBase input, focus
// and accessibility. A tall value indicator divides bright filled ticks from
// quiet unfilled ticks while swept ticks gently lift and settle one by one,
// pointer hover adds a restrained specular wave, and dragging past either end
// stretches smoothly without extending the numeric range. Key the original
// instance before calling. The returned element is the native slider.
func ElasticSlider(c *ui.Context, value *float64, lo, hi float64, o ElasticSliderOptions) ui.Element {
	checkSliderBounds(lo, hi, Options{Step: o.Step})
	// Consume the caller's key without wrapping the control, which is
	// itself the element the caller sizes and places in the parent.
	scope := ui.Box(c).Absolute().Size(1, 1).PassThrough().AccessHidden(true)
	ctrlState, cut, rotated := keySliderControlState(c, scope, value, o.Disabled)
	if !rotated && ctrlState.pressed && ctrlState.hasValue && !sameSliderFloat(*value, ctrlState.lastValue) {
		// An external host assignment while primary pointer capture is held
		// supersedes the in-flight drag; rotate the key before native input
		// runs so the old capture cannot overwrite the host's new value.
		ctrlState.keyGen = nextSliderControlKeyGen()
		ctrlState.pressed = false
		rotated = true
	}
	c.Key(sliderControlKeyString(ctrlState.keyGen))
	e := ui.SliderBase(c, value, lo, hi).FillWidth().MinWidth(0).Height(48).
		Step(o.Step).Label(o.Label).Disabled(o.Disabled).FocusRing(false)
	scope.AttachTo(e, ui.AnchorCenter, ui.AnchorCenter).AttachEdgeMargin(0)
	wakeState := ui.Local(e, "elastic-wake", func() elasticWakeState { return elasticWakeState{} })
	watch := paintutil.BindDisabledWatch(c, e)
	disabled := e.IsDisabled() || cut || wakeState.paintDisabled
	windowActive := c.WindowActive()
	reduced := motion.Reduced(c, o.ReduceMotion) || c.Instant() || disabled || cut || c.WindowHidden() || !windowActive
	focused := e.FocusVisible() && !disabled && windowActive
	// A captured drag remains held beyond the hit box; Pressed alone stops
	// at its edge and would lose the rubber-band feedback.
	button, heldByPointer := e.PressedButton()
	captured := heldByPointer && button == 0 && !disabled
	ctrlState.hasValue, ctrlState.lastValue = true, *value
	ctrlState.pressed = captured
	// Pass real pointer capture (not windowActive) to the commit state machine
	// so losing active window appearance never commits an unfinished drag.
	bindElasticCommit(c, scope, e, value, captured, cut || rotated, o)
	pressed := captured && windowActive
	x, _, inside := e.PointerPosition()
	// PointerPosition checks geometry. Native hover also respects which
	// control has the pointer, including while another control is pressed.
	over := inside && e.Hovered() && !disabled && windowActive
	width := e.LayoutBounds().W
	rtl := c.Direction() == ui.RightToLeft
	at := sliderVisualFraction(*value, lo, hi, rtl)
	followPointer := over || pressed
	lastPointer := ui.Local(e, "elastic-last-pointer", func() float32 { return at })
	if width > 0 && followPointer {
		*lastPointer = max(0, min(1, x/width))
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
	// Keep the hover wave fading out in place at the last pointer position
	// rather than sweeping horizontally back to the active value.
	if bloom <= 0.001 && !followPointer {
		*lastPointer = at
	}
	pointer := *lastPointer

	tok := theme.TokensOf(c)
	pal, disabledPal := resolveElasticPalette(tok, o.Color, disabled), resolveElasticPalette(tok, o.Color, true)
	focus := tok.Focus

	segments := elasticResolveSegments(o.Slim, o.Segments)
	emptyH, filledH, cursorBoost := float32(16), float32(22), float32(4)
	hoverPeakH, wakeMaxBoost, maxBarH := float32(29), float32(9), float32(33)
	markerH, markerHoverBoost, pressBoost := float32(40), float32(2), float32(2)
	maxBarW, minBarW, widthRatio, minPitch := float32(4.2), float32(1.5), float32(.40), float32(3.6)
	markerExtraW := float32(.6)
	cursorSigma2, hoverSigma2 := 3.6, 11.5
	if o.Slim {
		emptyH, filledH, cursorBoost = 13, 18, 3.5
		hoverPeakH, wakeMaxBoost, maxBarH = 25, 7.5, 28
		markerH, markerHoverBoost, pressBoost = 36, 2, 2
		maxBarW, minBarW, widthRatio, minPitch = 3.0, 1.1, .38, 3.0
		markerExtraW = .5
		cursorSigma2, hoverSigma2 = 4.2, 16.5
	}

	userEdited := e.Changed() || pressed
	wakeState.prepare(c.Now(), value, segments, rtl, userEdited, pressed, e.PressCanceled() || rotated, reduced, at)
	var pace motion.FramePace
	if !reduced {
		pace = motion.PaceOf(c, motion.CadenceInteractive)
	}

	e.Draw(func(p *ui.Painter, r ui.Rect) {
		paintDisabled, _ := watch.Sample(c, &wakeState.paintDisabled)
		if r.W <= 0 || r.H <= 0 || c.WindowHidden() || !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		drawDisabled := disabled || paintDisabled
		drawPal := pal
		drawBloom, drawHold, drawPull, drawFocused := bloom, hold, pull, focused
		if paintDisabled && !disabled {
			drawPal = disabledPal
			drawBloom, drawHold, drawPull, drawFocused = 0, 0, 0, false
		}
		drawStill := reduced || drawDisabled || !paintutil.PaintActive(c, r, p.Visible())

		drawSegments := elasticDrawSegments(segments, r.W, minPitch)
		count := float32(drawSegments)
		restPitch := r.W / count
		barW := min(maxBarW, max(minBarW, restPitch*widthRatio))
		if maxAllowed := restPitch - 1; maxAllowed < barW {
			barW = max(0, maxAllowed)
		}
		rounding := barW / 2
		// Pull stretches toward the active edge while anchoring the opposite
		// edge; the value indicator shares the exact same stretched coordinate.
		trackX := r.X + min(0, drawPull)
		trackW := r.W + max(drawPull, -drawPull)
		pitch := trackW / count
		markerW := min(r.W, barW+markerExtraW)
		markerX := trackX + max(markerW/2, min(trackW-markerW/2, at*trackW))
		midY := r.Y + float32(math.Floor(float64(r.H/2)))
		densityScale := float64(drawSegments) / float64(segments)
		scaledCursorSigma2 := max(1.0, cursorSigma2*densityScale*densityScale)
		scaledHoverSigma2 := max(1.5, hoverSigma2*densityScale*densityScale)
		cursorIdx := at*count - .5
		pointerIdx := pointer*count - .5
		snapCenter := drawPull == 0 && pitch >= barW+1.5
		// Keep every grid tick at its uniform stroke width barW and smoothly
		// dissolve ticks only inside the marker's clearance zone so dragging
		// across ticks never produces thin hairline slivers.
		touchDist := (markerW + barW) / 2
		fullGap := min(float32(.4), max(float32(.15), (pitch-markerW-barW)*.45))
		hideGap := float32(-.5)

		wakeState.advancePaint(p, drawSegments, trackX, trackW, pitch, markerW, markerX, rtl, drawStill, pace)

		if barW > 0 {
			for i := range drawSegments {
				rawCX := trackX + (float32(i)+.5)*pitch
				// Evaluate clearance from the unsnapped grid center so ticks on
				// opposite sides of the value indicator dissolve symmetrically.
				edgeGap := max(rawCX-markerX, markerX-rawCX) - touchDist
				if edgeGap <= hideGap {
					continue
				}
				cx := rawCX
				if snapCenter && edgeGap >= fullGap {
					cx = float32(math.Round(float64(rawCX)))
				}
				vis := float32(1)
				if edgeGap < fullGap {
					t := (edgeGap - hideGap) / (fullGap - hideGap)
					vis = t * t * (3 - 2*t)
				}
				cDist := float64(float32(i) - cursorIdx)
				restCrest := float32(math.Exp(-cDist * cDist / scaledCursorSigma2))
				hDist := float64(float32(i) - pointerIdx)
				hoverWave := drawBloom * float32(math.Exp(-hDist*hDist/scaledHoverSigma2))
				glow := float32(0)
				if hoverWave > 0 && !drawDisabled {
					glow = float32(math.Pow(float64(max(0, min(1, hoverWave))), 1.3))
				}

				litFrac := wakeState.lit[i]
				wakeAmt := wakeState.wake[i]
				if drawDisabled {
					wakeAmt = 0
				}

				unfilledInk := drawPal.quietInk.Mix(drawPal.neighborInk, .30*restCrest)
				unfilledGlow := max(glow, wakeAmt*.32)
				if unfilledGlow > 0 && !drawDisabled {
					unfilledInk = unfilledInk.Mix(drawPal.waveHighlight, min(1, unfilledGlow)*.70)
				}
				filledGlow := max(glow, wakeAmt*.55)
				filledInk := drawPal.filledBase.Mix(drawPal.active, min(1, restCrest*.65+filledGlow))
				ink := unfilledInk.Mix(filledInk, litFrac)
				if vis < 1 {
					ink = ink.Alpha(vis)
				}

				baseH := emptyH + (filledH-emptyH)*litFrac
				restH := baseH + cursorBoost*restCrest
				hoverLift := max(float32(0), hoverPeakH-restH) * hoverWave
				wakeLift := wakeMaxBoost * wakeAmt
				lift := max(hoverLift, wakeLift) + .35*min(hoverLift, wakeLift) + pressBoost*drawHold
				targetH := min(maxBarH, restH+lift)
				bar := ui.Rect{
					X: cx - barW/2,
					Y: midY - targetH/2,
					W: barW,
					H: targetH,
				}
				p.Fill(bar, ink, rounding)
			}
		}
		mDist := float64(cursorIdx - pointerIdx)
		markerWave := drawBloom * float32(math.Exp(-mDist*mDist/scaledHoverSigma2))
		valueH := markerH + markerHoverBoost*markerWave + pressBoost*drawHold
		p.Fill(ui.Rect{X: markerX - markerW/2, Y: midY - valueH/2, W: markerW, H: valueH}, drawPal.active, markerW/2)
		if drawFocused {
			r.X, r.W = trackX, trackW
			paintSliderFocus(p, r, 0, focus)
		}
	})
	return e
}
