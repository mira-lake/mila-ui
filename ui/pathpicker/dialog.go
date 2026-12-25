package pathpicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
)

// PathPickerDialog presents a modal browser while open is true. Confirmation,
// Cancel, Escape and backdrop dismissal close the signal. Programmatic
// closure and loss of the anchor do not invoke OnCancel.
// A nil open signal, nil state, or closed state returns an empty element.
func PathPickerDialog(open *ui.Signal[bool], state *State, o DialogOptions) ui.Element {
	if open == nil || state == nil || state.closed {
		return ui.Element{}
	}
	host := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.InsetStart(0), s.Size(1)).PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false)
	g := mountGate(host)
	host.Children(func() {
		mountPickerDialog(g, state, open, nil, o, renderBrowserSurface)
	})
	return host
}

// PathInput owns its draft and keeps its completion-style presentation.
func mountDialog(g *gate, state *State, open *ui.Signal[bool], guard func() bool, o DialogOptions) {
	mountPickerDialog(g, state, open, guard, o, renderInputDialog)
}

func mountPickerDialog(g *gate, state *State, open *ui.Signal[bool], guard func() bool, o DialogOptions, content func(*binding, func())) {
	c := g.c
	alive := true
	shown := ui.NewSignal(false)
	available := func() bool { return alive && !state.closed && !g.blocked() && (guard == nil || guard()) }
	mount.Bind(open, func(sig *ui.Signal[bool]) {
		if sig.Peek() {
			sig.Set(false)
		}
	})
	ui.OnCleanup(func() {
		alive = false
		shown.Set(false)
	})
	ui.Watch(func() bool {
		state.version().Get()
		return open.Get() && !state.closed && !g.unavailable()
	}, func(want, _ bool) {
		if !alive || (guard != nil && !guard()) {
			return
		}
		if !want {
			open.Set(false)
		}
		shown.Set(want)
	})
	ui.Watch(shown.Get, func(now, was bool) {
		if was && !now && alive && (guard == nil || guard()) && open.Peek() {
			open.Set(false)
			if available() && o.OnCancel != nil {
				o.OnCancel()
			}
		}
	})
	ui.DialogBase(shown, func(back, panel ui.Element) {
		opts := o.Options
		dismiss := func() {
			if !available() || !open.Peek() {
				return
			}
			open.Set(false)
			if o.OnCancel != nil {
				o.OnCancel()
			}
		}
		opts.OnConfirm = func(ev ConfirmEvent) {
			if !available() || !open.Peek() {
				return
			}
			open.Set(false)
			if o.OnConfirm != nil {
				o.OnConfirm(ev)
			}
		}
		h := bind(g, state, nil, open, guard, InputOptions{Options: opts})
		tokens := g.tokens
		back.Style(s.Background(func() s.Color { return tokens.Get().Surface.Scrim }))
		panel.Modal().Label(func() string {
			v := h.view.Get()
			if v.title != "" {
				return v.title
			}
			key := "pathPickerTitleDir"
			if h.opts.Mode == ModeFile {
				key = "pathPickerTitleFile"
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
		}).Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			size := c.Size().Get()
			w := min(uimath.FinitePositiveOr(o.Width, defaultDialogWidth), max(0, size.Width-24))
			height := min(uimath.FinitePositiveOr(o.MaxHeight, defaultDialogHeight), max(0, size.Height-24))
			return s.Of(tok.FloatingStyle(), s.Width(w), s.Height(height), s.MinWidth(0), s.MinHeight(0), s.Padding(0), s.Overflow(s.Clip))
		})).MaterialFunc(func() ui.Material { return tokens.Get().FloatingMaterial() })
		mount.ObserveInput(panel, func(ui.InputEvent) {
			if !available() && alive {
				open.Set(false)
			}
		})
		panel.Children(func() { content(h, dismiss) })
	})
}
