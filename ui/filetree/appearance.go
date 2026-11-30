package filetree

import (
	"unicode"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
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

// FileTreeFolderClick controls whether plain primary clicks on a directory row
// toggle expansion in addition to selecting the row. The zero value
// (FileTreeFolderClickToggle) toggles expandable directories on row click.
type FileTreeFolderClick uint8

const (
	// FileTreeFolderClickToggle selects the directory row and toggles expansion
	// on plain primary click (and Enter). Modifier clicks, drags, context menus,
	// trailing controls, and inline rename keep their own behavior.
	FileTreeFolderClickToggle FileTreeFolderClick = iota
	// FileTreeFolderClickSelectOnly selects the directory row on click;
	// expansion stays on the disclosure arrow and Left/Right keyboard commands.
	FileTreeFolderClickSelectOnly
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

func fileTreeIconTint(o Options, ignored bool) theme.Tint {
	if o.MonochromeIcons || ignored {
		return theme.TintPercent(0)
	}
	return o.IconTint
}

func fileTreeDrawGlyph(c *ui.Context, palette icons.FileTypePalette, n *FileNode, open bool, tint theme.Tint, muted ui.Color) {
	glyph := n.Icon
	if glyph == nil {
		if n.Directory {
			palette.DrawFolder(c, open, 16, tint)
		} else {
			palette.DrawFile(c, n.Name, 16, tint)
		}
		return
	}
	ui.Icon(c, glyph).Size(16, 16).TextColor(muted).Shrink(0).AccessHidden(true)
}

func fileTreeTone(tok theme.Tokens, tone FileTreeStatusTone) ui.Color {
	switch tone {
	case FileTreeStatusSuccess:
		return tok.Status.Success.Text
	case FileTreeStatusWarning:
		return tok.Status.Warning.Text
	case FileTreeStatusDanger:
		return tok.Status.Danger.Text
	default:
		return tok.Text.Muted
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

func (m *fileTreeModel) drawGuides(content ui.Element, row fileTreeRow, border theme.BorderTokens, rtl bool) {
	if row.depth == 0 {
		return
	}
	// Paint behind content, aligned to native ancestor arrows. No extra hit
	// targets or layout borders compete with the Outline's own row.
	content.Draw(func(p *ui.Painter, r ui.Rect) {
		parent := row.parent
		for level := row.depth - 1; level >= 0; level-- {
			color := border.Hairline
			if parent == m.activeDir {
				color = border.Strong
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

func fileTreeRowRing(c *ui.Context, color ui.Color) {
	// The Outline builds this overlay alongside the indentation, arrow and
	// content. Its measured box spans the native row in either direction.
	ui.Box(c.Key("row-ring")).Absolute().Left(0).Right(0).Top(0).Bottom(0).
		IgnoreInput(true).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Stroke(r, color, 2, 1)
	})
}
