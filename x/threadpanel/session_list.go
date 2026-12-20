package threadpanel

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SessionListCanvas builds a SessionCanvas with a virtual, variable-height
// transcript. Each item has a unique stable integer key. Only visible rows
// and their neighbors are mounted. Keep persistent row state with the item,
// and use reactive bindings for content that changes under the same key.
//
// The list replaces Body and provides its own reading track. FullBleed is
// ignored. The dock, side panels and FollowLatest work as in SessionCanvas.
// SessionListCanvas panics if state is nil.
func SessionListCanvas[T any, V ui.ListValue[T]](state *SessionCanvasState, items V, key func(T) int, row func(T), o SessionCanvasOptions) ui.Element {
	if state == nil {
		panic("threadpanel: SessionListCanvas requires a non-nil *SessionCanvasState")
	}
	o.FullBleed = false
	return sessionCanvas(state, o, func(lane sessionColumn) *sessionList {
		return newSessionList(lane, readers.ListOf[T](items).Snapshot(), key, row, len(o.Companion.Cards) > 0)
	})
}

func newSessionList[T any](lane sessionColumn, read func() []T, key func(T) int, row func(T), hasCompanion bool) *sessionList {
	list := ui.List(read, key, func(item T, r ui.ListRow) {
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
	// Revealing space above a prompt can put the list's anchor in the
	// previous row. Hold the prompt while that row finishes measuring.
	target, targetKey := -1, 0
	if hasCompanion {
		list.HoldRow(func() (int, float32, bool) {
			if target >= 0 {
				first, last := list.Visible()
				items := ui.Untrack(read)
				if target < first || target >= last || target >= len(items) || key(items[target]) != targetKey {
					target = -1
				}
			}
			return target, 0, target >= 0
		})
	}
	return &sessionList{
		track:    list.Element,
		atEnd:    list.AtEnd,
		scrollBy: list.ScrollBy,
		follow: func(latest bool) {
			target = -1
			list.FollowEnd()
			if !latest {
				list.HoldPlace()
			}
		},
		jump: func(index int) bool {
			items := ui.Untrack(read)
			if index < 0 || index >= len(items) {
				return false
			}
			target = -1
			if height := list.Bounds().H; index > 0 && hasCompanion && height > 0 {
				// Reveal a viewport starting just above the target. This
				// clears the floating controls even for unmeasured rows.
				target, targetKey = index, key(items[index])
				list.Reveal(index, -min(lane.top, height/2), height)
			} else {
				list.ScrollTo(index, style.Start)
			}
			return true
		},
	}
}

// ScrollToRow brings a zero-based row to the top of the reading track,
// leaving room for floating companion controls. Near the end it scrolls
// as far as possible. It returns false for an invalid index or when no
// SessionListCanvas is mounted.
func (s *SessionCanvasState) ScrollToRow(index int) bool {
	return s != nil && s.list != nil && s.list.track.Valid() && s.list.jump(index)
}

// Separate the typed item source from the canvas's per-mount commands.
type sessionList struct {
	track    ui.Element
	atEnd    func() bool
	scrollBy func(float32) bool
	follow   func(latest bool)
	jump     func(index int) bool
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
			ui.Column().Key("session-canvas-body").
				Style(style.Width(style.Fill), style.MaxWidth(lane.width), style.MinWidth(0)).
				Children(func() {
					if body != nil {
						body()
					}
				})
		})
}
