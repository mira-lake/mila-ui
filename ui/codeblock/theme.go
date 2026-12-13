package codeblock

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/codeblockcore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// CodeStyle selects a shared code palette, independently of its language.
// Empty follows the active preset. Unknown values use CodeStyleMila.
type CodeStyle string

const (
	// CodeStyleAuto selects the syntax palette paired with the active preset.
	CodeStyleAuto       CodeStyle = ""
	CodeStyleMila       CodeStyle = "mila"
	CodeStyleClassic    CodeStyle = "classic"
	CodeStyleCatppuccin CodeStyle = "catppuccin"
	CodeStyleGitHub     CodeStyle = "github"
	CodeStyleTokyoNight CodeStyle = "tokyo-night"
	CodeStyleDracula    CodeStyle = "dracula"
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
	if t == nil {
		t = theme.Theme(false)
	}
	style = resolveStyleForScheme(style, theme.TokensFor(t).SyntaxScheme)
	return codeThemeFromFace(ApplyFace(t, style, t.Dark), style)
}

// ResolveStyle normalizes unknown and empty styles to CodeStyleMila.
func ResolveStyle(style CodeStyle) CodeStyle {
	return CodeStyle(codeblockcore.ResolveStyle(codeblockcore.Style(style)))
}

// ResolveStyleFor selects the preset's paired syntax palette for the automatic style.
func ResolveStyleFor(style CodeStyle, preset theme.PresetID) CodeStyle {
	return resolveStyleForScheme(style, theme.SyntaxSchemeFor(preset))
}

func resolveStyleForScheme(style CodeStyle, scheme theme.SyntaxScheme) CodeStyle {
	return CodeStyle(codeblockcore.ResolveStyleForScheme(codeblockcore.Style(style), codeblockcore.SyntaxScheme(scheme)))
}

