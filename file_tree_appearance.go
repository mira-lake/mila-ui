package mila

import (
	"path/filepath"
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/icons"
)

// FileTreeDensity controls row geometry without changing native interaction.
type FileTreeDensity uint8

const (
	FileTreeDensityCompact FileTreeDensity = iota
	FileTreeDensityComfortable
)

// FileTreeSort orders only the displayed projection. Host nodes and selection
// results retain their original order.
type FileTreeSort uint8

const (
	FileTreeSortHost FileTreeSort = iota
	FileTreeSortName
)

const (
	fileTreeIndent = float32(12)
	fileTreeArrow  = float32(18)
	fileTreeEdge   = float32(8)
	fileTreeSlot   = float32(24)
)

func fileTreeRowHeight(d FileTreeDensity) float32 {
	if d == FileTreeDensityComfortable {
		return 32
	}
	return 24
}

type fileTreeGlyph struct {
	icon  *ui.SVG
	text  string
	color ui.Color
}

func fileTreeNodeGlyph(n *FileNode, open, monochrome bool, t *ui.Theme) fileTreeGlyph {
	g := fileTreeGlyph{icon: n.Icon, color: t.TextMuted}
	if g.icon != nil {
		return g
	}
	if n.Directory {
		g.icon = icons.FolderClosed()
		if open {
			g.icon = icons.FolderOpen()
		}
		return g
	}
	g.icon = icons.File()
	switch strings.ToLower(filepath.Ext(n.Name)) {
	case ".js", ".mjs", ".cjs", ".jsx":
		g.text, g.color = "JS", t.Warning
	case ".ts", ".mts", ".cts", ".tsx":
		g.text, g.color = "TS", t.Accent
	case ".go":
		g.text, g.color = "Go", t.Accent.Mix(t.Success, .55)
	case ".rs":
		g.text, g.color = "Rs", t.Warning.Mix(t.Danger, .4)
	case ".py", ".pyi":
		g.text, g.color = "Py", t.Accent
	case ".json", ".jsonc", ".json5":
		g.icon, g.color = icons.Braces(), t.Success
	case ".md", ".mdx", ".markdown":
		g.text, g.color = "M↓", t.Accent
	case ".html", ".htm", ".xml", ".vue", ".svelte":
		g.icon, g.color = icons.FileCode(), t.Warning
	case ".css", ".scss", ".sass", ".less":
		g.text, g.color = "#", t.Accent
	case ".yaml", ".yml", ".toml", ".ini", ".env":
		g.icon, g.color = icons.FileSliders(), t.Warning
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".ico":
		g.icon, g.color = icons.FileImage(), t.Accent.Mix(t.Danger, .45)
	case ".zip", ".gz", ".tar", ".7z":
		g.icon, g.color = icons.FileArchive(), t.Warning
	case ".txt", ".log":
		g.icon = icons.FileText()
	}
	if n.Name == "go.mod" || n.Name == "go.sum" {
		g.text, g.color = "Go", t.Accent.Mix(t.Success, .55)
	}
	if n.Name == ".gitignore" || n.Name == ".gitattributes" {
		g.icon, g.color = icons.GitBranch(), t.Warning
	}
	if monochrome || n.Ignored {
		g.color = t.TextMuted
	}
	return g
}

func fileTreeDrawGlyph(c *ui.Context, g fileTreeGlyph) {
	if g.text != "" {
		ui.Text(c, g.text).Font("monospace").FontSize(10).FontWeight(700).TextColor(g.color).
			Size(16, 16).TextAlign(ui.Center).Shrink(0).AccessHidden(true)
	} else {
		ui.Icon(c, g.icon).Size(16, 16).TextColor(g.color).Shrink(0).AccessHidden(true)
	}
}

func fileTreeTone(t *ui.Theme, tone FileTreeStatusTone) ui.Color {
	switch tone {
	case FileTreeStatusSuccess:
		return t.Success
	case FileTreeStatusWarning:
		return t.Warning
	case FileTreeStatusDanger:
		return t.Danger
	default:
		return t.TextMuted
	}
}

// Map through runes so case folding never corrupts multibyte text offsets.
func fileTreeSpans(text, query string, highlight ui.Color) []ui.Span {
	if query == "" {
		return []ui.Span{{Text: text}}
	}
	runes, needle := []rune(text), []rune(query)
	var spans []ui.Span
	start := 0
	for i := 0; i+len(needle) <= len(runes); {
		match := true
		for j, r := range needle {
			if unicode.ToLower(runes[i+j]) != unicode.ToLower(r) {
				match = false
				break
			}
		}
		if !match {
			i++
			continue
		}
		if i > start {
			spans = append(spans, ui.Span{Text: string(runes[start:i])})
		}
		spans = append(spans, ui.Span{Text: string(runes[i : i+len(needle)]), Background: highlight})
		i += len(needle)
		start = i
	}
	if start < len(runes) || len(spans) == 0 {
		spans = append(spans, ui.Span{Text: string(runes[start:])})
	}
	return spans
}

func (m *fileTreeModel) drawGuides(content ui.Element, row fileTreeRow, t *ui.Theme) {
	if row.depth == 0 {
		return
	}
	// Paint behind content, aligned to native ancestor arrows. No extra hit
	// targets or layout borders compete with the Outline's own row.
	content.Draw(func(p *ui.Painter, r ui.Rect) {
		parent := row.parent
		for level := row.depth - 1; level >= 0; level-- {
			color := t.Border.Alpha(.75)
			if parent == m.activeDir {
				color = t.TextMuted.Alpha(.75)
			}
			x := r.X - float32(row.depth-level)*fileTreeIndent - fileTreeArrow/2
			p.Fill(ui.Rect{X: x - .5, Y: r.Y, W: 1, H: r.H}, color, 0)
			parent = m.rows[parent].parent
		}
	})
}

func fileTreeRowRing(content ui.Element, depth int, color ui.Color) {
	content.DrawOver(func(p *ui.Painter, r ui.Rect) {
		left := 6 + float32(depth)*fileTreeIndent + fileTreeArrow
		p.Stroke(ui.Rect{X: r.X - left + .5, Y: r.Y + .5, W: r.W + left - 1, H: r.H - 1}, color, 2, 1)
	})
}
