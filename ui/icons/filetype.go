package icons

import (
	"path"
	"reflect"
	"strings"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// folderOpenGlyph is a crisp 24x24, 2px round-stroke open-folder contour whose
// tab, left wall, and baseline anchor directly to Folder() while lowering the
// front flap to y=11 with a crisp 24-degree tilt so open and closed states stay
// unmistakable at 14-16 DIP list sizes.
var folderOpenGlyph = sync.OnceValue(func() *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18.5 11V8a2 2 0 0 0-2-2h-4.4a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2h13.55a2 2 0 0 0 1.83-1.19l2.48-5.56A1.6 1.6 0 0 0 20.4 11H8.19a2 2 0 0 0-1.83 1.19L3.2 19.25"/></svg>`))
})

func fileTypeIconSize(size float32) float32 {
	if !finiteFloat32(size) || size <= 0 {
		return 16
	}
	return size
}

type fileIconTone uint8

const (
	fileIconNeutral fileIconTone = iota
	fileIconBrand
	fileIconBlue
	fileIconIndigo
	fileIconPurple
	fileIconTeal
	fileIconSuccess
	fileIconWarning
)

func isSymbolicColor(c s.Color) bool {
	if !c.IsSet() {
		return false
	}
	return ui.LightTheme().Resolve(c) != c || ui.DarkTheme().Resolve(c) != c
}

func resolveColorForTheme(t *ui.Theme, c s.Color) s.Color {
	if t != nil {
		return t.Resolve(c)
	}
	return c
}

func scopedNativeTheme(tok *theme.Tokens) *ui.Theme {
	if tok != nil {
		if tok.Native != nil {
			return tok.Native
		}
		return theme.Resolve(tok.Mode, tok.HighContrast).Native
	}
	return ui.LightTheme()
}

// FileTypePalette holds resolved semantic icon marks for one theme snapshot so
// virtualized lists and trees can draw many file and folder icons without
// recomputing theme tokens on every row. Symbolic palette colors are resolved
// against tok.Native when present or against the scoped native theme at draw
// time before Oklab tint mixing. The zero value falls back to resolving colors
// from the scoped theme tokens on demand.
type FileTypePalette struct {
	neutral     s.Color
	brand       s.Color
	blue        s.Color
	indigo      s.Color
	purple      s.Color
	teal        s.Color
	success     s.Color
	warning     s.Color
	native      *ui.Theme
	monoFont    string
	defaultTint float32
	symbolic    bool
	ready       bool
}

// NewFileTypePalette extracts the semantic file and folder icon marks from tok
// and neutral (typically tok.Text.Muted) for reuse across rows. When tok.Native
// is populated, symbolic palette colors are resolved immediately against it so
// intermediate Oklab tint mixes use concrete theme RGB values.
func NewFileTypePalette(tok theme.Tokens, neutral s.Color) FileTypePalette {
	native := tok.Native
	p := FileTypePalette{
		neutral:     resolveColorForTheme(native, neutral),
		brand:       resolveColorForTheme(native, tok.Accent.Brand.Mark),
		blue:        resolveColorForTheme(native, tok.Accent.Blue.Mark),
		indigo:      resolveColorForTheme(native, tok.Accent.Indigo.Mark),
		purple:      resolveColorForTheme(native, tok.Accent.Purple.Mark),
		teal:        resolveColorForTheme(native, tok.Accent.Teal.Mark),
		success:     resolveColorForTheme(native, tok.Accent.Green.Mark),
		warning:     resolveColorForTheme(native, tok.Accent.Amber.Mark),
		native:      native,
		monoFont:    tok.Typography.MonoFont,
		defaultTint: tok.DefaultTint.Amount(theme.DefaultTintAmount),
		ready:       true,
	}
	if native == nil {
		p.symbolic = isSymbolicColor(p.neutral) ||
			isSymbolicColor(p.brand) ||
			isSymbolicColor(p.blue) ||
			isSymbolicColor(p.indigo) ||
			isSymbolicColor(p.purple) ||
			isSymbolicColor(p.teal) ||
			isSymbolicColor(p.success) ||
			isSymbolicColor(p.warning)
	}
	return p
}

