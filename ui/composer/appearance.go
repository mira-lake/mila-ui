package composer

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	composerCardGap                float32 = 8
	composerNarrowThreshold        float32 = 420
	composerDefaultMinLines                = 2
	composerDefaultMaxLines                = 8
	composerDefaultExpanded        float32 = 280
	composerExpandBadgeSize        float32 = 22
	composerExpandBadgeIconSize    float32 = 12
	composerExpandBadgeRestOpacity float32 = 0.62
)

type composerPalette struct {
	surface          ui.Color
	border           ui.Color
	plan             theme.Tone
	mention          theme.Tone
	model            theme.Tone
	session          theme.Tone
	skill            theme.Tone
	command          theme.Tone
	attachment       theme.Tone
	chipBg           ui.Color
	chipHoverBg      ui.Color
	chipBorder       ui.Color
	chipHoverBorder  ui.Color
	chipActiveBorder ui.Color
	pasteAccent      ui.Color
	dropVeilBg       ui.Color
	dropVeilBorder   ui.Color
	dropAccent       ui.Color
	dropPillBg       ui.Color
}

func resolvePlanTintAmount(planMode bool, planTint theme.Tint) float32 {
	if !planMode {
		return 0
	}
	return planTint.Amount(0)
}

func resolveComposerPalette(tok theme.Tokens, planMode bool, planTint, tagTint theme.Tint) composerPalette {
	plan := tok.Accent.Green
	border := tok.Border.Control
	face := tok.Surface.Raised
	planAmount := resolvePlanTintAmount(planMode, planTint)
	if planAmount > 0 {
		planBorder := plan.Border
		if planAmount < 1 {
			border = border.MixOklab(planBorder, planAmount)
		} else {
			border = planBorder
		}
		// Keep Moon Dark on neutral Surface.Raised so the large composer card
		// avoids a muddy tinted slab while remaining opaque over scrolling
		// messages. Composite the Plan wash against Canvas on Light/OLED so the
		// card surface never shifts when messages pass underneath it.
		if tok.Mode != theme.AppearanceDark {
			planFace := theme.Composite(plan.Surface, tok.Surface.Canvas)
			if planAmount < 1 {
				face = face.MixOklab(planFace, planAmount)
			} else {
				face = planFace
			}
		}
	}
	return composerPalette{
		surface:          face,
		border:           border,
		plan:             plan,
		mention:          tok.TintTone(tok.Accent.Blue, tagTint),
		model:            tok.TintTone(tok.Accent.Brand, tagTint),
		session:          tok.TintTone(tok.Accent.Indigo, tagTint),
		skill:            tok.TintTone(tok.Accent.Green, tagTint),
		command:          tok.TintTone(tok.Accent.Teal, tagTint),
		attachment:       tok.TintTone(tok.Accent.Amber, tagTint),
		chipBg:           tok.Surface.Base,
		chipHoverBg:      neutralFace(tok, tok.Surface.Hover),
		chipBorder:       tok.Border.Control,
		chipHoverBorder:  tok.Border.Strong,
		chipActiveBorder: tok.Selection.Border,
		pasteAccent:      tok.TintColor(tok.Accent.Brand.Text, tok.Status.Neutral.Text, tagTint),
		dropVeilBg:       tok.Surface.Raised,
		dropVeilBorder:   tok.Selection.Mark,
		dropAccent:       tok.Selection.Text,
		dropPillBg:       tok.Selection.Surface,
	}
}

func expandBadgeColors(tok theme.Tokens, palette composerPalette, hovered, pressed, focused bool) (bg, border, ink ui.Color) {
	if tok.Traits.FlatRestingSurfaces {
		switch {
		case pressed:
			return tok.Surface.Canvas, tok.Text.Primary, tok.Text.Primary
		case hovered:
			return tok.Surface.Canvas, tok.Border.Strong, tok.Text.Primary
		case focused:
			return tok.Surface.Canvas, tok.Border.Control, tok.Text.Primary
		default:
			return tok.Surface.Canvas, tok.Border.Subtle, tok.Text.Muted
		}
	}
	switch {
	case pressed:
		return tok.Surface.Pressed, tok.Border.Strong, tok.Text.Primary
	case hovered:
		return tok.Surface.Hover, tok.Border.Control, tok.Text.Primary
	case focused:
		return palette.surface, tok.Border.Control, tok.Text.Primary
	default:
		edge := tok.Border.Subtle
		if tok.HighContrast {
			edge = tok.Border.Control
		}
		return palette.surface, edge, tok.Text.Muted
	}
}

