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

// StyleActiveTool marks a checked code tool in its local appearance.
func StyleActiveTool(b ui.Element, alpha float32) ui.Element {
	return StyleActiveToolWhen(b, true, alpha)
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
	baseTokens := theme.TokensOf()
	b.Style(s.Dynamic(func() s.Attr {
		on := initActive
		if activeDyn {
			on = readActive()
		}
		if !on {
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

func constEmptyString() string { return "" }

func resolveColor(t *ui.Theme, c s.Color) s.Color {
	if t != nil && c.Themed() {
		return t.Resolve(c)
	}
	return c
}

var disabledSentinelStyle = s.Of(
	s.Position(s.Absolute),
	s.Left(0),
	s.Top(0),
	s.Width(0),
	s.Height(0),
	s.Disabled(s.Pose(s.Transform{SkewX: 45, SkewY: 45})),
)

func mountDisabledSentinel(host ui.Element) ui.Element {
	if !host.Valid() {
		return ui.Element{}
	}
	var sentinel ui.Element
	func() {
		defer func() { _ = recover() }()
		host.Children(func() {
			sentinel = ui.Box().
				Style(disabledSentinelStyle).
				PassThrough(true).
				IgnoreInput(true).
				AccessHidden(true).
				DimDisabled(false)
		})
	}()
	return sentinel
}

// sentinelDisabledNow reports whether host or any ancestor currently has native
// Disabled applied synchronously (before the next paint), without moving focus.
func sentinelDisabledNow(host, sentinel ui.Element) bool {
	if !host.Valid() || !sentinel.Valid() {
		return false
	}
	_, _, ok := sentinel.WindowToLocal(0, 0)
	return !ok
}
