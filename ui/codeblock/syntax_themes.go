package codeblock

import (
	"github.com/mira-lake/mila-ui/internal/uikernel/codeblockcore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// CodeStyle selects a shared code palette independently of its language.
// Empty follows the active preset via theme.SyntaxSchemeFor. Unknown values
// fall back to CodeStyleMila. Palette color tables live in
// internal/uikernel/codeblockcore.
type CodeStyle string

const (
	// CodeStyleAuto selects the syntax palette paired with the active preset via theme.SyntaxSchemeFor.
	CodeStyleAuto CodeStyle = ""
	// CodeStyleMila selects the default Mila syntax palette.
	CodeStyleMila CodeStyle = "mila"
	// CodeStyleClassic selects the classic high-legibility IDE syntax palette.
	CodeStyleClassic CodeStyle = "classic"
	// CodeStyleCatppuccin selects the Catppuccin syntax palette.
	CodeStyleCatppuccin CodeStyle = "catppuccin"
	// CodeStyleGitHub selects the GitHub syntax palette.
	CodeStyleGitHub CodeStyle = "github"
	// CodeStyleTokyoNight selects the Tokyo Night syntax palette.
	CodeStyleTokyoNight CodeStyle = "tokyo-night"
	// CodeStyleDracula selects the Dracula syntax palette.
	CodeStyleDracula CodeStyle = "dracula"
)

// CodeStyles returns the built-in code styles in display order as a caller-owned slice.
func CodeStyles() []CodeStyle {
	builtIn := codeblockcore.BuiltInStyles()
	out := make([]CodeStyle, len(builtIn))
	for i, st := range builtIn {
		out[i] = CodeStyle(st)
	}
	return out
}

// ResolveStyle normalizes unknown and empty styles to CodeStyleMila.
func ResolveStyle(style CodeStyle) CodeStyle {
	return CodeStyle(codeblockcore.ResolveStyle(codeblockcore.Style(style)))
}

// ResolveStyleFor selects the preset's paired syntax palette for CodeStyleAuto
// by delegating to theme.SyntaxSchemeFor, mapping automatic schemes across
// CodeStyleMila, CodeStyleClassic, CodeStyleCatppuccin, CodeStyleGitHub,
// CodeStyleTokyoNight, and CodeStyleDracula.
func ResolveStyleFor(style CodeStyle, preset theme.PresetID) CodeStyle {
	return resolveStyleForScheme(style, theme.SyntaxSchemeFor(preset))
}

func resolveStyleForScheme(style CodeStyle, scheme theme.SyntaxScheme) CodeStyle {
	return CodeStyle(codeblockcore.ResolveStyleForScheme(codeblockcore.Style(style), codeblockcore.SyntaxScheme(scheme)))
}
