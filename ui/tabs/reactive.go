package tabs

import (
	"runtime"
	"slices"
	"strconv"
	"unsafe"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

func closureInstanceID(fn func()) uintptr {
	if fn == nil {
		return 0
	}
	return *(*uintptr)(unsafe.Pointer(&fn))
}

type funcSlot struct {
	fn  func()
	gen uint64
}

func funcOpt(static func(), fn func() func()) (read func() funcSlot, dyn bool) {
	if fn != nil {
		var prevFn func()
		var gen uint64
		hasPrev := false
		m := readers.MemoFunc(func() funcSlot {
			f := fn()
			if !hasPrev || closureInstanceID(f) != closureInstanceID(prevFn) {
				gen++
				hasPrev = true
			}
			runtime.KeepAlive(prevFn)
			prevFn = f
			return funcSlot{fn: f, gen: gen}
		}, func(a, b funcSlot) bool {
			return a.gen == b.gen && (a.fn == nil) == (b.fn == nil)
		})
		// Resolve in option order without retaining the first closure in the strip.
		m.Peek()
		return m.Get, true
	}
	return func() funcSlot { return funcSlot{fn: static, gen: 1} }, false
}

func sameTabMetadata(a, b Item) bool {
	return a.ID == b.ID && a.Label == b.Label && a.Subtitle == b.Subtitle &&
		a.Icon == b.Icon && a.Disabled == b.Disabled && a.Closable == b.Closable &&
		a.Attention == b.Attention
}

func tabItemsEqual(a, b []Item) bool {
	return slices.EqualFunc(a, b, func(a, b Item) bool {
		return sameTabMetadata(a, b) && closureInstanceID(a.Content) == closureInstanceID(b.Content)
	})
}

type tabSnapshot struct {
	list       []Item
	rows       []string
	byKey      map[string]int
	byID       map[string]int
	contentVer map[string]uint64
	gen        uint64
}

func newTabSnapshotMemo(readRaw func() []Item) ui.Reader[*tabSnapshot] {
	var gen uint64
	var verSeq uint64
	var prevContent map[string]func()
	var prevVer map[string]uint64
	return ui.NewMemoFunc(func() *tabSnapshot {
		raw := readRaw()
		gen++
		if len(raw) == 0 {
			prevContent = nil
			prevVer = nil
			return &tabSnapshot{gen: gen}
		}
		cp := slices.Clone(raw)
		rows := make([]string, len(cp))
		byKey := make(map[string]int, len(cp))
		byID := make(map[string]int, len(cp))
		nextContent := make(map[string]func(), len(cp))
		nextVer := make(map[string]uint64, len(cp))
		for i, it := range cp {
			var key string
			if it.ID != "" {
				if _, exists := byID[it.ID]; !exists {
					byID[it.ID] = i
					key = "tab:" + it.ID
				} else {
					key = "tabdup:" + strconv.Itoa(i) + ":" + it.ID
				}
			} else {
				key = "tabempty:" + strconv.Itoa(i)
			}
			rows[i] = key
			byKey[key] = i
			nextContent[key] = it.Content
			if it.Content == nil {
				nextVer[key] = 0
			} else if prevFn, ok := prevContent[key]; ok && prevFn != nil && closureInstanceID(it.Content) == closureInstanceID(prevFn) {
				nextVer[key] = prevVer[key]
			} else {
				verSeq++
				nextVer[key] = verSeq
			}
		}
		runtime.KeepAlive(prevContent)
		prevContent = nextContent
		prevVer = nextVer
		return &tabSnapshot{
			list:       cp,
			rows:       rows,
			byKey:      byKey,
			byID:       byID,
			contentVer: nextVer,
			gen:        gen,
		}
	}, func(a, b *tabSnapshot) bool {
		return tabItemsEqual(a.list, b.list)
	})
}

func (s *tabSnapshot) rowID(key string) string {
	if i, ok := s.byKey[key]; ok {
		return s.list[i].ID
	}
	return ""
}

func (st *tabsState) peekSnapshot() *tabSnapshot {
	if snap := st.snapMemo.Peek(); snap != nil {
		return snap
	}
	// An async source can still be pending on the first layout.
	return &tabSnapshot{}
}

func (st *tabsState) guardButton(btn ui.Element, generation func() uint64, disabled func() bool) *mount.PressGuard {
	return mount.GuardPress(btn, st.probe.HostProbe, generation, func() bool {
		return st.probe.IsDisabledSync() || disabled()
	})
}

// An OnPointer handler claims touch gestures before the scroll view. For a
// non-draggable tab use native press changes and observe the matching release
// without capturing the pointer. Space retains its own selection owner.
func (row *tabRowRuntime) bindScrollPress(st *tabsState, disabled func() bool, dismissTip func()) func() bool {
	tab := row.tab
	var pointer, primary, released, canceled, focused, blocked bool
	var owner, edges, spaceOwner uint64
	var space bool
	reject := func() {
		blocked = true
		st.c.Post(func() { blocked = false })
	}
	tab.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			dismissTip()
			primary = ev.Button == 0
			pointer, released, canceled, blocked = primary, false, false, false
			owner = st.currentSelOwnerGen()
		case ui.InputPointerUp:
			if ev.Button == 0 {
				canceled = ev.Canceled
				released = primary && !canceled && owner == st.currentSelOwnerGen()
				if !released {
					reject()
				}
			}
		case ui.InputKeyDown:
			blocked = false
			if ev.Key == ui.KeySpace && !ev.Repeat && ui.Untrack(tab.Focused) {
				space, spaceOwner = true, st.currentSelOwnerGen()
			}
		case ui.InputKeyUp:
			if ev.Key == ui.KeySpace && space {
				space = false
				if spaceOwner != st.currentSelOwnerGen() {
					reject()
				}
			}
		}
	})
	tab.OnPress(func(down bool) {
		if down {
			blocked = false
			if !pointer {
				owner = st.currentSelOwnerGen()
			}
			edges, focused = st.probe.DisabledEdges(), ui.Untrack(tab.Focused)
		} else {
			if pointer && !released || edges != st.probe.DisabledEdges() || owner != st.currentSelOwnerGen() ||
				focused && !ui.Untrack(tab.Focused) || st.probe.IsDisabledSync() || disabled() {
				reject()
			}
			pointer, primary, released = false, false, false
		}
		row.setPressed(st, down && !disabled(), canceled)
		canceled = false
	})
	return func() bool {
		ui.Flush()
		veto := blocked
		blocked = false
		return !veto && st.alive && tab.Valid() && !st.probe.IsDisabledSync() && !disabled()
	}
}