func (p FileTypePalette) mark(tone fileIconTone) s.Color {
	switch tone {
	case fileIconBrand:
		return p.brand
	case fileIconBlue:
		return p.blue
	case fileIconIndigo:
		return p.indigo
	case fileIconPurple:
		return p.purple
	case fileIconTeal:
		return p.teal
	case fileIconSuccess:
		return p.success
	case fileIconWarning:
		return p.warning
	default:
		return p.neutral
	}
}

func resolveFileIconColor(t *ui.Theme, base, neutral s.Color, amount float32) s.Color {
	if t != nil {
		base = t.Resolve(base)
		neutral = t.Resolve(neutral)
	}
	if amount <= 0 {
		return neutral
	}
	if amount >= 1 {
		return base
	}
	return neutral.MixOklab(base, amount)
}

func classifyFileType(name string) (glyph *ui.SVG, mark string, tone fileIconTone) {
	trimmed := strings.TrimSpace(name)
	if strings.IndexByte(trimmed, '\\') >= 0 {
		trimmed = strings.ReplaceAll(trimmed, "\\", "/")
	}
	key := strings.ToLower(path.Base(trimmed))
	switch key {
	case "go.mod", "go.sum", "go.work", ".gitignore", ".gitattributes", "dockerfile", "makefile":
	default:
		key = path.Ext(key)
	}
	switch key {
	case ".go", "go.mod", "go.sum", "go.work":
		return nil, "Go", fileIconTeal
	case ".gitignore", ".gitattributes":
		return GitBranch(), "", fileIconBrand
	case ".js", ".mjs", ".cjs", ".jsx":
		return nil, "JS", fileIconWarning
	case ".ts", ".mts", ".cts", ".tsx":
		return nil, "TS", fileIconBlue
	case ".rs":
		return nil, "Rs", fileIconBrand
	case ".py", ".pyi":
		return nil, "Py", fileIconBlue
	case ".sh", ".bash", ".zsh", ".fish", ".ps1":
		return Terminal(), "", fileIconSuccess
	case ".sql":
		return Database(), "", fileIconBlue
	case "dockerfile", ".dockerfile":
		return Container(), "", fileIconBlue
	case "makefile":
		return FileCode(), "", fileIconSuccess
	case ".lock":
		return Lock(), "", fileIconWarning
	case ".json", ".jsonc", ".json5":
		return Braces(), "", fileIconSuccess
	case ".md", ".mdx", ".markdown":
		return nil, "M↓", fileIconBlue
	case ".html", ".htm", ".xml", ".vue", ".svelte":
		return FileCode(), "", fileIconBrand
	case ".css", ".scss", ".sass", ".less":
		return nil, "#", fileIconIndigo
	case ".yaml", ".yml", ".toml", ".ini", ".env":
		return FileSliders(), "", fileIconWarning
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".ico":
		return FileImage(), "", fileIconPurple
	case ".zip", ".gz", ".tar", ".7z":
		return FileArchive(), "", fileIconWarning
	case ".txt", ".log":
		return FileText(), "", fileIconNeutral
	default:
		return File(), "", fileIconNeutral
	}
}

func (p FileTypePalette) colorFor(t *ui.Theme, tone fileIconTone, tint theme.Tint) s.Color {
	if t == nil {
		t = p.native
	}
	if tone == fileIconNeutral {
		return resolveColorForTheme(t, p.neutral)
	}
	amount := tint.Amount(p.defaultTint)
	return resolveFileIconColor(t, p.mark(tone), p.neutral, amount)
}

