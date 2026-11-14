package markdown

import (
	"github.com/egoist/mygo/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// applyReadingTypography keeps both reader entrypoints on the same scale.
// Ratios follow the 14 DIP baseline; native Markdown scales them with the body.
// Unset font and color roles still resolve against the current window theme.
func applyReadingTypography(th *markdown.Theme, body float32) {
	th.FontSize, th.LineHeight = body, theme.LineHeightReading
	th.CodeSize, th.CodeLineHeight = 13/theme.FontBody, 1.5
	th.BlockSpacing, th.ItemSpacing, th.ListIndent = 12/theme.FontBody, 4/theme.FontBody, 24/theme.FontBody
	sizes := [6]float32{2, 22 / theme.FontBody, 18 / theme.FontBody, 16 / theme.FontBody, 1, 1}
	for i := range th.Headings {
		th.Headings[i].Size, th.Headings[i].Weight = sizes[i], 600
		th.Headings[i].Top, th.Headings[i].Bottom = 24/theme.FontBody, 8/theme.FontBody
	}
}
