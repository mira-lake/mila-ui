package picker

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// mountPickerRows keeps the complete accessibility tree for small collections.
// For large collections the active row stays mounted across wheel scrolling.
func mountPickerRows(keys func() []string, active *ui.Signal[string], scroll *popupScroll, position func(string) (int, bool), maxHeight func() float32, build func(string)) {
	ui.DynamicOn(func() bool { return len(keys()) > multiVirtualThreshold }, func(windowed bool) {
		if !windowed {
			mount.ForStrings(keys, build)
			return
		}
		list := ui.List(keys, func(k string) string { return k }, func(key string, r ui.ListRow) {
			r.Element().Role(ui.RoleNone)
			build(key)
		})
		// The host handles navigation over the logical row set.
		list.Element.OnKey(func(ui.KeyEvent) bool { return false })
		list.Role(ui.RoleNone).KeepFocus().Style(s.Width(s.Fill), s.MaxHeight(maxHeight))
		list.EstimatedRowHeight(selectRowMinHeight).KeepOffset(true).RowStyle(s.Radius(0))
		var kept [1]int
		keep := func() []int {
			i, ok := position(active.Peek())
			if !ok {
				return nil
			}
			kept[0] = i
			return kept[:]
		}
		readers.WatchString(active.Get, func(string, string) { list.Keep(keep) })
		// Pointer edits can focus a clipped row without moving the viewport.
		// Only explicit navigation brings the entire row into view.
		last := scroll.req.Peek().seq
		ui.Effect(func() {
			req := scroll.req.Get()
			if req.seq == last {
				return
			}
			last = req.seq
			if i, ok := position(req.id); ok && req.id == active.Peek() {
				first, end := list.Visible()
				var align s.Alignment
				if i < first {
					align = s.Start
				} else if i >= end {
					align = s.End
				}
				list.ScrollTo(i, align)
			}
		})
	})
}

// Keep a plain Select independent of the list widget. Each section retains
// its measured height while offscreen, including headings and descriptions.
// The active section is always present for focus and accessibility.
func mountFlatRows(read func() *popupSnapshot, active *ui.Signal[string], build func(popupDisplayRow)) {
	const batch = 16
	ui.DynamicOn(func() bool { return len(read().keys) > multiVirtualThreshold }, func(large bool) {
		if !large {
			forPopupRows(read, build)
			return
		}
		current := ui.NewMemo(func() int {
			i, ok := read().rowIndex(active.Get())
			if !ok {
				return -1
			}
			return i / batch
		})
		selected := ui.NewSelector(current)
		mount.ForStrings(func() []string {
			keys := make([]string, (len(read().keys)+batch-1)/batch)
			for i := range keys {
				keys[i] = strconv.Itoa(i)
			}
			return keys
		}, func(key string) {
			i, _ := strconv.Atoi(key)
			part := ui.Column().Style(s.Width(s.Fill), s.NoShrink(true))
			near := part.InView(ui.InViewOptions{Margin: s.Pad(2 * selectRowMinHeight)})
			keys := func() []string {
				all := read().keys
				return all[min(i*batch, len(all)):min((i+1)*batch, len(all))]
			}
			part.Children(func() {
				// A negative count mounts the actual rows. Unmeasured sections
				// only need an estimate when their row count changes.
				shown := false
				ui.DynamicOn(func() int {
					if near.Get() || selected.Is(i) {
						return -1
					}
					return len(keys())
				}, func(count int) {
					if count >= 0 {
						box := ui.Box().AccessHidden(true)
						estimate := float32(count) * selectRowMinHeight
						height := part.LayoutBounds().H
						measured := shown && height > 0
						shown = false
						if !measured {
							box.Style(s.Height(s.Px(estimate)))
							return
						}
						query := ui.Untrack(read).query
						box.Style(s.Height(func() float32 {
							if read().query.Equal(query) {
								return height
							}
							return estimate
						}))
						return
					}
					shown = true
					mount.ForStrings(keys, func(key string) { build(ui.Untrack(read).byKey[key]) })
				})
			})
		})
	})
}

func stopCancel(fn *func()) {
	if *fn != nil {
		cancel := *fn
		*fn = nil
		cancel()
	}
}

// Readers see only mounted options (and ScrollView wrappers sit between
// RoleListBox panels and option rows), so report logical option positions.
func bindOptionPosition(item ui.Element, id string, read func() *popupSnapshot) {
	key := pickerSafeKey("o:", id)
	var last uint64
	ui.Effect(func() {
		snap := read()
		if row, ok := snap.byKey[key]; ok && row.optPos > 0 {
			packed := uint64(uint32(row.optPos))<<32 | uint64(uint32(snap.optionCount))
			if packed != last && item.Valid() {
				last = packed
				item.PositionInSet(row.optPos, snap.optionCount)
			}
		}
	})
}

func trackRowTabStop(active *ui.Signal[string], rows map[string]ui.Element) {
	readers.WatchString(active.Get, func(id, prev string) {
		if row := rows[prev]; row.Valid() {
			row.TabStop(false)
		}
		if row := rows[id]; row.Valid() {
			row.TabStop(true)
		}
	})
}
