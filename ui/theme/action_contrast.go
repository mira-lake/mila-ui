package theme

import "github.com/egoist/mygo/ui"

func (s SurfaceTokens) resting() [6]ui.Color {
	return [6]ui.Color{s.Canvas, s.Subtle, s.Base, s.Inset, s.Raised, Composite(s.Overlay, s.Canvas)}
}

func (s SurfaceTokens) contrastReference(dark bool) ui.Color {
	ref := s.Canvas
	for _, bg := range s.resting() {
		if dark && RelativeLuminance(bg) > RelativeLuminance(ref) || !dark && RelativeLuminance(bg) < RelativeLuminance(ref) {
			ref = bg
		}
	}
	return ref
}

type solidStates struct {
	fill, hover, pressed, ink ui.Color
}

func nativeSolidStates(t *ui.Theme) solidStates {
	opaqueFill := func(c ui.Color) ui.Color {
		if c.A != 0 && c.A != 255 {
			return ui.RGB(c.R, c.G, c.B)
		}
		return c
	}
	return solidStates{opaqueFill(t.Accent), opaqueFill(t.AccentHover), opaqueFill(t.AccentPressed), t.AccentText}
}

func (s solidStates) apply(t *ui.Theme) {
	t.Accent, t.AccentHover, t.AccentPressed, t.AccentText = s.fill, s.hover, s.pressed, s.ink
	t.InactiveAccent = s.fill
}

func (p *paletteSpec) primaryStates(highContrast bool) solidStates {
	if highContrast {
		return p.highContrastAction
	}
	return nativeSolidStates(&p.native)
}

func (s solidStates) valid(passes func(ui.Color) bool) bool {
	rest, hover, pressed := RelativeLuminance(s.fill), RelativeLuminance(s.hover), RelativeLuminance(s.pressed)
	return s.hover.A != 0 && s.pressed.A != 0 &&
		((rest < hover && hover < pressed) || (rest > hover && hover > pressed)) &&
		passes(s.fill) && passes(s.hover) && passes(s.pressed)
}

func (s solidStates) withDerived(hover, pressed ui.Color, passes func(ui.Color) bool) solidStates {
	// Keep an authored stop when it still fits the repaired ramp.
	candidate := solidStates{s.fill, hover, s.pressed, s.ink}
	if candidate.valid(passes) {
		return candidate
	}
	candidate = solidStates{s.fill, s.hover, pressed, s.ink}
	if candidate.valid(passes) {
		return candidate
	}
	return solidStates{s.fill, hover, pressed, s.ink}
}

// deriveSolidStates shades toward black while there is room, or lifts a fill
// near the floor. Try the opposite direction when the preferred direction
// cannot fit two visible steps within the available contrast.
func deriveSolidStates(fill ui.Color, dark bool, passes func(ui.Color) bool) (hover, pressed ui.Color, ok bool) {
	end := rgb000000
	lum := RelativeLuminance(fill)
	if lum < .04 {
		end = rgbFFFFFF
	}
	hoverMix, pressedMix := float32(.12), float32(.22)
	if dark || lum > .65 {
		hoverMix, pressedMix = .10, .18
	}
	if !passes(fill) {
		return fill, fill, false
	}
	for _, endpoint := range [...]ui.Color{end, textInkEndpoint(end == rgb000000)} {
		amount := pressedMix
		if !passes(fill.Mix(endpoint, amount)) {
			lo, hi := float32(0), amount
			for range 12 {
				mid := (lo + hi) * .5
				if passes(fill.Mix(endpoint, mid)) {
					lo = mid
				} else {
					hi = mid
				}
			}
			amount = lo
		}
		h, p := fill.Mix(endpoint, amount*hoverMix/pressedMix), fill.Mix(endpoint, amount)
		// Enforce a visible step after RGB quantization, even at a gamut pole.
		if stateColorDistance(fill, h) >= 8 && stateColorDistance(h, p) >= 8 &&
			passes(h) && passes(p) {
			return h, p, true
		}
	}
	return fill, fill, false
}

func stateColorDistance(a, b ui.Color) int {
	dr, dg, db := int(a.R)-int(b.R), int(a.G)-int(b.G), int(a.B)-int(b.B)
	return max(dr, -dr, dg, -dg, db, -db)
}

