package markdown

import (
	"math"

	"github.com/egoist/mygo/ui/editor"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/syntax"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// applyReadingTypography keeps both reader entrypoints on the same scale.
// Ratios follow the 14 DIP baseline; native Markdown scales them with the body.
// Unset font and color roles still resolve against the current window theme.
func applyReadingTypography(th *nativemd.Theme, body float32) {
	const baseline float32 = 14
	th.FontSize, th.LineHeight = body, theme.LineHeightReading
	th.CodeSize, th.CodeLineHeight = 13/baseline, 1.5
	th.BlockSpacing, th.ItemSpacing, th.ListIndent = 12/baseline, 4/baseline, 24/baseline
	sizes := [6]float32{2, 22 / baseline, 18 / baseline, 16 / baseline, 1, 1}
	for i := range th.Headings {
		th.Headings[i].Size, th.Headings[i].Weight = sizes[i], 600
		th.Headings[i].Top, th.Headings[i].Bottom = 24/baseline, 8/baseline
	}
}

// editorThemeToCodeColors adapts an editor syntax palette to MyGo 1.0's
// markdown.CodeColors using directly resolved colors for the active appearance.
func editorThemeToCodeColors(active *editor.Theme) *nativemd.CodeColors {
	if active == nil {
		return nil
	}
	cc := &nativemd.CodeColors{Text: active.Text}
	for k := range syntax.TokenKinds {
		tok := active.Tokens[k]
		cc.Tokens[k] = nativemd.TokenStyle{
			// Editors fall back to text ink for zero-alpha tokens. Markdown
			// would paint a resolved transparent color literally.
			Color:  active.TokenColor(syntax.TokenKind(k)),
			Italic: tok.Italic,
			Bold:   tok.Bold,
		}
	}
	return cc
}

func sameCodeColors(a, b *nativemd.CodeColors) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

// sameNativeMarkdownTheme reports whether two native Markdown themes produce
// identical layout and fixed colors, ignoring TableMaxColumn (which is tracked
// separately when the stream settles).
func sameNativeMarkdownTheme(a, b nativemd.Theme) bool {
	if !sameCodeColors(a.CodeColors, b.CodeColors) {
		return false
	}
	a.CodeColors, b.CodeColors = nil, nil
	a.TableMaxColumn, b.TableMaxColumn = 0, 0
	return a == b
}

// finiteMarkdownTheme keeps invalid overrides out of both native typography
// and the comparable appearance key. Zero lets the native theme fill defaults.
func finiteMarkdownTheme(th nativemd.Theme) nativemd.Theme {
	normalize := func(values ...*float32) {
		for _, value := range values {
			if !((*value >= 0 || value == &th.InlineCodeMargin && *value >= -math.MaxFloat32) && *value <= math.MaxFloat32) {
				*value = 0
			}
		}
	}
	normalize(
		&th.FontSize, &th.LineHeight, &th.CodeLineHeight, &th.CodeSize,
		&th.InlineCodeSize, &th.InlineCodeMargin, &th.InlineCodePadding, &th.BlockSpacing, &th.ItemSpacing, &th.ListIndent,
		&th.QuoteBarWidth, &th.CodeBlockRadius, &th.CodeBlockPadding,
		&th.TableCellPadding[0], &th.TableCellPadding[1], &th.TableMaxColumn,
	)
	for i := range th.Headings {
		heading := &th.Headings[i]
		normalize(&heading.Size, &heading.Top, &heading.Bottom)
	}
	return th
}
