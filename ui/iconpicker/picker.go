package iconpicker

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options configures the trigger, catalog and localized tool labels. A nil
// Catalog (or one returning nil) uses the embedded vocabulary. Nil or empty
// labels use the current locale. ClearSearchLabel names query-only clearing.
// CountText supplies an optional unit appended after the count. OnChange runs
// once after a changed explicit choice or clear, never for browsing. Disabled
// state is controlled via the returned element's .Disabled(...) method.
type Options struct {
	// Label supplies the accessible name for the trigger, popover, and grid.
	Label prop.Text
	// Placeholder supplies the trigger label shown when no icon is selected.
	Placeholder prop.Text
	// SearchLabel supplies the accessible name and placeholder for the search box.
	SearchLabel prop.Text
	// EmptyText supplies the status message shown when no icons match the filter.
	EmptyText prop.Text
	// ClearLabel supplies the label for the button clearing the selected icon.
	ClearLabel prop.Text
	// UnavailableText supplies the notice shown when the selected icon is absent from the catalog.
	UnavailableText prop.Text
	// ClearSearchLabel supplies the accessible name for clearing the search query.
	ClearSearchLabel prop.Text
	// CountText supplies an optional unit appended after the candidate count.
	CountText prop.Text
	// Catalog optionally supplies a reactive candidate catalog; nil uses DefaultCatalog().
	Catalog func() *Catalog
	// Clearable shows an explicit action in the footer to clear a non-empty selection.
	Clearable bool
	// IconOnly renders the trigger as a square icon-only button without text or chevron.
	IconOnly bool
	// OnChange runs once after an explicit user selection or clear changes value.
	OnChange func(string)
}

