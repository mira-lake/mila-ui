package theme

import (
	"math"

	"github.com/egoist/mygo/ui"
)

type textBackdrop struct {
	color     ui.Color
	luminance float64
}

// overlayInkBackdrop returns the end of the blurred host range that is
// closest to the usual ink polarity. ReduceTransparency uses the opaque tint,
// whose luminance lies between the black-host and white-host extremes.
func (s SurfaceTokens) overlayInkBackdrop(lightInk bool) ui.Color {
	return Composite(s.Overlay, textInkEndpoint(lightInk))
}

func (s SurfaceTokens) inkContrastReference(lightInk bool) ui.Color {
	ref, overlay := s.contrastReference(lightInk), s.overlayInkBackdrop(lightInk)
	if (RelativeLuminance(overlay) > RelativeLuminance(ref)) == lightInk {
		return overlay
	}
	return ref
}

func (t Tokens) floatingTextFloor() float64 {
	if t.Mode == AppearanceDark && t.HighContrast && t.Surface.Overlay.A < 255 {
		// Leave room for rounding when the renderer composites the tint.
		return ContrastAAA + .25
	}
	return ContrastNormalText
}

func (t *Tokens) adjustNeutralText() {
	s := t.Surface
	lightInk := t.Mode != AppearanceLight
	var surfaces [9]textBackdrop
	rest := appendTextBackdrops(surfaces[:0], s.Canvas, s.Canvas, s.Base, s.Inset, s.Subtle, s.Raised, s.Overlay)
	worstOverlay := s.overlayInkBackdrop(lightInk)
	if s.Overlay.A < 255 {
		rest = appendTextBackdrops(rest, s.Canvas, worstOverlay)
	}
	interactive := appendTextBackdrops(rest, s.Canvas, s.Hover, s.Pressed)

	t.Text.Primary = fitTextInk(t.Text.Primary, rest, lightInk)
	t.adjustSupportingText(rest, interactive, lightInk)
	t.Text.Faint = fitInkOnBackdrops(t.Text.Faint, rest, lightInk, controlBoundaryFloor(t.HighContrast))
	floatingFloor := t.floatingTextFloor()
	if floatingFloor > ContrastNormalText {
		for _, ink := range [...]*ui.Color{&t.Text.Primary, &t.Text.Secondary, &t.Text.Tertiary, &t.Text.Muted} {
			*ink = adjustContrast(*ink, worstOverlay, floatingFloor, lightInk)
		}
		t.Text.Faint = adjustContrast(t.Text.Faint, worstOverlay, ContrastNormalText, lightInk)
	}

	var actionFaces [3]textBackdrop
	inverse := appendTextBackdrops(actionFaces[:0], s.Canvas, s.Inverse)
	t.Text.OnInverse = fitTextInk(t.Text.OnInverse, inverse, !lightInk)
	secondary := appendTextBackdrops(actionFaces[:0], s.Canvas, t.Action.Secondary, t.Action.SecondaryHover, t.Action.SecondaryPressed)
	t.Action.OnSecondary = fitTextInk(t.Action.OnSecondary, secondary, lightInk)
	t.Action.OnGhost = fitTextInk(t.Action.OnGhost, interactive, lightInk)

	var layered [28]textBackdrop
	neutral := t.Status.Neutral
	neutralFaces := appendTextWashes(layered[:0], rest, [3]ui.Color{neutral.Surface, neutral.SurfaceHover, neutral.SurfacePressed})
	t.Status.Neutral.Text = fitTextInk(neutral.Text, neutralFaces, lightInk)
	if lightInk && s.Overlay.A < 255 {
		sel := &t.Selection
		ink := rgbFFFFFF
		if floatingFloor > ContrastNormalText {
			sel.Text = adjustContrast(sel.Text, worstOverlay, floatingFloor, true)
			ink = sel.Text
		}
		opacity := darkWashOpacity(sel.SurfacePressed, worstOverlay, ink, floatingFloor)
		sel.Surface = sel.Surface.Alpha(opacity)
		sel.SurfaceHover = sel.SurfaceHover.Alpha(opacity)
		sel.SurfacePressed = sel.SurfacePressed.Alpha(opacity)
	}
	sel := t.Selection
	selectionFaces := appendTextWashes(layered[:0], rest, [3]ui.Color{sel.Surface, sel.SurfaceHover, sel.SurfacePressed})
	t.Selection.Text = fitTextInk(sel.Text, selectionFaces, lightInk)
	selectionFaces = append(selectionFaces, rest...)
	floor := controlBoundaryFloor(t.HighContrast)
	t.Selection.Border = fitInkOnBackdrops(sel.Border, selectionFaces, lightInk, floor)
	t.Selection.Mark = fitInkOnBackdrops(sel.Mark, selectionFaces, lightInk, floor)

	if s.Overlay.A < 255 {
		t.adjustTranslucentToneText(rest, lightInk)
	}
}