// ApplyFace returns a copy of parent with the selected code palette and mode.
// Host geometry and typography are preserved. Native menus, find controls and
// tooltips inherit the returned theme; parent is never modified.
func ApplyFace(parent *ui.Theme, style CodeStyle, dark bool) *ui.Theme {
	if parent == nil {
		parent = theme.Theme(dark)
	}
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
	if !applyNamedSyntaxFace(&face, style, dark) {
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
	if dark != parent.Dark {
		setScrollbarColors(&face, parent, highContrast)
	}
	return &face
}

func setScrollbarColors(face, parent *ui.Theme, highContrast bool) {
	tok := theme.TokensFor(face)
	st := parent.ScrollbarStyle
	st.Track = s.Transparent
	st.Thumb, st.Hover, st.Active = face.Scrollbar, tok.Border.Strong, tok.Text.Muted
	if highContrast {
		st.Thumb, st.Hover, st.Active = tok.Text.Muted, tok.Text.Secondary, tok.Text.Primary
	}
	face.ScrollbarStyle = st
}

type codeThemeKey struct {
	options   theme.AppearanceOptions
	window    ui.Theme
	style     CodeStyle
	mode      CodeColorMode
	custom    [5]s.Color
	hasCustom bool
}

// AppearanceState caches one reading or editing surface's local UI and syntax
// palettes. Retain it with the original code surface rather than sharing it
// across independently styled controls.
type AppearanceState struct {
	themeKey       codeThemeKey
	local          theme.Appearance
	theme          *editor.Theme
	rawCustom      editor.Theme
	customParent   ui.Theme
	resolvedCustom *editor.Theme
}

// Resolve returns a shallow appearance snapshot and a syntax palette scoped to
// the active theme scope via theme.TokensOf(), style, mode and custom colors.
// Under window-level theme.Adopt, Resolve tracks window appearance changes
// reactively; inside a subtree theme.WithAppearance / theme.WithTokens scope,
// capture tok := theme.TokensOf() once in the component body and call
// ResolveFor(tok.Get(), ...) inside reactive memos, effects, or style bindings.
// Bare ui.Themed scopes inherit their mount-time theme without reactive updates
// on later signal changes, so consumers under a dynamic bare ui.Themed scope
// should pass the observed theme or tokens into ResolveFor or ResolveAppearance
// (as CodeBlock does via its paint probe).
func (st *AppearanceState) Resolve(style CodeStyle, mode CodeColorMode, custom *editor.Theme) (theme.Appearance, *editor.Theme) {
	return st.ResolveFor(theme.TokensOf().Get(), style, mode, custom)
}

// ResolveFor returns a shallow appearance snapshot and a syntax palette scoped
// to tok, style, mode and custom colors. Custom backgrounds (including symbolic
// style.Palette and style.LightDark colors resolved against the parent theme)
// determine the local dark/light mode; translucent colors are evaluated over
// the resolved parent background. A concrete custom syntax theme is returned
// unchanged; when a custom syntax theme contains symbolic colors, a resolved
// copy is returned without mutating the caller's value. Its chrome colors are
// cached by value so in-place updates reach native toolbars and find controls.
// Safe to call outside a window and with a nil receiver or nil tok.
func (st *AppearanceState) ResolveFor(tok *theme.Tokens, style CodeStyle, mode CodeColorMode, custom *editor.Theme) (theme.Appearance, *editor.Theme) {
	if tok == nil {
		tok = theme.TokensPtrFor(theme.Theme(false))
	}
	parent := tok.Native
	if parent == nil {
		parent = theme.Theme(tok.Mode != theme.AppearanceLight)
	}
	options := theme.AppearanceOptions{
		Mode:          tok.Mode,
		Radius:        tok.Radius.Style,
		PanelMaterial: tok.PanelMaterial,
		Tint:          tok.DefaultTint,
		HighContrast:  tok.HighContrast,
		Typography: theme.TypographyOptions{
			UIFont:   tok.Typography.UIFont,
			MonoFont: tok.Typography.MonoFont,
			BaseSize: tok.Typography.Body,
		},
	}
	if parent.Dark {
		options.DarkPreset = tok.Preset
	} else {
		options.LightPreset = tok.Preset
	}
	return st.resolveWith(parent, options, tok.Surface.Overlay, style, mode, custom)
}

// ResolveAppearance returns a shallow appearance snapshot and a syntax palette
// scoped to an explicit outer Appearance (preserving paired light/dark presets,
// panel material, and overlay updates), style, mode and custom colors. Safe to
// call outside a window and with a nil receiver or zero outer appearance.
func (st *AppearanceState) ResolveAppearance(outer theme.Appearance, style CodeStyle, mode CodeColorMode, custom *editor.Theme) (theme.Appearance, *editor.Theme) {
	if outer.Theme == nil {
		return st.ResolveFor(nil, style, mode, custom)
	}
	return st.resolveWith(outer.Theme, outer.Options, outer.Overlay, style, mode, custom)
}

func resolveSymbolicColor(parent *ui.Theme, c s.Color) s.Color {
	if c == (s.Color{}) || !c.Themed() || parent == nil {
		return c
	}
	return parent.Resolve(c)
}

func editorThemeHasSymbolic(ct *editor.Theme) bool {
	if ct == nil {
		return false
	}
	for _, c := range [...]s.Color{
		ct.Background, ct.Text, ct.LineNumber, ct.ActiveLineNumber, ct.ActiveLine,
		ct.Selection, ct.InactiveSelection, ct.Cursor, ct.MatchingBracket,
		ct.Match, ct.CurrentMatch, ct.Occurrence,
		ct.IndentGuide, ct.ActiveIndentGuide, ct.WrapGuide, ct.Whitespace,
		ct.Error, ct.Warning, ct.Info, ct.Hint,
		ct.Added, ct.Deleted, ct.Modified,
	} {
		if c.Themed() {
			return true
		}
	}
	for i := range ct.Tokens {
		if ct.Tokens[i].Color.Themed() {
			return true
		}
	}
	return false
}

func resolveEditorTheme(parent *ui.Theme, ct *editor.Theme) *editor.Theme {
	out := *ct
	res := func(c *s.Color) {
		if c.Themed() {
			*c = parent.Resolve(*c)
		}
	}
	res(&out.Background)
	res(&out.Text)
	res(&out.LineNumber)
	res(&out.ActiveLineNumber)
	res(&out.ActiveLine)
	res(&out.Selection)
	res(&out.InactiveSelection)
	res(&out.Cursor)
	res(&out.MatchingBracket)
	res(&out.Match)
	res(&out.CurrentMatch)
	res(&out.Occurrence)
	res(&out.IndentGuide)
	res(&out.ActiveIndentGuide)
	res(&out.WrapGuide)
	res(&out.Whitespace)
	res(&out.Error)
	res(&out.Warning)
	res(&out.Info)
	res(&out.Hint)
	res(&out.Added)
	res(&out.Deleted)
	res(&out.Modified)
	for i := range out.Tokens {
		res(&out.Tokens[i].Color)
	}
	return &out
}

func (st *AppearanceState) resolveWith(
	parent *ui.Theme,
	options theme.AppearanceOptions,
	parentOverlay s.Color,
	style CodeStyle,
	mode CodeColorMode,
	custom *editor.Theme,
) (theme.Appearance, *editor.Theme) {
	if st == nil {
		var tmp AppearanceState
		return tmp.resolveWith(parent, options, parentOverlay, style, mode, custom)
	}
	if parent == nil {
		parent = theme.Theme(false)
	}
	parentBg := resolveSymbolicColor(parent, parent.Background)
	key := codeThemeKey{window: *parent, options: options, style: style, mode: mode}
	if custom != nil {
		key.hasCustom = true
		key.custom = [5]s.Color{
			resolveSymbolicColor(parent, custom.Background),
			resolveSymbolicColor(parent, custom.Text),
			resolveSymbolicColor(parent, custom.LineNumber),
			resolveSymbolicColor(parent, custom.Cursor),
			resolveSymbolicColor(parent, custom.Selection),
		}
	}
	if st.theme == nil || st.themeKey != key {
		var dark bool
		if key.custom[0].A > 0 && (isWideColor(key.custom[0]) || isWideColor(parentBg)) {
			// Use the visible surface, rather than raw RGB or an opacity cutoff.
			dark = theme.RelativeLuminance(key.custom[0].Over(parentBg)) < .179
		} else {
			dark = codeblockcore.ResolveDark(parent.Dark, codeblockcore.ColorMode(mode), toCoreRGBA(key.custom[0]), toCoreRGBA(parentBg))
		}
		base := parent
		cross := dark != parent.Dark
		if cross {
			options.Mode = theme.AppearanceLight
			if dark {
				options.Mode = theme.AppearanceDark
			}
			other := theme.NewAppearance(options)
			base = other.Theme
			base.Font, base.FontSize, base.Spacing, base.Radius = parent.Font, parent.FontSize, parent.Spacing, parent.Radius
			base.TooltipDelay, base.ScrollbarWidth = parent.TooltipDelay, parent.ScrollbarWidth
			base.FocusRingWidth, base.FocusRingOffset = parent.FocusRingWidth, parent.FocusRingOffset
			st.local.Overlay = other.Overlay
		} else {
			st.local.Overlay = parentOverlay
		}
		var scheme theme.SyntaxScheme
		if theme.ModeOf(base) != theme.AppearanceBlack {
			preset := options.LightPreset
			if dark {
				preset = options.DarkPreset
			}
			scheme = theme.SyntaxSchemeFor(preset)
		}
		effective := resolveStyleForScheme(style, scheme)
		face := ApplyFace(base, effective, dark)
		// An explicit dark preset keeps its own surface on an OLED window.
		if mode == CodeColorDark && theme.TraitsFor(theme.ModeOf(parent), false).FlatRestingSurfaces && effective == CodeStyleMila {
			face.Background = theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Tokens().Surface.Inset
		}
		if custom != nil {
			highContrast := options.HighContrast
			for i, field := range []*s.Color{&face.Background, &face.Text, &face.TextMuted, &face.Accent, &face.Selection} {
				if key.custom[i] != (s.Color{}) {
					*field = key.custom[i]
				}
			}
			face.Focus = face.Accent
			if highContrast {
				face.Scrollbar = face.TextMuted
			}
		}
		if cross {
			setScrollbarColors(face, parent, options.HighContrast)
		}
		st.themeKey, st.theme = key, codeThemeFromFace(face, effective)
		options.Mode = theme.ModeOf(face)
		st.local.Options, st.local.Theme = options, face
	}
	if st.local.Theme.Dark == parent.Dark {
		st.local.Overlay = parentOverlay
	}
	st.local.Editor = st.theme
	if custom != nil {
		if editorThemeHasSymbolic(custom) {
			if st.resolvedCustom == nil || st.rawCustom != *custom || st.customParent != *parent {
				st.rawCustom = *custom
				st.customParent = *parent
				st.resolvedCustom = resolveEditorTheme(parent, custom)
			}
			st.local.Editor = st.resolvedCustom
		} else {
			st.resolvedCustom = nil
			st.local.Editor = custom
		}
	} else {
		st.resolvedCustom = nil
	}
	return st.local, st.local.Editor
}
