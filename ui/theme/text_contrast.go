package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/internal/uikernel/designcore"
)

// overlayInkBackdrop returns the end of the blurred host range that is
// closest to the usual ink polarity. ReduceTransparency uses the opaque tint,
// whose luminance lies between the black-host and white-host extremes.
func (surf SurfaceTokens) overlayInkBackdrop(lightInk bool) s.Color {
	return Composite(surf.Overlay, textInkEndpoint(lightInk))
}

func (surf SurfaceTokens) inkContrastReference(lightInk bool) s.Color {
	ref, overlay := surf.contrastReference(lightInk), surf.overlayInkBackdrop(lightInk)
	if (RelativeLuminance(overlay) > RelativeLuminance(ref)) == lightInk {
		return overlay
	}
	return ref
}

func (t *Tokens) floatingTextFloor() float64 {
	if t.Mode == AppearanceDark && t.HighContrast && t.Surface.Overlay.A < 255 {
		// Leave room for rounding when the renderer composites the tint.
		return ContrastAAA + .25
	}
	return ContrastNormalText
}

func (t *Tokens) adjustNeutralText(customSurface bool) (hotMuted, selectedMuted s.Color) {
	surf := t.Surface
	lightInk := t.Mode != AppearanceLight
	var surfaces [9]designcore.Backdrop
	rest := appendTextBackdrops(surfaces[:0], surf.Canvas, surf.Canvas, surf.Base, surf.Inset, surf.Subtle, surf.Raised, surf.Overlay)
	worstOverlay := surf.overlayInkBackdrop(lightInk)
	if surf.Overlay.A < 255 {
		rest = appendTextBackdrops(rest, surf.Canvas, worstOverlay)
	}
	interactive := appendTextBackdrops(rest, surf.Canvas, surf.Hover, surf.Pressed)

	t.Text.Primary = fitTextInk(t.Text.Primary, rest, lightInk)
	t.adjustSupportingText(rest, interactive, lightInk)
	t.Text.Faint = nativeFitter.FitInk(t.Text.Faint, rest, lightInk, controlBoundaryFloor(t.HighContrast))
	floatingFloor := t.floatingTextFloor()
	if floatingFloor > ContrastNormalText {
		for _, ink := range [...]*s.Color{&t.Text.Primary, &t.Text.Secondary, &t.Text.Tertiary, &t.Text.Muted} {
			*ink = adjustContrast(*ink, worstOverlay, floatingFloor, lightInk)
		}
		t.Text.Faint = adjustContrast(t.Text.Faint, worstOverlay, ContrastNormalText, lightInk)
	}

	var actionFaces [3]designcore.Backdrop
	inverse := appendTextBackdrops(actionFaces[:0], surf.Canvas, surf.Inverse)
	t.Text.OnInverse = fitTextInk(t.Text.OnInverse, inverse, !lightInk)
	secondary := appendTextBackdrops(actionFaces[:0], surf.Canvas, t.Action.Secondary, t.Action.SecondaryHover, t.Action.SecondaryPressed)
	t.Action.OnSecondary = fitTextInk(t.Action.OnSecondary, secondary, lightInk)
	var ghostFaces [11]designcore.Backdrop
	ghost := append(ghostFaces[:0], interactive...)
	ghost = appendTextBackdrops(ghost, surf.Canvas, t.Action.GhostHover, t.Action.GhostPressed)
	t.Action.OnGhost = fitTextInk(t.Action.OnGhost, ghost, lightInk)

	var layered [28]designcore.Backdrop
	neutral := t.Status.Neutral
	neutralFaces := appendTextWashes(layered[:0], rest, [3]s.Color{neutral.Surface, neutral.SurfaceHover, neutral.SurfacePressed})
	t.Status.Neutral.Text = fitTextInk(neutral.Text, neutralFaces, lightInk)
	if lightInk && surf.Overlay.A < 255 {
		sel := &t.Selection
		ink := rgbFFFFFF
		if floatingFloor > ContrastNormalText {
			sel.Text = adjustContrast(sel.Text, worstOverlay, floatingFloor, true)
			ink = sel.Text
		}
		opacity := designcore.WashOpacity(channels(sel.SurfacePressed), channels(worstOverlay), channels(ink), floatingFloor)
		sel.Surface = sel.Surface.Alpha(opacity)
		sel.SurfaceHover = sel.SurfaceHover.Alpha(opacity)
		sel.SurfacePressed = sel.SurfacePressed.Alpha(opacity)
	}
	sel := t.Selection
	selectionFaces := appendTextWashes(layered[:0], rest, [3]s.Color{sel.Surface, sel.SurfaceHover, sel.SurfacePressed})
	// Rows share these faces but keep the quieter supporting ink at rest.
	hotMuted = fitTextInk(t.Text.Muted, interactive, lightInk)
	selectedMuted = fitTextInk(t.Text.Muted, selectionFaces, lightInk)
	t.Selection.Text = fitTextInk(sel.Text, selectionFaces, lightInk)
	selectionFaces = append(selectionFaces, rest...)
	floor := controlBoundaryFloor(t.HighContrast)
	t.Selection.Border = nativeFitter.FitInk(sel.Border, selectionFaces, lightInk, floor)
	t.Selection.Mark = nativeFitter.FitInk(sel.Mark, selectionFaces, lightInk, floor)

	if customSurface || surf.Overlay.A < 255 {
		t.Action.InlineText = fitTextInk(t.Action.InlineText, rest, lightInk)
		t.Action.InlineHover = fitTextInk(t.Action.InlineHover, rest, lightInk)
		t.adjustToneText(rest, lightInk)
	}
	return hotMuted, selectedMuted
}

