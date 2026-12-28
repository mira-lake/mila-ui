package toolbar

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

type menuTarget struct {
	group, item string
	row         ui.Element
	disabled    ui.Reader[bool]
	subOpen     bool
}

// MenuParts registers traversal order as rows mount. Rebuild only for
// structural edits, retaining focus by identity, the nearest enabled row,
// or the menu panel when no enabled row survives.
func mountMenuLevel(c *ui.Context, panel ui.Element, order func() []string, build func(add func(string, string) *menuTarget)) {
	var keys []string
	var rows []*menuTarget
	var focus *menuTarget
	var index, generation int
	var focusPanel, fromSubmenu bool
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
		build(func(group, item string) *menuTarget {
			target := &menuTarget{group: group, item: item}
			rows = append(rows, target)
			return target
		})
		if focus == nil && !focusPanel {
			return
		}
		var best *menuTarget
		if focus != nil {
			for i, r := range rows {
				if !r.row.Valid() || r.disabled.Peek() {
					continue
				}
				if r.item == focus.item && r.group == focus.group {
					best = r
					break
				}
				if best == nil || i <= index {
					best = r
				}
			}
		}
		restoreSub := fromSubmenu
		focus = nil
		focusPanel = false
		fromSubmenu = false

		restore := func() {
			if best != nil && best.row.Valid() && !best.disabled.Peek() {
				best.row.Focus()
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
