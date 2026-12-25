package paintutil

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type styleRole uint8

const (
	roleCaption styleRole = iota
	roleMicroCaption
	rolePrimaryLabel
	roleDangerCaption
	roleSecondaryCaption
	roleMutedCaption
	roleSecondaryLabel
	rolePrimaryBody
	roleSecondaryBody
	roleMutedBody
	roleEditorInk
	roleLabelTip
	rolePanel
	roleInset
	rolePopupPanel
	roleSurfaceBase
	roleSurfaceSubtle
	roleSubtleCardSurface
	roleHeaderDivider
)

func roleStyle(r ui.Reader[*theme.Tokens], role styleRole) s.Attr {
	return s.Dynamic(func() s.Attr {
		tok := r.Get()
		if tok == nil {
			return s.Attr{}
		}
		valid := tok.Recipes.ValidFor(tok)
		switch role {
		case roleCaption:
			if valid {
				return tok.Recipes.Caption
			}
			return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
		case roleMicroCaption:
			if valid {
				return tok.Recipes.MicroCaption
			}
			return s.Of(s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Tertiary))
		case rolePrimaryLabel:
			if valid {
				return tok.Recipes.PrimaryLabel
			}
			return s.Of(s.FontSize(tok.Typography.Label), s.TextColor(tok.Text.Primary))
		case roleDangerCaption:
			if valid {
				return tok.Recipes.DangerCaption
			}
			return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Status.Danger.Text))
		case roleSecondaryCaption:
			return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Secondary))
		case roleMutedCaption:
			if valid {
				return tok.Recipes.MutedCaption
			}
			return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
		case roleSecondaryLabel:
			return s.Of(s.FontSize(tok.Typography.Label), s.TextColor(tok.Text.Secondary))
		case rolePrimaryBody:
			return s.Of(s.FontSize(tok.Typography.Body), s.TextColor(tok.Text.Primary))
		case roleSecondaryBody:
			return s.Of(s.FontSize(tok.Typography.Body), s.TextColor(tok.Text.Secondary))
		case roleMutedBody:
			if valid {
				return tok.Recipes.MutedBody
			}
			return s.Of(s.FontSize(tok.Typography.Body), s.TextColor(tok.Text.Muted))
		case roleEditorInk:
			if valid {
				return tok.Recipes.EditorInk
			}
			return s.Of(
				s.TextColor(tok.Text.Primary),
				s.PlaceholderColor(tok.Text.Muted),
				s.CaretColor(tok.Text.Primary),
				s.SelectionColor(tok.Selection.TextSurface),
				s.Disabled(s.TextColor(tok.Disabled.Text), s.PlaceholderColor(tok.Disabled.Text)),
			)
		case roleLabelTip:
			if valid {
				return tok.Recipes.LabelTip
			}
			return s.Of(InverseFloatingStyle(*tok), s.MaxWidth(320), s.PaddingY(5), s.PaddingX(8),
				s.Radius(tok.Radius.Control), s.FontSize(tok.Typography.Label))
		case rolePanel:
			if valid {
				return tok.Recipes.Panel
			}
			return tok.PanelStyle()
		case roleInset:
			if valid {
				return tok.Recipes.Inset
			}
			return tok.InsetStyle()
		case rolePopupPanel:
			if valid {
				return tok.Recipes.PopupPanel
			}
			return tok.FloatingStyle()
		case roleSurfaceBase:
			if valid {
				return tok.Recipes.SurfaceBase
			}
			return s.Background(tok.Surface.Base)
		case roleSurfaceSubtle:
			if valid {
				return tok.Recipes.SurfaceSubtle
			}
			return s.Background(tok.Surface.Subtle)
		case roleSubtleCardSurface:
			return s.Of(
				s.Background(tok.Surface.Subtle),
				s.BorderWidth(theme.BorderWidthBase),
				s.BorderColor(tok.Border.Subtle),
				s.Radius(tok.Radius.Control),
			)
		case roleHeaderDivider:
			return s.Of(
				s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
				s.BorderColor(tok.Border.Separator),
			)
		default:
			return s.Attr{}
		}
	})
}

func CaptionSize(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.FontSize(func() float32 { return tokens.Get().Typography.Caption })
}

func LabelSize(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.FontSize(func() float32 { return tokens.Get().Typography.Label })
}

func MicroSize(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.FontSize(func() float32 { return tokens.Get().Typography.Micro })
}

func BodySize(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.FontSize(func() float32 { return tokens.Get().Typography.Body })
}

func MutedText(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.TextColor(func() s.Color { return tokens.Get().Text.Muted })
}

func PrimaryText(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.TextColor(func() s.Color { return tokens.Get().Text.Primary })
}

// TextColorOrPrimary keeps a reading legible when an optional color source
// has no visible ink. Preserve symbolic colors for native theme resolution.
func TextColorOrPrimary(tokens ui.Reader[*theme.Tokens], color func() s.Color) s.Attr {
	if color == nil {
		return PrimaryText(tokens)
	}
	return s.TextColor(func() s.Color {
		if c := color(); c.Themed() || (c.IsSet() && c.A != 0) {
			return c
		}
		return tokens.Get().Text.Primary
	})
}

func SecondaryText(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.TextColor(func() s.Color { return tokens.Get().Text.Secondary })
}

func TertiaryText(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.TextColor(func() s.Color { return tokens.Get().Text.Tertiary })
}

func DangerText(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.TextColor(func() s.Color { return tokens.Get().Status.Danger.Text })
}

func ControlRadius(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Radius(func() float32 { return tokens.Get().Radius.Control })
}

