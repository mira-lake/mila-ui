package codechrome

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// BindPanelFocus gives a press on panel whitespace a focus target before the
// enclosing editor. Tab skips the surface and Escape returns through the
// native panel's close action.
func BindPanelFocus(bar ui.Element, close func()) {
	bar.TabStop(false).OnShortcut(0, ui.KeyEscape, close)
}

func bindVisiblePanelFocus(c *ui.Context, bar ui.Element, close func()) {
	BindPanelFocus(bar, func() {
		if !c.WindowHidden() {
			close()
		}
	})
}

func panelField(c *ui.Context, value *string, label string) ui.Element {
	return input.StyleInput(c, ui.TextInputBase(c, value)).Height(28).FontSize(theme.TokensOf(c).Typography.Label).
		Padding(0, 6).MinWidth(0).Background(c.Theme().Background).Label(i18n.Text(c, label, nil))
}

// Bind before the native part reads Submitted and claims its Escape shortcut.
func bindPanelInput(c *ui.Context, field ui.Element, bind func(ui.Element) ui.Element, close func()) *overlay.PreeditTracker {
	p := overlay.TrackPreedit(field)
	field.OnTextKey(func(k ui.TextKey) bool {
		switch k.Key {
		case ui.KeyEnter, ui.KeyEscape, ui.KeyTab:
			return p.Composing(k)
		}
		return false
	})
	escape := p.Shortcut(field, 0, ui.KeyEscape)
	if !c.WindowHidden() && !field.IsDisabled() {
		if escape {
			close()
		}
		bind(field)
	}
	return p
}
