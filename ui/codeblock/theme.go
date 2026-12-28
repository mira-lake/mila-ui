package codeblock

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/codeblockcore"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// CodeColorMode chooses the appearance of one code surface, without changing
// its window. Empty and unknown values follow the enclosing UI theme.
type CodeColorMode string

const (
	// CodeColorAuto follows the enclosing UI appearance.
	CodeColorAuto CodeColorMode = ""
	// CodeColorLight pins the code surface to a light palette.
	CodeColorLight CodeColorMode = "light"
	// CodeColorDark pins the code surface to a dark palette.
	CodeColorDark CodeColorMode = "dark"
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

func inheritHostThemeMetrics(dst, parent *ui.Theme) {
	dst.DisableAutoDimming = parent.DisableAutoDimming
	dst.DisabledOpacity = parent.DisabledOpacity
	dst.Font = parent.Font
	dst.FontSize = parent.FontSize
	dst.Spacing = parent.Spacing
	dst.Radius = parent.Radius
	dst.TooltipDelay = parent.TooltipDelay
	dst.TooltipWarm = parent.TooltipWarm
	dst.FocusRingWidth = parent.FocusRingWidth
	dst.FocusRingOffset = parent.FocusRingOffset
	dst.ScrollbarWidth = parent.ScrollbarWidth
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
		inheritHostThemeMetrics(base, parent)
		face = *base
	}
	face.Dark = dark
	if style == CodeStyleAuto {
		style = resolveStyleForScheme(style, theme.TokensFor(&face).SyntaxScheme)
	}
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
	themeReady     bool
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
		parent = theme.NewAppearance(theme.AppearanceOptions{Mode: tok.Mode}).Theme
	}
	options := theme.AppearanceOptions{
		Mode:          tok.Mode,
		LightPreset:   tok.PairedPreset(theme.AppearanceLight),
		DarkPreset:    tok.PairedPreset(theme.AppearanceDark),
		Radius:        tok.Radius.Style,
		PanelMaterial: tok.PanelMaterial,
		Tint:          tok.DefaultTint,
		HighContrast:  tok.HighContrast,
		ReduceMotion:  tok.ReduceMotion,
		Typography: theme.TypographyOptions{
			UIFont:      tok.Typography.UIFont,
			MonoFont:    tok.Typography.MonoFont,
			ReadingFont: tok.Typography.ReadingFont,
			BaseSize:    tok.Typography.Body,
			ReadingSize: tok.Typography.ReadingSize,
		},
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
	opts := outer.Options
	tok := outer.Tokens()
	opts.LightPreset = tok.PairedPreset(theme.AppearanceLight)
	opts.DarkPreset = tok.PairedPreset(theme.AppearanceDark)
	opts.ReduceMotion = outer.ReduceMotion
	return st.resolveWith(outer.Theme, opts, outer.Overlay, style, mode, custom)
}

func resolveSymbolicColor(parent *ui.Theme, c s.Color) s.Color {
	if c == (s.Color{}) || !c.Themed() || parent == nil {
		return c
	}
	return parent.Resolve(c)
}

func visitEditorThemeColors(ct *editor.Theme, visit func(*s.Color) bool) {
	for _, field := range [...]*s.Color{
		&ct.Background, &ct.Text, &ct.LineNumber, &ct.ActiveLineNumber, &ct.ActiveLine,
		&ct.ActiveLineGutter, &ct.GutterBorder,
		&ct.Selection, &ct.InactiveSelection, &ct.Cursor, &ct.StickyBorder, &ct.MatchingBracket,
		&ct.Match, &ct.CurrentMatch, &ct.Occurrence,
		&ct.IndentGuide, &ct.ActiveIndentGuide, &ct.WrapGuide, &ct.Whitespace,
		&ct.Error, &ct.Warning, &ct.Info, &ct.Hint,
		&ct.Added, &ct.Deleted, &ct.Modified,
	} {
		if !visit(field) {
			return
		}
	}
	for i := range ct.Brackets {
		if !visit(&ct.Brackets[i]) {
			return
		}
	}
	for i := range ct.Tokens {
		if !visit(&ct.Tokens[i].Color) {
			return
		}
	}
}

func editorThemeHasSymbolic(ct *editor.Theme) bool {
	if ct == nil {
		return false
	}
	found := false
	visitEditorThemeColors(ct, func(c *s.Color) bool {
		if c.Themed() {
			found = true
			return false
		}
		return true
	})
	return found
}

