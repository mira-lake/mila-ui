package theme

import (
	"math"

	"github.com/egoist/mygo/ui"
)

type textBackdrop struct {
	color     ui.Color
	luminance float64
}

func (t *Tokens) adjustNeutralText() {
	s := t.Surface
	lightInk := t.Mode != AppearanceLight
	var surfaces [8]textBackdrop
	base := appendTextBackdrops(surfaces[:0], s.Canvas, s.Canvas, s.Base, s.Inset)
	rest := appendTextBackdrops(base, s.Canvas, s.Subtle, s.Raised, s.Overlay)
	interactive := appendTextBackdrops(rest, s.Canvas, s.Hover, s.Pressed)

	t.Text.Primary = fitTextInk(t.Text.Primary, rest, lightInk)
	t.adjustSupportingText(rest, interactive, lightInk)

	var actionFaces [3]textBackdrop
	inverse := appendTextBackdrops(actionFaces[:0], s.Canvas, s.Inverse)
	t.Text.OnInverse = fitTextInk(t.Text.OnInverse, inverse, !lightInk)
	secondary := appendTextBackdrops(actionFaces[:0], s.Canvas, t.Action.Secondary, t.Action.SecondaryHover, t.Action.SecondaryPressed)
	t.Action.OnSecondary = fitTextInk(t.Action.OnSecondary, secondary, lightInk)
	t.Action.OnGhost = fitTextInk(t.Action.OnGhost, interactive, lightInk)

	var layered [9]textBackdrop
	bases := [3]ui.Color{s.Canvas, s.Base, s.Inset}
	neutral := t.Status.Neutral
	neutralFaces := appendTextWashes(layered[:0], s.Canvas, bases, [3]ui.Color{neutral.Surface, neutral.SurfaceHover, neutral.SurfacePressed})
	t.Status.Neutral.Text = fitTextInk(neutral.Text, neutralFaces, lightInk)
	sel := t.Selection
	selectionFaces := appendTextWashes(layered[:0], s.Canvas, bases, [3]ui.Color{sel.Surface, sel.SurfaceHover, sel.SurfacePressed})
	t.Selection.Text = fitTextInk(sel.Text, selectionFaces, lightInk)
}

func (t *Tokens) adjustSupportingText(rest, interactive []textBackdrop, lightInk bool) {
	if meetsTextContrast(t.Text.Muted, rest) && meetsTextContrast(t.Text.Tertiary, interactive) &&
		meetsTextContrast(t.Text.Secondary, rest) {
		return
	}
	// Move all supporting inks the same distance towards black or white when
	// practical. Clipping each ink to the floor independently collapses the
	// hierarchy as soon as two of the original stops fall below it.
	if limit, ok := textLuminanceLimit(interactive, lightInk); ok {
		restLimit, _ := textLuminanceLimit(rest, lightInk)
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

func appendTextWashes(dst []textBackdrop, canvas ui.Color, bases, washes [3]ui.Color) []textBackdrop {
	for i, base := range bases {
		if canvas.A == 255 {
			bases[i] = Composite(base, canvas)
		}
	}
	for _, wash := range washes {
		if wash.A == 255 {
			dst = appendTextBackdrops(dst, canvas, wash)
			continue
		}
		for _, base := range bases {
			dst = appendTextBackdrops(dst, base, wash)
		}
	}
	return dst
}

func meetsTextContrast(ink ui.Color, backdrops []textBackdrop) bool {
	inkLuminance := RelativeLuminance(ink)
	for _, backdrop := range backdrops {
		luminance := inkLuminance
		if ink.A != 255 {
			luminance = RelativeLuminance(Composite(ink, backdrop.color))
		}
		if luminanceContrast(luminance, backdrop.luminance) < ContrastNormalText {
			return false
		}
	}
	return true
}

func fitTextInk(ink ui.Color, backdrops []textBackdrop, lightInk bool) ui.Color {
	if meetsTextContrast(ink, backdrops) {
		return ink
	}
	// Prefer the host's RGB even if its original opacity made it unreadable.
	if ink.A != 255 {
		ink.A = 255
		if meetsTextContrast(ink, backdrops) {
			return ink
		}
	}
	for _, lighten := range [...]bool{lightInk, !lightInk} {
		if limit, ok := textLuminanceLimit(backdrops, lighten); ok {
			return ink.Mix(textInkEndpoint(lighten), textBlendAmount(ink, limit, lighten))
		}
	}
	return bestGrayInk(ink, backdrops)
}

func textInkEndpoint(lightInk bool) ui.Color {
	if lightInk {
		return ui.RGB(255, 255, 255)
	}
	return ui.RGB(0, 0, 0)
}

// In a consistent polarity the darkest backdrop constrains dark ink and the
// lightest constrains light ink. Solve the WCAG ratio for ink luminance once.
func textLuminanceLimit(backdrops []textBackdrop, lightInk bool) (float64, bool) {
	if lightInk {
		brightest := 0.0
		for _, bg := range backdrops {
			brightest = max(brightest, bg.luminance)
		}
		limit := (brightest+.05)*ContrastNormalText - .05
		return limit, limit <= 1
	}
	darkest := 1.0
	for _, bg := range backdrops {
		darkest = min(darkest, bg.luminance)
	}
	limit := (darkest+.05)/ContrastNormalText - .05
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
func bestGrayInk(ink ui.Color, backdrops []textBackdrop) ui.Color {
	inkLuminance := RelativeLuminance(ink)
	var best ui.Color
	bestRatio, bestDistance := 0.0, math.Inf(1)
	for v := range 256 {
		gray := uint8(v)
		luminance := srgbLuminance[gray]
		ratio := ContrastNormalText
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
