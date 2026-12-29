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
		return newSessionList(state, lane, readers.ListOf[T](items), key, row, len(o.Companion.Cards) > 0)
	})
}

func newSessionList[T any](state *State, lane sessionColumn, source readers.List[T], key func(T) int, row func(T), hasCompanion bool) *sessionList {
	read := source.Snapshot()
	jump := sessionJump{index: -1, rows: make(map[int]ui.ListRow)}
	restore := state.listPlace
	if restore.scroll != state.Scroll || state.pendingLatest {
		restore = sessionPlace{}
	}
	if restore.scroll != nil {
		scroll := restore.scroll
		ui.Watch(func() bool {
			_, _, explicit := scroll.Target()
			return explicit
		}, func(explicit, _ bool) {
			if explicit {
				restore = sessionPlace{}
			}
		})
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
		jump.mount(key(item), r)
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
	// Indices are only hints until the next layout. A history page can
	// arrive between navigation and placement.
	resolve := func(items []T, index, id int) int {
		if index >= 0 && index < len(items) && key(items[index]) == id {
			return index
		}
		for i, item := range items {
			if key(item) == id {
				return i
			}
		}
		return -1
	}
	pending := -1
	var pendingKey int
	var footer bool
	var appliedHeight float32
	place := func(index int, height float32) {
		pending, appliedHeight = index, height
		jump.index = -1
		switch {
		case footer:
			list.ScrollTo(index, style.End)
		case index > 0 && hasCompanion:
			if height > 0 {
				jump.index, jump.key, jump.placed = index, pendingKey, false
				list.Reveal(index, -min(lane.top, height/2), height)
			}
		default:
			list.ScrollTo(index, style.Start)
		}
	}
	// Only read a live source in a binding. It can be suspended when
	// an asynchronous page is unavailable during a frame callback.
	placedItems := source.Static
	if source.Live != nil {
		readers.WatchFunc(read, func(items, _ []T) {
			placedItems = items
			if pending >= 0 {
				if index := resolve(items, pending, pendingKey); index != pending {
					place(index, list.Bounds().H)
				}
			}
		}, nil)
	}
	ui.AfterFrame(func() {
		if retired || state.track != list.Element {
			return
		}
		h := list.Bounds().H
		if h <= 0 {
			return
		}
		items := placedItems
		if pending >= 0 {
			if !footer && hasCompanion && pending > 0 && h != appliedHeight {
				place(pending, h)
				return
			}
			pending = -1
		}
		// TrackScroll applies its saved numeric row during first layout.
		// Correct it only if the same message has moved in the meantime.
		if restore.scroll != nil {
			old := restore
			restore = sessionPlace{}
			if index := resolve(items, old.index, old.key); index >= 0 && index != old.index {
				list.Reveal(index, old.offset, h)
				return
			}
		}
		first, last := list.Visible()
		if first < last && first < len(items) {
			id := key(items[first])
			if row, ok := jump.rows[id]; ok {
				offset := list.LayoutBounds().Y - row.Element().LayoutBounds().Y
				state.listPlace = sessionPlace{scroll: state.mountedScroll, index: first, key: id, offset: offset}
			}
		}
	})
	if hasCompanion {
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
		track: list.Element,
		atEnd: list.AtEnd,
		hold:  list.HoldPlace,
		restore: func(at sessionPlace) {
			if index := resolve(placedItems, at.index, at.key); index >= 0 {
				list.Reveal(index, at.offset, list.Bounds().H)
			}
		},
		scrollBy: list.ScrollBy,
		follow: func(latest bool) {
			if latest {
				restore = sessionPlace{}
			}
			pending = -1
			jump.index = -1
			list.FollowEnd()
			if !latest {
				list.HoldPlace()
			}
		},
		jump: func(index int, end bool) bool {
			items := ui.Untrack(read)
			if index < 0 || index >= len(items) {
				return false
			}
			restore = sessionPlace{}
			pendingKey, footer = key(items[index]), end
			place(index, list.Bounds().H)
			return true
		},
	}
}

type sessionPlace struct {
	scroll     *ui.ScrollState
	index, key int
	offset     float32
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
	hold     func()
	restore  func(sessionPlace)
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