func renderComposerScopeCheckBox(c *ui.Context, owner ui.Element, tok theme.Tokens, checked, disabled, reduceMotion bool) {
	state := ui.CheckOff
	if checked {
		state = ui.CheckOn
	}
	checkedFill, checkedBorder, markInk := tok.Action.Primary, tok.Action.Primary, tok.Action.OnPrimary
	pressGlow, uncheckedGlow := tok.Action.Primary, tok.Border.Strong
	if tok.Traits.FlatRestingSurfaces {
		checkedFill, checkedBorder, markInk = tok.Selection.Surface, tok.Selection.Border, tok.Selection.Text
		pressGlow, uncheckedGlow = ui.Transparent, ui.Transparent
	}
	if disabled {
		pressGlow, uncheckedGlow = ui.Transparent, ui.Transparent
	}
	choiceface.CheckboxBox(c, owner, choiceface.CheckboxBoxOptions{
		Size:               14,
		Radius:             tok.Radius.Small,
		State:              state,
		Pressed:            !disabled && owner.Pressed(),
		Hovered:            !disabled && owner.Hovered(),
		Disabled:           disabled,
		ReduceMotion:       reduceMotion,
		UncheckedFill:      ui.Transparent,
		UncheckedBorder:    tok.Border.Control,
		HoverBorder:        tok.Border.Strong,
		CheckedFill:        checkedFill,
		CheckedBorder:      checkedBorder,
		MarkInk:            markInk,
		PressGlow:          pressGlow,
		UncheckedPressGlow: uncheckedGlow,
	})
}

func neutralFace(tok theme.Tokens, color ui.Color) ui.Color {
	return tok.RestingSurface(color)
}

// The compact OLED outline uses a single stroke and honors a stronger focus
// width requested by the high-contrast appearance or the host.
func compactFocusWidth(tok theme.Tokens) float32 {
	if tok.Focus.Width > theme.BorderWidthStrong {
		return tok.Focus.Width
	}
	return theme.BorderWidthBase
}

func oledControl(tok theme.Tokens, e ui.Element, framed, active bool) {
	if !tok.Traits.FlatRestingSurfaces && !tok.Traits.StrokeElevation {
		return
	}
	if tok.Traits.FlatRestingSurfaces {
		e.Background(tok.Surface.Canvas)
	}
	if !tok.Traits.StrokeElevation {
		return
	}
	edge := ui.Transparent
	if framed {
		edge = tok.Border.Control
	}
	if active {
		edge = tok.Selection.Border
	} else if !e.IsDisabled() && (e.Hovered() || e.Focused() || e.Pressed()) {
		edge = tok.Border.Strong
	}
	width := theme.BorderWidthBase
	if !e.IsDisabled() && e.FocusVisible() {
		edge = tok.Focus.Ring
		width = compactFocusWidth(tok)
	}
	e.BorderColor(ui.Transparent).FocusRing(false)
	if edge.A != 0 {
		insideStroke(e, width, edge)
	}
}

// oledToneControl preserves a semantic tone outline on OLED Pure Black while
// keeping a true-black face, strengthening the outline on pointer hover/press,
// and switching to Focus.Ring on keyboard focus.
func oledToneControl(tok theme.Tokens, e ui.Element, tone theme.Tone) {
	if !tok.Traits.FlatRestingSurfaces && !tok.Traits.StrokeElevation {
		return
	}
	if tok.Traits.FlatRestingSurfaces {
		e.Background(tok.Surface.Canvas)
	}
	if !tok.Traits.StrokeElevation {
		return
	}
	edge := tone.Border
	if !e.IsDisabled() {
		if e.Pressed() {
			edge = tone.Text
		} else if e.Hovered() || e.Focused() {
			edge = tone.Mark
		}
	}
	width := theme.BorderWidthBase
	if !e.IsDisabled() && e.FocusVisible() {
		edge = tok.Focus.Ring
		width = compactFocusWidth(tok)
	}
	e.BorderColor(ui.Transparent).FocusRing(false)
	if edge.A != 0 {
		insideStroke(e, width, edge)
	}
}

func popupRowInk(tok theme.Tokens, highlighted bool) (secondary, accent ui.Color) {
	if highlighted && tok.Traits.FlatRestingSurfaces {
		return tok.Text.Primary, tok.Text.Primary
	}
	return tok.Text.Muted, tok.Action.InlineText
}

// insideStroke paints a perimeter without changing layout or replacing DrawOver.
func insideStroke(e ui.Element, width float32, color ui.Color) {
	e.InsetShadow(0, 0, 0, width, color)
}

// startAt and endAt are the opaque stops adjoining the edge fades.
func scrollEdgeGradient(opaque ui.Color, hasStart, hasEnd bool, startAt, endAt, angle float32) ui.LinearGradient {
	stops := make([]ui.GradientStop, 0, 4)
	if hasStart {
		stops = append(stops,
			ui.GradientStop{Color: ui.Transparent, At: 0},
			ui.GradientStop{Color: opaque, At: startAt},
		)
	} else {
		stops = append(stops, ui.GradientStop{Color: opaque, At: 0})
	}
	if hasEnd {
		stops = append(stops,
			ui.GradientStop{Color: opaque, At: endAt},
			ui.GradientStop{Color: ui.Transparent, At: 1},
		)
	} else {
		stops = append(stops, ui.GradientStop{Color: opaque, At: 1})
	}
	return ui.LinearGradient{Angle: angle, Stops: stops}
}
