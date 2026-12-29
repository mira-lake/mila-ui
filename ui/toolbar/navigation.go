package toolbar

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

type menuRowKey struct {
	id       string
	kind     toolbarcore.InlineItemKind
	keepOpen bool
}

type menuTarget struct {
	item         string
	recoverFocus func()
	row          ui.Element
	disabled     ui.Reader[bool]
	subOpen      bool
}

// MenuParts registers traversal order as rows mount. Rebuild only for
// structural edits, retaining focus by identity, the nearest enabled row,
// or the menu panel when no enabled row survives.
func mountMenuLevel(c *ui.Context, panel ui.Element, order func() []menuRowKey, build func(add func(string) *menuTarget)) {
	var keys []menuRowKey
	var rows []*menuTarget
	var focus *menuTarget
	var index, generation int
	var focusPanel, fromSubmenu bool
	restoreRow := func(item string, index int) {
		var best ui.Element
		distance := len(rows) + index + 1
		for i, r := range rows {
			if !r.row.Valid() || r.disabled.Peek() {
				continue
			}
			if r.item == item {
				best = r.row
				break
			}
			if d := max(i-index, index-i); d < distance {
				best, distance = r.row, d
			}
		}
		if best.Valid() {
			best.Focus()
		} else if panel.Valid() {
			panel.Focus()
		}
	}
	mount.KeyedInt(func() int {
		next := order()
		if !slices.Equal(keys, next) {
			focus = nil
			focusPanel = false
			fromSubmenu = false
			for i, r := range rows {
				if r.row.Valid() && ui.Untrack(r.row.Focused) {
					focus, index = r, i
					break
				}
			}
			if focus == nil && c != nil && c.FocusInOverlay() {
				for i, r := range rows {
					if r.subOpen {
						focus, index, fromSubmenu = r, i, true
						break
					}
				}
			}
			if focus == nil && panel.Valid() && ui.Untrack(panel.Focused) {
				focusPanel = true
			}
			keys = next
			generation++
		}
		return generation
	}, func(_ int) {
		rows = nil
		build(func(item string) *menuTarget {
			pos := len(rows)
			target := &menuTarget{item: item, recoverFocus: func() { restoreRow(item, pos) }}
			rows = append(rows, target)
			return target
		})
		if focus == nil && !focusPanel {
			return
		}
		previous, pos := focus, index
		restoreSub := fromSubmenu
		focus = nil
		focusPanel = false
		fromSubmenu = false

		restore := func() {
			if previous != nil {
				restoreRow(previous.item, pos)
			} else if panel.Valid() {
				panel.Focus()
			}
		}
		restore()
		if restoreSub && c != nil {
			c.Post(func() {
				if panel.Valid() && !c.FocusInOverlay() && !ui.Untrack(c.Root().FocusWithin) {
					restore()
				}
			})
		}
	})
}
