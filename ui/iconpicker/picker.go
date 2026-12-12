package iconpicker

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options configures the trigger, catalog and localized tool labels. A nil
// Catalog uses the embedded vocabulary. Empty labels use the current locale.
// ClearSearchLabel names query-only clearing. CountText supplies an optional
// unit appended after the count. Non-nil Func fields override the corresponding
// options or Picker arguments reactively. Replacing the value signal or State
// retires the previous popup. OnChange runs once after a changed explicit
// choice or clear, never for browsing.
type Options struct {
	Label, Placeholder, SearchLabel, EmptyText, ClearLabel, UnavailableText string
	ClearSearchLabel, CountText                                             string
	Catalog                                                                 *Catalog
	Disabled, Clearable, IconOnly                                           bool
	OnChange                                                                func(string)

	LabelFunc, PlaceholderFunc, SearchLabelFunc, EmptyTextFunc               func() string
	ClearLabelFunc, UnavailableTextFunc, ClearSearchLabelFunc, CountTextFunc func() string
	CatalogFunc                                                              func() *Catalog
	DisabledFunc, ClearableFunc, IconOnlyFunc                                func() bool
	StateFunc                                                                func() *State
	ValueFunc                                                                func() *ui.Signal[string]
}

func option[T any](v T, read func() T) T {
	if read != nil {
		return read()
	}
	return v
}

