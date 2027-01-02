package themerecipe

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SlideConfirmGripPlan holds the animated gradient endpoints, resting glyph
// ink candidate, and minimum contrast floor for the slide-confirm thumb grip.
type SlideConfirmGripPlan struct {
	// Top is the upper gradient endpoint for the grip surface.
	Top s.Color
	// Bottom is the lower gradient endpoint for the grip surface.
	Bottom s.Color
	// OffInk is the resting glyph ink candidate (or disabled mark ink).
	OffInk s.Color
	// ContrastFloor is the minimum contrast ratio enforced by FitAnimatedInk.
	ContrastFloor float64
}

// SlideConfirmGrip derives the slide-confirm thumb gradient endpoints, resting
// glyph ink candidate, and contrast floor for tone.
func SlideConfirmGrip(tok *theme.Tokens, tone theme.Tone, disabled bool, position, heat float32) SlideConfirmGripPlan {
	if disabled {
		return SlideConfirmGripPlan{Top: tone.Fill, Bottom: tone.Fill, OffInk: tone.Mark}
	}
	position = clamp01Finite32(position)
	heat = clamp01Finite32(heat)
	lift := min(float32(1), position*6)
	top := tone.FillHover.Mix(tone.OnFill, .14+.09*heat).Mix(tone.OnFill, lift)
	bottom := tone.FillPressed.Mix(tone.OnFill, lift*.87)
	floor := theme.ContrastNonText
	if tok != nil && tok.HighContrast {
		floor = theme.ContrastNormalText
		top = tone.Fill.Mix(tone.OnFill, lift)
	}
	return SlideConfirmGripPlan{
		Top:           top,
		Bottom:        bottom,
		OffInk:        tone.OnFill.Mix(tone.Fill, .12),
		ContrastFloor: floor,
	}
}

// PrecisionTrackPlan holds resolved colors for the precision slider track,
// ticks, thumb, and value bubble.
type PrecisionTrackPlan struct {
	// TrackBg is the unfilled track surface color.
	TrackBg s.Color
	// TrackBorder is the optional track perimeter border color.
	TrackBorder s.Color
	// Fill is the active track fill color.
	Fill s.Color
	// ThumbCore is the inner thumb fill color.
	ThumbCore s.Color
	// ThumbRing is the outer thumb stroke color.
	ThumbRing s.Color
	// TickEmpty is the color for unfilled tick marks.
	TickEmpty s.Color
	// TickFilled is the color for filled tick marks.
	TickFilled s.Color
	// BubbleBg is the value bubble background color.
	BubbleBg s.Color
	// BubbleFg is the value bubble text color.
	BubbleFg s.Color
	// Focus holds resolved focus ring and halo colors with theme metrics.
	Focus theme.FocusTokens
}

// PrecisionTrack resolves colors for precision single and range sliders against native.
func PrecisionTrack(tok *theme.Tokens, native *ui.Theme, disabled bool) PrecisionTrackPlan {
	if tok == nil {
		return PrecisionTrackPlan{}
	}
	var resolve toggleResolver
	if native != nil {
		resolve = native.Resolve
	} else if tok.Native != nil {
		resolve = tok.Native.Resolve
	}
	canvas := resolve.ink(tok.Surface.Canvas)
	overlayBg := resolve.ink(tok.Surface.Overlay)
	primary := resolve.ink(tok.Text.Primary)
	secondary := resolve.ink(tok.Text.Secondary)
	muted := resolve.ink(tok.Text.Muted)
	borderCtrl := resolve.ink(tok.Border.Control)
	progTrack := resolve.ink(tok.Progress.Track)
	disIcon := resolve.ink(tok.Disabled.Icon)
	disBorder := resolve.ink(tok.Disabled.Border)

	focus := tok.Focus
	focus.Ring = resolve.ink(focus.Ring)
	focus.Halo = resolve.ink(focus.Halo)

	plan := PrecisionTrackPlan{
		BubbleBg: primary,
		Focus:    focus,
	}
	if tok.Mode == theme.AppearanceLight {
		plan.BubbleFg = overlayBg
		plan.ThumbCore = overlayBg
	} else {
		plan.BubbleFg = canvas
		plan.ThumbCore = canvas
	}

	if disabled {
		plan.Fill = disIcon
		plan.ThumbRing = disIcon
		plan.ThumbCore = canvas
		plan.TrackBg = canvas.Mix(disIcon, .28)
		if tok.Selection.Outline.A != 0 {
			plan.TrackBorder = disBorder
		}
		plan.TickEmpty = disBorder
		plan.TickFilled = disIcon
		return plan
	}

	plan.Fill = primary
	plan.ThumbRing = primary
	plan.TrackBg = progTrack
	if tok.Selection.Outline.A != 0 {
		plan.TrackBorder = borderCtrl
	}

	if tok.HighContrast {
		plan.TickEmpty = secondary
		plan.TickFilled = primary
	} else {
		plan.TickEmpty = borderCtrl
		plan.TickFilled = muted
	}
	return plan
}