func drawFileTypeStatic(glyph *ui.SVG, mark, monoFont string, size float32, color s.Color) ui.Element {
	if mark != "" {
		return ui.Row().Style(
			s.Width(size), s.Height(size),
			s.Align(s.Center), s.Justify(s.Center),
			s.NoShrink(true),
		).AccessHidden(true).Children(func() {
			attrs := []s.Attr{
				s.FontSize(size * 0.625),
				s.FontWeight(s.Bold),
				s.TextColor(color),
				s.SingleLine(true),
			}
			if monoFont != "" {
				attrs = append(attrs, s.Font(monoFont))
			}
			ui.Text(mark).Style(attrs...)
		})
	}
	return ui.Icon(glyph).Style(
		s.Width(size), s.Height(size),
		s.TextColor(color),
		s.NoShrink(true),
	).AccessHidden(true)
}

func drawFileTypeColorFn(glyph *ui.SVG, mark, monoFont string, size float32, colorFn func() s.Color, fontFn func() string) ui.Element {
	if mark != "" {
		return ui.Row().Style(
			s.Width(size), s.Height(size),
			s.Align(s.Center), s.Justify(s.Center),
			s.NoShrink(true),
		).AccessHidden(true).Children(func() {
			attrs := []s.Attr{
				s.FontSize(size * 0.625),
				s.FontWeight(s.Bold),
				s.TextColor(colorFn),
				s.SingleLine(true),
			}
			if fontFn != nil {
				attrs = append(attrs, s.Font(fontFn))
			} else if monoFont != "" {
				attrs = append(attrs, s.Font(monoFont))
			}
			ui.Text(mark).Style(attrs...)
		})
	}
	return ui.Icon(glyph).Style(
		s.Width(size), s.Height(size),
		s.TextColor(colorFn),
		s.NoShrink(true),
	).AccessHidden(true)
}

func drawFileTypeReactive(glyph *ui.SVG, mark string, tone fileIconTone, size float32, tint theme.Tint, tokens ui.Reader[*theme.Tokens]) ui.Element {
	colorFn := func() s.Color {
		tok := tokens.Get()
		if tok == nil {
			return s.Color{}
		}
		return NewFileTypePalette(*tok, tok.Text.Muted).colorFor(scopedNativeTheme(tok), tone, tint)
	}
	fontFn := func() string {
		if tok := tokens.Get(); tok != nil {
			return tok.Typography.MonoFont
		}
		return ""
	}
	return drawFileTypeColorFn(glyph, mark, "", size, colorFn, fontFn)
}

// DrawFile draws a decorative file icon in a square slot using this palette.
// Plain-text and unknown files stay neutral across all tint concentrations.
func (p FileTypePalette) DrawFile(name string, size float32, tint theme.Tint) ui.Element {
	if !p.ready {
		return DrawFileType(name, size, tint)
	}
	size = fileTypeIconSize(size)
	glyph, mark, tone := classifyFileType(name)
	if p.symbolic {
		tokens := theme.TokensOf()
		return drawFileTypeColorFn(glyph, mark, p.monoFont, size, func() s.Color {
			return p.colorFor(scopedNativeTheme(tokens.Get()), tone, tint)
		}, nil)
	}
	return drawFileTypeStatic(glyph, mark, p.monoFont, size, p.colorFor(p.native, tone, tint))
}

// DrawFolder draws a decorative open or closed folder icon in a square slot
// using this palette.
func (p FileTypePalette) DrawFolder(open bool, size float32, tint theme.Tint) ui.Element {
	if !p.ready {
		return DrawFolder(open, size, tint)
	}
	size = fileTypeIconSize(size)
	glyph := Folder()
	if open {
		glyph = folderOpenGlyph()
	}
	amount := tint.Amount(p.defaultTint)
	if p.symbolic {
		tokens := theme.TokensOf()
		return ui.Icon(glyph).Style(
			s.Width(size), s.Height(size),
			s.TextColor(func() s.Color {
				return resolveFileIconColor(scopedNativeTheme(tokens.Get()), p.warning, p.neutral, amount)
			}),
			s.NoShrink(true),
		).AccessHidden(true)
	}
	color := resolveFileIconColor(p.native, p.warning, p.neutral, amount)
	return ui.Icon(glyph).Style(
		s.Width(size), s.Height(size),
		s.TextColor(color),
		s.NoShrink(true),
	).AccessHidden(true)
}