func label(v string, read func() string, key string) func() string {
	c := ui.Current()
	return func() string {
		if text := option(v, read); text != "" {
			return text
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
	}
}

type owner struct {
	state *State
	value *ui.Signal[string]
}

// Picker edits a caller-owned canonical icon name through a native popover.
// Arrows move the highlight. A click or grid Enter confirms. Search Enter
// never selects, including during IME composition. Escape, outside press and
// Tab away dismiss without adoption. Missing values remain readable.
// A nil value disables the picker. A nil state uses local presentation.
func Picker(value *ui.Signal[string], state *State, o Options) ui.Element {
	if o.CatalogFunc != nil {
		o.Catalog = nil
	}
	if o.ValueFunc != nil {
		value = nil
	}
	if o.StateFunc != nil {
		state = nil
	}
	root := ui.Row().Style(s.MinWidth(0))
	if o.IconOnlyFunc != nil {
		root.Style(s.Dynamic(func() s.Attr {
			if o.IconOnlyFunc() {
				return s.Width(button.Medium.Height())
			}
			return s.Width(s.Auto)
		}))
	} else if o.IconOnly {
		root.Style(s.Width(button.Medium.Height()))
	}
	root.Children(func() {
		if o.StateFunc == nil && o.ValueFunc == nil {
			mountPicker(owner{state, value}, o)
			return
		}
		ui.DynamicOn(func() owner {
			return owner{option(state, o.StateFunc), option(value, o.ValueFunc)}
		}, func(src owner) { mountPicker(src, o) })
	})
	return root
}

type field struct {
	owner
	opts     Options
	trigger  ui.Element
	tokens   ui.Reader[*theme.Tokens]
	title    func() string
	disabled *ui.Memo[bool]
	guard    ui.Element
	pressing bool
	revision uint64
	visible  ui.Reader[bool]
	panel    ui.Element
}

func mountPicker(src owner, o Options) {
	if src.state == nil {
		src.state = NewState()
	}
	st := src.state
	st.init()
	mount.Bind(src, func(old owner) { old.state.dismiss() })
	writable := src.value != nil
	if !writable {
		src.value = ui.NewSignal("")
	}
	c := ui.Current()
	f := &field{owner: src, opts: o, title: label(o.Label, o.LabelFunc, "iconPickerLabel")}
	f.disabled = ui.NewMemo(func() bool {
		return !writable || option(o.Disabled, o.DisabledFunc) || !c.WindowActive().Get()
	})
	base := theme.TokensOf()
	override := ui.NewSignal[*ui.Theme](nil)
	f.tokens = ui.NewMemo(func() *theme.Tokens {
		if nt := override.Get(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
		return base.Get()
	})
	f.trigger = f.mountTrigger()
	bounds := f.observeAnchor(base, override)
	ui.PopoverBase(f.trigger, st.Open, func(panel ui.Element) {
		f.panel = panel
		ui.OnCleanup(func() { f.panel = ui.Element{} })
		f.mountPanel(panel, bounds)
	}, ui.Placement{EdgeMargin: edgeMargin})
}

// observeAnchor keeps the popup aligned with the painted trigger, including
// transforms and local themes. Only an open popup needs position updates.
func (f *field) observeAnchor(base ui.Reader[*theme.Tokens], override *ui.Signal[*ui.Theme]) ui.Reader[ui.Rect] {
	c := ui.Current()
	bounds := ui.NewSignal(ui.Rect{})
	var probe ui.Element
	var latest ui.Rect
	var native *ui.Theme
	var queued bool
	f.trigger.Children(func() {
		// The disabled pose is singular so input can check inherited
		// disablement synchronously. Size reports changes after layout.
		f.guard = ui.Box().Style(s.Position(s.Absolute), s.Width(0), s.Height(0),
			s.Disabled(s.Width(1), s.Pose(s.Transform{SkewX: 45, SkewY: 45}))).
			PassThrough(true).IgnoreInput(true).AccessHidden(true)
		probe = ui.Box().Style(s.Position(s.Absolute), s.Insets(0)).PassThrough(true).IgnoreInput(true).AccessHidden(true).
			Draw(func(p *ui.Painter, _ ui.Rect) {
				latest = ui.Rect{}
				if f.state.Open.Peek() && f.trigger.Valid() {
					latest = f.trigger.Bounds()
				}
				native = p.Theme()
				if t := base.Peek().Native; t == native || (t != nil && native != nil && *t == *native) {
					native = nil
				}
				if queued || (latest == bounds.Peek() && native == override.Peek()) {
					return
				}
				queued = true
				c.Post(func() {
					queued = false
					if f.trigger.Valid() {
						if f.state.Open.Peek() {
							bounds.Set(latest)
						}
						override.Set(native)
					}
				})
			})
	})
	f.visible = f.trigger.InView(ui.InViewOptions{})
	f.trigger.ObserveInput(func(e ui.InputEvent) {
		if e.Kind == ui.InputPointerDown && e.Button == 0 {
			f.pressing = true
			c.Post(func() { f.pressing = false })
		}
	})
	size := f.guard.Size()
	type availability struct{ open, blocked bool }
	ui.Watch(func() availability {
		_ = size.Get()
		_ = bounds.Get()
		blocked := c.WindowHidden().Get() || f.disabled.Get() || !f.guardEnabled() ||
			(!f.visible.Get() && f.trigger.LayoutBounds().H > 0)
		return availability{f.state.Open.Get(), blocked}
	}, func(next, prev availability) {
		if next.blocked {
			f.revision++
			if next.open {
				f.releaseFocus()
				f.state.dismiss()
			}
		} else if next.open && !prev.open {
			probe.Repaint()
		}
		if !next.open && prev.open {
			bounds.Set(ui.Rect{})
		}
	})
	return bounds
}

func (f *field) mountTrigger() ui.Element {
	o := f.opts
	compact := ui.NewMemo(func() bool { return option(o.IconOnly, o.IconOnlyFunc) })
	display := ui.NewMemo(func() string {
		v := f.value.Get()
		if name := canonicalName(v); name != "" {
			return name
		}
		return strings.Clone(v)
	})
	placeholder := label(o.Placeholder, o.PlaceholderFunc, "iconPickerPlaceholder")
	b := button.Button(f.title, button.Options{
		Style: button.Style{Variant: button.Neutral, Size: button.Medium, DisabledFunc: f.disabled.Get, ReduceMotion: true},
		Content: func() {
			ui.Icon(func() *ui.SVG {
				name := display.Get()
				if name == "" {
					return icons.Plus()
				}
				if glyph, ok := icons.ByName(name); ok {
					return glyph
				}
				return icons.CircleHelp()
			}).Style(s.Width(16), s.Height(16)).AccessHidden(true)
			ui.Show(func() bool { return !compact.Get() }, func() {
				ui.Text(func() string {
					if text := display.Get(); text != "" {
						return text
					}
					return placeholder()
				}).Style(s.SingleLine(true), s.MinWidth(0), s.Grow(1)).AccessHidden(true)
				ui.Icon(icons.ChevronsUpDown()).Style(s.Width(14), s.Height(14),
					s.TextColor(func() s.Color { return f.tokens.Get().Text.Muted })).AccessHidden(true)
			})
		},
	}).Style(s.Grow(1), s.MinWidth(0), s.Shrink(1), s.Gap(8), s.Dynamic(func() s.Attr {
		if !compact.Get() {
			return s.Padding(0, 12)
		}
		a := s.Of(s.Padding(0), s.Justify(s.Center))
		if display.Get() == "" {
			return s.Of(a, s.TextColor(f.tokens.Get().Text.Muted), s.BorderColor(s.Transparent))
		}
		return a
	})).Value(display).Role(ui.RolePopUpButton).HasPopup(ui.PopupDialog)
	b.Tooltip(func() string {
		if compact.Get() && !f.state.Open.Get() {
			return f.title()
		}
		return ""
	})
	b.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if compact.Peek() && display.Peek() == "" {
			t := paintTokens(p, f.tokens.Peek())
			edge := t.Border.Control
			if p.Disabled() {
				edge = t.Disabled.Border
			}
			p.StrokeDashed(r, edge, t.Radius.Control, theme.BorderWidthBase)
		}
	})
	bindClick(b, &f.revision, func() {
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

func (f *field) guardEnabled() bool {
	_, _, ok := f.guard.WindowToLocal(0, 0)
	return ok
}

func (f *field) enabled() bool {
	ui.Flush()
	return f.guard.Valid() && !f.disabled.Peek() && !ui.Current().WindowHidden().Peek() && f.guardEnabled()
}

func (f *field) releaseFocus() {
	if ui.Untrack(f.panel.FocusWithin) || ui.Untrack(f.trigger.FocusWithin) {
		ui.Current().Root().TabStop(false).Focus(ui.FocusOptions{PreventScroll: true})
	}
}

// A secondary press can take capture from a primary press. The native
// release still calls OnClick when button zero comes up over the new target.
func bindClick(el ui.Element, revision *uint64, action func()) {
	c := ui.Current()
	var primary, hadFocus, blocked bool
	var pressed uint64
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			primary = ev.Button == 0
			hadFocus = ui.Untrack(el.Focused)
			blocked = false
			pressed = *revision
		case ui.PointerCancel:
			primary = false
		case ui.PointerRelease:
			if ev.Button != 0 {
				return
			}
			ui.Flush()
			if !primary || pressed != *revision || (hadFocus && !ui.Untrack(el.Focused)) {
				blocked = true
				c.Post(func() { blocked = false })
			}
			primary = false
		}
	}).OnClick(func() {
		if !blocked && el.Valid() {
			action()
		}
	})
}
