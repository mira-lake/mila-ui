package modelpicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func modelLabelStyle(tokens ui.Reader[*theme.Tokens], disabled bool) s.Attr {
	if disabled {
		return s.Of(paintutil.LabelSize(tokens), paintutil.MutedText(tokens))
	}
	return paintutil.PrimaryLabel(tokens)
}

func captionMuted(tok *theme.Tokens) s.Attr {
	return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
}