func (t *Tokens) adjustToneText(bases []designcore.Backdrop, lightInk bool) {
	var layered [21]designcore.Backdrop
	for _, tone := range [...]*Tone{
		&t.Accent.Brand, &t.Accent.Blue, &t.Accent.Indigo, &t.Accent.Purple,
		&t.Accent.Teal, &t.Accent.Green, &t.Accent.Amber, &t.Accent.Rose,
		&t.Status.Info, &t.Status.Success, &t.Status.Warning, &t.Status.Danger,
	} {
		faces := appendTextWashes(layered[:0], bases, [3]s.Color{tone.Surface, tone.SurfaceHover, tone.SurfacePressed})
		tone.Text = fitTextInk(tone.Text, faces, lightInk)
		tone.Mark = nativeFitter.FitInk(tone.Mark, bases, lightInk, ContrastNonText)
	}
	faces := appendTextWashes(layered[:0], bases, [3]s.Color{t.Brand.Surface})
	t.Brand.Text = fitTextInk(t.Brand.Text, faces, lightInk)
	t.Action.DangerText = t.Status.Danger.Text
}

func (t *Tokens) adjustSupportingText(rest, interactive []designcore.Backdrop, lightInk bool) {
	if meetsTextContrast(t.Text.Muted, rest) && meetsTextContrast(t.Text.Tertiary, interactive) &&
		meetsTextContrast(t.Text.Secondary, rest) {
		return
	}
	// Move all supporting inks the same distance towards black or white when
	// practical. Clipping each ink to the floor independently collapses the
	// hierarchy as soon as two of the original stops fall below it.
	if limit, ok := designcore.LuminanceLimit(interactive, lightInk, ContrastNormalText); ok {
		restLimit, _ := designcore.LuminanceLimit(rest, lightInk, ContrastNormalText)
		amount := max(
			nativeFitter.BlendAmount(t.Text.Secondary, restLimit, lightInk),
			nativeFitter.BlendAmount(t.Text.Tertiary, limit, lightInk),
			nativeFitter.BlendAmount(t.Text.Muted, restLimit, lightInk),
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

func appendTextBackdrops(dst []designcore.Backdrop, underlay s.Color, fills ...s.Color) []designcore.Backdrop {
	for _, fill := range fills {
		dst = designcore.AppendBackdrop(dst, channels(underlay), channels(fill))
	}
	return dst
}

func appendTextWashes(dst, bases []designcore.Backdrop, washes [3]s.Color) []designcore.Backdrop {
	for _, wash := range washes {
		dst = designcore.AppendWash(dst, bases, channels(wash))
	}
	return dst
}

func meetsTextContrast(ink s.Color, backdrops []designcore.Backdrop) bool {
	return designcore.MeetsContrast(channels(ink), backdrops, ContrastNormalText)
}

func fitTextInk(ink s.Color, backdrops []designcore.Backdrop, lightInk bool) s.Color {
	return nativeFitter.FitInk(ink, backdrops, lightInk, ContrastNormalText)
}

func textInkEndpoint(lightInk bool) s.Color {
	if lightInk {
		return rgbFFFFFF
	}
	return rgb000000
}
