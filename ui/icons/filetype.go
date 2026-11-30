package icons

import (
	"path"
	"strings"
	"sync"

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

// FileTypePalette holds resolved semantic icon marks for one theme build so
// virtualized lists and trees can draw many file and folder icons without
// recomputing theme.TokensFor on every row. The zero value falls back to
// resolving colors from the context theme on demand.
type FileTypePalette struct {
	neutral ui.Color
	brand   ui.Color
	blue    ui.Color
	indigo  ui.Color
	purple  ui.Color
	teal    ui.Color
	success ui.Color
	warning ui.Color
	ready   bool
}

// NewFileTypePalette extracts the semantic file and folder icon marks from tok
// and neutral (typically c.Theme().TextMuted) for reuse within one frame.
func NewFileTypePalette(tok theme.Tokens, neutral ui.Color) FileTypePalette {
	return FileTypePalette{
		neutral: neutral,
		brand:   tok.Accent.Brand.Mark,
		blue:    tok.Accent.Blue.Mark,
		indigo:  tok.Accent.Indigo.Mark,
		purple:  tok.Accent.Purple.Mark,
		teal:    tok.Accent.Teal.Mark,
		success: tok.Status.Success.Mark,
		warning: tok.Status.Warning.Mark,
		ready:   true,
	}
}

func (p FileTypePalette) mark(tone fileIconTone) ui.Color {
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

func resolveFileIconColor(base, neutral ui.Color, amount float32) ui.Color {
	if amount <= 0 {
		return neutral
	}
	if amount >= 1 {
		return base
	}
	return neutral.MixOklab(base, amount)
}

func fileIconNeutralColor(c *ui.Context) ui.Color {
	if t := c.Theme(); t != nil {
		return t.TextMuted
	}
	return theme.TokensFor(nil).Text.Muted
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

func drawFileTypeResolved(c *ui.Context, glyph *ui.SVG, mark string, size float32, color ui.Color) {
	if mark != "" {
		ui.Row(c).Size(size, size).AlignItems(ui.Center).Justify(ui.Center).Shrink(0).AccessHidden(true).Children(func() {
			ui.Text(c, mark).Font("monospace").FontSize(size * 0.625).FontWeight(700).TextColor(color).SingleLine()
		})
		return
	}
	ui.Icon(c, glyph).Size(size, size).TextColor(color).Shrink(0).AccessHidden(true)
}

// DrawFile draws a decorative file icon in a square slot using this palette.
// Plain-text and unknown files stay neutral across all tint concentrations.
func (p FileTypePalette) DrawFile(c *ui.Context, name string, size float32, tint theme.Tint) {
	if !p.ready {
		DrawFileTypeTinted(c, name, size, tint)
		return
	}
	size = fileTypeIconSize(size)
	glyph, mark, tone := classifyFileType(name)
	color := p.neutral
	if tone != fileIconNeutral {
		amount := tint.Amount(theme.DefaultTagTintAmount)
		if amount > 0 {
			color = resolveFileIconColor(p.mark(tone), p.neutral, amount)
		}
	}
	drawFileTypeResolved(c, glyph, mark, size, color)
}

// DrawFolder draws a decorative open or closed folder icon in a square slot
// using this palette.
func (p FileTypePalette) DrawFolder(c *ui.Context, open bool, size float32, tint theme.Tint) {
	if !p.ready {
		DrawFolderTinted(c, open, size, tint)
		return
	}
	size = fileTypeIconSize(size)
	glyph := Folder()
	if open {
		glyph = folderOpenGlyph()
	}
	amount := tint.Amount(theme.DefaultTagTintAmount)
	color := resolveFileIconColor(p.warning, p.neutral, amount)
	ui.Icon(c, glyph).Size(size, size).TextColor(color).Shrink(0).AccessHidden(true)
}

// DrawFileType draws a decorative file icon for a filename or path in a square slot.
// Exact base names take precedence over extensions, ignoring case. Unknown types
// use the generic file icon. Pass monochrome=true for neutral 0% monochrome;
// monochrome=false uses the default theme.Tint concentration (40%).
func DrawFileType(c *ui.Context, name string, size float32, monochrome bool) {
	var tint theme.Tint
	if monochrome {
		tint = theme.TintPercent(0)
	}
	DrawFileTypeTinted(c, name, size, tint)
}

// DrawFileTypeTinted draws a decorative file icon for a filename or path in a
// square slot, scaling its semantic color concentration from 0% neutral
// monochrome to 100% vivid semantic tint via tint. The zero value uses
// theme.DefaultTagTintPercent (40%). Plain-text and unknown files stay neutral.
func DrawFileTypeTinted(c *ui.Context, name string, size float32, tint theme.Tint) {
	size = fileTypeIconSize(size)
	glyph, mark, tone := classifyFileType(name)
	neutral := fileIconNeutralColor(c)
	color := neutral
	if tone != fileIconNeutral {
		if amount := tint.Amount(theme.DefaultTagTintAmount); amount > 0 {
			p := NewFileTypePalette(theme.TokensFor(c.Theme()), neutral)
			color = resolveFileIconColor(p.mark(tone), neutral, amount)
		}
	}
	drawFileTypeResolved(c, glyph, mark, size, color)
}

// DrawFolder draws a decorative open or closed folder in a square slot.
// Pass monochrome=true for neutral 0% monochrome; monochrome=false uses the
// default theme.Tint concentration (40%).
func DrawFolder(c *ui.Context, open bool, size float32, monochrome bool) {
	var tint theme.Tint
	if monochrome {
		tint = theme.TintPercent(0)
	}
	DrawFolderTinted(c, open, size, tint)
}

// DrawFolderTinted draws a decorative open or closed folder in a square slot,
// scaling its warm amber tint from 0% neutral monochrome to 100% vivid semantic
// tint via tint. The zero value uses theme.DefaultTagTintPercent (40%).
func DrawFolderTinted(c *ui.Context, open bool, size float32, tint theme.Tint) {
	size = fileTypeIconSize(size)
	glyph := Folder()
	if open {
		glyph = folderOpenGlyph()
	}
	neutral := fileIconNeutralColor(c)
	color := neutral
	if amount := tint.Amount(theme.DefaultTagTintAmount); amount > 0 {
		tok := theme.TokensFor(c.Theme())
		color = resolveFileIconColor(tok.Status.Warning.Mark, neutral, amount)
	}
	ui.Icon(c, glyph).Size(size, size).TextColor(color).Shrink(0).AccessHidden(true)
}
