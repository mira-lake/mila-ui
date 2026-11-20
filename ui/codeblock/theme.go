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
)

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
// Classic adapts VS Code's Light+/Dark+ colors; Catppuccin adapts Latte/Mocha.
// Colors map to MyGo's token classes, not TextMate scopes or semantic tokens.
// Small token text is adjusted to at least 4.5:1 against the code surface.
func CodeThemeFor(t *ui.Theme, style CodeStyle) *editor.Theme {
	style = ResolveStyle(style)
	return codeThemeFromFace(ApplyFace(t, style, t.Dark), style)
}

func codeThemeFromFace(face *ui.Theme, style CodeStyle) *editor.Theme {
	code := editor.DefaultTheme(face)
	code.Background, code.LineNumber = face.Background, face.TextMuted
	if style == CodeStyleMila {
		if theme.ModeOf(face) == theme.AppearanceBlack {
			// Nonzero transparent ink bypasses the SDK's default caret-row
			// tint while leaving native caller-supplied line backgrounds visible.
			code.ActiveLine = ui.Color{R: 1}
		}
		if !face.Dark {
			code.Tokens[editor.TokenFunction].Color = ui.Hex("#7842cc")
			code.Tokens[editor.TokenMeta].Color = ui.Hex("#7842cc")
			code.Tokens[editor.TokenComment].Color = ui.Hex("#626b75")
			code.Tokens[editor.TokenInvalid].Color = ui.Hex("#c8202b")
		}
		return code
	}
	var colors [25]string
	if style == CodeStyleClassic {
		if face.Dark {
			colors = [25]string{"#d4d4d4", "#c586c0", "#4ec9b0", "#dcdcaa", "#9cdcfe", "#9cdcfe", "#4fc1ff", "#b5cea8", "#ce9178", "#d7ba7d", "#d16969", "#6a9955", "#d4d4d4", "#d4d4d4", "#569cd6", "#9cdcfe", "#c586c0", "#569cd6", "", "", "#6a9fc3", "#ce9178", "#b5cea8", "#f48771", "#f48771"}
		} else {
			colors = [25]string{"#000000", "#0000ff", "#267f99", "#795e26", "#001080", "#001080", "#0070c1", "#098658", "#a31515", "#ee0000", "#811f3f", "#008000", "#000000", "#000000", "#800000", "#d70000", "#0000ff", "#0000ff", "", "", "#0451a5", "#a31515", "#098658", "#cd3131", "#cd3131"}
		}
	} else if face.Dark {
		colors = [25]string{"#cdd6f4", "#cba6f7", "#f9e2af", "#89b4fa", "#cdd6f4", "#b4befe", "#fab387", "#fab387", "#a6e3a1", "#f5c2e7", "#f5c2e7", "#9399b2", "#89dceb", "#9399b2", "#cba6f7", "#f9e2af", "#fab387", "#89b4fa", "", "", "#74c7ec", "#a6e3a1", "#a6e3a1", "#f38ba8", "#f38ba8"}
	} else {
		colors = [25]string{"#4c4f69", "#8839ef", "#df8e1d", "#1e66f5", "#4c4f69", "#7287fd", "#fe640b", "#fe640b", "#40a02b", "#ea76cb", "#ea76cb", "#7c7f93", "#04a5e5", "#7c7f93", "#8839ef", "#df8e1d", "#fe640b", "#1e66f5", "", "", "#209fb5", "#40a02b", "#40a02b", "#d20f39", "#d20f39"}
	}
	for kind, hex := range colors {
		if hex != "" {
			code.Tokens[kind].Color = codeReadable(ui.Hex(hex), code.Background, face.Text)
		}
	}
	return code
}

// ResolveStyle normalizes unknown and empty styles to CodeStyleMila.
func ResolveStyle(style CodeStyle) CodeStyle {
	switch style {
	case CodeStyleClassic, CodeStyleCatppuccin:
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
	if dark != parent.Dark {
		base := theme.Theme(dark)
		base.Font, base.FontSize, base.Spacing, base.Radius = parent.Font, parent.FontSize, parent.Spacing, parent.Radius
		base.TooltipDelay = parent.TooltipDelay
		base.FocusRingWidth, base.FocusRingOffset, base.ScrollbarWidth = parent.FocusRingWidth, parent.FocusRingOffset, parent.ScrollbarWidth
		face = *base
	}
	face.Dark = dark
	switch style {
	case CodeStyleClassic:
		if dark {
			face.Background, face.Surface, face.SurfaceHover, face.SurfacePressed = ui.Hex("#1e1e1e"), ui.Hex("#252526"), ui.Hex("#333333"), ui.Hex("#3c3c3c")
			face.Text, face.TextMuted, face.Border, face.Accent = ui.Hex("#d4d4d4"), ui.Hex("#a3a3a3"), ui.Hex("#454545"), ui.Hex("#6cb6ff")
		} else {
			face.Background, face.Surface, face.SurfaceHover, face.SurfacePressed = ui.Hex("#ffffff"), ui.Hex("#f3f3f3"), ui.Hex("#e8e8e8"), ui.Hex("#dedede")
			face.Text, face.TextMuted, face.Border, face.Accent = ui.Hex("#000000"), ui.Hex("#616161"), ui.Hex("#cecece"), ui.Hex("#005fb8")
		}
	case CodeStyleCatppuccin:
		if dark {
			face.Background, face.Surface, face.SurfaceHover, face.SurfacePressed = ui.Hex("#1e1e2e"), ui.Hex("#313244"), ui.Hex("#45475a"), ui.Hex("#585b70")
			face.Text, face.TextMuted, face.Border, face.Accent = ui.Hex("#cdd6f4"), ui.Hex("#a6adc8"), ui.Hex("#45475a"), ui.Hex("#89b4fa")
		} else {
			face.Background, face.Surface, face.SurfaceHover, face.SurfacePressed = ui.Hex("#eff1f5"), ui.Hex("#e6e9ef"), ui.Hex("#dce0e8"), ui.Hex("#ccd0da")
			face.Text, face.TextMuted, face.Border, face.Accent = ui.Hex("#4c4f69"), ui.Hex("#6c6f85"), ui.Hex("#bcc0cc"), ui.Hex("#1e66f5")
		}
	default:
		face.Background = theme.PaletteFor(&face).Inset
		return &face
	}
	face.AccentHover, face.AccentPressed = face.Accent.Mix(face.Text, .1), face.Accent.Mix(face.Text, .2)
	face.AccentText, face.InactiveAccent, face.Focus = ui.Hex("#ffffff"), face.Accent, face.Accent
	face.Selection, face.Scrollbar = face.Accent.Alpha(.25), face.Text.Alpha(.2)
	face.Inverse, face.InverseText = ui.Color{}, ui.Color{}
	return &face
}

func codeReadable(color, background, ink ui.Color) ui.Color {
	bg := theme.RelativeLuminance(background)
	for range 24 {
		fg := theme.RelativeLuminance(color)
		if (max(fg, bg)+.05)/(min(fg, bg)+.05) >= 4.5 {
			break
		}
		color = color.Mix(ink, .08)
	}
	return color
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
			face.Background = theme.Colors(dark).Inset
		}
		for i, field := range []*ui.Color{&face.Background, &face.Text, &face.TextMuted, &face.Accent, &face.Selection} {
			if key.custom[i] != (ui.Color{}) {
				*field = key.custom[i]
			}
		}
		if custom != nil {
			face.Focus = face.Accent
		}
		s.themeKey, s.face, s.theme = key, face, codeThemeFromFace(face, key.style)
	}
	if custom != nil {
		return s.face, custom
	}
	return s.face, s.theme
}
