package markdowneditor

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func richBodyFont(tok theme.Tokens, bodySize float32) ui.Font {
	size := bodySize
	if !(size > 0 && size <= math.MaxFloat32) {
		size = tok.Typography.ReadingSize
	}
	return ui.Font{
		Family:     tok.Typography.ReadingFont,
		Size:       size,
		LineHeight: theme.LineHeightReading,
	}
}

// buildRichTheme maps semantic theme.Tokens onto a richtext.Theme matching
// ui/markdown's heading ratios and reading rhythm without raw color literals or
// ad-hoc alpha derivations.
func buildRichTheme(tok theme.Tokens) *richtext.Theme {
	const baseline float32 = 14

	codeBg := tok.Surface.Inset
	codeBlockBg := tok.Surface.Inset
	switch tok.Mode {
	case theme.AppearanceBlack:
		// OLED resting surfaces collapse to pure black; Selection.Surface
		// gives inline code and code blocks restrained neutral separation.
		codeBg = tok.Selection.Surface
		codeBlockBg = tok.Selection.Surface
	case theme.AppearanceLight:
		// In Light mode Surface.Inset sits very close to Surface.Base;
		// Surface.Hover gives inline code pills and code blocks crisp, calm
		// contrast on both framed Raised paper and frameless Base panels.
		codeBg = tok.Surface.Hover
		codeBlockBg = tok.Surface.Hover
	}

	quoteBar := tok.Border.Base
	if tok.Mode == theme.AppearanceBlack || tok.HighContrast {
		quoteBar = tok.Border.Control
	}

	th := &richtext.Theme{
		Text:                tok.Text.Primary,
		Muted:               tok.Text.Muted,
		Link:                tok.Action.InlineText,
		Caret:               tok.Focus.Ring,
		Selection:           tok.Selection.TextSurface,
		CodeFont:            tok.Typography.MonoFont,
		CodeSize:            13 / baseline,
		Code:                tok.Text.Primary,
		CodeBackground:      codeBg,
		CodeBlockBackground: codeBlockBg,
		CodeBlockRadius:     0.4,
		CodeBlockPadding:    [2]float32{0.85, 0.65},
		ParagraphSpacing:    12 / baseline,
		Indent:              24 / baseline,
		Marker:              tok.Text.Secondary,
		Checkbox:            tok.Action.Primary,
		Checkmark:           tok.Action.OnPrimary,
		QuoteBar:            quoteBar,
		QuoteText:           tok.Text.Secondary,
		QuoteBarWidth:       3,
	}

	// Heading ratios mirror ui/markdown/typography.go against the 14 DIP baseline.
	// richtext multiplies HeadingStyle.Top by HeadingStyle.Size, so divide by size
	// to keep top spacing consistent in body ems.
	sizes := [6]float32{2, 22 / baseline, 18 / baseline, 16 / baseline, 1, 1}
	leadings := [6]float32{1.25, 1.3, 1.35, 1.4, 1.45, 1.45}
	for i, size := range sizes {
		th.Headings[i] = richtext.HeadingStyle{
			Size:       size,
			Weight:     600,
			Color:      tok.Text.Primary,
			Top:        (24 / baseline) / size,
			Bottom:     8 / baseline,
			LineHeight: leadings[i],
		}
	}
	return th
}
