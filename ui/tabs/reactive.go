package tabs

import (
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

var disabledLayoutStyle = s.Of(
	s.Position(s.Absolute),
	s.Size(0),
	s.Disabled(s.Width(1)),
)

// tabsDisabled mirrors effective disabled state (direct or inherited from an
// ancestor) on the returned tabs root without writing Disabled onto root.
type tabsDisabled struct {
	host     ui.Element
	leaf     ui.Element
	size     ui.Reader[ui.Size]
	eff      ui.Reader[bool]
	sentinel ui.Element
	alive    bool
}

func newTabsDisabled(host ui.Element) *tabsDisabled {
	d := &tabsDisabled{
		host:     host,
		sentinel: paintutil.DisabledProbe(host),
		alive:    true,
	}
	if leaf, ok := paintutil.PassiveCanvas(host, disabledLayoutStyle); ok {
		d.leaf = leaf
		d.size = leaf.Size()
	} else {
		d.eff = paintutil.EffectiveDisabled(host)
	}
	ui.OnCleanup(func() {
		d.alive = false
		d.host = ui.Element{}
		d.leaf = ui.Element{}
		d.sentinel = ui.Element{}
	})
	return d
}

// Get subscribes to the effective disabled state (true = disabled).
func (d *tabsDisabled) Get() bool {
	if d == nil {
		return true
	}
	if d.size != nil {
		sz := d.size.Get()
		return !d.alive || !d.host.Valid() || !d.leaf.Valid() || sz.Width > 0
	}
	return !d.alive || !d.host.Valid() || d.eff.Get()
}

// Peek samples the effective disabled state without subscribing.
func (d *tabsDisabled) Peek() bool {
	if d == nil || !d.alive || !d.host.Valid() {
		return true
	}
	if d.sentinel.Valid() {
		if !paintutil.DisabledNow(d.host, d.sentinel) {
			return false
		}
		if _, _, ok := d.host.WindowToLocal(0, 0); ok {
			return true
		}
	}
	if d.size != nil {
		return !d.leaf.Valid() || d.size.Peek().Width > 0
	}
	return d.eff.Peek()
}

// syncNow flushes pending reactive disabled bindings and probes the synchronous
// disabled transform so zero-frame ancestor disables block clicks immediately.
func (d *tabsDisabled) syncNow() bool {
	if d == nil {
		return true
	}
	ui.Flush()
	if !d.alive || !d.host.Valid() {
		return true
	}
	if !d.sentinel.Valid() {
		return d.Peek()
	}
	if !paintutil.DisabledNow(d.host, d.sentinel) {
		return false
	}
	_, _, ok := d.host.WindowToLocal(0, 0)
	return ok || d.Peek()
}

func sameTabMetadata(a, b Item) bool {
	return a.ID == b.ID && a.Label == b.Label && a.Subtitle == b.Subtitle &&
		a.Icon == b.Icon && a.Disabled == b.Disabled && a.Closable == b.Closable &&
		a.Attention == b.Attention
}

type tabSnapshot struct {
	list       []Item
	hasContent []bool
	rows       []string
	byKey      map[string]int
	byID       map[string]int
	gen        uint64
}

func tabSnapshotsEqual(a, b *tabSnapshot) bool {
	return slices.EqualFunc(a.list, b.list, sameTabMetadata) && slices.Equal(a.hasContent, b.hasContent)
}

func newTabSnapshotMemo(readRaw func() []Item, latestContent *map[string]func()) ui.Reader[*tabSnapshot] {
	var gen uint64
	return ui.NewMemoFunc(func() *tabSnapshot {
		raw := readRaw()
		gen++
		if len(raw) == 0 {
			if latestContent != nil {
				*latestContent = nil
			}
			return &tabSnapshot{gen: gen}
		}
		cp := slices.Clone(raw)
		hasContent := make([]bool, len(cp))
		rows := make([]string, len(cp))
		byKey := make(map[string]int, len(cp))
		byID := make(map[string]int, len(cp))
		var content map[string]func()
		for i := range cp {
			it := &cp[i]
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
			if it.Content != nil {
				hasContent[i] = true
				if content == nil {
					content = make(map[string]func(), len(cp))
				}
				content[key] = it.Content
				it.Content = nil
			}
		}
		if latestContent != nil {
			*latestContent = content
		}
		return &tabSnapshot{
			list:       cp,
			hasContent: hasContent,
			rows:       rows,
			byKey:      byKey,
			byID:       byID,
			gen:        gen,
		}
	}, tabSnapshotsEqual)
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

// bindButtonClick guards an internal button click against secondary-button
// capture steal and mid-press ancestor or element disabling.
func (st *tabsState) bindButtonClick(btn ui.Element, disabled func() bool, onClick func()) {
	if !btn.Valid() || onClick == nil {
		return
	}
	c := st.c
	alive := true
	ui.OnCleanup(func() { alive = false })

	var (
		pointerActive   bool
		primaryDown     bool
		awaitingRelease bool
		pressCanceled   bool
		clearPosted     bool
	)
	scheduleClear := func(clearCanceled bool) {
		if clearPosted {
			if clearCanceled {
				c.Post(func() {
					if alive && !awaitingRelease {
						pressCanceled = false
					}
				})
			}
			return
		}
		clearPosted = true
		c.Post(func() {
			clearPosted = false
			if alive && !awaitingRelease {
				pointerActive = false
				primaryDown = false
				if clearCanceled {
					pressCanceled = false
				}
			}
		})
	}
	btn.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 {
				pressCanceled = false
				awaitingRelease = true
			}
		case ui.InputPointerUp:
			if ev.Button == 0 && !ev.Canceled {
				awaitingRelease = false
			}
		case ui.InputKeyDown:
			pressCanceled = false
		}
	})
	btn.OnPress(func(down bool) {
		if !down && awaitingRelease {
			pressCanceled = true
			primaryDown = false
			awaitingRelease = false
			scheduleClear(false)
		}
	})
	btn.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			pointerActive = true
			primaryDown = ev.Button == 0
			pressCanceled = false
		case ui.PointerCancel:
			pointerActive = false
			primaryDown = false
			awaitingRelease = false
		case ui.PointerRelease:
			if ev.Button != 0 {
				primaryDown = false
			}
			scheduleClear(true)
		}
	})
	btn.OnClick(func() {
		if pressCanceled {
			pressCanceled = false
			pointerActive = false
			primaryDown = false
			awaitingRelease = false
			return
		}
		if pointerActive {
			pointerActive = false
			ok := primaryDown && !awaitingRelease
			primaryDown = false
			awaitingRelease = false
			if !ok {
				return
			}
		}
		if !st.alive || !btn.Valid() || st.dis.syncNow() || (disabled != nil && disabled()) {
			return
		}
		onClick()
	})
}