// A bright accent wash can leave too little room for light ink over
// glass. Reduce the opacity of the whole ramp by the same factor so the
// selected faces retain their hue and state order.
func darkWashOpacity(pressed, backdrop, ink ui.Color, floor float64) float32 {
	passes := func(amount float32) bool {
		return ContrastRatio(ink, Composite(pressed.Alpha(amount), backdrop)) >= floor
	}
	if passes(1) {
		return 1
	}
	lo, hi := float32(0), float32(1)
	for range 12 {
		mid := (lo + hi) * .5
		if passes(mid) {
			lo = mid
		} else {
			hi = mid
		}
	}
	return lo
}

func (t *Tokens) adjustTranslucentToneText(bases []textBackdrop, lightInk bool) {
	var layered [21]textBackdrop
	for _, tone := range [...]*Tone{
		&t.Accent.Brand, &t.Accent.Blue, &t.Accent.Indigo, &t.Accent.Purple,
		&t.Accent.Teal, &t.Accent.Green, &t.Accent.Amber, &t.Accent.Rose,
		&t.Status.Info, &t.Status.Success, &t.Status.Warning, &t.Status.Danger,
	} {
		faces := appendTextWashes(layered[:0], bases, [3]ui.Color{tone.Surface, tone.SurfaceHover, tone.SurfacePressed})
		tone.Text = fitTextInk(tone.Text, faces, lightInk)
	}
	faces := appendTextWashes(layered[:0], bases, [3]ui.Color{t.Brand.Surface})
	t.Brand.Text = fitTextInk(t.Brand.Text, faces, lightInk)
	t.Action.DangerText = t.Status.Danger.Text
}

func (t *Tokens) adjustSupportingText(rest, interactive []textBackdrop, lightInk bool) {
	if meetsTextContrast(t.Text.Muted, rest) && meetsTextContrast(t.Text.Tertiary, interactive) &&
		meetsTextContrast(t.Text.Secondary, rest) {
		return
	}
	// Move all supporting inks the same distance towards black or white when
	// practical. Clipping each ink to the floor independently collapses the
	// hierarchy as soon as two of the original stops fall below it.
	if limit, ok := textLuminanceLimit(interactive, lightInk, ContrastNormalText); ok {
		restLimit, _ := textLuminanceLimit(rest, lightInk, ContrastNormalText)
		amount := max(
			textBlendAmount(t.Text.Secondary, restLimit, lightInk),
			textBlendAmount(t.Text.Tertiary, limit, lightInk),
			textBlendAmount(t.Text.Muted, restLimit, lightInk),
		)
		end := textInkEndpoint(lightInk)
		t.Text.Secondary = t.Text.Secondary.Mix(end, amount)
		t.Text.Tertiary = t.Text.Tertiary.Mix(end, amount)
		t.Text.Muted = t.Text.Muted.Mix(end, amount)
		return
	}
	t.Text.Secondary = fitTextInk(t.Text.Secondary, rest, lightInk)
	t.Text.Tertiary = fitTextInk(t.Text.Tertiary, interactive, lightInk)
	t.Text.Muted = fitTextInk(t.Text.Muted, rest, lightInk)
}

func appendTextBackdrops(dst []textBackdrop, underlay ui.Color, fills ...ui.Color) []textBackdrop {
	for _, fill := range fills {
		if fill.A != 255 {
			if underlay.A != 255 {
				continue // The host's backdrop beneath the canvas is unknown.
			}
			fill = Composite(fill, underlay)
		}
		dst = append(dst, textBackdrop{color: fill, luminance: RelativeLuminance(fill)})
	}
	return dst
}

func appendTextWashes(dst []textBackdrop, bases []textBackdrop, washes [3]ui.Color) []textBackdrop {
	for _, wash := range washes {
		if wash.A == 255 {
			dst = appendTextBackdrops(dst, ui.Color{}, wash)
			continue
		}
		for _, base := range bases {
			dst = appendTextBackdrops(dst, base.color, wash)
		}
	}
	return dst
}

