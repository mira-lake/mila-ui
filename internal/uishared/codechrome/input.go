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

// bindVisiblePanelFocus gives a press on panel whitespace a focus target before
// the enclosing editor. Tab skips the surface and Escape closes the panel while
// the window is visible, tracking held Escape presses when escape is non-nil.
func bindVisiblePanelFocus(bar ui.Element, escape *mount.EscapePress, close func()) {
	if !bar.Valid() {
		return
	}
	bar.TabStop(false)
	if close == nil {
		return
	}
	winHidden := ui.Current().WindowHidden()
	if escape == nil {
		bar.OnShortcut(0, ui.KeyEscape, func() {
			if !winHidden.Peek() {
				close()
			}
		})
		return
	}
	bar.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 || k.Key != ui.KeyEscape {
			return false
		}
		if winHidden.Peek() {
			return true
		}
		escape.Take()
		if k.Repeat {
			return true
		}
		close()
		return true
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
		if renderer.Escape != nil {
			field.Element.OnKey(renderer.Escape.Handle)
		}
		p.OnShortcut(field.Element, 0, ui.KeyEscape, func() {
			if !winHidden.Peek() {
				if renderer.Escape != nil {
					renderer.Escape.Take()
				}
				close()
			}
		})
	}
	if bind != nil {
		bind(field)
	}
	return p
}
