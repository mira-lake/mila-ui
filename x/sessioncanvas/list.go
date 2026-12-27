package sessioncanvas

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ListCanvas builds a Canvas with a virtual, variable-height transcript. Each
// item has a unique stable integer key. Only visible rows and their neighbors
// are mounted. Keep persistent row state with the item, and use reactive
// bindings for content that changes under the same key.
//
// The list replaces Body and provides its own reading track. FullBleed is
// ignored. The dock, side panels and FollowLatest work as in Canvas.
// ListCanvas panics if state is nil.
func ListCanvas[T any, V ui.ListValue[T]](state *State, items V, key func(T) int, row func(T), o Options) ui.Element {
	if state == nil {
		panic("sessioncanvas: ListCanvas requires a non-nil *State")
	}
	o.FullBleed = false
	return sessionCanvas(state, o, func(lane sessionColumn) *sessionList {
		return newSessionList(lane, readers.ListOf[T](items).Snapshot(), key, row, len(o.Companion.Cards) > 0)
	})
}

func newSessionList[T any](lane sessionColumn, read func() []T, key func(T) int, row func(T), hasCompanion bool) *sessionList {
	jump := sessionJump{index: -1}
	if hasCompanion {
		jump.rows = make(map[int]ui.ListRow)
	}
	// A pending reveal can request new rows during an exit animation,
	// after the list source and the column's layout bindings are gone.
	retired := false
	ui.OnCleanup(func() {
		retired = true
		jump.index = -1
	})
	list := ui.List(read, key, func(item T, r ui.ListRow) {
		if retired {
			return
		}
		if hasCompanion {
			jump.mount(key(item), r)
		}
		// The outer padding scrolls with the first and last rows.
		lane.content(func() { row(item) }, style.PaddingTop(func() float32 {
			if r.Index() == 0 {
				return lane.top
			}
			return 0
		}), style.PaddingBottom(func() float32 {
			if r.Index() == len(read())-1 {
				return lane.bottom
			}
			return 0
		}))
	}).Style(style.Gap(theme.SpaceSection))
	pending := -1
	var pendingKey int
	var appliedHeight float32
	reveal := func(index, id int, height float32) {
		jump.index, jump.key, jump.placed = index, id, false
		list.Reveal(index, -min(lane.top, height/2), height)
	}
	if hasCompanion {
		// Recheck the first layout after a request. A dock can resize the
		// viewport in the same batch, or the list may not be laid out yet.
		ui.AfterFrame(func() {
			if retired || pending < 0 {
				return
			}
			h := list.Bounds().H
			if h <= 0 {
				return
			}
			index := pending
			pending = -1
			if h != appliedHeight {
				items := ui.Untrack(read)
				if index < len(items) && key(items[index]) == pendingKey {
					reveal(index, pendingKey, h)
				}
			}
		})
		list.HoldRow(func() (int, float32, bool) {
			if jump.index >= 0 {
				first, last := list.Visible()
				if jump.index < first || jump.index >= last || !jump.atLanding(list.Element) {
					jump.index = -1
				}
			}
			return jump.index, 0, jump.index >= 0
		})
	}
	return &sessionList{
		track:    list.Element,
		atEnd:    list.AtEnd,
		scrollBy: list.ScrollBy,
		follow: func(latest bool) {
			pending = -1
			jump.index = -1
			list.FollowEnd()
			if !latest {
				list.HoldPlace()
			}
		},
		jump: func(index int, footer bool) bool {
			items := ui.Untrack(read)
			if index < 0 || index >= len(items) {
				return false
			}
			pending = -1
			jump.index = -1
			if footer {
				list.ScrollTo(index, style.End)
			} else if index > 0 && hasCompanion {
				// Reveal a viewport starting just above the target. This
				// clears the floating controls even for unmeasured rows.
				pending, pendingKey, appliedHeight = index, key(items[index]), list.Bounds().H
				if appliedHeight > 0 {
					reveal(index, pendingKey, appliedHeight)
				}
			} else {
				list.ScrollTo(index, style.Start)
			}
			return true
		},
	}
}

// The space above a jump destination can leave the list anchored in the
// previous row. Hold the destination while that row finishes measuring.
type sessionJump struct {
	rows       map[int]ui.ListRow
	index, key int
	top        float32
	placed     bool
}

func (j *sessionJump) mount(key int, row ui.ListRow) {
	j.rows[key] = row
	ui.OnCleanup(func() {
		if j.rows[key] == row {
			delete(j.rows, key)
		}
	})
}

// A change in the row's position within the viewport hands control back
// to the reader, regardless of how they scrolled. Use only mounted rows:
// an exiting list may still lay out after its item source is disposed.
func (j *sessionJump) atLanding(track ui.Element) bool {
	row, ok := j.rows[j.key]
	if !ok || ui.Untrack(row.Index) != j.index {
		return false
	}
	b := row.Element().LayoutBounds()
	if b.W <= 0 {
		return true // Still measuring, with no placement to compare.
	}
	y := b.Y - track.LayoutBounds().Y
	if !j.placed {
		j.top, j.placed = y, true
	}
	return y >= j.top-0.5 && y <= j.top+0.5
}

// ScrollToRow brings a zero-based row to the top of the reading track,
// leaving room for floating companion controls. Near the end it scrolls
// as far as possible. It returns false for an invalid index or when no
// ListCanvas is mounted.
func (s *State) ScrollToRow(index int) bool {
	return s != nil && s.list != nil && s.list.track.Valid() && s.list.jump(index, false)
}

// ScrollToRowEnd brings the bottom of a row into view. Use it to reach the
// controls at the end of an expanded row taller than the reading area.
// It returns false for an invalid index or an unmounted list.
func (s *State) ScrollToRowEnd(index int) bool {
	return s != nil && s.list != nil && s.list.track.Valid() && s.list.jump(index, true)
}

// Separate the typed item source from the canvas's per-mount commands.
type sessionList struct {
	track    ui.Element
	atEnd    func() bool
	scrollBy func(float32) bool
	follow   func(latest bool)
	jump     func(index int, footer bool) bool
}

type sessionColumn struct {
	width, top, bottom float32
	left, right        func() float32
}

func (lane sessionColumn) content(body func(), padding ...style.Attr) {
	ui.Column().Key("session-canvas-body-wrap").
		Style(padding...).
		Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.PaddingStart(lane.left), style.PaddingEnd(lane.right)).
		Children(func() {
			column := ui.Column().Key("session-canvas-body").Style(style.Width(style.Fill), style.MinWidth(0))
			if lane.width > 0 {
				column.Style(style.MaxWidth(lane.width))
			}
			column.Children(func() {
				if body != nil {
					body()
				}
			})
		})
}
