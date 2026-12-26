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
	b := quietIconBase()
	renderQuietIcon(b, label, glyph)
	return b
}

func quietIconBase() ui.Element {
	return button.StyleButton(ui.ButtonBase(), quietIconStyle).KeepFocus()
}

func renderQuietIcon[S ui.StringValue](b ui.Element, label S, glyph *ui.SVG) {
	readLabel, dyn, initLabel := readers.MemoString(label)
	if dyn {
		b.Label(readLabel).Tooltip(readLabel)
		button.RenderContent(b, readLabel, button.Options{Style: quietIconStyle, Icon: func() *ui.SVG { return glyph }})
		return
	}
	b.Label(initLabel).Tooltip(initLabel)
	button.RenderContent(b, initLabel, button.Options{Style: quietIconStyle, Icon: func() *ui.SVG { return glyph }})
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
	if !activeDyn && !initActive {
		return b
	}
	return styleActiveTool(b, readActive, alpha)
}

func styleActiveTool(b ui.Element, active func() bool, alpha float32) ui.Element {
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