func resolveEditorTheme(parent *ui.Theme, ct *editor.Theme) *editor.Theme {
	out := *ct
	visitEditorThemeColors(&out, func(c *s.Color) bool {
		if c.Themed() {
			*c = parent.Resolve(*c)
		}
		return true
	})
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
	if !st.themeReady || st.themeKey != key {
		var dark bool
		if key.custom[0].A > 0 && (isWideColor(key.custom[0]) || isWideColor(parentBg)) {
			// Use the visible surface, rather than raw RGB or an opacity cutoff.
			dark = theme.RelativeLuminance(key.custom[0].Over(parentBg)) < .179
		} else {
			dark = codeblockcore.ResolveDark(parent.Dark, codeblockcore.ColorMode(mode), toCoreRGBA(key.custom[0]), toCoreRGBA(parentBg))
		}
		base := parent
		cross := dark != parent.Dark
		var crossScheme theme.SyntaxScheme
		if cross {
			options.Mode = theme.AppearanceLight
			if dark {
				options.Mode = theme.AppearanceDark
			}
			other := theme.NewAppearance(options)
			base = other.Theme
			inheritHostThemeMetrics(base, parent)
			st.local.Overlay = other.Overlay
			crossScheme = other.Tokens().SyntaxScheme
		} else {
			st.local.Overlay = parentOverlay
		}
		var scheme theme.SyntaxScheme
		if theme.ModeOf(base) != theme.AppearanceBlack {
			if cross {
				scheme = crossScheme
			} else {
				preset := options.LightPreset
				if dark {
					preset = options.DarkPreset
				}
				scheme = theme.SyntaxSchemeFor(preset)
			}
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
		st.themeKey = key
		st.themeReady = true
		if custom == nil {
			st.theme = codeThemeFromFace(face, effective)
		} else {
			st.theme = nil
		}
		options.Mode = theme.ModeOf(face)
		st.local.Options = options
		st.local.Theme = face
		st.local.ReduceMotion = options.ReduceMotion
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

type resolvedBlockAppearance struct {
	app       *theme.Appearance
	syntax    *editor.Theme
	tok       theme.Tokens
	tokPtr    *theme.Tokens
	parentTok *theme.Tokens
	style     CodeStyle
	colorMode CodeColorMode
	hasCustom bool
}

// resolvedLanguageName resolves the display language name deterministically
// from the declared option language without depending on buffer watch ordering.
func resolvedLanguageName(st *State, optLang string) string {
	if optLang != "" {
		if l := editor.LanguageNamed(optLang); l != nil {
			return l.Name
		}
		return ""
	}
	if st.language != "" {
		return ""
	}
	if st.view.Buffer != nil {
		if l := st.view.Buffer.Language(); l != nil {
			return l.Name
		}
	}
	return ""
}

func newBlockAppearanceMemo(
	parentTokens ui.Reader[*theme.Tokens],
	st *State,
	o Options,
	styleSig, colorModeSig *ui.Signal[uint64],
) *ui.Memo[*resolvedBlockAppearance] {
	return ui.NewMemoFunc(func() *resolvedBlockAppearance {
		parentTok := parentTokens.Get()
		_ = styleSig.Get()
		_ = colorModeSig.Get()
		style := st.styleOr(o.Style)
		mode := st.colorModeOr(o.ColorMode)
		custom := o.Theme
		app, syntax := st.appearance.ResolveFor(parentTok, style, mode, custom)
		localTok := app.Tokens()
		effStyle := resolveStyleForScheme(style, localTok.SyntaxScheme)
		if custom != nil || effStyle != CodeStyleMila {
			localTok.Text.Muted = app.Theme.TextMuted
		}
		appCopy := app
		res := &resolvedBlockAppearance{
			app:       &appCopy,
			syntax:    syntax,
			tok:       localTok,
			parentTok: parentTok,
			style:     effStyle,
			colorMode: mode,
			hasCustom: custom != nil,
		}
		res.tokPtr = &res.tok
		return res
	}, nil)
}

func resolveEffectiveSyntax(st *State, app *resolvedBlockAppearance, language string, focused bool) *editor.Theme {
	syntax := app.syntax
	if app.hasCustom {
		return syntax
	}
	bufferLang := resolvedLanguageName(st, language)
	diffLang := codeblockcore.IsDiffLanguage(language, bufferLang)
	if !diffLang && focused {
		return syntax
	}
	hunkInk := app.tok.Accent.Blue.Text
	if st.derivedSyntax == nil || st.derivedBase != syntax || st.derivedDiff != diffLang || st.derivedFocused != focused || st.derivedHunkInk != hunkInk {
		cloned := *syntax
		if diffLang {
			// Keep diff @@ hunk headers in calm cool metadata ink so red stays
			// reserved for deleted lines and failure semantics.
			if isWideColor(hunkInk) || isWideColor(cloned.ActiveLine) || isWideColor(cloned.Background) || isWideColor(cloned.Text) {
				cloned.Tokens[editor.TokenKeyword].Color = themerecipe.CodeReadableInk(hunkInk, theme.Composite(cloned.ActiveLine, cloned.Background), cloned.Text)
			} else {
				cloned.Tokens[editor.TokenKeyword].Color = fromCoreRGBA(codeblockcore.DeriveDiffHunkInk(
					toCoreRGBA(hunkInk), toCoreRGBA(cloned.ActiveLine), toCoreRGBA(cloned.Background), toCoreRGBA(cloned.Text),
				))
			}
		}
		if !focused {
			// Suppress stray bracket-match outlines while the read-only block
			// does not hold focus (non-zero color with zero alpha avoids
			// editor.Theme's zero-value fallback).
			cloned.MatchingBracket = transparentEditorInk()
		}
		st.derivedSyntax = &cloned
		st.derivedBase = syntax
		st.derivedDiff = diffLang
		st.derivedFocused = focused
		st.derivedHunkInk = hunkInk
	}
	return st.derivedSyntax
}
