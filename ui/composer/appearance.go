package composer

import (
	"github.com/egoist/mygo/ui"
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

func composerTokens(c *ui.Context, appearance *theme.Appearance) theme.Tokens {
	if theme.AppearanceOf(c) == nil && appearance != nil && appearance.Theme == c.Theme() {
		tok := appearance.Tokens()
		tok.ReduceTransparency = c.Preferences().ReduceTransparency
		return tok
	}
	return theme.TokensOf(c)
}

func resolveComposerPalette(tok theme.Tokens, planMode bool, tagTint theme.Tint) composerPalette {
	plan := tok.Accent.Green
	border := tok.Border.Control
	face := tok.Surface.Raised
	if planMode {
		border = plan.Border
		// Keep Moon Dark on neutral Surface.Raised so the large composer card
		// avoids a muddy tinted slab while remaining opaque over scrolling
		// messages. Composite the Plan wash against Canvas on Light/OLED so the
		// card surface never shifts when messages pass underneath it.
		if tok.Mode != theme.AppearanceDark {
			face = theme.Composite(plan.Surface, tok.Surface.Canvas)
		}
	}
	return composerPalette{
		surface:          face,
		border:           border,
		plan:             plan,
		mention:          tok.TintTone(tok.Accent.Blue, tagTint, theme.DefaultTagTintAmount),
		model:            tok.TintTone(tok.Accent.Brand, tagTint, theme.DefaultTagTintAmount),
		session:          tok.TintTone(tok.Accent.Indigo, tagTint, theme.DefaultTagTintAmount),
		skill:            tok.TintTone(tok.Accent.Green, tagTint, theme.DefaultTagTintAmount),
		command:          tok.TintTone(tok.Accent.Teal, tagTint, theme.DefaultTagTintAmount),
		attachment:       tok.TintTone(tok.Accent.Amber, tagTint, theme.DefaultTagTintAmount),
		chipBg:           tok.Surface.Base,
		chipHoverBg:      neutralFace(tok, tok.Surface.Hover),
		chipBorder:       tok.Border.Control,
		chipHoverBorder:  tok.Border.Strong,
		chipActiveBorder: tok.Selection.Border,
		pasteAccent:      tok.TintColor(tok.Accent.Brand.Text, tok.Status.Neutral.Text, tagTint, theme.DefaultTagTintAmount),
		dropVeilBg:       tok.Surface.Raised,
		dropVeilBorder:   tok.Selection.Mark,
		dropAccent:       tok.Selection.Text,
		dropPillBg:       tok.Selection.Surface,
	}
}

func expandBadgeColors(tok theme.Tokens, palette composerPalette, hovered, pressed, focused bool) (bg, border, ink ui.Color) {
	if tok.Mode == theme.AppearanceBlack {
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

func actionText(tok theme.Tokens) ui.Color {
	if tok.Mode == theme.AppearanceBlack {
		return tok.Text.Primary
	}
	return tok.Action.OnPrimary
}

func scopeCheckColors(tok theme.Tokens, checked bool) (face, edge, ink ui.Color) {
	if !checked {
		return ui.Transparent, tok.Border.Control, tok.Text.Muted
	}
	if tok.Mode == theme.AppearanceBlack {
		return tok.Selection.Surface, tok.Selection.Border, tok.Selection.Text
	}
	return tok.Action.Primary, tok.Action.Primary, tok.Action.OnPrimary
}

func neutralFace(tok theme.Tokens, color ui.Color) ui.Color {
	if tok.Mode == theme.AppearanceBlack {
		return tok.Surface.Canvas
	}
	return color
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
	if tok.Mode != theme.AppearanceBlack {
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
	e.Background(tok.Surface.Canvas).BorderColor(ui.Transparent).FocusRing(false)
	if edge.A != 0 {
		insideStroke(e, width, edge)
	}
}

// oledToneControl preserves a semantic tone outline on OLED Pure Black while
// keeping a true-black face, strengthening the outline on pointer hover/press,
// and switching to Focus.Ring on keyboard focus.
func oledToneControl(tok theme.Tokens, e ui.Element, tone theme.Tone) {
	if tok.Mode != theme.AppearanceBlack {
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
	e.Background(tok.Surface.Canvas).BorderColor(ui.Transparent).FocusRing(false)
	if edge.A != 0 {
		insideStroke(e, width, edge)
	}
}

func popupRowInk(tok theme.Tokens, highlighted bool) (secondary, accent ui.Color) {
	if highlighted && tok.Mode == theme.AppearanceBlack {
		return tok.Text.Primary, tok.Text.Primary
	}
	return tok.Text.Muted, tok.Action.InlineText
}

// insideStroke paints a perimeter without changing layout or replacing DrawOver.
func insideStroke(e ui.Element, width float32, color ui.Color) {
	e.InsetShadow(0, 0, 0, width, color)
}

func styleComposerFloating(panel ui.Element, tok theme.Tokens, appearance *theme.Appearance) {
	if appearance != nil && appearance.Theme == nil {
		tok.ApplyFloating(panel, appearance)
		return
	}
	tok.ApplyFloating(panel)
}
