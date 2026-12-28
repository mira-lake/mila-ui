package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/designcore"
)

func (st SurfaceTokens) resting() [6]s.Color {
	faces := [6]s.Color{st.Canvas, st.Subtle, st.Base, st.Inset, st.Raised, st.Overlay}
	if st.Canvas.A == 255 {
		for i, face := range faces {
			if face.A != 255 {
				faces[i] = Composite(face, st.Canvas)
			}
		}
	}
	return faces
}

func (st SurfaceTokens) contrastReference(dark bool) s.Color {
	// With an unknown canvas underlay, only opaque faces are reliable.
	ref := st.Canvas
	for _, bg := range st.resting() {
		if bg.A != 255 {
			continue
		}
		if ref.A != 255 || dark && RelativeLuminance(bg) > RelativeLuminance(ref) || !dark && RelativeLuminance(bg) < RelativeLuminance(ref) {
			ref = bg
		}
	}
	return WithAlpha8(ref, 255)
}

type solidStates designcore.SolidStates[s.Color]

func nativeSolidStates(t *ui.Theme) solidStates {
	opaqueFill := func(c s.Color) s.Color {
		if c.A != 0 && c.A != 255 {
			return s.RGB(c.R, c.G, c.B)
		}
		return c
	}
	return solidStates{WithAlpha8(t.Accent, 255), opaqueFill(t.AccentHover), opaqueFill(t.AccentPressed), t.AccentText}
}

func (st solidStates) apply(t *ui.Theme) {
	t.Accent, t.AccentHover, t.AccentPressed, t.AccentText = st.Fill, st.Hover, st.Pressed, st.Ink
	t.InactiveAccent = st.Fill
}

func (p *paletteSpec) primaryStates(highContrast bool) solidStates {
	if highContrast {
		return p.highContrastAction
	}
	return nativeSolidStates(&p.native)
}

func fitSolidStates(st solidStates, dark bool, ref s.Color, floor float64) solidStates {
	return solidStates(nativeFitter.FitSolidStates(designcore.SolidStates[s.Color](st), dark, ref, floor))
}

func controlBoundaryFloor(hc bool) float64 {
	if hc {
		return ContrastNormalText
	}
	return ContrastNonText
}

func primaryActionBorderBackdrops(mode AppearanceMode, highContrast bool, surface SurfaceTokens) (baseBg, overlayBg s.Color, minRatio float64) {
	dark := mode != AppearanceLight
	return surface.contrastReference(dark), surface.overlayInkBackdrop(dark), controlBoundaryFloor(highContrast)
}

func fitNativePrimary(t *ui.Theme, surface SurfaceTokens, hc bool) {
	fitSolidStates(nativeSolidStates(t), t.Dark, surface.contrastReference(t.Dark), controlBoundaryFloor(hc)).apply(t)
}

func applyAccent(t *ui.Theme, seed s.Color, surface SurfaceTokens, hc bool) {
	seed = s.RGB(seed.R, seed.G, seed.B)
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
		t.Focus = adjustContrast(t.Accent, surface.inkContrastReference(t.Dark), target, t.Dark)
		t.Selection = t.Focus.Alpha(.25)
	}
}

func resolveAccentInks(t *ui.Theme, surf SurfaceTokens, action *ActionTokens, selection *SelectionTokens, hc bool) {
	ref := surf.inkContrastReference(t.Dark)
	base := surf.Base
	if base.A != 255 {
		if surf.Canvas.A == 255 {
			base = Composite(base, surf.Canvas)
		} else {
			base = ref
		}
	}
	selected := Composite(selection.Surface, base)
	inlineFloor := 4.75
	if hc {
		inlineFloor = 7
	}
	ink := adjustContrast(WithAlpha8(t.Accent, 255), ref, inlineFloor, t.Dark)
	action.InlineText = adjustContrast(ink, selected, inlineFloor, t.Dark)
	action.InlineHover = action.InlineText.Mix(textInkEndpoint(t.Dark), .20)
	if ModeOf(t) != AppearanceBlack {
		selection.Border, selection.Mark = t.Focus, t.Focus
	}
}
