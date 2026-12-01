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

func actionStates(primary, ink ui.Color, dark bool) (ui.Color, ui.Color) {
	end := rgb000000
	hover, pressed := float32(.12), float32(.22)
	if RelativeLuminance(ink) >= .5 {
		if dark {
			hover, pressed = .10, .18
		}
		if RelativeLuminance(primary) < .04 {
			end = rgbFFFFFF
		}
	} else if RelativeLuminance(primary) > .65 {
		hover, pressed = .10, .18
	} else {
		end = rgbFFFFFF
	}
	return primary.Mix(end, hover), primary.Mix(end, pressed)
}

func applyAccent(t *ui.Theme, seed ui.Color, spec *paletteSpec, hc bool) {
	seed = ui.RGB(seed.R, seed.G, seed.B)
	surface := buildSurfaceTokens(t, spec, spec.palette(t), ModeOf(t), overlaySurfaceColor(t))
	ref := surface.contrastReference(t.Dark)
	minSurf := ContrastNonText
	if hc {
		minSurf = ContrastNormalText
	}
	primary := adjustContrast(seed, ref, minSurf+.15, t.Dark)
	ink := rgbFFFFFF
	if t.Dark && (ContrastRatio(rgb000000, primary) >= 4.75 || ContrastRatio(rgbFFFFFF, primary) < 4.75) {
		ink = rgb000000
		primary = adjustContrast(primary, ink, 4.75, true)
	} else if !t.Dark {
		primary = adjustContrast(primary, ink, 4.75, false)
	}
	hover, pressed := actionStates(primary, ink, t.Dark)
	valid := func(p, h, d, ink ui.Color) bool {
		if p == h || p == d || h == d {
			return false
		}
		for _, c := range [...]ui.Color{p, h, d} {
			if ContrastRatio(c, ref) < minSurf || ContrastRatio(c, ink) < ContrastNormalText {
				return false
			}
		}
		return true
	}
	if !valid(primary, hover, pressed, ink) {
		if t.Dark && ink == rgbFFFFFF {
			// Lift the group just far enough for its darkest pressed state.
			lo, hi := float32(0), float32(1)
			for range 12 {
				mid := (lo + hi) * .5
				p := primary.Mix(rgbFFFFFF, mid)
				_, d := actionStates(p, ink, true)
				if ContrastRatio(d, ref) >= minSurf {
					hi = mid
				} else {
					lo = mid
				}
			}
			primary = primary.Mix(rgbFFFFFF, hi)
			hover, pressed = actionStates(primary, ink, true)
		}
		if !valid(primary, hover, pressed, ink) {
			if t.Dark {
				ink = rgb000000
			}
			primary = adjustContrast(primary, ink, 4.75, t.Dark)
			primary = adjustContrast(primary, ref, minSurf+.15, t.Dark)
			hover, pressed = actionStates(primary, ink, t.Dark)
		}
	}
	t.Accent, t.AccentHover, t.AccentPressed, t.AccentText = primary, hover, pressed, ink
	t.InactiveAccent = primary
	if ModeOf(t) != AppearanceBlack {
		target := 3.2
		if hc {
			target = 4.5
		}
		t.Focus = adjustContrast(primary, ref, target, t.Dark)
		t.Selection = t.Focus.Alpha(.25)
	}
}

func resolveAccentInks(t *ui.Theme, s SurfaceTokens, action *ActionTokens, selection *SelectionTokens, hc bool) {
	ref := s.contrastReference(t.Dark)
	selected := Composite(selection.Surface, s.Base)
	inlineFloor, ringFloor := 4.75, 3.2
	if hc {
		inlineFloor, ringFloor = 7, 4.5
	}
	ink := adjustContrast(t.Accent, ref, inlineFloor, t.Dark)
	action.InlineText = adjustContrast(ink, selected, inlineFloor, t.Dark)
	action.InlineHover = action.InlineText.Mix(textInkEndpoint(t.Dark), .20)
	if ModeOf(t) != AppearanceBlack {
		selection.Border = adjustContrast(t.Focus, selected, ringFloor, t.Dark)
		selection.Mark = selection.Border
	}
}