// PrecisionThumbPlan holds the computed concentric ring and optional focus
// halo geometry for a precision slider thumb. Rect arrays store [x, y, w, h].
type PrecisionThumbPlan struct {
	// OuterR is the outer thumb radius in DIPs.
	OuterR float32
	// InnerR is the inner thumb core radius in DIPs.
	InnerR float32
	// RingW is the thumb ring stroke width in DIPs.
	RingW float32
	// Outer is the outer thumb bounding box [x, y, w, h].
	Outer [4]float32
	// Inner is the inner thumb bounding box [x, y, w, h].
	Inner [4]float32
	// DrawHalo reports whether to paint the outer focus halo.
	DrawHalo bool
	// Halo is the outer focus halo bounding box [x, y, w, h].
	Halo [4]float32
	// HaloRadius is the outer focus halo corner radius.
	HaloRadius float32
}

// PrecisionThumbGeometry computes the concentric ring and optional focus halo
// geometry for a precision slider thumb using tok's focus and contrast metrics.
func PrecisionThumbGeometry(tok *theme.Tokens, native *ui.Theme, cx, cy, hover, active float32, focused bool) PrecisionThumbPlan {
	var geom slidercore.PrecisionThumbGeometry
	if tok == nil {
		geom = slidercore.ComputePrecisionThumb(cx, cy, hover, active, theme.BorderWidthStrong, 0, 0, false, focused, false)
	} else {
		var resolve toggleResolver
		if native != nil {
			resolve = native.Resolve
		} else if tok.Native != nil {
			resolve = tok.Native.Resolve
		}
		halo := resolve.ink(tok.Focus.Halo)
		geom = slidercore.ComputePrecisionThumb(
			cx, cy, hover, active,
			theme.BorderWidthStrong, tok.Focus.Offset, tok.Focus.Width,
			tok.HighContrast, focused, halo.A != 0,
		)
	}
	return PrecisionThumbPlan{
		OuterR:     geom.OuterR,
		InnerR:     geom.InnerR,
		RingW:      geom.RingW,
		Outer:      [4]float32{geom.OuterRect.X, geom.OuterRect.Y, geom.OuterRect.W, geom.OuterRect.H},
		Inner:      [4]float32{geom.InnerRect.X, geom.InnerRect.Y, geom.InnerRect.W, geom.InnerRect.H},
		DrawHalo:   geom.HasHalo,
		Halo:       [4]float32{geom.HaloRect.X, geom.HaloRect.Y, geom.HaloRect.W, geom.HaloRect.H},
		HaloRadius: geom.HaloRadius,
	}
}

// ElasticSliderPlan holds the resolved segmented tick ramp for ElasticSlider.
type ElasticSliderPlan struct {
	// QuietInk is the resting unfilled tick color.
	QuietInk s.Color
	// NeighborInk is the tick color adjacent to the pointer wave.
	NeighborInk s.Color
	// FilledBase is the filled-segment tick color.
	FilledBase s.Color
	// Active is the active indicator and peak color.
	Active s.Color
	// WaveHighlight is the specular hover-wave crest color.
	WaveHighlight s.Color
}

// ElasticSliderPalette resolves the segmented tick ramp for ElasticSlider
// against native, honoring an optional custom active color and disabled state.
func ElasticSliderPalette(tok *theme.Tokens, native *ui.Theme, custom s.Color, disabled bool) ElasticSliderPlan {
	if tok == nil {
		return ElasticSliderPlan{}
	}
	var resolve toggleResolver
	if native != nil {
		resolve = native.Resolve
	} else if tok.Native != nil {
		resolve = tok.Native.Resolve
	}
	primary := resolve.ink(tok.Text.Primary)
	canvas := resolve.ink(tok.Surface.Canvas)
	disIcon := resolve.ink(tok.Disabled.Icon)
	quietInk := resolve.ink(tok.Border.Control)
	neighborInk := quietInk.Mix(primary, .30)

	customColor := custom.IsSet()
	active := resolve.ink(custom)
	if !customColor {
		active = primary
	}
	filledBase := quietInk.Mix(active, .82)
	if customColor {
		filledBase = quietInk.Mix(active, .86)
	}
	waveHighlight := primary
	if disabled {
		active = disIcon
		quietInk = canvas.Mix(active, .38)
		neighborInk = quietInk.Mix(active, .28)
		filledBase = quietInk.Mix(active, .72)
		waveHighlight = active
	}
	return ElasticSliderPlan{
		QuietInk:      quietInk,
		NeighborInk:   neighborInk,
		FilledBase:    filledBase,
		Active:        active,
		WaveHighlight: waveHighlight,
	}
}
