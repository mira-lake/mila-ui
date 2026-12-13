package workbench

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func wbCaptionSize(tokens ui.Reader[*theme.Tokens]) style.Attr {
	return style.FontSize(func() float32 { return tokens.Get().Typography.Caption })
}

func wbLabelSize(tokens ui.Reader[*theme.Tokens]) style.Attr {
	return style.FontSize(func() float32 { return tokens.Get().Typography.Label })
}

func wbBodySize(tokens ui.Reader[*theme.Tokens]) style.Attr {
	return style.FontSize(func() float32 { return tokens.Get().Typography.Body })
}

func wbPrimaryText(tokens ui.Reader[*theme.Tokens]) style.Attr {
	return style.TextColor(func() style.Color { return tokens.Get().Text.Primary })
}

func wbSecondaryText(tokens ui.Reader[*theme.Tokens]) style.Attr {
	return style.TextColor(func() style.Color { return tokens.Get().Text.Secondary })
}

func wbMutedText(tokens ui.Reader[*theme.Tokens]) style.Attr {
	return style.TextColor(func() style.Color { return tokens.Get().Text.Muted })
}

func wbControlRadius(tokens ui.Reader[*theme.Tokens]) style.Attr {
	return style.Radius(func() float32 { return tokens.Get().Radius.Control })
}
