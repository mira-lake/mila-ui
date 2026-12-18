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
// A nil value locks out the picker. A nil state uses local presentation.
func Picker(value *ui.Signal[string], state *State, o Options) ui.Element {
	if state == nil {
		state = NewState()
	}
	state.init()
	ui.OnCleanup(func() { state.dismiss() })
	writable := value != nil
	if !writable {
		value = ui.NewSignal("")
	}
	c := ui.Current()
	f := &field{
		state:    state,
		value:    value,
		writable: writable,
		opts:     o,
		title:    labelProp(o.Label, "iconPickerLabel"),
	}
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
	visible      ui.Reader[bool]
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
	f.visible = f.trigger.InView(ui.InViewOptions{})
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
		blocked := !f.writable || c.WindowHidden().Get() || !c.WindowActive().Get() ||
			sz.Width > 0 || f.disabledNowNoFlush() ||
			(!f.visible.Get() && f.trigger.LayoutBounds().H > 0)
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

	f.bindClick(b, &f.revision, func() {
		if f.enabled() {
			f.state.Open.Set(!f.state.Open.Peek())
		}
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
	c := ui.Current()
	return !f.disabledNowSync() && !c.WindowHidden().Peek() && c.WindowActive().Peek()
}

func (f *field) releaseFocus() {
	if ui.Untrack(f.panel.FocusWithin) || ui.Untrack(f.trigger.FocusWithin) {
		ui.Current().Root().TabStop(false).Focus(ui.FocusOptions{PreventScroll: true})
	}
}

func (f *field) bindClick(el ui.Element, revision *uint64, action func()) {
	c := ui.Current()
	var (
		pressed       bool
		pressRev      uint64
		suppressClick bool
		suppressSeq   uint64
	)
	ui.Watch(el.Focused, func(in, was bool) {
		if was && !in && pressed {
			pressed = false
			suppressClick = true
		}
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				pressed = true
				pressRev = *revision
				suppressClick = false
			} else {
				pressed = false
				suppressClick = true
			}
		case ui.PointerRelease:
			if ev.Button != 0 {
				pressed = false
				suppressClick = true
				return
			}
			ok := pressed && pressRev == *revision && !suppressClick && !f.disabledNowNoFlush()
			pressed = false
			if !ok {
				suppressClick = true
				suppressSeq++
				seq := suppressSeq
				c.Post(func() {
					if suppressSeq == seq {
						suppressClick = false
					}
				})
			}
		case ui.PointerCancel:
			pressed = false
			suppressClick = false
		}
	})
	el.OnClick(func() {
		blocked := suppressClick
		suppressClick = false
		if !blocked && el.Valid() && !f.disabledNowSync() {
			action()
		}
	})
}