func labelProp(p prop.Text, key string) func() string {
	c := ui.Current()
	return func() string {
		if text := prop.ReadText(p); text != "" {
			return text
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
	}
}

// Picker edits a caller-owned canonical icon name through a native popover.
// Arrows move the highlight. A click or grid Enter confirms. Search Enter
// never selects, including during IME composition. Escape, outside press and
// Tab away dismiss without adoption. Missing values remain readable.
// Rebinding the state to a different value signal clears the highlight
// and preserves the query and category filters.
// A nil value locks out the picker. A nil state uses local presentation.
func Picker(value *ui.Signal[string], state *State, o Options) ui.Element {
	if state == nil {
		state = NewState()
	}
	state.bind(value)
	writable := value != nil
	if !writable {
		value = ui.NewSignal("")
	}
	c := ui.Current()
	f := &field{
		c:        c,
		alive:    true,
		state:    state,
		value:    value,
		writable: writable,
		opts:     o,
		title:    labelProp(o.Label, "iconPickerLabel"),
	}
	ui.OnCleanup(func() {
		f.alive = false
		state.dismiss()
	})
	f.trigger = f.mountTrigger()
	f.attachTriggerStyling()
	f.observeAnchor(c)
	ui.PopoverBase(f.trigger, state.Open, func(panel ui.Element) {
		f.panel = panel
		ui.OnCleanup(func() { f.panel = ui.Element{} })
		anchorLayout := overlay.WatchAnchorLayout(f.trigger)
		f.mountPanel(panel, anchorLayout.Bounds())
	}, ui.Placement{EdgeMargin: edgeMargin})
	return f.trigger
}

type field struct {
	c            *ui.Context
	alive        bool
	escape       mount.EscapePress
	confirmPulse func()
	state        *State
	value        *ui.Signal[string]
	writable     bool
	opts         Options
	trigger      ui.Element
	tokens       ui.Reader[*theme.Tokens]
	disSentinel  ui.Element
	title        func() string
	pressing     bool
	revision     uint64
	gate         *overlay.AvailabilityGate
	panel        ui.Element
}

func (f *field) disabledNowNoFlush() bool {
	if !f.writable || !f.trigger.Valid() {
		return true
	}
	if !f.disSentinel.Valid() {
		return false
	}
	if !paintutil.DisabledNow(f.trigger, f.disSentinel) {
		return false
	}
	_, _, ok := f.trigger.WindowToLocal(0, 0)
	return ok
}

func (f *field) disabledNowSync() bool {
	if !f.writable || !f.trigger.Valid() {
		return true
	}
	ui.Flush()
	return f.disabledNowNoFlush()
}

// observeAnchor watches trigger visibility, disabled state, and pointer presses
// so an open popup retires before paint whenever its anchor becomes unavailable.
func (f *field) observeAnchor(c *ui.Context) {
	f.gate = overlay.TrackAvailability(f.trigger, nil, nil)
	mount.ObserveRelease(f.trigger, func(e ui.InputEvent) {
		if e.Kind == ui.InputPointerDown && e.Button == 0 {
			f.pressing = true
			c.Post(func() { f.pressing = false })
		}
	})

	// Retire the popup during layout, before the next paint.
	watch, _ := paintutil.PassiveCanvas(f.trigger, paintutil.WatchDisabledStyle)
	f.disSentinel = watch
	size := watch.Size()
	readers.WatchInt(func() int {
		sz := size.Get()
		blocked := !f.gate.Get().CanAnimate() || sz.Width > 0 || f.disabledNowNoFlush()
		var bits int
		if f.state.Open.Get() {
			bits |= 1
		}
		if blocked {
			bits |= 2
		}
		return bits
	}, func(next, _ int) {
		openNow := next&1 != 0
		blocked := next&2 != 0
		if blocked {
			f.revision++
			if openNow {
				f.releaseFocus()
				f.state.dismiss()
			}
		}
	})
}

func (f *field) mountTrigger() ui.Element {
	o := f.opts
	display := ui.NewMemo(func() string {
		v := f.value.Get()
		if name := canonicalName(v); name != "" {
			return name
		}
		return strings.Clone(v)
	})
	placeholder := labelProp(o.Placeholder, "iconPickerPlaceholder")
	var chevron, preview ui.Element
	b := button.Button(f.title, button.Options{
		Style: button.Style{Variant: button.Neutral, Size: button.Medium},
		Content: func() {
			preview = ui.Icon(func() *ui.SVG {
				name := display.Get()
				if name == "" {
					return icons.Plus()
				}
				if glyph, ok := icons.ByName(name); ok {
					return glyph
				}
				return icons.CircleHelp()
			}).Style(s.Width(16), s.Height(16)).AccessHidden(true)
			if !o.IconOnly {
				ui.Text(func() string {
					if text := display.Get(); text != "" {
						return text
					}
					return placeholder()
				}).Style(s.SingleLine(true), s.MinWidth(0), s.Grow(1)).AccessHidden(true)
				chevron = ui.Icon(icons.ChevronsUpDown()).Style(s.Width(14), s.Height(14)).AccessHidden(true)
			}
		},
	}).Value(display).Role(ui.RolePopUpButton).HasPopup(ui.PopupDialog)
	pulse, fire := choiceface.MicroPulse(preview, nil)
	preview.Style(ui.LivePose(func() s.Transform { return s.Transform{Scale: 1 + 0.14*pulse.Get()} }))
	f.confirmPulse = fire
	f.tokens = paintutil.ObserveTheme(b)
	if chevron.Valid() {
		chevron.Style(paintutil.MutedText(f.tokens))
	}

	if o.IconOnly {
		b.Style(
			s.Width(button.Medium.Height()),
			s.MinWidth(0),
			s.Padding(0),
			s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				if display.Get() == "" {
					return s.Of(s.TextColor(f.tokens.Get().Text.Muted), s.BorderColor(s.Transparent))
				}
				return s.Attr{}
			}),
		)
		b.Tooltip(func() string {
			if !f.state.Open.Get() {
				return f.title()
			}
			return ""
		})
		b.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if display.Peek() == "" {
				t := paintutil.PaintTokens(f.tokens.Peek(), p.Theme())
				edge := t.Border.Control
				if p.Disabled() || !f.writable {
					edge = t.Disabled.Border
				}
				p.StrokeDashed(r, edge, t.Radius.Control, theme.BorderWidthBase)
			}
		})
	} else {
		b.Style(s.MinWidth(0), s.Gap(8), s.Padding(0, 12))
	}

	if !f.writable {
		mount.BindLockout(b, prop.True, nil, prop.True, ui.KeyDown)
	}

	// Confirmation returns focus here before the held Enter is released.
	b.OnKey(func(k ui.KeyEvent) bool { return f.escape.Handle(k) || mount.RepeatEnter(k) })
	f.bindButton(b, &f.revision, func() {
		f.state.Open.Set(!f.state.Open.Peek())
	})
	b.OnShortcut(0, ui.KeyDown, func() {
		if f.enabled() {
			f.state.Open.Set(true)
		}
	})
	return b
}

