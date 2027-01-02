package themerecipe

import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ActiveTool preserves symbolic palette colors until native resolution.
func ActiveTool(tok *theme.Tokens, alpha float32) s.Attr {
	if tok == nil {
		return s.Attr{}
	}
	if tok.Traits.StrokeElevation {
		return s.Of(
			s.Background(s.Palette.Background),
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(s.Palette.Focus),
			s.TextColor(s.Palette.Focus),
		)
	}
	return s.Of(
		s.Background(s.Palette.Accent.Alpha(alpha)),
		s.TextColor(s.Palette.Accent),
	)
}

// InlineDiff fits both foregrounds against their final inline washes.
func InlineDiff(tok *theme.Tokens) theme.DiffTokens {
	if tok == nil {
		return theme.DiffTokens{}
	}
	out := tok.Diff
	if tok.Traits.FlatRestingSurfaces {
		out.AddedSurface = tok.InlineWash(tok.Status.Success)
		out.DeletedSurface = tok.Surface.Canvas.Mix(tok.Status.Danger.Mark, 0.30)
		out.AddedText = FitInk(out.AddedText, out.AddedSurface, theme.ContrastNormalText, tok.Text.Primary)
		out.DeletedText = FitInk(out.DeletedText, out.DeletedSurface, theme.ContrastNormalText, tok.Text.Primary)
	}
	return out
}

// DiffGutterWashes reproduces the native editor's row and gutter fills.
// Narrow colors mix opaque channels with separate alpha interpolation.
func DiffGutterWashes(bg, ink s.Color, dark bool) (line, gutter s.Color, alpha uint8) {
	lineT, gutterT := float32(0.12), float32(0.09)
	if dark {
		lineT, gutterT = 0.20, 0.15
	}
	mixBg, mixInk := bg, ink
	wide := bg.IsWide() || ink.IsWide()
	if !wide {
		mixBg = theme.WithAlpha8(bg, 255)
		mixInk = theme.WithAlpha8(ink, 255)
	}
	lineCol := mixBg.MixOklab(mixInk, lineT)
	gutterCol := mixBg.MixOklab(mixInk, gutterT)
	gutterA := gutterCol.A
	if !wide {
		gutterA = uint8(float32(bg.A)*(1-gutterT) + float32(ink.A)*gutterT + 0.5)
	}
	return lineCol, gutterCol, gutterA
}