func meetsTextContrast(ink ui.Color, backdrops []textBackdrop) bool {
	return meetsInkContrast(ink, backdrops, ContrastNormalText)
}

func meetsInkContrast(ink ui.Color, backdrops []textBackdrop, floor float64) bool {
	inkLuminance := RelativeLuminance(ink)
	for _, backdrop := range backdrops {
		luminance := inkLuminance
		if ink.A != 255 {
			luminance = RelativeLuminance(Composite(ink, backdrop.color))
		}
		if luminanceContrast(luminance, backdrop.luminance) < floor {
			return false
		}
	}
	return true
}

func fitTextInk(ink ui.Color, backdrops []textBackdrop, lightInk bool) ui.Color {
	return fitInkOnBackdrops(ink, backdrops, lightInk, ContrastNormalText)
}

func fitInkOnBackdrops(ink ui.Color, backdrops []textBackdrop, lightInk bool, floor float64) ui.Color {
	if meetsInkContrast(ink, backdrops, floor) {
		return ink
	}
	if ink.A != 255 {
		opaque := ink
		opaque.A = 255
		if meetsInkContrast(opaque, backdrops, floor) {
			// Keep the tint and use only as much opacity as the worst pairing needs.
			lo, hi := int(ink.A), 255
			for hi-lo > 1 {
				mid := (lo + hi) / 2
				ink.A = uint8(mid)
				if meetsInkContrast(ink, backdrops, floor) {
					hi = mid
				} else {
					lo = mid
				}
			}
			opaque.A = uint8(hi)
			return opaque
		}
		ink = opaque
	}
	for _, lighten := range [...]bool{lightInk, !lightInk} {
		if limit, ok := textLuminanceLimit(backdrops, lighten, floor); ok {
			return ink.Mix(textInkEndpoint(lighten), textBlendAmount(ink, limit, lighten))
		}
	}
	return bestGrayInk(ink, backdrops, floor)
}

func textInkEndpoint(lightInk bool) ui.Color {
	if lightInk {
		return ui.RGB(255, 255, 255)
	}
	return ui.RGB(0, 0, 0)
}

// In a consistent polarity the darkest backdrop constrains dark ink and the
// lightest constrains light ink. Solve the WCAG ratio for ink luminance once.
func textLuminanceLimit(backdrops []textBackdrop, lightInk bool, floor float64) (float64, bool) {
	if lightInk {
		brightest := 0.0
		for _, bg := range backdrops {
			brightest = max(brightest, bg.luminance)
		}
		limit := (brightest+.05)*floor - .05
		return limit, limit <= 1
	}
	darkest := 1.0
	for _, bg := range backdrops {
		darkest = min(darkest, bg.luminance)
	}
	limit := (darkest+.05)/floor - .05
	return limit, limit >= 0
}

func textBlendAmount(ink ui.Color, limit float64, lightInk bool) float32 {
	passes := func(c ui.Color) bool {
		luminance := RelativeLuminance(c)
		if lightInk {
			return luminance >= limit
		}
		return luminance <= limit
	}
	if passes(ink) {
		return 0
	}
	end := textInkEndpoint(lightInk)
	lo, hi := float32(0), float32(1)
	for range 12 {
		mid := (lo + hi) * .5
		if passes(ink.Mix(end, mid)) {
			hi = mid
		} else {
			lo = mid
		}
	}
	return hi
}

// Neither black nor white can pass on every backdrop. Look for a readable
// intermediate gray and otherwise maximize the worst pairing.
func bestGrayInk(ink ui.Color, backdrops []textBackdrop, floor float64) ui.Color {
	inkLuminance := RelativeLuminance(ink)
	var best ui.Color
	bestRatio, bestDistance := 0.0, math.Inf(1)
	for v := range 256 {
		gray := uint8(v)
		luminance := srgbLuminance[gray]
		ratio := floor
		for _, bg := range backdrops {
			ratio = min(ratio, luminanceContrast(luminance, bg.luminance))
		}
		distance := math.Abs(luminance - inkLuminance)
		if ratio > bestRatio || (ratio == bestRatio && distance < bestDistance) {
			best, bestRatio, bestDistance = ui.RGB(gray, gray, gray), ratio, distance
		}
	}
	return best
}
