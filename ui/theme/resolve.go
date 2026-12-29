package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/designcore"
)

func buildTokens(t *ui.Theme, spec *paletteSpec, mode AppearanceMode, highContrast, reduceTransparency bool, overlay s.Color, ed diffPalette, o AppearanceOptions) Tokens {
	p := spec.palette(t)
	white := rgbFFFFFF
	index := 0
	if highContrast {
		index = 1
	}
	roles := &spec.roles[index]
	traits := TraitsFor(mode, highContrast)
	surface := buildSurfaceTokens(t, spec, p, mode, overlay)
	border := roles.border
	if border.Base != t.Border {
		border = buildBorderTokens(t, spec, mode, highContrast)
		border.Strong = roles.border.Strong
	}
	text := roles.text
	text.Primary = t.Text
	text.OnInverse = t.InverseText
	if !text.OnInverse.IsSet() {
		text.OnInverse = t.Background
	}
	disabled := roles.disabled
	if mode != AppearanceBlack && (spec.ID != PresetQuietNoir || highContrast) {
		disabled.Surface = surface.Subtle
		if t.Border != roles.border.Base {
			disabled.Border = buildDisabledTokens(t, surface, mode, highContrast).Border
		}
	}
	accent := spec.accents.forMode(mode, highContrast)
	if spec.ID == PresetQuietNoir {
		accent.Brand = quietBrand
	}
	status := roles.status
	if mode != AppearanceBlack {
		status.Neutral.Surface, status.Neutral.SurfaceHover, status.Neutral.SurfacePressed, status.Neutral.Border = t.Surface, t.SurfaceHover, t.SurfacePressed, t.Border
	}
	ref := surface.inkContrastReference(t.Dark)
	customSurface := surface.Canvas != spec.canvas || surface.Base != spec.base || WithAlpha8(surface.Overlay, 255) != spec.overlay
	if customSurface {
		border.Control = adjustContrast(border.Control, ref, controlBoundaryFloor(highContrast), t.Dark)
		border.Strong = adjustContrast(border.Strong, ref, controlBoundaryFloor(highContrast), t.Dark)
		if traits.StrongBorders {
			border.Base = adjustContrast(border.Base, ref, ContrastNonText, t.Dark)
		}
		if highContrast {
			border.Floating = border.Control
			if mode == AppearanceBlack {
				border.Floating = border.Strong
			}
		}
	}
	if t.Danger.A != 0 && t.Danger != spec.native.Danger {
		status.Danger = toneFromSeed(t.Danger, mode, highContrast, ref)
	}
	if t.Warning.A != 0 && t.Warning != spec.native.Warning {
		status.Warning = toneFromSeed(t.Warning, mode, highContrast, ref)
	}
	if t.Success.A != 0 && t.Success != spec.native.Success {
		status.Success = toneFromSeed(t.Success, mode, highContrast, ref)
	}
	text.OnDestructive = status.Danger.OnFill
	brand := BrandTokens{
		Primary: p.Brand,
		Surface: accent.Brand.Surface,
		Border:  accent.Brand.Border,
		Text:    accent.Brand.Text,
	}
	action := buildActionTokens(t, spec, mode, highContrast, o.Accent.A != 0, surface, border, text, status)
	text.OnAccent = action.OnPrimary
	focus := buildFocusTokens(t, spec, traits, highContrast)
	// A native focus override is authoritative on the original surfaces.
	// Accent-derived rings are already fitted when the accent is applied.
	if customSurface {
		var faces [1]designcore.Backdrop
		focus.Ring = nativeFitter.FitInk(focus.Ring, appendTextBackdrops(faces[:0], ref, ref), t.Dark, ContrastNonText)
		if traits.FocusHalo {
			focus.Halo = focus.Ring.Alpha(.22)
		}
	}
	selection := buildSelectionTokens(t, mode, highContrast, surface, text, action.Primary)
	// A seed matching the preset fill can still move an independent focus color
	// onto that fill, as on palettes with a distinct default selection.
	customAccent := t.Accent != spec.primaryStates(highContrast).Fill || t.Focus != spec.focus
	if spec.ID == PresetQuietNoir && !customAccent {
		selection.Surface, selection.SurfaceHover, selection.SurfacePressed = white.Alpha(.10), white.Alpha(.14), white.Alpha(.18)
		selection.Border, selection.Mark, selection.Text = white.Alpha(.36), t.Focus, quietSelectionText
		if highContrast {
			selection.Border = white
		}
	}
	if spec.ID == PresetMistSlate && !customAccent {
		selection.Surface = mistSelection
		selection.SurfaceHover = mistSelection.Mix(t.Focus, .08)
		selection.SurfacePressed = mistSelection.Mix(t.Focus, .16)
		selection.Border, selection.Mark = t.Focus, t.Focus
	}
	if customAccent {
		resolveAccentInks(t, surface, &action, &selection, highContrast)
	}
	diff := diffTokensFor(surface.Canvas, surface.Base, mode, ed)
	if (!customSurface || surface.Overlay.A < 255) && (ed.background.A == 0 || ed.background == surface.Canvas) {
		// The editor fit already considered a custom base, which may
		// have the opposite polarity. Only the floating face is missing.
		diffRef := ref
		if customSurface {
			diffRef = surface.overlayInkBackdrop(t.Dark)
		}
		diff.AddedText = adjustContrast(diff.AddedText, Composite(diff.AddedSurface, diffRef), ContrastNormalText, t.Dark)
		diff.DeletedText = adjustContrast(diff.DeletedText, Composite(diff.DeletedSurface, diffRef), ContrastNormalText, t.Dark)
		diff.ModifiedText = adjustContrast(diff.ModifiedText, Composite(diff.ModifiedSurface, diffRef), ContrastNormalText, t.Dark)
	}
	typ := o.Typography
	typ.UIFont, typ.BaseSize = t.Font, t.FontSize
	tokens := Tokens{
		Preset:             spec.ID,
		SyntaxScheme:       spec.syntaxScheme,
		Radius:             radiusFromControl(t.Radius),
		Typography:         typ.tokens(),
		PanelMaterial:      o.PanelMaterial,
		DefaultTint:        TintAmount(o.Tint.Amount(DefaultTintAmount)),
		Mode:               mode,
		Traits:             traits,
		traitsMode:         mode,
		traitsHighContrast: highContrast,
		lightPreset:        resolveSpec(AppearanceLight, o.LightPreset).ID,
		darkPreset:         resolveSpec(AppearanceDark, o.DarkPreset).ID,
		HighContrast:       highContrast,
		ReduceTransparency: reduceTransparency,
		ReduceMotion:       o.ReduceMotion,
		hasAccentSeed:      true,
		customAccent:       customAccent || o.Accent.A != 0,
		accentSeed:         t.Accent,
		Surface:            surface,
		Border:             border,
		Text:               text,
		Disabled:           disabled,
		Brand:              brand,
		Action:             action,
		Status:             status,
		Accent:             accent,
		Focus:              focus,
		Selection:          selection,
		Shadow:             spec.shadow,
		Diff:               diff,
		Progress:           roles.progress,
		Chart:              roles.chart,
	}
	hotMuted, selectedMuted := tokens.adjustNeutralText(customSurface)
	if customSurface {
		tokens.Focus.InvalidRing = adjustContrast(tokens.Focus.InvalidRing, ref, ContrastNonText, t.Dark)
		if traits.FocusHalo {
			tokens.Focus.InvalidHalo = tokens.Focus.InvalidRing.Alpha(.22)
		}
	}
	if customSurface || surface.Overlay.A < 255 {
		var face [1]designcore.Backdrop
		bases := appendTextBackdrops(face[:0], ref, ref)
		tokens.Chart.Cursor = nativeFitter.FitInk(tokens.Chart.Cursor, bases, t.Dark, ContrastNonText)
		tokens.Brand.Primary = nativeFitter.FitInk(tokens.Brand.Primary, bases, t.Dark, ContrastNonText)
		tokens.Selection.Track = nativeFitter.FitInk(tokens.Selection.Track, bases, t.Dark, ContrastNonText)
		for i := range tokens.Chart.Series {
			ink := &tokens.Chart.Series[i]
			*ink = nativeFitter.FitInk(*ink, bases, t.Dark, ContrastNonText)
		}
		for _, ink := range [...]*s.Color{&tokens.Progress.Active, &tokens.Progress.ActiveDim, &tokens.Progress.Complete} {
			*ink = adjustContrast(*ink, ref, ContrastNonText, t.Dark)
		}
	}
	tokens.Chart.Axis, tokens.Chart.Live, tokens.Chart.Threshold = tokens.Text.Tertiary, tokens.Status.Success.Mark, tokens.Status.Warning.Mark
	populateDerivedRoles(&tokens)
	nativeCopy := *t
	nativeCopy.DisableAutoDimming = true
	if !nativeCopy.BorderStrong.IsSet() {
		nativeCopy.BorderStrong = tokens.Border.Control
	}
	tokens.Native = &nativeCopy
	tokens.Recipes = buildRecipes(&tokens, hotMuted, selectedMuted)
	return tokens
}
