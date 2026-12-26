package codechrome

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var quietIconStyle = button.Style{Variant: button.Quiet, Size: button.Compact, IconOnly: true}

// QuietTool builds a compact icon button that retains the current editor focus.
// Checked state, active styling and activation belong to the caller.
func QuietTool[S ui.StringValue](label S, glyph *ui.SVG) ui.Element {
	readLabel, dyn, initLabel := readers.MemoString(label)
	return buildQuietTool(readLabel, dyn, initLabel, glyph)
}

func buildQuietTool(readLabel func() string, dyn bool, initLabel string, glyph *ui.SVG) ui.Element {
	b := button.StyleButton(ui.ButtonBase(), quietIconStyle).KeepFocus()
	opts := button.Options{Style: quietIconStyle, Icon: func() *ui.SVG { return glyph }}
	if dyn {
		b.Label(readLabel).Tooltip(readLabel)
		button.RenderContent(b, readLabel, opts)
		return b
	}
	b.Label(initLabel).Tooltip(initLabel)
	button.RenderContent(b, initLabel, opts)
	return b
}

// StyleActiveToolWhen reactively marks a code tool as active while active holds.
// It uses symbolic theme palette tokens so it safely styles both container
// controls (buttons) and leaf elements (Text, text Link) without inserting
// child probe elements.
func StyleActiveToolWhen[V ui.BoolValue](b ui.Element, active V, alpha float32) ui.Element {
	if !b.Valid() {
		return b
	}
	readActive, activeDyn, initActive := readers.MemoBool(active)
	return styleActiveTool(b, readActive, activeDyn, initActive, alpha)
}

func styleActiveTool(b ui.Element, active func() bool, dyn, init bool, alpha float32) ui.Element {
	if !dyn && !init {
		return b
	}
	baseTokens := theme.TokensOf()
	b.Style(s.Dynamic(func() s.Attr {
		if !active() {
			return s.Attr{}
		}
		tok := baseTokens.Get()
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
	}))
	return b
}
