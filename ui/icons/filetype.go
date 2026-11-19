package icons

import (
	"path"
	"strings"

	"github.com/egoist/mygo/ui"
)

// DrawFileType draws the default icon for a base filename in a square slot.
// Full names take precedence over extensions. Matching ignores case and unknown
// types use the generic file icon. The icon is decorative; label its parent row.
func DrawFileType(c *ui.Context, name string, size float32, monochrome bool) {
	t := c.Theme()
	glyph, color := File(), t.TextMuted
	var mark string
	name = strings.ToLower(name)
	switch name {
	case "go.mod", "go.sum", ".gitignore", ".gitattributes":
	default:
		name = path.Ext(name)
	}
	switch name {
	case ".go", "go.mod", "go.sum":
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
		ui.Text(c, mark).Font("monospace").FontSize(size*0.625).FontWeight(700).TextColor(color).
			Size(size, size).TextAlign(ui.Center).Shrink(0).AccessHidden(true)
		return
	}
	ui.Icon(c, glyph).Size(size, size).TextColor(color).Shrink(0).AccessHidden(true)
}
