package pathpicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
)

// PathPickerDialog presents a modal browser while open is true. Confirmation,
// Cancel, Escape and backdrop dismissal close the signal. Programmatic
// closure and loss of the anchor do not invoke OnCancel.
// A nil state without StateFunc returns an empty element.
func PathPickerDialog(open *ui.Signal[bool], state *State, o DialogOptions) ui.Element {
	if open == nil && o.OpenFunc == nil || state == nil && o.StateFunc == nil {
		return ui.Element{}
	}
	host := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.InsetStart(0), s.Size(1)).PassThrough(true)
	g := mountGate(host)
	key, current := trackOwner(func() owner {
		return owner{state: readers.Resolve(state, o.StateFunc), open: readers.Resolve(open, o.OpenFunc)}
	})
	host.Children(func() {
		mount.Keyed(key.Get, func(id owner) {
			if id.open != nil && id.state != nil {
				mountPickerDialog(g, id, current, o, renderBrowserSurface)
			}
		})
	})
	return host
}

// PathInput owns its draft and keeps its completion-style presentation.
func mountDialog(g *gate, id owner, current func() owner, o DialogOptions) {
	mountPickerDialog(g, id, current, o, renderInputDialog)
}

func mountPickerDialog(g *gate, id owner, current func() owner, o DialogOptions, content func(*binding, func())) {
	c := g.c
	shown := ui.NewSignal(false)
	available := func() bool { return current() == id && !g.blocked() && !readers.Resolve(o.Disabled, o.DisabledFunc) }
	ui.Watch(func() bool {
		id.state.version().Get()
		return id.open.Get() && !id.state.closed && !g.unavailable() && !readers.Resolve(o.Disabled, o.DisabledFunc)
	}, func(want, _ bool) {
		if id != current() {
			return
		}
		if !want {
			id.open.Set(false)
		}
		shown.Set(want)
	})
	ui.Watch(shown.Get, func(now, was bool) {
		if was && !now && current() == id && id.open.Peek() {
			id.open.Set(false)
			if available() && o.OnCancel != nil {
				o.OnCancel()
			}
		}
	})
	ui.DialogBase(shown, func(back, panel ui.Element) {
		opts := o.Options
		dismiss := func() {
			if !available() || !id.open.Peek() {
				return
			}
			id.open.Set(false)
			if o.OnCancel != nil {
				o.OnCancel()
			}
		}
		opts.OnConfirm = func(ev ConfirmEvent) {
			if !available() || !id.open.Peek() {
				return
			}
			id.open.Set(false)
			if o.OnConfirm != nil {
				o.OnConfirm(ev)
			}
		}
		h := bind(g, id, current, InputOptions{Options: opts})
		back.Style(s.Background(func() s.Color { return h.view.Get().tok.Surface.Scrim }))
		panel.Modal().Label(func() string {
			v := h.view.Get()
			if v.Title != "" {
				return v.Title
			}
			key := "pathPickerTitleDir"
			if v.Mode == ModeFile {
				key = "pathPickerTitleFile"
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
		}).Style(s.Dynamic(func() s.Attr {
			v := h.view.Get()
			size := c.Size().Get()
			w := min(uimath.FinitePositiveOr(v.Width, defaultDialogWidth), max(0, size.Width-24))
			height := min(uimath.FinitePositiveOr(readers.Resolve(o.MaxHeight, o.MaxHeightFunc), defaultDialogHeight), max(0, size.Height-24))
			return s.Of(v.tok.FloatingStyle(), s.Width(w), s.Height(height), s.MinWidth(0), s.MinHeight(0), s.Padding(0), s.Overflow(s.Clip))
		})).MaterialFunc(func() ui.Material { return h.view.Get().tok.FloatingMaterial() })
		panel.ObserveInput(func(ui.InputEvent) {
			if !available() && current() == id {
				id.open.Set(false)
			}
		})
		panel.Children(func() { content(h, dismiss) })
	})
}
