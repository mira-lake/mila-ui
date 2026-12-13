package threadpanel

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type panelUpdates struct {
	revision      *ui.Signal[uint64]
	cancelPreview func()
}

// Refresh publishes direct edits to the panel's retained fields. Use the
// snapshot reader for host data. Call Refresh on the UI thread.
func (p *panelUpdates) Refresh() {
	if p.revision != nil {
		p.revision.Set(p.revision.Peek() + 1)
	}
}

func (p *panelUpdates) changes() uint64 {
	if p.revision == nil {
		p.revision = ui.NewSignal(uint64(0))
	}
	return p.revision.Get()
}

func scrollState(slot **ui.ScrollState) *ui.ScrollState {
	if *slot == nil {
		*slot = ui.NewScrollState()
	}
	return *slot
}

// fieldSignal binds a control to its owner's retained value for this mount.
// Skip initial delivery so rebuilding a disclosure cannot trigger a change.
func fieldSignal[T comparable](field *T, changed ...func()) *ui.Signal[T] {
	value := ui.NewSignal(*field)
	readers.WatchSnapshot(value.Get, func(v, _ T) {
		if *field == v {
			return
		}
		*field = v
		for _, notify := range changed {
			notify()
		}
	})
	return value
}

func panelRTL(c *ui.Context) bool {
	return ui.Untrack(func() bool { return c.Direction() == ui.RightToLeft })
}

func panelFrame() ui.Element { return ui.Column().Style(s.Size(s.Fill), s.MinWidth(0), s.MinHeight(0)) }
func hoverOf(el ui.Element) *ui.Signal[bool] {
	over := ui.NewSignal(false).OwnedWrite()
	el.OnHover(over.Set)
	return over
}

// A session outline includes independent, focusable actions on each row.
// Reserve slots in tree order so opening a dynamic branch does not move its
// children past later siblings. Tab still reaches the actions within a row.
type sessionRows []struct {
	el    ui.Element
	depth int
}

func (rows *sessionRows) reserve(count int) int {
	first := len(*rows)
	*rows = append(*rows, make(sessionRows, count)...)
	return first
}

func (rows *sessionRows) row(index int, id string, depth int, open *bool, refresh func()) ui.Element {
	row := ui.Row().Key(threadPanelSafeKey("session-", id)).Role(ui.RoleTreeItem).Level(depth + 1).Focusable().TabStop(true)
	slot := &(*rows)[index]
	slot.el, slot.depth = row, depth
	ui.OnCleanup(func() {
		if (*rows)[index].el == row {
			(*rows)[index].el = ui.Element{}
		}
	})
	if open != nil {
		row.Expanded(*open)
	}
	back, forward := ui.KeyLeft, ui.KeyRight
	if panelRTL(ui.Current()) {
		back, forward = forward, back
	}
	row.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
		from, step := index+1, 1
		switch k.Key {
		case ui.KeyDown:
		case ui.KeyUp:
			from, step = index-1, -1
		case ui.KeyHome:
			from = 0
		case ui.KeyEnd:
			from, step = len(*rows)-1, -1
		case back:
			if open != nil && *open {
				*open = false
				refresh()
				return true
			}
			from, step = index-1, -1
		case forward:
			if open == nil {
				return true
			}
			if !*open {
				*open = true
				refresh()
				return true
			}
		default:
			return false
		}
		for i := from; i >= 0 && i < len(*rows); i += step {
			next := (*rows)[i]
			if !next.el.Valid() || k.Key == back && next.depth >= depth {
				continue
			}
			if k.Key != forward || next.depth > depth {
				next.el.Focus()
			}
			break
		}
		return true
	})
	return row
}

func panelPress(el ui.Element) *mount.PressGuard {
	probe := paintutil.NewHostProbe(false, nil, nil)
	probe.Attach(el)
	return mount.GuardPress(el, probe, nil, ui.Current().WindowHidden().Peek)
}

