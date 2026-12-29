package codechrome

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/input"
)

// bindPanelFocus gives a press on panel whitespace a focus target before the
// enclosing editor. Tab skips the surface and Escape returns through the
// native panel's close action.
func bindPanelFocus(bar ui.Element, close func()) {
	if !bar.Valid() {
		return
	}
	bar.TabStop(false)
	if close != nil {
		bar.OnShortcut(0, ui.KeyEscape, close)
	}
}

func bindVisiblePanelFocus(bar ui.Element, close func()) {
	c := ui.Current()
	winHidden := c.WindowHidden()
	bindPanelFocus(bar, func() {
		if !winHidden.Peek() && close != nil {
			close()
		}
	})
}

func panelField(value *ui.Signal[string], labelKey string) *ui.TextInputElement {
	c := ui.Current()
	in := input.StyleInput(ui.TextInputBase(value))
	mount.StopInputCaretOnCleanup(in)
	tokens := paintutil.ObserveTheme(in.Element)
	in.Element.Style(
		s.Height(28),
		s.Padding(0, 6),
		s.MinWidth(0),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			bg := tok.Surface.Canvas
			if tok.Native != nil {
				bg = tok.Native.Background
			}
			return s.Of(
				s.FontSize(tok.Typography.Label),
				s.Background(bg),
			)
		}),
	).Label(func() string {
		return i18n.TextFor(i18n.ResolveLocaleIn(c), labelKey, nil)
	})
	return in
}

// bindPanelInput tracks IME preedit, suppresses panel actions while hidden or
// composing, routes Escape to close, and invokes bind to attach native editor
// submit behavior onto field.
func (renderer PanelRenderer) bindPanelInput(
	field *ui.TextInputElement,
	hub *overlay.InputHub,
	bind func(*ui.TextInputElement) *ui.TextInputElement,
	close func(),
) *overlay.PreeditTracker {
	c := ui.Current()
	winHidden := c.WindowHidden()
	p := overlay.TrackPreedit(field, hub)
	if renderer.TrackField != nil {
		renderer.TrackField(field)
	}
	field.OnTextKey(func(k ui.TextKey) bool {
		if winHidden.Peek() || k.Key == ui.KeyEnter && renderer.generation() == 0 {
			return true
		}
		switch k.Key {
		case ui.KeyEnter, ui.KeyEscape, ui.KeyTab:
			return p.Composing(k)
		}
		return false
	})
	if close != nil {
		p.OnShortcut(field.Element, 0, ui.KeyEscape, func() {
			if !winHidden.Peek() {
				close()
			}
		})
	}
	if bind != nil {
		bind(field)
	}
	return p
}
