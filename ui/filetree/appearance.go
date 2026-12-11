package filetree

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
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

func fileTreeIconTint(tint theme.Tint, ignored bool) theme.Tint {
	if ignored {
		return theme.TintPercent(0)
	}
	return tint
}

func fileTreeDrawGlyph(
	n *FileNode,
	open bool,
	tint theme.Tint,
	muted s.Color,
	palette icons.FileTypePalette,
) {
	if n == nil {
		return
	}
	if n.Icon != nil {
		ui.Icon(n.Icon).Style(
			s.Width(16), s.Height(16),
			s.TextColor(muted),
			s.NoShrink(true),
		).AccessHidden(true)
		return
	}
	if n.Directory {
		palette.DrawFolder(open, 16, tint)
		return
	}
	palette.DrawFile(n.Name, 16, tint)
}

func fileTreeTone(tok *theme.Tokens, tone FileTreeStatusTone) s.Color {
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

func fileTreeMatchStyle(tok *theme.Tokens, selected bool, fill, baseColor s.Color) (searchmatch.HighlightStyle, s.Color, s.Color) {
	if selected {
		bg := theme.Composite(fill, tok.Surface.Canvas)
		return searchmatch.HighlightWeightOnly, s.Color{}, paintutil.FitInk(tok.Selection.Text, bg, theme.ContrastNormalText, tok.Text.Primary)
	}
	matchBg := tok.Selection.TextSurface
	if tok.Traits.FlatRestingSurfaces {
		// Lift search match backing on pure black OLED so matched segments read crisply.
		matchBg = tok.Surface.Canvas.Mix(tok.Accent.Blue.Mark, 0.36)
	}
	composed := theme.Composite(matchBg, tok.Surface.Canvas)
	matchColor := paintutil.FitInk(baseColor, composed, theme.ContrastNormalText, tok.Text.Primary)
	return searchmatch.HighlightDefault, matchBg, matchColor
}

func fileTreeSelectionFill(tok *theme.Tokens, active bool) s.Color {
	if active {
		return tok.Selection.Surface.Over(tok.Surface.Canvas)
	}
	if tok.Traits.FlatRestingSurfaces {
		return tok.Selection.Surface
	}
	return tok.Surface.Hover
}

func fileTreeSupportingInk(tok *theme.Tokens, fill s.Color) s.Color {
	if fill.A == 0 {
		return tok.Text.Muted
	}
	bg := theme.Composite(fill, tok.Surface.Canvas)
	return paintutil.FitInk(tok.Text.Muted, bg, theme.ContrastNormalText, tok.Selection.Text)
}

func fileTreeRevealPeakAlpha(tok *theme.Tokens) float32 {
	switch {
	case tok.Traits.FlatRestingSurfaces:
		return 0.22
	case tok.Mode == theme.AppearanceDark:
		return 0.18
	default:
		return 0.14
	}
}

// paintRowGuides paints hierarchy guide lines aligned to ancestor disclosure
// arrow centerlines directly across the full row bounds in LTR or RTL.
func paintRowGuides(p *ui.Painter, r ui.Rect, m *fileTreeModel, row fileTreeRow, border theme.BorderTokens, rtl bool) {
	if m == nil || row.Depth == 0 || r.W <= 0 || r.H <= 0 {
		return
	}
	pt := p.Theme()
	hairline := border.Hairline
	strong := border.Strong
	if pt != nil {
		hairline = pt.Resolve(hairline)
		strong = pt.Resolve(strong)
	}
	parent := row.Parent
	for level := row.Depth - 1; level >= 0; level-- {
		col := hairline
		if parent == m.activeDir {
			col = strong
		}
		x := r.X + 6 + float32(level)*fileTreeIndent + fileTreeArrow/2
		if rtl {
			x = r.X + r.W - 6 - float32(level)*fileTreeIndent - fileTreeArrow/2
		}
		p.Fill(ui.Rect{X: x - 0.5, Y: r.Y, W: 1, H: r.H}, col, 0)
		parent = m.Rows[parent].Parent
	}
}

func paintRowRing(p *ui.Painter, r ui.Rect, col s.Color) {
	if col.A == 0 || r.W <= 0 || r.H <= 0 {
		return
	}
	if pt := p.Theme(); pt != nil {
		col = pt.Resolve(col)
	}
	p.Border(r, col, 2, 1)
}
