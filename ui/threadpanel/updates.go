package threadpanel

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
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
	ui.Watch(value.Get, func(v, _ T) {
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
	if ui.Untrack(ui.Current().Direction) == ui.RightToLeft {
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

// A release can reach a pressed child after its parent was disabled.
// The disabled style makes this probe non-invertible before the next frame.
func inputAvailable(root ui.Element) func() bool {
	hidden := ui.Current().WindowHidden()
	var probe ui.Element
	root.Children(func() {
		probe = ui.Box().Style(s.Position(s.Absolute), s.Size(0), s.Disabled(s.Skew(45, 45))).IgnoreInput(true).PassThrough(true).AccessHidden(true)
	})
	return func() bool {
		if !probe.Valid() || hidden.Peek() {
			return false
		}
		_, _, ok := probe.WindowToLocal(0, 0)
		return ok
	}
}

// Capture can move between sibling controls on a secondary or middle
// press. Only accept a primary release paired with this element's press.
func acceptsClick(el ui.Element) func() bool {
	available := inputAvailable(el)
	c := ui.Current()
	var primary, blocked bool
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			primary, blocked = ev.Button == 0, false
		case ui.PointerRelease:
			if ev.Button == 0 && !primary {
				blocked = true
				c.Post(func() { blocked = false })
			}
			primary = false
		case ui.PointerCancel:
			primary, blocked = false, false
		}
	})
	return func() bool { return !blocked && available() }
}

func onPanelClick(el ui.Element, action func()) ui.Element {
	accept := acceptsClick(el)
	return el.OnClick(func() {
		if action != nil && accept() {
			action()
		}
	})
}

// A passive layout probe follows both inherited and chained disabled state.
// It observes style resolution without posting work from the paint path.
func disabledProbe(root ui.Element) ui.Reader[bool] {
	var probe ui.Element
	root.Children(func() {
		probe = ui.Box().Style(s.Position(s.Absolute), s.Size(0), s.Disabled(s.Width(1))).IgnoreInput(true).PassThrough(true).AccessHidden(true)
	})
	size := probe.Size()
	return ui.NewMemo(func() bool { return size.Get().Width > 0 })
}

// Keep snapshot dependencies separate from reads made by child controls.
// A new host publication also covers mutations to arrays held in place.
// Only track a size here when it selects the panel layout. Child controls
// that fit their own viewport should not remount the surrounding editors.
func mountSnapshot[D, O any](updates *panelUpdates, size ui.Reader[ui.Size], data D, opts O, read func() (D, O), build func(D, O), prepare ...func(D, O)) {
	type snapshot struct {
		data    D
		options O
	}
	c := ui.Current()
	tokens := ui.NewMemo(theme.TokensOf().Get)
	direction := ui.NewMemo(c.Direction)
	current := ui.NewSignal((*snapshot)(nil))
	ui.Watch(func() *snapshot {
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
		d, o := data, opts
		if read != nil {
			d, o = read()
		}
		return &snapshot{d, o}
	}, func(s, _ *snapshot) {
		if updates.cancelPreview != nil {
			updates.cancelPreview()
		}
		for _, sync := range prepare {
			sync(s.data, s.options)
		}
		current.Set(s)
	})
	ui.DynamicOn(current.Get, func(s *snapshot) {
		if s != nil {
			build(s.data, s.options)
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
