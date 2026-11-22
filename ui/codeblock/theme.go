package codeblock

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// CodeStyle selects a shared code palette, independently of its language.
// Empty and unknown values use CodeStyleMila.
type CodeStyle string

const (
	CodeStyleMila       CodeStyle = "mila"
	CodeStyleClassic    CodeStyle = "classic"
	CodeStyleCatppuccin CodeStyle = "catppuccin"
	CodeStyleGitHub     CodeStyle = "github"
	CodeStyleTokyoNight CodeStyle = "tokyo-night"
	CodeStyleDracula    CodeStyle = "dracula"
)

// CodeStyles returns the built-in code styles in display order as a caller-owned slice.
func CodeStyles() []CodeStyle {
	return []CodeStyle{CodeStyleMila, CodeStyleClassic, CodeStyleCatppuccin, CodeStyleGitHub, CodeStyleTokyoNight, CodeStyleDracula}
}

// CodeColorMode chooses the appearance of one code surface, without changing
// its window. Empty and unknown values follow the enclosing UI theme.
type CodeColorMode string

const (
	CodeColorAuto  CodeColorMode = ""
	CodeColorLight CodeColorMode = "light"
	CodeColorDark  CodeColorMode = "dark"
)

// CodeTheme returns the shared Mila code palette. The result belongs to the
// caller and may be supplied to a native editor or diff.
func CodeTheme(t *ui.Theme) *editor.Theme { return CodeThemeFor(t, CodeStyleMila) }

// CodeThemeFor returns a caller-owned native code theme for a style and window appearance.
// The IDE palettes adapt their upstream colors to MyGo's token classes.
// Small token text is adjusted to at least 4.5:1 against the code surface.
func CodeThemeFor(t *ui.Theme, style CodeStyle) *editor.Theme {
	style = ResolveStyle(style)
	return codeThemeFromFace(ApplyFace(t, style, t.Dark), style)
}

// ResolveStyle normalizes unknown and empty styles to CodeStyleMila.
func ResolveStyle(style CodeStyle) CodeStyle {
	switch style {
	case CodeStyleMila, CodeStyleClassic, CodeStyleCatppuccin, CodeStyleGitHub, CodeStyleTokyoNight, CodeStyleDracula:
		return style
	default:
		return CodeStyleMila
	}
}

// ApplyFace returns a copy of parent with the selected code palette and mode.
// Host geometry and typography are preserved. Native menus, find controls and
// tooltips inherit the returned theme; parent is never modified.
func ApplyFace(parent *ui.Theme, style CodeStyle, dark bool) *ui.Theme {
	face := *parent
	highContrast := theme.TokensFor(parent).HighContrast
	if dark != parent.Dark {
		base := theme.Theme(dark)
		if highContrast {
			mode := theme.AppearanceLight
			if dark {
				mode = theme.AppearanceDark
			}
			base = theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: true}).Theme
		}
		base.Font, base.FontSize, base.Spacing, base.Radius = parent.Font, parent.FontSize, parent.Spacing, parent.Radius
		base.TooltipDelay = parent.TooltipDelay
		base.FocusRingWidth, base.FocusRingOffset, base.ScrollbarWidth = parent.FocusRingWidth, parent.FocusRingOffset, parent.ScrollbarWidth
		face = *base
	}
	face.Dark = dark
	if palette := syntaxPaletteFor(style, dark); palette != nil {
		palette.applyFace(&face)
	} else {
		tok := theme.TokensFor(&face)
		face.Background = tok.Surface.Inset
		face.Surface = tok.Surface.Base
		if highContrast {
			applyCodeChromeInk(&face)
		}
	}
	if highContrast {
		applyHighContrastFace(&face)
	}
	return &face
}

type codeThemeKey struct {
	window    ui.Theme
	style     CodeStyle
	mode      CodeColorMode
	custom    [5]ui.Color
	hasCustom bool
}

// AppearanceState caches one reading or editing surface's local UI and syntax
// palettes. Retain it with the original code surface rather than sharing it
// across independently styled controls.
type AppearanceState struct {
	themeKey codeThemeKey
	face     *ui.Theme
	theme    *editor.Theme
}

// Resolve returns palettes scoped to parent, style, mode and custom colors.
// Custom backgrounds determine the local dark/light mode; translucent colors
// are evaluated over parent.Background. A supplied custom syntax theme is
// returned unchanged; its chrome colors are cached by value so in-place updates
// reach native toolbars and find controls.
func (s *AppearanceState) Resolve(parent *ui.Theme, style CodeStyle, mode CodeColorMode, custom *editor.Theme) (*ui.Theme, *editor.Theme) {
	key := codeThemeKey{window: *parent, style: ResolveStyle(style), mode: mode}
	if custom != nil {
		key.hasCustom = true
		key.custom = [5]ui.Color{custom.Background, custom.Text, custom.LineNumber, custom.Cursor, custom.Selection}
	}
	if s.theme == nil || s.themeKey != key {
		dark := parent.Dark
		switch mode {
		case CodeColorLight:
			dark = false
		case CodeColorDark:
			dark = true
		}
		// Use the visible surface, rather than raw RGB or an opacity cutoff.
		if key.custom[0].A > 0 {
			dark = theme.RelativeLuminance(key.custom[0].Over(parent.Background)) < .179
		}
		face := ApplyFace(parent, key.style, dark)
		// An explicit dark preset keeps its own surface on an OLED window.
		if mode == CodeColorDark && key.style == CodeStyleMila {
			face.Background = theme.TokensFor(theme.Theme(dark)).Surface.Inset
		}
		if custom != nil {
			highContrast := theme.TokensFor(face).HighContrast
			for i, field := range []*ui.Color{&face.Background, &face.Text, &face.TextMuted, &face.Accent, &face.Selection} {
				if key.custom[i] != (ui.Color{}) {
					*field = key.custom[i]
				}
			}
			face.Focus = face.Accent
			if highContrast {
				face.Scrollbar = face.TextMuted
			}
		}
		s.themeKey, s.face, s.theme = key, face, codeThemeFromFace(face, key.style)
	}
	if custom != nil {
		return s.face, custom
	}
	return s.face, s.theme
}