func stringReader[S ui.StringValue](v S) (read func() string, dynamic bool, initial string) {
	switch x := any(v).(type) {
	case string:
		return func() string { return x }, false, x
	case func() string:
		if x == nil {
			return func() string { return "" }, false, ""
		}
		return x, true, ""
	case *ui.Signal[string]:
		if x == nil {
			return func() string { return "" }, false, ""
		}
		return x.Get, true, ""
	case *ui.Memo[string]:
		if x == nil {
			return func() string { return "" }, false, ""
		}
		return x.Get, true, ""
	case *ui.Async[string]:
		if x == nil {
			return func() string { return "" }, false, ""
		}
		return x.Get, true, ""
	default:
		val := reflect.ValueOf(v).String()
		return func() string { return val }, false, val
	}
}

func boolReader[B ui.BoolValue](v B) (read func() bool, dynamic bool, initial bool) {
	switch x := any(v).(type) {
	case bool:
		return func() bool { return x }, false, x
	case func() bool:
		if x == nil {
			return func() bool { return false }, false, false
		}
		return x, true, false
	case *ui.Signal[bool]:
		if x == nil {
			return func() bool { return false }, false, false
		}
		return x.Get, true, false
	case *ui.Memo[bool]:
		if x == nil {
			return func() bool { return false }, false, false
		}
		return x.Get, true, false
	case *ui.Async[bool]:
		if x == nil {
			return func() bool { return false }, false, false
		}
		return x.Get, true, false
	default:
		val := reflect.ValueOf(v).Bool()
		return func() bool { return val }, false, val
	}
}

// DrawFileType draws the file glyph with the scoped decorative tint and follows
// scoped theme updates reactively. Passing a reactive StringValue also tracks
// filename changes in place.
func DrawFileType[S ui.StringValue](name S, size float32, tint theme.Tint) ui.Element {
	size = fileTypeIconSize(size)
	tokens := theme.TokensOf()
	readName, dynamic, staticName := stringReader(name)
	if !dynamic {
		glyph, mark, tone := classifyFileType(staticName)
		return drawFileTypeReactive(glyph, mark, tone, size, tint, tokens)
	}
	type fileClass struct {
		glyph *ui.SVG
		mark  string
		tone  fileIconTone
	}
	return ui.Box().Style(
		s.Width(size), s.Height(size),
		s.NoShrink(true),
	).AccessHidden(true).Children(func() {
		ui.DynamicOn(func() fileClass {
			g, m, t := classifyFileType(readName())
			return fileClass{glyph: g, mark: m, tone: t}
		}, func(fc fileClass) {
			drawFileTypeReactive(fc.glyph, fc.mark, fc.tone, size, tint, tokens)
		})
	})
}

// DrawFolder draws the open or closed folder glyph with the scoped decorative
// tint and follows scoped theme updates reactively. Passing a reactive
// BoolValue updates the open/closed contour in place.
func DrawFolder[B ui.BoolValue](open B, size float32, tint theme.Tint) ui.Element {
	size = fileTypeIconSize(size)
	tokens := theme.TokensOf()
	readOpen, dynamic, staticOpen := boolReader(open)
	var icon ui.Element
	if !dynamic {
		glyph := Folder()
		if staticOpen {
			glyph = folderOpenGlyph()
		}
		icon = ui.Icon(glyph)
	} else {
		icon = ui.Icon(func() *ui.SVG {
			if readOpen() {
				return folderOpenGlyph()
			}
			return Folder()
		})
	}
	return icon.Style(
		s.Width(size), s.Height(size),
		s.NoShrink(true),
		s.TextColor(func() s.Color {
			tok := tokens.Get()
			if tok == nil {
				return s.Color{}
			}
			amount := tint.Amount(tok.DefaultTint.Amount(theme.DefaultTintAmount))
			return resolveFileIconColor(scopedNativeTheme(tok), tok.Accent.Amber.Mark, tok.Text.Muted, amount)
		}),
	).AccessHidden(true)
}
