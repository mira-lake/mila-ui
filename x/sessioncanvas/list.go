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
	cancel := func() {
		if state.track == list.Element {
			state.pendingLatest = false
		}
		restore = sessionPlace{}
		pending, jump.index = -1, -1
	}
	// A native row request cannot be withdrawn before its first layout.
	// Keep it here until the frame that will actually place it.
	scroll := state.Scroll
	type target struct {
		x, y   float32
		active bool
	}
	readTarget := func() target {
		x, y, active := scroll.Target()
		return target{x, y, active}
	}
	var earlier target
	c := ui.Current()
	var queued, placed bool
	place := func() {
		if queued || earlier.active {
			return
		}
		queued = true
		c.Post(func() {
			queued = false
			if pending < 0 || retired || earlier.active {
				return
			}
			placed = true
			appliedHeight = list.Bounds().H
			switch {
			case footer:
				list.ScrollTo(pending, style.End)
			case pending > 0 && hasCompanion && appliedHeight > 0:
				jump.index, jump.key, jump.placed = pending, pendingKey, false
				list.Reveal(pending, -min(lane.top, appliedHeight/2), appliedHeight)
			default:
				list.ScrollTo(pending, style.Start)
			}
		})
	}
	ui.Watch(readTarget, func(now, _ target) {
		if now.active {
			if now != earlier {
				cancel()
			}
		} else if pending >= 0 && earlier.active {
			earlier = target{}
			place()
		}
	})
	// Only read a live source in a binding. It can be suspended when
	// an asynchronous page is unavailable during a frame callback.
	placedItems := source.Static
	var empty bool
	if source.Live != nil {
		readers.WatchFunc(read, func(items, _ []T) {
			placedItems = items
			if len(items) == 0 {
				// The native list keeps its last anchor key even across an
				// empty layout. A refilled transcript starts afresh.
				empty = true
				list.KeepOffset(true)
				cancel()
				state.listPlace = sessionPlace{}
			} else if pending >= 0 {
				if index := resolve(items, pending, pendingKey); index < 0 {
					cancel()
				} else if index != pending {
					pending, placed = index, false
					place()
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
		state.pendingLatest = false
		items := placedItems
		if empty && len(items) > 0 {
			empty = false
			list.KeepOffset(false)
		}
		if pending >= 0 {
			if !placed {
				return
			}
			if !footer && hasCompanion && pending > 0 && h != appliedHeight {
				placed = false
				place()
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
		track:    list.Element,
		cancel:   cancel,
		atEnd:    list.AtEnd,
		hold:     list.HoldPlace,
		scrollBy: list.ScrollBy,
		follow: func(latest bool) {
			list.FollowEnd()
			if latest {
				cancel()
				list.ScrollToEnd()
			} else {
				list.HoldPlace()
			}
		},
		jump: func(index int, end bool) bool {
			items := ui.Untrack(read)
			if index < 0 || index >= len(items) {
				return false
			}
			cancel()
			earlier = ui.Untrack(readTarget)
			// An animation has already consumed its target and can be interrupted.
			earlier.active = earlier.active && !ui.Untrack(scroll.Scrolling)
			pending, pendingKey, footer, placed = index, key(items[index]), end, false
			place()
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
	cancel   func()
	atEnd    func() bool
	hold     func()
	scrollBy func(float32) bool
	follow   func(latest bool)
	jump     func(index int, footer bool) bool
}

type sessionColumn struct {
	width, top, bottom float32
	left, right        func() float32
}

func (lane sessionColumn) content(body func(), padding ...style.Attr) ui.Element {
	return ui.Column().Key("session-canvas-body-wrap").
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