func (f *field) attachTriggerStyling() {
	if !f.writable {
		f.trigger.Style(
			paintutil.DisabledText(f.tokens),
			s.BorderColor(func() s.Color { return f.tokens.Get().Disabled.Border }),
		)
	}
}

func (f *field) enabled() bool {
	return !f.disabledNowSync() && f.alive && f.gate.Peek().CanAct()
}

func (f *field) currentCatalog() *Catalog {
	if f.opts.Catalog != nil {
		if cat := ui.Untrack(f.opts.Catalog); cat != nil {
			return cat
		}
	}
	return DefaultCatalog()
}

func (f *field) catalogContains(name string) bool {
	canon := canonicalName(name)
	if canon == "" {
		return false
	}
	_, ok := f.currentCatalog().index[canon]
	return ok
}

func (f *field) releaseFocus() {
	if ui.Untrack(f.panel.FocusWithin) || ui.Untrack(f.trigger.FocusWithin) {
		if f.c != nil {
			if root := f.c.Root(); root.Valid() {
				root.Focusable().TabStop(false).Focus(ui.FocusOptions{PreventScroll: true})
			}
		}
	}
}

// Only tab stops activate on Space. Check the gesture on release while
// leaving direct accessibility activations independent of keyboard history.
func (f *field) bindButton(el ui.Element, revision *uint64, action func()) {
	suppress := f.bindClick(el, revision, action)
	var held, eligible bool
	var rev uint64
	var value string
	mount.ObserveInput(el, func(ev ui.InputEvent) {
		if !ui.Untrack(el.Focused) {
			return
		}
		switch ev.Kind {
		case ui.InputKeyDown:
			suppress(false)
			if ev.Key == ui.KeySpace && ev.Mods == 0 && !ev.Repeat {
				held, eligible = true, f.enabled()
				rev, value = *revision, f.value.Peek()
			}
		case ui.InputKeyUp:
			if ev.Key == ui.KeySpace && held {
				suppress(!eligible || !f.enabled() || rev != *revision || value != f.value.Peek())
				held, value = false, ""
			}
		}
	})
}

// Pointer and keyboard releases share one suppression flag. The click
// consumes it immediately, or a posted cleanup expires it if no click follows.
func (f *field) bindClick(el ui.Element, revision *uint64, action func()) func(bool) {
	c := ui.Current()
	var (
		pressed       bool
		pressRev      uint64
		suppressClick bool
		suppressSeq   uint64
	)
	suppress := func(blocked bool) {
		suppressClick = blocked
		if !blocked {
			return
		}
		suppressSeq++
		seq := suppressSeq
		c.Post(func() {
			if suppressSeq == seq {
				suppressClick = false
			}
		})
	}
	ui.Watch(el.Focused, func(in, was bool) {
		if was && !in && pressed {
			pressed = false
		}
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				pressed = f.enabled()
				pressRev = *revision
				suppressClick = false
			} else {
				pressed = false
			}
		case ui.PointerRelease:
			if ev.Button != 0 {
				pressed = false
				return
			}
			ok := pressed && !suppressClick && f.enabled() && pressRev == *revision
			pressed = false
			suppress(!ok)
		case ui.PointerCancel:
			pressed = false
			suppressClick = false
		}
	})
	el.OnClick(func() {
		blocked := suppressClick
		suppressClick = false
		if !blocked && el.Valid() && f.enabled() {
			action()
		}
	})
	return suppress
}
