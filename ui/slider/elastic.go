package slider

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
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

type elasticWakeState struct {
	core          slidercore.ElasticWake
	lastSource    *float64
	paintDisabled bool
}

func elasticQuietColor(tok *theme.Tokens) ui.Color {
	if tok.HighContrast {
		return tok.Border.Control
	}
	if tok.Traits.StrokeElevation {
		return tok.Border.Subtle.Mix(tok.Border.Control, .50)
	}
	return tok.Border.Control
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
	if !rotated && ctrlState.pressed && ctrlState.hasValue && !slidercore.SameFloat(*value, ctrlState.lastValue) {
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
	at := slidercore.VisualFraction(*value, lo, hi, rtl)
	followPointer := over || pressed
	lastPointer := ui.Local(e, "elastic-last-pointer", func() float32 { return at })
	if width > 0 && followPointer {
		*lastPointer = max(0, min(1, x/width))
	}
	pull := float32(0)
	if pressed && !reduced && width > 0 {
		pull = slidercore.ElasticRubberBandPull(x, width)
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

	segments := slidercore.ElasticResolveSegments(o.Slim, o.Segments)
	metrics := slidercore.ElasticPresetMetrics(o.Slim)

	userEdited := e.Changed() || pressed
	rebound := wakeState.lastSource != value
	wakeState.lastSource = value
	wakeState.core.Prepare(c.Now(), rebound, segments, rtl, userEdited, pressed, e.PressCanceled() || rotated, reduced, at)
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

		var barBuf [slidercore.ElasticMaxSegments]slidercore.ElasticBar
		frame, bars := slidercore.ComputeElasticFrame(slidercore.ElasticFrameInput{
			Now:      p.Now(),
			Rect:     toCoreRect(r),
			Segments: segments,
			Metrics:  metrics,
			At:       at,
			Pointer:  pointer,
			Bloom:    drawBloom,
			Hold:     drawHold,
			Pull:     drawPull,
			RTL:      rtl,
			Disabled: drawDisabled,
			Still:    drawStill,
		}, &wakeState.core, barBuf[:0])
		if !frame.Valid {
			return
		}
		if frame.Animating {
			motion.RequestFrame(p, pace)
		}

		for _, bar := range bars {
			unfilledInk := drawPal.quietInk.Mix(drawPal.neighborInk, .30*bar.RestCrest)
			if bar.UnfilledGlow > 0 && !drawDisabled {
				unfilledInk = unfilledInk.Mix(drawPal.waveHighlight, min(1, bar.UnfilledGlow)*.70)
			}
			filledInk := drawPal.filledBase.Mix(drawPal.active, min(1, bar.RestCrest*.65+bar.FilledGlow))
			ink := unfilledInk.Mix(filledInk, bar.LitFrac)
			if bar.Alpha < 1 {
				ink = ink.Alpha(bar.Alpha)
			}
			p.Fill(fromCoreRect(bar.Rect), ink, bar.Rounding)
		}
		p.Fill(fromCoreRect(frame.MarkerRect), drawPal.active, frame.MarkerRadius)
		if drawFocused {
			paintSliderFocus(p, fromCoreRect(frame.FocusRect), 0, focus)
		}
	})
	return e
}