func fitSolidStates(states solidStates, dark bool, ref ui.Color, floor float64) solidStates {
	passes := func(fill ui.Color) bool {
		return ContrastRatio(states.ink, fill) >= ContrastNormalText &&
			(floor == 0 || ContrastRatio(fill, ref) >= floor)
	}
	if states.valid(passes) {
		return states
	}
	// First keep the resting fill and the authored ink. Try a new ink at
	// the same fill before moving the resting hue.
	if h, p, ok := deriveSolidStates(states.fill, dark, passes); ok {
		return states.withDerived(h, p, passes)
	}
	ink := ContrastPole(states.fill)
	if states.ink != ink {
		states.ink = ink
		if h, p, ok := deriveSolidStates(states.fill, dark, passes); ok {
			return states.withDerived(h, p, passes)
		}
	}

	// When the surround and ink leave too little room, use the ink opposite
	// the fill direction and move the resting hue only to the applicable floor.
	fillLighter := dark
	if floor == 0 {
		fillLighter = ink == rgb000000
	} else if ContrastRatio(textInkEndpoint(fillLighter), ref) < floor {
		fillLighter = !fillLighter
	}
	states.ink = textInkEndpoint(!fillLighter)
	if floor > 0 {
		states.fill = adjustContrast(states.fill, ref, floor, fillLighter)
	}
	states.fill = adjustContrast(states.fill, states.ink, ContrastNormalText, fillLighter)
	if h, p, ok := deriveSolidStates(states.fill, dark, passes); ok {
		states.hover, states.pressed = h, p
		return states
	}

	// Preserve the part of the ramp that fits very narrow host ranges.
	end := textInkEndpoint(fillLighter)
	states.hover, states.pressed = states.fill.Mix(end, .10), states.fill.Mix(end, .18)
	return states
}

func controlBoundaryFloor(hc bool) float64 {
	if hc {
		return ContrastNormalText
	}
	return ContrastNonText
}

func primaryActionBorderBackdrops(mode AppearanceMode, highContrast bool, surface SurfaceTokens) (baseBg, overlayBg ui.Color, minRatio float64) {
	baseBg = surface.Inset
	switch mode {
	case AppearanceDark:
		baseBg = surface.Raised
	case AppearanceBlack:
		baseBg = surface.Canvas
	}
	overlayBg = Composite(surface.Overlay, ContrastPole(surface.Canvas))
	minRatio = ContrastNonText
	if highContrast {
		minRatio = ContrastNormalText
	}
	return baseBg, overlayBg, minRatio
}

func primaryActionBorder(bg, baseBg, overlayBg ui.Color, minRatio float64, fallback ui.Color) ui.Color {
	surround := baseBg
	if ContrastRatio(bg, overlayBg) < ContrastRatio(bg, surround) {
		surround = overlayBg
	}
	passes := func(c ui.Color) bool { return ContrastRatio(c, surround) >= minRatio }
	if passes(bg) {
		return bg
	}
	pole := ContrastPole(surround)
	if !passes(pole) {
		return pole
	}
	preferred := bg
	preferred.A = 255
	if passes(preferred) {
		return preferred
	}
	end := pole
	luminance := RelativeLuminance(surround)
	if fallback.A == 255 && passes(fallback) &&
		(RelativeLuminance(pole) > luminance) == (RelativeLuminance(fallback) > luminance) {
		end = fallback
	}
	lo, hi := float32(0), float32(1)
	best := end
	for range 12 {
		mid := (lo + hi) * .5
		if candidate := preferred.Mix(end, mid); passes(candidate) {
			best, hi = candidate, mid
		} else {
			lo = mid
		}
	}
	return best
}

func fitNativePrimary(t *ui.Theme, surface SurfaceTokens, hc bool) {
	fitSolidStates(nativeSolidStates(t), t.Dark, surface.contrastReference(t.Dark), controlBoundaryFloor(hc)).apply(t)
}

func applyAccent(t *ui.Theme, seed ui.Color, surface SurfaceTokens, hc bool) {
	seed = ui.RGB(seed.R, seed.G, seed.B)
	if seed != t.Accent {
		t.Accent, t.AccentHover, t.AccentPressed = seed, seed, seed
		t.AccentText = ContrastPole(seed)
	}
	fitNativePrimary(t, surface, hc)
	if ModeOf(t) != AppearanceBlack {
		target := 3.2
		if hc {
			target = 4.5
		}
		t.Focus = adjustContrast(t.Accent, surface.contrastReference(t.Dark), target, t.Dark)
		t.Selection = t.Focus.Alpha(.25)
	}
}

func resolveAccentInks(t *ui.Theme, s SurfaceTokens, action *ActionTokens, selection *SelectionTokens, hc bool) {
	ref := s.contrastReference(t.Dark)
	selected := Composite(selection.Surface, s.Base)
	inlineFloor := 4.75
	if hc {
		inlineFloor = 7
	}
	ink := adjustContrast(t.Accent, ref, inlineFloor, t.Dark)
	action.InlineText = adjustContrast(ink, selected, inlineFloor, t.Dark)
	action.InlineHover = action.InlineText.Mix(textInkEndpoint(t.Dark), .20)
	if ModeOf(t) != AppearanceBlack {
		selection.Border, selection.Mark = t.Focus, t.Focus
	}
}
