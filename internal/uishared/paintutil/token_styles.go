package paintutil

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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
	return s.Of(CaptionSize(tokens), TertiaryText(tokens))
}

func MicroCaption(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Of(MicroSize(tokens), TertiaryText(tokens))
}

func PrimaryLabel(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Of(LabelSize(tokens), PrimaryText(tokens))
}

func DangerCaption(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Of(CaptionSize(tokens), DangerText(tokens))
}

func SecondaryCaption(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Of(CaptionSize(tokens), SecondaryText(tokens))
}

func MutedCaption(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Of(CaptionSize(tokens), MutedText(tokens))
}

func SecondaryLabel(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Of(LabelSize(tokens), SecondaryText(tokens))
}

func TertiaryLabel(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Of(LabelSize(tokens), TertiaryText(tokens))
}

func PrimaryBody(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Of(BodySize(tokens), PrimaryText(tokens))
}

func SecondaryBody(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Of(BodySize(tokens), SecondaryText(tokens))
}

func AccentText(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.TextColor(func() s.Color { return tokens.Get().Accent.Brand.Text })
}

func DisabledText(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.TextColor(func() s.Color { return tokens.Get().Disabled.Text })
}

func SurfaceBase(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Background(func() s.Color { return tokens.Get().Surface.Base })
}

func SurfaceRaised(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Background(func() s.Color { return tokens.Get().Surface.Raised })
}

func SurfaceSubtle(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Background(func() s.Color { return tokens.Get().Surface.Subtle })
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

func CardSurface(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		return s.Of(
			s.Background(tok.Surface.Raised),
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(tok.Border.Base),
			s.Radius(tok.Radius.Card),
		)
	})
}

func SubtleCardSurface(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		return s.Of(
			s.Background(tok.Surface.Subtle),
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(tok.Border.Subtle),
			s.Radius(tok.Radius.Control),
		)
	})
}

func LabelTipStyle(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		return s.Of(InverseFloatingStyle(*tok), s.MaxWidth(320), s.PaddingY(5), s.PaddingX(8),
			s.Radius(tok.Radius.Control), s.FontSize(tok.Typography.Label))
	})
}
