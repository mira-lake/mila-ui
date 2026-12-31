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
		// The native range is sorted. Its anchor is the endpoint shared
		// by successive ranges, even after the caret crosses it. On the
		// first drag the press is visible, so only a clipped end moves.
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
			if containingBlock(m.view.tables, el).Valid() {
				el.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true, Align: s.Center})
				return true
			}
			body := containingBlock(m.view.codeBodies, el)
			if !body.Valid() || m.d.st.wrapSignal().Peek() {
				return false
			}
			if layout == nil {
				layout = &findBlockEntry{kind: findBlockCode}
			}
			layout.plain = part.Text
			th := m.presMemo.Peek().theme
			if lay := layout.ensureLayout(r.W, th, false, false); lay != nil {
				x, _, _ := lay.Caret(pos)
				box := body.LayoutBounds()
				if r.X+x < box.X {
					body.ScrollTo(x, 0)
					return true
				} else if r.X+x >= box.X+box.W {
					body.ScrollTo(x+2*thCodeBlockPad(th)-box.W, 0)
					return true
				}
			}
			return false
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
