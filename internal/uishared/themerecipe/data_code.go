package themerecipe

import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/internal/uikernel/codeblockcore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// CodeHighlightPlan holds the static line-highlight render path, colors, and
// locate-pulse colors for a code block.
type CodeHighlightPlan struct {
	// DrawGutterMarks reports whether static highlights render as gutter marks
	// rather than full-line washes.
	DrawGutterMarks bool
	// GutterMark is the static highlight ink when DrawGutterMarks is true.
	GutterMark s.Color
	// LineWash is the static highlight wash when DrawGutterMarks is false.
	LineWash s.Color
	// PulseBase is the base ink for locate-arrival pulses.
	PulseBase s.Color
	// PulseWash supplies the target alpha ceiling for locate-arrival pulses.
	PulseWash s.Color
}

// CodeHighlight resolves static line-highlight mode and locate-pulse colors
// for a code block surface.
func CodeHighlight(tok *theme.Tokens, hasHighlights, hasCustomTheme bool, style codeblockcore.Style, colorMode codeblockcore.ColorMode) CodeHighlightPlan {
	if tok == nil {
		return CodeHighlightPlan{}
	}
	shade := tok.Accent.Blue.SurfacePressed
	markLines := codeblockcore.UseGutterMarks(hasHighlights, hasCustomTheme, style, colorMode, tok.Traits.FlatRestingSurfaces)
	if tok.Traits.FlatRestingSurfaces {
		shade = tok.Selection.TextSurface
		if markLines {
			shade = tok.Focus.Ring
		}
	}
	pulseBase := tok.Accent.Blue.Mark
	pulseWash := tok.Accent.Blue.SurfacePressed
	switch {
	case tok.Mode == theme.AppearanceLight:
		pulseWash = tok.Selection.SurfacePressed
	case tok.Traits.FlatRestingSurfaces:
		pulseBase, pulseWash = tok.Focus.Ring, tok.Selection.TextSurface
	}
	if markLines {
		return CodeHighlightPlan{
			DrawGutterMarks: true,
			GutterMark:      shade,
			PulseBase:       pulseBase,
			PulseWash:       pulseWash,
		}
	}
	return CodeHighlightPlan{
		LineWash:  shade,
		PulseBase: pulseBase,
		PulseWash: pulseWash,
	}
}

// CodeSyntaxChromeAlpha derives selection and scrollbar colors for a named
// syntax face from its resolved accent and text inks.
func CodeSyntaxChromeAlpha(accent, text s.Color) (selection, scrollbar s.Color) {
	return theme.WithAlpha8(accent, codeblockcore.SelectionAlpha),
		theme.WithAlpha8(text, codeblockcore.ScrollbarAlpha)
}

// CodeChromeAccentStates derives hover and pressed accent inks for a code
// chrome face.
func CodeChromeAccentStates(accent, text s.Color) (hover, pressed s.Color) {
	return accent.Mix(text, .1), accent.Mix(text, .2)
}

// CodeReadableInk shifts c toward ink in fixed steps until normal-text contrast
// against background is met, falling back to ink or a contrast pole.
func CodeReadableInk(c, background, ink s.Color) s.Color {
	for range 25 {
		if theme.ContrastRatio(c, background) >= theme.ContrastNormalText {
			return c
		}
		c = c.Mix(ink, .08)
	}
	if theme.ContrastRatio(ink, background) >= theme.ContrastNormalText {
		return ink
	}
	return theme.ContrastPole(background)
}

// DiffWordOverlay returns the word-level diff overlay tint for tone.
func DiffWordOverlay(tok *theme.Tokens, tone theme.Tone) s.Color {
	if tok != nil && tok.Traits.FlatRestingSurfaces {
		return theme.WithAlpha8(tone.Mark, 64)
	}
	return tone.SurfacePressed
}

// DiffStatsPendingInks returns the resting and bright inks for pending cells in
// the five-cell diff statistics bar.
func DiffStatsPendingInks(tok *theme.Tokens) (resting, bright s.Color) {
	if tok == nil {
		return s.Color{}, s.Color{}
	}
	if tok.Traits.FlatRestingSurfaces && !tok.HighContrast {
		return tok.Border.Strong, tok.Text.Secondary
	}
	return tok.Border.Base, tok.Border.Strong
}
