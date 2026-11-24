package icons

import (
	"path"
	"strings"

	"github.com/egoist/mygo/ui"
)

func fileTypeIconSize(size float32) float32 {
	if !finiteFloat32(size) || size <= 0 {
		return 16
	}
	return size
}

// DrawFileType draws a decorative file icon for a filename or path in a square slot.
// Exact base names take precedence over extensions, ignoring case. Unknown types
// use the generic file icon.
func DrawFileType(c *ui.Context, name string, size float32, monochrome bool) {
	size = fileTypeIconSize(size)
	t := c.Theme()
	glyph, color := File(), t.TextMuted
	var mark string
	name = strings.ToLower(path.Base(strings.ReplaceAll(strings.TrimSpace(name), "\\", "/")))
	switch name {
	case "go.mod", "go.sum", "go.work", ".gitignore", ".gitattributes", "dockerfile", "makefile":
	default:
		name = path.Ext(name)
	}
	switch name {
	case ".go", "go.mod", "go.sum", "go.work":
		mark, color = "Go", t.Accent.Mix(t.Success, .55)
	case ".gitignore", ".gitattributes":
		glyph, color = GitBranch(), t.Warning
	case ".js", ".mjs", ".cjs", ".jsx":
		mark, color = "JS", t.Warning
	case ".ts", ".mts", ".cts", ".tsx":
		mark, color = "TS", t.Accent
	case ".rs":
		mark, color = "Rs", t.Warning.Mix(t.Danger, .4)
	case ".py", ".pyi":
		mark, color = "Py", t.Accent
	case ".sh", ".bash", ".zsh", ".fish", ".ps1":
		glyph, color = Terminal(), t.Success
	case ".sql":
		glyph, color = Database(), t.Accent
	case "dockerfile", ".dockerfile":
		glyph, color = Container(), t.Accent
	case "makefile":
		glyph, color = FileCode(), t.Success
	case ".lock":
		glyph, color = Lock(), t.Warning
	case ".json", ".jsonc", ".json5":
		glyph, color = Braces(), t.Success
	case ".md", ".mdx", ".markdown":
		mark, color = "M↓", t.Accent
	case ".html", ".htm", ".xml", ".vue", ".svelte":
		glyph, color = FileCode(), t.Warning
	case ".css", ".scss", ".sass", ".less":
		mark, color = "#", t.Accent
	case ".yaml", ".yml", ".toml", ".ini", ".env":
		glyph, color = FileSliders(), t.Warning
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".ico":
		glyph, color = FileImage(), t.Accent.Mix(t.Danger, .45)
	case ".zip", ".gz", ".tar", ".7z":
		glyph, color = FileArchive(), t.Warning
	case ".txt", ".log":
		glyph = FileText()
	}
	if monochrome {
		color = t.TextMuted
	}
	if mark != "" {
		ui.Row(c).Size(size, size).AlignItems(ui.Center).Justify(ui.Center).Shrink(0).AccessHidden(true).Children(func() {
			ui.Text(c, mark).Font("monospace").FontSize(size * 0.625).FontWeight(700).TextColor(color).SingleLine()
		})
		return
	}
	ui.Icon(c, glyph).Size(size, size).TextColor(color).Shrink(0).AccessHidden(true)
}

// DrawFolder draws a decorative open or closed folder in a square slot.
func DrawFolder(c *ui.Context, open bool, size float32, monochrome bool) {
	size = fileTypeIconSize(size)
	t := c.Theme()
	glyph, color := FolderClosed(), t.TextMuted
	if open {
		glyph = FolderOpen()
	}
	if !monochrome {
		color = t.Warning.Mix(t.TextMuted, .28)
	}
	ui.Icon(c, glyph).Size(size, size).TextColor(color).Shrink(0).AccessHidden(true)
}
