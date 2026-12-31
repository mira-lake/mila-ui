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
		inside      bool
	}
	// OnPointer makes the selectable root take finger drags away from
	// native scrolling. Its parent still sees hover transitions during
	// mouse capture, including a crossing within a single character.
	if m.mountedTables && m.view.inside == nil {
		m.view.inside = ui.NewSignal(false)
		m.view.frame.OnHover(m.view.inside.Set)
	}
	var layout *findBlockEntry
	readers.WatchAny(func() any {
		parts := root.SelectedTexts()
		if len(parts) == 0 {
			return ends{}
		}
		return ends{parts[0], parts[len(parts)-1], m.view.inside != nil && m.view.inside.Get()}
	}, func(nextRaw, prevRaw any) {
		next := nextRaw.(ends)
		prev, _ := prevRaw.(ends)
		if !next.first.Element.Valid() || !m.gate.alive || !ui.Untrack(root.FocusWithin) ||
			!m.view.extending && (m.view.touch || !ui.Untrack(root.Selecting)) {
			layout = nil
			return
		}
		reveal := func(part ui.SelectedText, pos int) bool {
			el := part.Element
			r := el.LayoutBounds()
			if r.W <= 0 || el.Shown().W >= r.W {
				return false
			}
			// The native selection keeps focus on the text where the drag began.
			table := containingBlock(m.view.tables, el)
			if table.Valid() && !m.view.extending {
				if next.inside || next.first.Element != next.last.Element && el.Focused() {
					return false
				}
			} else if el == prev.first.Element && pos == prev.first.Start || el == prev.last.Element && pos == prev.last.End {
				return false
			}
			if table.Valid() {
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
			lay := layout.ensureLayout(r.W, th, false, false)
			if lay == nil {
				return false
			}
			x, _, _ := lay.Caret(pos)
			box := body.LayoutBounds()
			if r.X+x >= box.X && r.X+x < box.X+box.W {
				return false
			}
			if r.X+x < box.X {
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
