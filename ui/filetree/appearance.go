package filetree

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"path/filepath"
	"strings"
	"unicode"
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
	Icon  *ui.SVG
	Text  string
	Color ui.Color
}

func fileTreeNodeGlyph(n *FileNode, open, monochrome bool, t *ui.Theme) fileTreeGlyph {
	g := fileTreeGlyph{Icon: n.Icon, Color: t.TextMuted}
	if g.Icon != nil {
		return g
	}
	if n.Directory {
		g.Icon = icons.FolderClosed()
		if open {
			g.Icon = icons.FolderOpen()
		}
		return g
	}
	g.Icon = icons.File()
	switch strings.ToLower(filepath.Ext(n.Name)) {
	case ".js", ".mjs", ".cjs", ".jsx":
		g.Text, g.Color = "JS", t.Warning
	case ".ts", ".mts", ".cts", ".tsx":
		g.Text, g.Color = "TS", t.Accent
	case ".go":
		g.Text, g.Color = "Go", t.Accent.Mix(t.Success, .55)
	case ".rs":
		g.Text, g.Color = "Rs", t.Warning.Mix(t.Danger, .4)
	case ".py", ".pyi":
		g.Text, g.Color = "Py", t.Accent
	case ".json", ".jsonc", ".json5":
		g.Icon, g.Color = icons.Braces(), t.Success
	case ".md", ".mdx", ".markdown":
		g.Text, g.Color = "M↓", t.Accent
	case ".html", ".htm", ".xml", ".vue", ".svelte":
		g.Icon, g.Color = icons.FileCode(), t.Warning
	case ".css", ".scss", ".sass", ".less":
		g.Text, g.Color = "#", t.Accent
	case ".yaml", ".yml", ".toml", ".ini", ".env":
		g.Icon, g.Color = icons.FileSliders(), t.Warning
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".ico":
		g.Icon, g.Color = icons.FileImage(), t.Accent.Mix(t.Danger, .45)
	case ".zip", ".gz", ".tar", ".7z":
		g.Icon, g.Color = icons.FileArchive(), t.Warning
	case ".txt", ".log":
		g.Icon = icons.FileText()
	}
	if n.Name == "go.mod" || n.Name == "go.sum" {
		g.Text, g.Color = "Go", t.Accent.Mix(t.Success, .55)
	}
	if n.Name == ".gitignore" || n.Name == ".gitattributes" {
		g.Icon, g.Color = icons.GitBranch(), t.Warning
	}
	if monochrome || n.Ignored {
		g.Color = t.TextMuted
	}
	return g
}

func fileTreeDrawGlyph(c *ui.Context, g fileTreeGlyph) {
	if g.Text != "" {
		ui.Text(c, g.Text).Font("monospace").FontSize(10).FontWeight(700).TextColor(g.Color).
			Size(16, 16).TextAlign(ui.Center).Shrink(0).AccessHidden(true)
	} else {
		ui.Icon(c, g.Icon).Size(16, 16).TextColor(g.Color).Shrink(0).AccessHidden(true)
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

func (m *fileTreeModel) drawGuides(content ui.Element, row fileTreeRow, t *ui.Theme, rtl bool) {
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
			if rtl {
				x = r.X + r.W + float32(row.depth-level)*fileTreeIndent + fileTreeArrow/2
			}
			p.Fill(ui.Rect{X: x - .5, Y: r.Y, W: 1, H: r.H}, color, 0)
			parent = m.Rows[parent].parent
		}
	})
}

func fileTreeRowRing(content ui.Element, depth int, color ui.Color, rtl bool) {
	content.DrawOver(func(p *ui.Painter, r ui.Rect) {
		left := 6 + float32(depth)*fileTreeIndent + fileTreeArrow
		x := r.X - left
		if rtl {
			x = r.X
		}
		p.Stroke(ui.Rect{X: x + .5, Y: r.Y + .5, W: r.W + left - 1, H: r.H - 1}, color, 2, 1)
	})
}
