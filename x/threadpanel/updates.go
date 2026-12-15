package threadpanel

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type panelUpdates struct {
	revision         *ui.Signal[uint64]
	cancelPreview    func()
	cancelPreviewKey *int
}

// Refresh publishes direct edits to the panel's retained fields. Call Refresh
// on the UI thread.
func (p *panelUpdates) Refresh() {
	if p == nil {
		return
	}
	p.cancelActivePreview()
	if p.revision != nil {
		p.revision.Set(p.revision.Peek() + 1)
	}
}

func (p *panelUpdates) cancelActivePreview() {
	if p != nil && p.cancelPreview != nil {
		p.cancelPreview()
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

// fieldBool binds a boolean control signal to its owner's retained bool field
// for this mount without firing on initial value.
func fieldBool(field *bool, changed ...func()) *ui.Signal[bool] {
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

// fieldString binds a string control signal to its owner's retained string
// field for this mount without firing on initial value.
func fieldString(field *string, changed ...func()) *ui.Signal[string] {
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

// bindBool binds a boolean signal to a retained field and syncs external
// mutations published via Refresh back into the signal.
func (p *panelUpdates) bindBool(field *bool, changed ...func()) *ui.Signal[bool] {
	value := fieldBool(field, changed...)
	if p != nil {
		readers.WatchUint64(func() uint64 { return p.changes() }, func(_, _ uint64) {
			if value.Peek() != *field {
				value.Set(*field)
			}
		})
	}
	return value
}

// bindString binds a string signal to a retained field and syncs external
// mutations published via Refresh back into the signal.
func (p *panelUpdates) bindString(field *string, changed ...func()) *ui.Signal[string] {
	value := fieldString(field, changed...)
	if p != nil {
		readers.WatchUint64(func() uint64 { return p.changes() }, func(_, _ uint64) {
			if value.Peek() != *field {
				value.Set(*field)
			}
		})
	}
	return value
}

func panelRTL(c *ui.Context) bool {
	if c == nil {
		return false
	}
	return ui.Untrack(func() bool { return c.Direction() == ui.RightToLeft })
}

func panelFrame() ui.Element { return ui.Column().Style(s.Size(s.Fill), s.MinWidth(0), s.MinHeight(0)) }

func hoverOf(el ui.Element) *ui.Signal[bool] {
	over := ui.NewSignal(false).OwnedWrite()
	el.OnHover(over.Set)
	return over
}

func readPtr[T any](sig *ui.Signal[*T]) *T {
	if sig == nil {
		return nil
	}
	return sig.Get()
}

func peekPtr[T any](sig *ui.Signal[*T]) *T {
	if sig == nil {
		return nil
	}
	return sig.Peek()
}

func resolvePropText(t prop.Text, fallback string) string {
	if t != nil {
		if v := t(); v != "" {
			return v
		}
	}
	return fallback
}

func propTextOr(t prop.Text, fallback string) prop.Text {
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

func propTextOrI18n(c *ui.Context, t prop.Text, key string) prop.Text {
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

func panelWidth(explicit float32, measured ui.Element) float32 {
	if threadcore.IsFinitePositive(explicit) {
		return explicit
	}
	if measured.Valid() {
		if w := measured.Size().Get().Width; threadcore.IsFinitePositive(w) {
			return w
		}
	}
	if c := ui.Current(); c != nil {
		if w := c.Size().Get().Width; threadcore.IsFinitePositive(w) {
			return w
		}
	}
	return 0
}

func newDiffBuffers(oldText, newText string) (*editor.Buffer, *editor.Buffer) {
	return editor.NewBuffer(oldText), editor.NewBuffer(newText)
}

func revisionChoice(revs []ArtifactRevision, selectedID string) (ArtifactRevision, bool) {
	if len(revs) == 0 {
		return ArtifactRevision{}, true
	}
	latest := revs[len(revs)-1]
	if selectedID == "" || selectedID == latest.ID {
		return latest, true
	}
	for _, r := range revs {
		if r.ID == selectedID {
			return r, r.ID == latest.ID
		}
	}
	return latest, true
}

type saveTimer struct {
	cancel func()
	paused bool
	gen    uint64
}

func (t *saveTimer) stop() {
	if t == nil {
		return
	}
	if t.cancel != nil {
		t.cancel()
		t.cancel = nil
	}
	t.paused = false
}

func (t *saveTimer) invalidate() {
	if t == nil {
		return
	}
	t.gen++
	t.stop()
}

func (t *saveTimer) schedule(c *ui.Context, delay time.Duration, fn func()) {
	if t == nil || c == nil || fn == nil {
		return
	}
	t.stop()
	t.gen++
	gen := t.gen
	if c.WindowHidden().Peek() {
		t.paused = true
		return
	}
	t.cancel = c.After(delay, func() {
		if t.gen != gen {
			return
		}
		t.cancel = nil
		fn()
	})
}

func (t *saveTimer) pause() {
	if t == nil || t.cancel == nil {
		return
	}
	t.cancel()
	t.cancel = nil
	t.paused = true
}

func (t *saveTimer) pending() bool {
	return t != nil && (t.cancel != nil || t.paused)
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
	c := ui.Current()
	row := ui.Row().Key(threadPanelSafeKey("session-", id)).Role(ui.RoleTreeItem).Level(depth + 1).Focusable().TabStop(true)
	slot := &(*rows)[index]
	slot.el, slot.depth = row, depth
	ui.OnCleanup(func() {
		if index < len(*rows) && (*rows)[index].el == row {
			(*rows)[index].el = ui.Element{}
		}
	})
	if open != nil {
		row.Expanded(*open)
	}
	row.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
		back, forward := ui.KeyLeft, ui.KeyRight
		if panelRTL(c) {
			back, forward = forward, back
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
				next.el.Focus(ui.FocusOptions{FocusVisible: true})
			}
			break
		}
		return true
	})
	return row
}

// bindPanelClick wires guarded click delivery onto an internal button or
// interactive row container without clobbering el.ObserveInput (needed by
// ScrollView overlays, HoverCard, ContextMenu, and double-click observers) and
// without mounting a hit-testable ZIndex overlay that could block children or
// be shadowed by an ancestor ContextMenu catcher. It enforces primary-press
// ownership, secondary-button hijack veto, and no-layout double-Flush
// ancestor/self disable invalidation for both pointer and Space presses.
func bindPanelClick(el ui.Element, action func()) ui.Element {
	if !el.Valid() || action == nil {
		return el
	}
	c := ui.Current()
	hidden := c.WindowHidden()
	probe := paintutil.DisabledProbe(el)
	alive := true
	ui.OnCleanup(func() {
		alive = false
		el = ui.Element{}
		probe = ui.Element{}
	})

	disabledNow := func() bool {
		if !el.Valid() {
			return true
		}
		if !probe.Valid() || !paintutil.DisabledNow(el, probe) {
			return false
		}
		_, _, ok := el.WindowToLocal(0, 0)
		return ok
	}

	var (
		primaryOwned  bool
		pressCanceled bool
		spaceOwned    bool
		spaceCanceled bool
		blockClick    bool
	)
	// When an ancestor or el itself disables mid-press (including a no-layout
	// double-Flush disable/re-enable), MyGo clears statePressed during
	// inheritDisabled BEFORE restyling probe. Bumping pressLossCheck schedules a
	// reactive check that runs at the end of the SAME ui.Flush(), after probe
	// has inherited stateDisabled.
	pressLossCheck := ui.NewSignal(uint64(0))
	readers.WatchUint64(pressLossCheck.Get, func(_, _ uint64) {
		if !alive {
			return
		}
		if (primaryOwned || spaceOwned) && disabledNow() {
			if primaryOwned {
				pressCanceled = true
				primaryOwned = false
			}
			if spaceOwned {
				spaceCanceled = true
				spaceOwned = false
			}
		}
	})
	mount.ObservePress(el, func(down bool) {
		if !alive {
			return
		}
		if down {
			blockClick = false
			if !primaryOwned {
				spaceOwned = !disabledNow()
				spaceCanceled = !spaceOwned
			}
			return
		}
		if primaryOwned || spaceOwned {
			if disabledNow() {
				if primaryOwned {
					pressCanceled = true
					primaryOwned = false
				}
				if spaceOwned {
					spaceCanceled = true
					spaceOwned = false
				}
			} else {
				pressLossCheck.Set(pressLossCheck.Peek() + 1)
			}
		}
		if spaceOwned {
			c.Post(func() {
				if alive {
					spaceOwned = false
					spaceCanceled = false
				}
			})
		}
	})
	el.OnFocusLeave(func() {
		spaceOwned = false
		spaceCanceled = false
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			blockClick = false
			spaceOwned = false
			spaceCanceled = false
			if ev.Button == 0 {
				primaryOwned = !disabledNow()
				pressCanceled = !primaryOwned
			} else {
				primaryOwned = false
				pressCanceled = true
			}
		case ui.PointerCancel:
			primaryOwned = false
			pressCanceled = false
			blockClick = false
		case ui.PointerRelease:
			if ev.Button != 0 {
				primaryOwned = false
				return
			}
			ui.Flush()
			wasOwned := primaryOwned
			wasCanceled := pressCanceled
			primaryOwned = false
			pressCanceled = false
			blocked := !wasOwned || wasCanceled || disabledNow()
			r := el.LayoutBounds()
			inBox := ev.X >= 0 && ev.Y >= 0 && ev.X < r.W && ev.Y < r.H
			if blocked && inBox {
				blockClick = true
				c.Post(func() {
					if alive {
						blockClick = false
					}
				})
			} else {
				blockClick = false
			}
		}
	})
	el.OnClick(func() {
		if blockClick || spaceCanceled {
			blockClick = false
			spaceCanceled = false
			spaceOwned = false
			return
		}
		ui.Flush()
		if !alive || !el.Valid() || hidden.Peek() || disabledNow() {
			return
		}
		action()
	})
	return el
}

// bindBusyPanelClick wires guarded click delivery onto an internal leaf button
// that uses button.Style.Busy (whose BindLockout chains cleanly with
// GuardTargetRelease's OnPointer).
func bindBusyPanelClick(el ui.Element, busy func() bool, action func()) ui.Element {
	return bindGuardedPanelAction(el, busy, nil, action)
}

// bindGuardedPanelAction guards a leaf button (with optional Busy state and
// operation identity) across pointer and Space presses, rejecting cross-button
// secondary hijack, no-layout double-Flush disable/re-enable, hidden windows,
// busy transitions, and A -> B -> A action swaps during a held press.
func bindGuardedPanelAction(el ui.Element, busy func() bool, identity func() string, action func()) ui.Element {
	if !el.Valid() || action == nil {
		return el
	}
	hidden := ui.Current().WindowHidden()
	var opGen uint64
	readID := func() string {
		var id string
		if identity != nil {
			id = identity()
		}
		if busy != nil && busy() {
			return id + "\x00busy=1"
		}
		return id + "\x00busy=0"
	}
	readers.WatchString(readID, func(_, _ string) {
		opGen++
	})
	blocked := mount.GuardTargetRelease(el, func() func() bool {
		ui.Flush()
		if hidden.Peek() || (busy != nil && ui.Untrack(busy)) {
			return func() bool { return false }
		}
		gen := opGen
		snap := ui.Untrack(readID)
		return func() bool {
			ui.Flush()
			return !hidden.Peek() && (busy == nil || !ui.Untrack(busy)) && opGen == gen && ui.Untrack(readID) == snap
		}
	})
	el.OnClick(func() {
		if blocked() || hidden.Peek() || (busy != nil && ui.Untrack(busy)) {
			return
		}
		action()
	})
	return el
}

// Drag previews are visible through the preferences pointer. A refresh or
// unmount restores an unfinished preview before the next layout reads it.
func (p *panelUpdates) paneWidth(width *float32) (*ui.Signal[float32], func(float32)) {
	start := *width
	preview := ui.NewSignal(start)
	last := start
	dragging := false
	key := new(int)
	cancel := func() {
		if dragging {
			dragging = false
			if *width == last {
				*width = start
			}
			last = *width
			preview.Set(last)
			return
		}
		if *width != last {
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
		if v == last {
			return
		}
		if !dragging {
			start = *width
			dragging = true
		}
		if *width == last {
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