func MicroRadius(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Radius(func() float32 { return tokens.Get().Radius.Micro })
}

// Caption uses the supporting tone that also covers interactive surfaces.
func Caption(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return roleStyle(tokens, roleCaption)
}

func MicroCaption(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return roleStyle(tokens, roleMicroCaption)
}

func PrimaryLabel(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return roleStyle(tokens, rolePrimaryLabel)
}

func DangerCaption(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return roleStyle(tokens, roleDangerCaption)
}

func SecondaryCaption(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return roleStyle(tokens, roleSecondaryCaption)
}

func MutedCaption(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return roleStyle(tokens, roleMutedCaption)
}

func SecondaryLabel(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return roleStyle(tokens, roleSecondaryLabel)
}

func PrimaryBody(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return roleStyle(tokens, rolePrimaryBody)
}

func SecondaryBody(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return roleStyle(tokens, roleSecondaryBody)
}

// MutedBody styles body-sized supporting prose with Text.Muted.
func MutedBody(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return roleStyle(tokens, roleMutedBody)
}

// EditorInk applies theme text, placeholder, caret, selection, and disabled
// ink roles for native text input and editor surfaces.
func EditorInk(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return roleStyle(tokens, roleEditorInk)
}

// Panel applies the theme's precompiled Panel surface recipe.
func Panel(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return roleStyle(tokens, rolePanel)
}

// Inset applies the theme's precompiled Inset surface recipe.
func Inset(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return roleStyle(tokens, roleInset)
}

// FloatingSurface styles el as a floating popup surface using the theme's
// PopupPanel recipe and binds its ReduceTransparency-aware FloatingMaterial.
func FloatingSurface(el ui.Element, tokens ui.Reader[*theme.Tokens]) ui.Element {
	if !el.Valid() {
		return el
	}
	return el.Style(roleStyle(tokens, rolePopupPanel)).MaterialFunc(func() ui.Material {
		return tokens.Get().FloatingMaterial()
	})
}

// CodeFrame returns the bordered/rounded frame style for code blocks, code
// editors, and diff viewers, returning an empty attribute when frameless.
func CodeFrame(tokens ui.Reader[*theme.Tokens], frameless, compact bool) s.Attr {
	if frameless {
		return s.Attr{}
	}
	return s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		if tok == nil {
			return s.Attr{}
		}
		edge := tok.Border.Base
		if compact {
			edge = tok.Border.Subtle
		}
		return s.Of(
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(edge),
			s.Radius(tok.Radius.Card),
		)
	})
}

// HeaderDivider returns a 1-DIP bottom hairline divider styled from the active
// theme's Border.Separator role.
func HeaderDivider(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return roleStyle(tokens, roleHeaderDivider)
}

func DisabledText(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.TextColor(func() s.Color { return tokens.Get().Disabled.Text })
}

func SurfaceBase(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return roleStyle(tokens, roleSurfaceBase)
}

func SurfaceRaised(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Background(func() s.Color { return tokens.Get().Surface.Raised })
}

func SurfaceSubtle(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return roleStyle(tokens, roleSurfaceSubtle)
}

func SurfaceInset(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Background(func() s.Color { return tokens.Get().Surface.Inset })
}

func BorderBase(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.BorderColor(func() s.Color { return tokens.Get().Border.Base })
}

func BorderSubtle(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.BorderColor(func() s.Color { return tokens.Get().Border.Subtle })
}

func BorderHairline(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.BorderColor(func() s.Color { return tokens.Get().Border.Hairline })
}

func PanelRadius(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Radius(func() float32 { return tokens.Get().Radius.Panel })
}

func CardRadius(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Radius(func() float32 { return tokens.Get().Radius.Card })
}

func HairlineBorder(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Of(s.BorderWidth(theme.BorderWidthBase), BorderBase(tokens))
}

func SubtleBorder(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Of(s.BorderWidth(theme.BorderWidthBase), BorderSubtle(tokens))
}

func SubtleCardSurface(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return roleStyle(tokens, roleSubtleCardSurface)
}

func LabelTipStyle(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return roleStyle(tokens, roleLabelTip)
}

// IconWell returns a reactive tinted icon plinth styled from the active theme's
// IconWellStyle recipe.
func IconWell(tokens ui.Reader[*theme.Tokens], tint s.Color) s.Attr {
	return s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		if tok == nil {
			return s.Attr{}
		}
		return tok.IconWellStyle(TokenColor(tok, tint))
	})
}

// TaskTitleStyle styles a finite task or plan row title for a ui/status.State
// ordinal (0=Unknown, 1=Pending, 2=Running, 3=Done, 4=Failed).
func TaskTitleStyle(tok *theme.Tokens, state uint8) s.Attr {
	switch state {
	case 3: // status.Done
		return s.Of(
			s.FontSize(tok.Typography.Body),
			s.FontWeight(400),
			s.TextColor(tok.Text.Muted),
			s.Strikethrough(true),
		)
	case 2: // status.Running
		return s.Of(
			s.FontSize(tok.Typography.Body),
			s.FontWeight(500),
			s.TextColor(tok.Text.Primary),
			s.Strikethrough(false),
		)
	case 4: // status.Failed
		return s.Of(
			s.FontSize(tok.Typography.Body),
			s.FontWeight(400),
			s.TextColor(tok.Status.Danger.Text),
			s.Strikethrough(false),
		)
	default:
		return s.Of(
			s.FontSize(tok.Typography.Body),
			s.FontWeight(400),
			s.TextColor(tok.Text.Muted),
			s.Strikethrough(false),
		)
	}
}
