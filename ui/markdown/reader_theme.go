package markdown

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type markdownStyleKey struct {
	options             theme.AppearanceOptions
	link, underline     s.Color
	overlay             s.Color
	canvas              ui.Theme
	codeFace            ui.Theme
	codeFont            string
	hasCodeFace         bool
	body                float32
	style               codeblock.CodeStyle
	colorMode           codeblock.CodeColorMode
	custom              nativemd.Theme
	hasCustom           bool
	customCodeColors    nativemd.CodeColors
	hasCustomCodeColors bool
}

type resolvedReaderPresentation struct {
	app        *theme.Appearance
	tok        *theme.Tokens
	theme      *nativemd.Theme
	body       float32
	underline  s.Color
	customMax  bool
	colorMode  codeblock.CodeColorMode
	findColors findColorPair
}

type readerThemeSnapshot struct {
	revision   uint64
	pres       *resolvedReaderPresentation
	source     string
	displaySrc string
	streaming  bool
	viewport   tableViewport
}

// Seed the native theme before the first source read. An existing resolved
// theme signal belongs to the host and cannot be written in a view body.
func (st *State) seedPresentation(p *resolvedReaderPresentation) {
	st.effectiveTheme = *p.theme
	st.Native.Theme = &st.effectiveTheme
	if st.resolvedThemeSig == nil {
		st.resolvedThemeSig = ui.NewSignalFunc(p.app.Theme, paintutil.SameTheme)
	}
}

func (d *readerBodyDeps) presentation(alive *bool) ui.Reader[*resolvedReaderPresentation] {
	// An exiting reader can still paint. Keep its last presentation without
	// letting late style updates write through to the new owner's cache.
	return readers.MemoFunc(func() *resolvedReaderPresentation {
		if !*alive {
			return nil
		}
		p := d.st.resolvePresentation(
			d.parentTokens.Get(),
			d.st.effectiveStyle(d.o.Style),
			d.st.effectiveColorMode(d.o.ColorMode),
			d.o.BodySize,
			d.o.Theme,
		)
		return &p
	}, func(prev, next *resolvedReaderPresentation) bool {
		return next == nil || prev != nil && prev.theme == next.theme
	})
}

func (st *State) resolvePresentation(
	parentTok *theme.Tokens,
	style codeblock.CodeStyle,
	colorMode codeblock.CodeColorMode,
	bodyOpt float32,
	customPtr *nativemd.Theme,
) resolvedReaderPresentation {
	if parentTok == nil {
		parentTok = theme.TokensPtrFor(nil)
	}
	parent := parentTok.Native
	if parent == nil {
		parent = theme.NewAppearance(theme.AppearanceOptions{Mode: parentTok.Mode}).Theme
	}

	app, syntax := st.code.ResolveFor(parentTok, style, colorMode, nil)
	codeFace := app.Theme
	codeTokens := app.TokensPtr()
	typ := codeTokens.Typography
	body := bodyOpt
	if !(body > 0 && body <= math.MaxFloat32) {
		body = typ.ReadingSize
	}

	key := markdownStyleKey{
		options:   app.Options,
		overlay:   app.Overlay,
		codeFont:  typ.MonoFont,
		body:      body,
		style:     style,
		colorMode: colorMode,
	}
	if codeFace != nil {
		// Named code palettes can hide changes to the surrounding page.
		if parent.Dark == codeFace.Dark {
			key.canvas = *parent
		}
		key.codeFace = *codeFace
		key.hasCodeFace = true
	}
	if customPtr != nil {
		clean := finiteMarkdownTheme(*customPtr)
		if clean.CodeFont != "" {
			key.codeFont = clean.CodeFont
		}
		clean.CodeFont = key.codeFont
		if clean.CodeColors != nil {
			key.customCodeColors = *clean.CodeColors
			key.hasCustomCodeColors = true
			clean.CodeColors = nil
		}
		key.custom = clean
		key.hasCustom = true
	}

	// A named code palette can have a different accent from the reading surface.
	page, canvas := parentTok, parent
	if parent.Dark != codeFace.Dark {
		page = theme.ResolveOptions(app.Options, false)
		canvas = page.Native
	}
	if !key.custom.Link.IsSet() {
		key.link, key.underline = page.ReadingLink()
	}

	if st.theme != nil && key == st.key && st.local.Theme != nil {
		return st.cachedPresentation(st.local.TokensPtr())
	}

	face := codeblock.ApplyFace(canvas, codeblock.CodeStyleMila, codeFace.Dark)
	face.Background = canvas.Background
	face.Font, face.FontSize, face.Radius, face.Spacing = codeFace.Font, codeFace.FontSize, codeFace.Radius, codeFace.Spacing
	face.TooltipDelay, face.ScrollbarWidth, face.ScrollbarStyle = codeFace.TooltipDelay, codeFace.ScrollbarWidth, codeFace.ScrollbarStyle

	st.local = app
	st.local.Theme = face
	tok := st.local.TokensPtr()

	codeColors := editorThemeToCodeColors(syntax)

	th := nativemd.DefaultTheme(face)
	th.Font, th.CodeFont = typ.ReadingFont, typ.MonoFont
	applyReadingTypography(th, body)
	codeEdge := codeTokens.Border.Base
	th.CodeBlockBackground = syntax.Background
	th.CodeBlockBorder = codeEdge
	th.CodeBlockRadius = tok.Radius.Card
	th.CodeBlockPadding = 12.0 / 14
	th.CodeColors = codeColors
	th.CodeBackground = tok.Surface.Inset
	th.TableHeader = tok.Surface.Base

	if key.hasCustom {
		*th = key.custom
		if key.hasCustomCodeColors {
			cc := key.customCodeColors
			th.CodeColors = &cc
		}
		if th.FontSize <= 0 {
			th.FontSize = body
		}
		if th.CodeColors == nil {
			th.CodeColors = codeColors
		}
		if !th.CodeBlockBackground.IsSet() {
			th.CodeBlockBackground = syntax.Background
		}
		if !th.CodeBlockBorder.IsSet() {
			th.CodeBlockBorder = codeEdge
		}
		if th.CodeBlockRadius <= 0 {
			th.CodeBlockRadius = tok.Radius.Card
		}
	}

	// Native task markers use a fixed white check, even on a light accent.
	if !key.custom.Checkbox.IsSet() && theme.ContrastRatio(theme.SymbolContrastInks()[0], face.Accent) < theme.ContrastNonText {
		th.Checkbox = tok.Text.Faint
	}
	if !key.custom.Link.IsSet() {
		th.Link = key.link
		th.LinkUnderline = th.LinkUnderline || key.underline.IsSet()
	}

	st.key = key
	st.theme = th
	return st.cachedPresentation(tok)
}

func (st *State) cachedPresentation(tok *theme.Tokens) resolvedReaderPresentation {
	app := st.local
	return resolvedReaderPresentation{
		app:        &app,
		tok:        tok,
		theme:      st.theme,
		body:       st.key.body,
		underline:  st.key.underline,
		customMax:  st.key.hasCustom && st.key.custom.TableMaxColumn > 0,
		colorMode:  st.key.colorMode,
		findColors: findColorsFor(tok),
	}
}
