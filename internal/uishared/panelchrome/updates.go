package panelchrome

import (
	"math"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// Updates manages manual Refresh revision publishing and live drag-preview
// cancellation for caller-owned panel state structs.
type Updates struct {
	revision         *ui.Signal[uint64]
	cancelPreview    func()
	cancelPreviewKey *int
}

// Refresh publishes direct edits to the panel's retained fields. Call Refresh
// on the UI thread.
func (p *Updates) Refresh() {
	if p == nil {
		return
	}
	if p.cancelPreview != nil {
		p.cancelPreview()
	}
	if p.revision != nil {
		p.revision.Set(p.revision.Peek() + 1)
	}
}

// Changes returns the reactive revision counter incremented by Refresh.
func (p *Updates) Changes() uint64 {
	if p.revision == nil {
		p.revision = ui.NewSignal(uint64(0))
	}
	return p.revision.Get()
}

// ScrollState lazily initializes and returns *slot.
func ScrollState(slot **ui.ScrollState) *ui.ScrollState {
	if *slot == nil {
		*slot = ui.NewScrollState()
	}
	return *slot
}

// FieldBool binds a boolean control signal to its owner's retained bool field
// for this mount without firing on initial value.
func FieldBool(field *bool, changed ...func()) *ui.Signal[bool] {
	value := ui.NewSignal(*field)
	readers.WatchBool(value.Get, func(v, _ bool) {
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

// FieldString binds a string control signal to its owner's retained string
// field for this mount without firing on initial value.
func FieldString(field *string, changed ...func()) *ui.Signal[string] {
	value := ui.NewSignal(*field)
	readers.WatchString(value.Get, func(v, _ string) {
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

// BindBool binds a boolean signal to a retained field and syncs external
// mutations published via Refresh back into the signal.
func (p *Updates) BindBool(field *bool, changed ...func()) *ui.Signal[bool] {
	return bindField(p, field, changed)
}

// BindString binds a string signal to a retained field and syncs external
// mutations published via Refresh back into the signal.
func (p *Updates) BindString(field *string, changed ...func()) *ui.Signal[string] {
	return bindField(p, field, changed)
}

// Resolve both sides in one watch so queue order cannot overwrite a host
// edit. A refresh of other fields must still allow the control to commit.
func bindField[T bool | string](p *Updates, field *T, changed []func()) *ui.Signal[T] {
	last := *field
	value := ui.NewSignal(last)
	var revision, published uint64
	var next T
	readers.Watch(func() bool {
		next = value.Get()
		if p != nil {
			revision = p.Changes()
		}
		return next == last && revision == published
	}, func() {
		refreshed := revision != published
		published = revision
		if refreshed && *field != last {
			last = *field
			if next != last {
				value.Set(last)
			}
			return
		}
		last = next
		if *field == next {
			return
		}
		*field = next
		for _, notify := range changed {
			notify()
		}
	})
	return value
}

func sameWidth(a, b float32) bool {
	return a == b || math.IsNaN(float64(a)) && math.IsNaN(float64(b))
}

// PaneWidth binds a draggable pane width preview signal to *width and restores
// unfinished drag previews on Refresh or unmount.
func (p *Updates) PaneWidth(width *float32) (*ui.Signal[float32], func(float32)) {
	start := *width
	preview := ui.NewSignal(start)
	last := start
	dragging := false
	key := new(int)
	cancel := func() {
		if dragging {
			dragging = false
			if sameWidth(*width, last) {
				*width = start
			}
			last = *width
			preview.Set(last)
			return
		}
		if !sameWidth(*width, last) {
			start = *width
			last = *width
			preview.Set(last)
		}
	}
	p.cancelPreview = cancel
	p.cancelPreviewKey = key
	ui.OnCleanup(func() {
		cancel()
		if p.cancelPreviewKey == key {
			p.cancelPreview = nil
			p.cancelPreviewKey = nil
		}
	})
	ui.Watch(preview.Get, func(v, _ float32) {
		if sameWidth(v, last) {
			return
		}
		if !dragging {
			start = *width
			dragging = true
		}
		if sameWidth(*width, last) {
			*width = v
			last = v
		}
	})
	return preview, func(v float32) {
		dragging = false
		*width = v
		start = v
		last = v
		preview.Set(v)
	}
}

// RTL reports whether the current layout direction of c is right-to-left without
// subscribing to direction signals.
func RTL(c *ui.Context) bool {
	if c == nil {
		return false
	}
	return ui.Untrack(func() bool { return c.Direction() == ui.RightToLeft })
}

// PanelFrame returns a full-size zero-min-size vertical column container.
func PanelFrame() ui.Element {
	return ui.Column().Style(s.Size(s.Fill), s.MinWidth(0), s.MinHeight(0))
}

// HoverOf tracks pointer hover over el using an owned-write signal.
func HoverOf(el ui.Element) *ui.Signal[bool] {
	over := ui.NewSignal(false).OwnedWrite()
	el.OnHover(over.Set)
	return over
}

// ReadPtr reactively reads *T from a nil-safe pointer signal.
func ReadPtr[T any](sig *ui.Signal[*T]) *T {
	if sig == nil {
		return nil
	}
	return sig.Get()
}

// PeekPtr reads *T without subscribing from a nil-safe pointer signal.
func PeekPtr[T any](sig *ui.Signal[*T]) *T {
	if sig == nil {
		return nil
	}
	return sig.Peek()
}

// ResolvePropText evaluates t and returns fallback when empty or nil.
func ResolvePropText(t prop.Text, fallback string) string {
	if t != nil {
		if v := t(); v != "" {
			return v
		}
	}
	return fallback
}

// PropTextOr returns a prop.Text that resolves t or falls back to fallback when empty.
func PropTextOr(t prop.Text, fallback string) prop.Text {
	if t == nil {
		return prop.Str(fallback)
	}
	return func() string {
		if v := t(); v != "" {
			return v
		}
		return fallback
	}
}

// PropTextOrI18n returns a prop.Text resolving t or the localized i18n key when blank.
func PropTextOrI18n(c *ui.Context, t prop.Text, key string) prop.Text {
	if t == nil {
		return i18n.Live(c, key)
	}
	return func() string {
		if v := strings.TrimSpace(t()); v != "" {
			return v
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
	}
}

// BindClick wires guarded click delivery onto an internal button or interactive
// row container without clobbering el.ObserveInput.
func BindClick(el ui.Element, action func()) ui.Element {
	return bindClickCore(el, false, action)
}

// BindClickWithEnter installs BindClick plus a guarded Enter key handler when
// el itself is focused.
func BindClickWithEnter(el ui.Element, action func()) ui.Element {
	return bindClickCore(el, true, action)
}

func bindClickCore(el ui.Element, focusedEnter bool, action func()) ui.Element {
	if !el.Valid() || action == nil {
		return el
	}
	c := ui.Current()
	hidden := c.WindowHidden()
	probe := paintutil.DisabledProbe(el)
	alive := true
	ui.OnCleanup(func() {
		alive = false
		if probe.Valid() {
			probe.Remove()
		}
		el = ui.Element{}
		probe = ui.Element{}
	})

	var primaryOwned, spaceOwned, spaceCanceled, blockClick bool
	var spaceGen, blockGen uint64
	cancelActive := func() {
		primaryOwned = false
		if spaceOwned {
			spaceCanceled, spaceOwned = true, false
		}
	}
	pressLossCheck := ui.NewSignal(uint64(0))
	readers.WatchUint64(pressLossCheck.Get, func(_, _ uint64) {
		if alive && (primaryOwned || spaceOwned) && mount.DisabledSync(el, probe) {
			cancelActive()
		}
	})
	mount.ObservePress(el, func(down bool) {
		if !alive {
			return
		}
		if down {
			blockGen++
			blockClick = false
			if !primaryOwned {
				spaceGen++
				spaceOwned = !mount.DisabledSync(el, probe)
				spaceCanceled = !spaceOwned
			}
			return
		}
		if primaryOwned || spaceOwned {
			if mount.DisabledSync(el, probe) {
				cancelActive()
			} else {
				pressLossCheck.Set(pressLossCheck.Peek() + 1)
			}
		}
		if spaceOwned {
			spaceGen++
			gen := spaceGen
			c.Post(func() {
				if alive && spaceGen == gen {
					spaceOwned, spaceCanceled = false, false
				}
			})
		}
	})
	readers.WatchBool(el.Focused, func(focused, _ bool) {
		if !focused {
			spaceGen++
			spaceOwned, spaceCanceled = false, false
		}
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			blockGen++
			spaceGen++
			blockClick, spaceOwned, spaceCanceled = false, false, false
			primaryOwned = ev.Button == 0 && !mount.DisabledSync(el, probe)
		case ui.PointerCancel:
			blockGen++
			primaryOwned, blockClick = false, false
		case ui.PointerRelease:
			if ev.Button != 0 {
				primaryOwned = false
				return
			}
			ui.Flush()
			wasOwned := primaryOwned
			primaryOwned = false
			blockGen++
			if !wasOwned || mount.DisabledSync(el, probe) {
				blockClick = true
				gen := blockGen
				c.Post(func() {
					if alive && blockGen == gen {
						blockClick = false
					}
				})
			} else {
				blockClick = false
			}
		}
	})
	invokeGuarded := func() {
		ui.Flush()
		if !alive || !el.Valid() || hidden.Peek() || mount.DisabledSync(el, probe) {
			return
		}
		action()
	}
	if focusedEnter {
		el.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 || k.Key != ui.KeyEnter || !el.Focused() {
				return false
			}
			if !alive || hidden.Peek() {
				return true
			}
			invokeGuarded()
			return true
		})
	}
	el.OnClick(func() {
		if blockClick || spaceCanceled {
			blockClick, spaceCanceled, spaceOwned = false, false, false
			return
		}
		invokeGuarded()
	})
	return el
}

// FocusWhenMounted schedules focus on el after layout/mount commits without scrolling.
func FocusWhenMounted(el ui.Element) {
	mount.ScheduleAction(func() {
		if el.Valid() {
			el.Focus(ui.FocusOptions{PreventScroll: true})
		}
	})
}
