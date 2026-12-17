package gallery

import (
	"math"

	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	textAreaAutoMinLines = 3
	textAreaAutoMaxLines = 8
	textAreaFixedLines   = 4
	textAreaSampleKey    = "textDiffSample2Before"
)

func textAreaOptions(id string, locale string) textarea.Options {
	o := textarea.Options{
		Label: prop.Str(galleryText(locale, "textAreaLabel")), Placeholder: prop.Str(galleryText(locale, "textAreaPlaceholder")),
		MinLines: textAreaAutoMinLines, MaxLines: textAreaAutoMaxLines,
	}
	if id == "textarea-fixed" {
		o.MinLines, o.MaxLines = textAreaFixedLines, textAreaFixedLines
	}
	return o
}

func textAreaSampleText(locale string) string {
	return galleryText(locale, textAreaSampleKey)
}

func textAreaAutoReservedHeight(tok *theme.Tokens) float32 {
	if tok == nil {
		return 0
	}
	lineH := float32(math.Ceil(float64(tok.Typography.Body * theme.LineHeightBody)))
	return float32(textAreaAutoMaxLines)*lineH + 2*theme.SpaceTight + 2*theme.BorderWidthBase
}
