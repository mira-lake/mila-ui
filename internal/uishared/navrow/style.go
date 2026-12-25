// Package navrow supplies shared navigation row styling and inline actions.
package navrow

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Gap is the space between navigation row contents.
const Gap = 8

var navRowOverlayStyle = s.Of(
	s.Position(s.Absolute),
	s.Insets(0),
	s.ZIndex(10),
)

// Fill returns the row background for its current interaction state.
func Fill(tok theme.Tokens, selected, hovered, pressed bool) s.Color {
	if tok.Traits.FlatRestingSurfaces {
		switch {
		case selected && pressed:
			return tok.Selection.SurfacePressed
		case selected && hovered:
			return tok.Selection.SurfaceHover
		case selected:
			return tok.Selection.Surface
		case pressed:
			return tok.Selection.Surface.Mix(tok.Surface.Canvas, 0.25)
		case hovered:
			return tok.Selection.Surface.Mix(tok.Surface.Canvas, 0.50)
		default:
			return tok.Surface.Canvas
		}
	}
	switch {
	case selected && pressed:
		return tok.Selection.SurfacePressed
	case selected && hovered:
		return tok.Selection.SurfaceHover
	case selected:
		return tok.Selection.Surface
	case pressed:
		return tok.Surface.Pressed
	case hovered:
		return tok.Surface.Hover
	default:
		return s.Transparent
	}
}

// RowStyle returns the shared 34-DIP navigation row style bundle for a given
// appearance snapshot, indentation, and selection state, using native hover,
// press, checked, and disabled layers.
func RowStyle(tok theme.Tokens, indent float32, selected bool) s.Attr {
	rest := Fill(tok, selected, false, false)
	hover := Fill(tok, selected, true, false)
	press := Fill(tok, selected, false, true)
	var textAttr s.Attr
	var checkedAttr s.Attr
	if selected {
		textAttr = s.TextColor(tok.Selection.Text)
		checkedAttr = s.Checked(
			s.Background(rest),
			s.TextColor(tok.Selection.Text),
		)
	}
	return s.Of(
		s.Direction(s.Horizontal),
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Height(34),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Padding(0, 8),
		s.PaddingStart(8+max(0, indent)),
		s.Gap(Gap),
		s.Radius(tok.Radius.Control),
		s.Background(rest),
		textAttr,
		checkedAttr,
		s.Hover(s.Background(hover)),
		s.Pressed(s.Background(press)),
		s.Disabled(s.Background(rest)),
	)
}

// PaintFocus paints the navigation row keyboard focus outline over r.
func PaintFocus(p *ui.Painter, r ui.Rect, tok theme.Tokens, radius float32) {
	ring := tok.Focus
	col := paintutil.Color(p.Theme(), ring.Ring)
	p.Border(r, col, ring.Width, radius)
}

// PaintBlack paints the focus outline or OLED high-contrast selection outline
// over r.
func PaintBlack(p *ui.Painter, r ui.Rect, tok theme.Tokens, radius float32, focusVisible, selected bool) {
	if focusVisible {
		PaintFocus(p, r, tok, radius)
		return
	}
	if tok.HighContrast && selected {
		edge := paintutil.Color(p.Theme(), tok.Selection.Border)
		p.Border(r, edge, 1, radius)
	}
}

// StyleNavigationRow gives navigation destinations and tree rows a shared
// 34-DIP full-width hit, hover, and selection geometry. Apply before adding row
// content. Caller Draw, DrawOver, and Disabled slots on row are preserved.
func StyleNavigationRow[S ui.BoolValue](row ui.Element, depth int, selected S) ui.Element {
	return StyleIndented(row, 16*float32(max(0, depth)), selected)
}

// StyleIndented styles a navigation row at a resolved indentation with reactive
// appearance, selection, and non-clobbering focus/OLED outlines.
func StyleIndented[S ui.BoolValue](row ui.Element, indent float32, selected S) ui.Element {
	if !row.Valid() {
		return row
	}
	readSel, selDyn, initSel := readers.MemoBool(selected)
	if selDyn {
		row.Checked(readSel)
	} else {
		row.Checked(initSel)
	}
	row.FocusRing(false)

	overlayCanvas, _ := paintutil.PassiveCanvas(row, navRowOverlayStyle)
	tokens := paintutil.ObserveThemeOn(overlayCanvas, func(p *ui.Painter, r ui.Rect, tok *theme.Tokens) {
		radius := tok.Radius.Control
		focusVis := ui.Untrack(row.FocusVisible)
		sel := ui.Untrack(readSel)
		if tok.Traits.StrokeElevation {
			PaintBlack(p, r, *tok, radius, focusVis, sel)
		} else if focusVis {
			PaintFocus(p, r, *tok, radius)
		}
	})

	row.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		return RowStyle(*tok, indent, readSel())
	}))

	if overlayCanvas.Valid() {
		ui.OnCleanup(overlayCanvas.Remove)
		type outlineSnap struct {
			tok      uint64
			focusVis bool
			sel      bool
		}
		paintutil.RepaintOn(func() any {
			return outlineSnap{
				tok:      paintutil.TokenStamp(tokens.Get()),
				focusVis: row.FocusVisible(),
				sel:      readSel(),
			}
		}, overlayCanvas)
	}
	return row
}
