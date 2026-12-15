package composer

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
	surface          s.Color
	border           s.Color
	plan             theme.Tone
	mention          theme.Tone
	model            theme.Tone
	session          theme.Tone
	skill            theme.Tone
	command          theme.Tone
	attachment       theme.Tone
	chipBg           s.Color
	chipHoverBg      s.Color
	chipBorder       s.Color
	chipHoverBorder  s.Color
	chipActiveBorder s.Color
	pasteAccent      s.Color
	dropVeilBg       s.Color
	dropVeilBorder   s.Color
	dropAccent       s.Color
	dropPillBg       s.Color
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

func expandBadgeColors(tok theme.Tokens, palette composerPalette, hovered, pressed, focused bool) (bg, border, ink s.Color) {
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

func buildComposerScopeCheckRow(tok theme.Tokens, checked, hoverable, disabled, reduceMotion bool, label string, widthAttr s.Attr, body func()) ui.Element {
	row := ui.CheckboxBase(ui.NewSignal(checked)).
		Style(widthAttr, s.MinWidth(0), s.Padding(5, 7), s.Radius(tok.Radius.Control), s.Gap(7), s.Align(s.Center), s.BorderWidth(1), s.BorderColor(s.Transparent)).
		Label(label)
	if checked {
		row.Style(s.Background(tok.Selection.SurfaceHover)).Style(s.BorderWidth(1), s.BorderColor(tok.Selection.Border))
	} else if hoverable {
		row.Style(s.Hover(s.Background(neutralFace(tok, tok.Surface.Hover))))
	}
	if row.Focused() {
		row.Style(s.BorderWidth(1), s.BorderColor(tok.Focus.Ring))
	}
	oledControl(tok, row, false, false)
	row.Children(func() {
		renderComposerScopeCheckBox(row, tok, checked, disabled, reduceMotion)
		body()
	})
	return row
}

func renderComposerScopeCheckBox(owner ui.Element, tok theme.Tokens, checked, disabled, reduceMotion bool) {
	state := ui.CheckOff
	if checked {
		state = ui.CheckOn
	}
	checkedFill, checkedBorder, markInk := tok.Action.Primary, tok.Action.Primary, tok.Action.OnPrimary
	pressGlow, uncheckedGlow := tok.Action.Primary, tok.Border.Strong
	if tok.Traits.FlatRestingSurfaces {
		checkedFill, checkedBorder, markInk = tok.Selection.Surface, tok.Selection.Border, tok.Selection.Text
		pressGlow, uncheckedGlow = s.Transparent, s.Transparent
	}
	if disabled {
		pressGlow, uncheckedGlow = s.Transparent, s.Transparent
	}
	var pressed, hovered ui.Reader[bool]
	if !disabled {
		down, hot := ui.NewSignal(false).OwnedWrite(), ui.NewSignal(false).OwnedWrite()
		mount.ObservePress(owner, down.Set)
		owner.OnHover(hot.Set)
		pressed, hovered = down, hot
	}
	choiceface.CheckboxBox(owner, choiceface.CheckboxBoxOptions{
		Size:               14,
		Radius:             tok.Radius.Small,
		State:              state,
		PressedReader:      pressed,
		HoveredReader:      hovered,
		Disabled:           disabled,
		ReduceMotion:       reduceMotion,
		UncheckedFill:      s.Transparent,
		UncheckedBorder:    tok.Border.Control,
		HoverBorder:        tok.Border.Strong,
		CheckedFill:        checkedFill,
		CheckedBorder:      checkedBorder,
		MarkInk:            markInk,
		PressGlow:          pressGlow,
		UncheckedPressGlow: uncheckedGlow,
	})
}

func tagMark(tok *theme.Tokens, tone theme.Tone) s.Color {
	if tone == tok.Status.Neutral || tone.Mark.A == 0 {
		return s.Color{}
	}
	return tone.Mark
}

func modelLabelStyle(tokens ui.Reader[*theme.Tokens], disabled bool) s.Attr {
	if disabled {
		return s.Of(paintutil.LabelSize(tokens), paintutil.MutedText(tokens))
	}
	return paintutil.PrimaryLabel(tokens)
}

func microStyle(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Of(paintutil.MicroSize(tokens), paintutil.MutedText(tokens))
}

func captionStyle(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return paintutil.MutedCaption(tokens)
}

func peekDirection(c *ui.Context) (d ui.Direction) {
	readers.Untrack(func() { d = c.Direction() })
	return d
}

func captionMuted(tok *theme.Tokens) s.Attr {
	return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
}

func neutralFace(tok theme.Tokens, color s.Color) s.Color {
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
	e.Style(oledControlStyle(&tok, framed, active))
	if tok.Traits.StrokeElevation {
		e.FocusRing(false)
	}
}

func compactBareStyle(tok *theme.Tokens) s.Attr { return oledControlStyle(tok, false, false) }

func compactFramedStyle(tok *theme.Tokens) s.Attr { return oledControlStyle(tok, true, false) }

func compactActiveStyle(tok *theme.Tokens) s.Attr { return oledControlStyle(tok, false, true) }

// Keep the native ring and the inset focus stroke mutually exclusive when
// the same control moves between appearances.
func bindOLEDControl(tokens ui.Reader[*theme.Tokens], e ui.Element, framed, active bool) {
	switch {
	case active:
		e.Style(theme.Style(compactActiveStyle))
	case framed:
		e.Style(theme.Style(compactFramedStyle))
	default:
		e.Style(theme.Style(compactBareStyle))
	}
	bindOLEDFocus(tokens, e)
}

func bindOLEDFocus(tokens ui.Reader[*theme.Tokens], e ui.Element) {
	readers.WatchSnapshot(tokens.Get, func(tok, _ *theme.Tokens) {
		e.FocusRing(!tok.Traits.StrokeElevation)
	})
}

func oledControlStyle(tok *theme.Tokens, framed, active bool) s.Attr {
	if tok.Recipes.ValidFor(tok) {
		switch {
		case active:
			return tok.Recipes.CompactActive
		case framed:
			return tok.Recipes.CompactFramed
		default:
			return tok.Recipes.CompactBare
		}
	}
	var base, edge s.Attr
	if tok.Traits.FlatRestingSurfaces {
		face := s.Background(tok.Surface.Canvas)
		base = s.Of(face, s.Hover(face), s.Pressed(face), s.Focused(face), s.FocusVisible(face))
	}
	if !tok.Traits.StrokeElevation {
		return base
	}
	if framed {
		edge = stroke(theme.BorderWidthBase, tok.Border.Control)
	}
	if active {
		edge = stroke(theme.BorderWidthBase, tok.Selection.Border)
	} else {
		hot := stroke(theme.BorderWidthBase, tok.Border.Strong)
		edge = s.Of(edge, s.Hover(hot), s.Focused(hot), s.Pressed(hot))
	}
	return s.Of(base, edge, s.BorderColor(s.Transparent), s.FocusVisible(stroke(compactFocusWidth(*tok), tok.Focus.Ring)))
}

func oledToneControl(tok theme.Tokens, e ui.Element, tone theme.Tone) {
	if tok.Traits.FlatRestingSurfaces {
		face := s.Background(tok.Surface.Canvas)
		e.Style(face, s.Hover(face), s.Pressed(face), s.Focused(face), s.FocusVisible(face))
	}
	if !tok.Traits.StrokeElevation {
		return
	}
	hot := stroke(theme.BorderWidthBase, tone.Mark)
	e.Style(s.BorderColor(s.Transparent), stroke(theme.BorderWidthBase, tone.Border), s.Hover(hot),
		s.Focused(hot), s.Pressed(stroke(theme.BorderWidthBase, tone.Text)), s.FocusVisible(stroke(compactFocusWidth(tok), tok.Focus.Ring))).FocusRing(false)
}

func stroke(w float32, col s.Color) s.Attr {
	return theme.InsideStrokeStyle(w, col)
}

func popupRowInk(tok theme.Tokens, highlighted bool) (secondary, accent s.Color) {
	if highlighted && tok.Traits.FlatRestingSurfaces {
		return tok.Text.Primary, tok.Text.Primary
	}
	return tok.Text.Muted, tok.Action.InlineText
}

// insideStroke paints a perimeter without changing layout or replacing DrawOver.
func insideStroke(e ui.Element, width float32, color s.Color) {
	e.Style(stroke(width, color))
}

// Animate once for this mount. A window deactivation finishes the effect
// without leaving a frame loop behind.
func animateEntry(from, to float32, animation ui.Animation) *ui.Animated {
	v := ui.NewAnimated(from, animation)
	ui.Watch(ui.Current().WindowActive().Get, func(active, _ bool) {
		if active {
			v.Set(to)
		} else {
			v.Jump(to)
		}
	})
	return v
}

func composerTokens(p *ui.Painter) *theme.Tokens { return theme.TokensPtrFor(p.Theme()) }