func onPanelClick(el ui.Element, action func()) ui.Element {
	probe := paintutil.NewHostProbe(false, nil, nil)
	probe.Attach(el)
	hidden := ui.Current().WindowHidden()
	// Scroll overlays can receive the observed release while the native
	// button retains capture. Track that button's action for the whole press.
	alive := true
	ui.OnCleanup(func() { alive = false })
	mount.BindOwnerClick(el, &alive, mount.StaticOwner(&action),
		func(fn *func()) bool { return *fn != nil },
		func(fn *func()) { (*fn)() },
		mount.ClickOptions{Unavailable: func() bool {
			return !el.Valid() || hidden.Peek() || probe.IsDisabledSync()
		}})
	return el
}

type panelSnapshot struct {
	prepare, build func()
}

// Keep snapshot dependencies separate from reads made by child controls.
// A new host publication also covers mutations to arrays held in place.
// Only track a size here when it selects the panel layout. Child controls
// that fit their own viewport should not remount the surrounding editors.
func mountSnapshot[D, O any](updates *panelUpdates, size ui.Reader[ui.Size], data D, opts O, read func() (D, O), build func(D, O), prepare ...func(D, O)) {
	mountPanel(updates, size, func() *panelSnapshot {
		d, o := data, opts
		if read != nil {
			d, o = read()
		}
		return &panelSnapshot{
			prepare: func() {
				for _, sync := range prepare {
					sync(d, o)
				}
			},
			build: func() { build(d, o) },
		}
	})
}

func mountPanel(updates *panelUpdates, size ui.Reader[ui.Size], capture func() *panelSnapshot) {
	c := ui.Current()
	tokens := ui.NewMemo(theme.TokensOf().Get)
	direction := ui.NewMemo(func() int { return int(c.Direction()) })
	current := ui.NewSignal((*panelSnapshot)(nil))
	readers.WatchSnapshot(func() *panelSnapshot {
		updates.changes()
		tokens.Get()
		if size != nil {
			size.Get()
		}
		direction.Get()
		c.Preferences()
		c.Locale()
		c.Zoom()
		c.WindowHidden().Get()
		return capture()
	}, func(s, _ *panelSnapshot) {
		if updates.cancelPreview != nil {
			updates.cancelPreview()
		}
		s.prepare()
		current.Set(s)
	})
	ui.DynamicOn(current.Get, func(s *panelSnapshot) {
		if s != nil {
			s.build()
		}
	})
}

// Drag previews are visible through the preferences pointer. A replacement
// must restore an unfinished preview before the next layout reads that pointer.
func (p *panelUpdates) paneWidth(width *float32) (*ui.Signal[float32], func(float32)) {
	start := *width
	preview := ui.NewSignal(start)
	last := start
	done := false
	cancel := func() {
		if done {
			return
		}
		done = true
		p.cancelPreview = nil
		if *width == last {
			*width = start
		}
	}
	p.cancelPreview = cancel
	ui.OnCleanup(cancel)
	ui.Watch(preview.Get, func(v, _ float32) {
		if !done && *width == last {
			*width = v
			last = v
		}
	})
	return preview, func(v float32) {
		if !done {
			done = true
			p.cancelPreview = nil
			*width = v
		}
	}
}

func focusWhenMounted(el ui.Element) {
	mount.ScheduleAction(func() {
		if el.Valid() {
			el.Focus(ui.FocusOptions{PreventScroll: true})
		}
	})
}

func retireEditor(el ui.Element) {
	if el.Valid() && ui.Untrack(el.FocusWithin) {
		el.IgnoreInput(true)
		el.IgnoreInput(false)
	}
}

// A nonempty search has its own Escape-to-clear shortcut. Only an empty,
// committed input can dismiss its containing search strip.
func onEmptySearchEscape(ed *ui.TextInputElement, query *ui.Signal[string], closeSearch func()) {
	ed.OnTextKey(func(k ui.TextKey) bool {
		if k.Key != ui.KeyEscape || k.Mods != 0 || query.Peek() != "" || ui.Untrack(ed.Composing) {
			return false
		}
		closeSearch()
		return true
	})
}
