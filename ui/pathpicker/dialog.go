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
// closure and loss of the anchor do not invoke OnCancel. While disabled,
// the dialog rejects open requests by resetting open to false. Enabling
// the dialog requires a fresh open request.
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
	// A rejected request must be observed even when the dialog was closed.
	const (
		closed = iota
		rejected
		visible
	)
	ui.Watch(func() int {
		state.version().Get()
		if !open.Get() {
			return closed
		}
		if state.closed || g.unavailable() {
			return rejected
		}
		return visible
	}, func(next, _ int) {
		if !alive || (guard != nil && !guard()) {
			return
		}
		if next == rejected {
			open.Set(false)
		}
		shown.Set(next == visible)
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
		// Route Escape from every dialog control through the same layer order.
		panel.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 || k.Key != ui.KeyEscape || state.helpOpen || !state.create.Open || state.create.Pending || !h.editable() {
				return false
			}
			state.CancelCreateFolder()
			h.focus()
			return true
		})
		var escape mount.EscapePress
		escape.Panel(panel)
		mount.MirrorDirection(panel, g.dir)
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
