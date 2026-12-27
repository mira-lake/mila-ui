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
}

// MenuParts registers traversal order as rows mount. Rebuild only for
// structural edits, retaining focus by identity or the nearest enabled row.
func mountMenuLevel(order func() []string, build func(add func(string, string) *menuTarget)) {
	var keys []string
	var rows []*menuTarget
	var focus *menuTarget
	var index, generation int
	mount.KeyedInt(func() int {
		next := order()
		if !slices.Equal(keys, next) {
			focus = nil
			for i, r := range rows {
				if r.row.Valid() && ui.Untrack(r.row.Focused) {
					focus, index = r, i
					break
				}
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
		if focus == nil {
			return
		}
		var best *menuTarget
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
		focus = nil
		if best != nil {
			best.row.Focus()
		}
	})
}
