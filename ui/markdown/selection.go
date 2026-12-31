package markdown

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// The native selection belongs to the whole article. Its drag scrolling
// therefore misses scroll containers nested inside it, such as code fences
// and tables. Follow only the moving end, leaving Select All in place.
func (m *readerBodyMount) followSelection(root ui.Element) {
	type ends struct {
		first, last ui.SelectedText
	}
	var layout *findBlockEntry
	readers.WatchAny(func() any {
		parts := root.SelectedTexts()
		if len(parts) == 0 {
			return ends{}
		}
		return ends{parts[0], parts[len(parts)-1]}
	}, func(nextRaw, prevRaw any) {
		next := nextRaw.(ends)
		prev, _ := prevRaw.(ends)
		if !next.first.Element.Valid() {
			layout = nil
			return
		}
		if !m.gate.alive || !ui.Untrack(root.FocusWithin) || !ui.Untrack(root.Selecting) && !m.view.extending {
			return
		}
		part, pos := next.last, next.last.End
		endFixed := prev.last.Element == next.last.Element && prev.last.End == next.last.End
		if endFixed || !prev.first.Element.Valid() && m.view.backwards {
			part, pos = next.first, next.first.Start
		}
		el := part.Element
		r, shown := el.LayoutBounds(), el.Shown()
		if shown.W >= r.W || r.W <= 0 {
			return
		}
		if body := m.view.codeBody(el); body.Valid() {
			if m.d.st.wrapSignal().Peek() {
				return
			}
			if layout == nil {
				layout = &findBlockEntry{kind: findBlockCode}
			}
			layout.plain = part.Text
			lay := layout.ensureLayout(r.W, m.presMemo.Peek().theme, false, false)
			if lay != nil {
				x, y, h := lay.Caret(pos)
				if x < shown.X || x >= shown.X+shown.W {
					el.Reveal(ui.Rect{X: x, Y: y, W: 1, H: h})
				}
			}
			return
		}
		// A table cell wraps to its column. Show the whole cell's text
		// inside its own horizontal viewport without moving the page.
		if viewport := m.d.st.outline.viewportEl; viewport.Valid() {
			bounds := viewport.LayoutBounds()
			if r.Y+r.H <= bounds.Y || r.Y >= bounds.Y+bounds.H {
				return
			}
		}
		th := m.presMemo.Peek().theme
		padding := th.TableCellPadding[0]*thFontSize(th) + theme.BorderWidthBase
		el.Reveal(ui.Rect{X: -padding, Y: r.H / 2, W: r.W + 2*padding, H: 1})
	})
}

func (v *readerViewState) codeBody(text ui.Element) ui.Element {
	y := text.LayoutBounds().Center().Y
	for el := range v.codeBodies {
		if r := el.LayoutBounds(); y >= r.Y && y < r.Y+r.H {
			return el
		}
	}
	return ui.Element{}
}
