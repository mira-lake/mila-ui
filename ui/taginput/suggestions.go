package taginput

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// suggestionValues projects the current host directory without mutating it.
// Exact matches come first, and suppress the separate creation action.
func suggestionValues(directory, selected []string, draft string) (matches []string, create bool) {
	query := strings.TrimSpace(draft)
	contains := func(values []string, value string) bool {
		return slices.ContainsFunc(values, func(v string) bool { return strings.EqualFold(strings.TrimSpace(v), value) })
	}
	if query != "" && contains(selected, query) {
		return nil, false
	}
	exact := contains(directory, query)
	for _, raw := range directory {
		value := strings.TrimSpace(raw)
		if value == "" || contains(selected, value) || contains(matches, value) || (!strings.EqualFold(value, query) && !strings.Contains(strings.ToLower(value), strings.ToLower(query))) {
			continue
		}
		if strings.EqualFold(value, query) {
			matches = append([]string{value}, matches...)
		} else {
			matches = append(matches, value)
		}
	}
	return matches, query != "" && !exact
}

func suggestionPopup(c *ui.Context, cb ui.ComboboxParts, field ui.Element, state *State, selected, directory []string) {
	matches, create := suggestionValues(directory, selected, state.Draft)
	cb.Popup(func(panel ui.Element) {
		t := c.Theme()
		width, height := c.Size()
		// Native anchoring keeps a four-DIP edge gutter; bound explicit width
		// too, since a horizontally oversized host field can exceed the window.
		panelWidth := min(field.Bounds().W, max(float32(0), width-8))
		surface.StyleFloating(c, panel, nil).MinWidth(0).Width(panelWidth).
			AttachTo(field, ui.AnchorBottomStart, ui.AnchorTopStart).Margin(4, 0, 0).Padding(4).Radius(t.Radius).Border(1, t.Border).
			Role(ui.RoleListBox)
		ui.Scroll(c).FillWidth().MaxHeight(min(float32(280), max(float32(64), height-40))).Children(func() {
			row := func(value, label string) {
				c.Key(value)
				item := cb.Item(value).Role(ui.RoleOption).Label(label).FillWidth().MinWidth(0).Padding(8, 12).Radius(t.Radius)
				if item.Highlighted() {
					item.Background(t.Accent).TextColor(t.AccentText)
				}
				item.Children(func() { ui.Text(c, label).FontSize(theme.FontBody).MinWidth(0).LineHeight(1.5).AccessHidden(true) })
			}
			for _, value := range matches {
				row(value, value)
			}
			if create {
				row(strings.TrimSpace(state.Draft), i18n.Text(c, "tagInputCreate", map[string]any{"label": strings.TrimSpace(state.Draft)}))
			}
			if len(matches) == 0 && !create {
				ui.Text(c, i18n.Text(c, "selectEmpty", nil)).FontSize(theme.FontBody).Padding(8, 12).TextColor(t.TextMuted)
			}
		})
	})
}