// bindTabPress observes press and release lifecycles on a tab element. For
// non-draggable tabs this avoids OnPointer so touch scroll gestures pass through
// to the horizontal scroll view; draggable tabs additionally feed pointer events
// to tabDragHost.
func (row *tabRowRuntime) bindTabPress(st *tabsState, disabled func() bool, dismissTip func(), onPointer func(ui.PointerEvent)) func() bool {
	tab := row.tab
	var pointer, primary, released, canceled, focused, blocked bool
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
		case ui.InputPointerUp:
			if ev.Button == 0 {
				canceled = ev.Canceled
				released = primary && !canceled
				if !released {
					reject()
				}
			}
		case ui.InputKeyDown:
			blocked = false
		}
	})
	if onPointer != nil {
		tab.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				dismissTip()
				if ev.Button == 0 {
					primary = true
					pointer, released, canceled, blocked = true, false, false, false
					focused = ui.Untrack(tab.Focused)
					if !disabled() {
						row.setPressed(st, true, false)
					}
				} else {
					primary = false
					reject()
				}
			case ui.PointerRelease:
				if ev.Button == 0 {
					row.setPressed(st, false, false)
					if pointer && (!released || (focused && !ui.Untrack(tab.Focused)) || st.dis.syncNow() || disabled()) {
						reject()
					}
					pointer, primary, released = false, false, false
				} else {
					primary = false
				}
			case ui.PointerCancel:
				pointer, primary, released = false, false, false
				row.setPressed(st, false, true)
			}
			onPointer(ev)
		})
	} else {
		tab.OnPress(func(down bool) {
			if down {
				blocked = false
				focused = ui.Untrack(tab.Focused)
			} else {
				if (pointer && !released) || (focused && !ui.Untrack(tab.Focused)) || st.dis.syncNow() || disabled() {
					reject()
				}
				pointer, primary, released = false, false, false
			}
			row.setPressed(st, down && !disabled(), canceled)
			canceled = false
		})
	}
	return func() bool {
		ui.Flush()
		veto := blocked
		blocked = false
		return !veto && st.alive && tab.Valid() && !st.dis.syncNow() && !disabled()
	}
}
