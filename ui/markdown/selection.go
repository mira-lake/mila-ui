package markdown

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// The native selection belongs to the whole article. Its drag scrolling
// therefore misses scroll containers nested inside it, such as code fences
// and tables. Follow only the moving end, leaving Select All in place.
func (m *readerBodyMount) followSelection(root ui.Element) {
	type ends struct{ first, last ui.SelectedText }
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
		if !next.first.Element.Valid() || !m.gate.alive || !ui.Untrack(root.FocusWithin) ||
			!ui.Untrack(root.Selecting) && !m.view.extending {
			layout = nil
			return
		}
		// The native range is sorted. Its anchor is shared by successive
		// ranges, or identified by the press on the first table drag.
		reveal := func(part ui.SelectedText, pos int) bool {
			if part.Element == prev.first.Element && pos == prev.first.Start ||
				part.Element == prev.last.Element && pos == prev.last.End {
				return false
			}
			el := part.Element
			r := el.LayoutBounds()
			if r.W <= 0 || el.Shown().W >= r.W {
				return false
			}
			body, kind := containingBlock(m.view.tables, el), findBlockTable
			if !body.Valid() {
				body, kind = containingBlock(m.view.codeBodies, el), findBlockCode
				if !body.Valid() || m.d.st.wrapSignal().Peek() {
					return false
				}
			} else if !m.view.extending && el.Bounds().Contains(m.view.press) {
				return false
			}
			if layout == nil || layout.kind != kind {
				layout = &findBlockEntry{kind: kind}
			}
			layout.plain = part.Text
			th := m.presMemo.Peek().theme
			lay := layout.ensureLayout(r.W, th, false, false)
			if lay == nil {
				return false
			}
			x, _, _ := lay.Caret(pos)
			box := body.LayoutBounds()
			if (kind == findBlockCode || !m.view.extending) && r.X+x >= box.X && r.X+x < box.X+box.W {
				return false
			}
			if kind == findBlockTable {
				el.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true, Align: s.Center})
			} else if r.X+x < box.X {
				body.ScrollTo(x, 0)
			} else {
				body.ScrollTo(x+2*thCodeBlockPad(th)-box.W, 0)
			}
			return true
		}
		if !reveal(next.first, next.first.Start) {
			reveal(next.last, next.last.End)
		}
	})
}

func containingBlock(blocks map[ui.Element]struct{}, text ui.Element) ui.Element {
	y := text.LayoutBounds().Center().Y
	for el := range blocks {
		if r := el.LayoutBounds(); y >= r.Y && y < r.Y+r.H {
			return el
		}
	}
	return ui.Element{}
}
