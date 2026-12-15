package buttonexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// MenuModel holds host-owned open signals for Button06.
type MenuModel struct {
	ActionsOpen *ui.Signal[bool]
	MoreOpen    *ui.Signal[bool]
}

// Button06 demonstrates text and icon-only menu buttons with styled popups.
//
//mila:example Button-06
func Button06(model *MenuModel, copyLink, rename, archive func()) {
	// Text menu button
	{
		parts := button.MenuButton(model.ActionsOpen, "Actions", button.Options{})
		parts.Popup(func(panel ui.Element) {
			menu.StyleMenuPanel(panel)
			for _, action := range []struct {
				label string
				run   func()
			}{
				{"Copy link", copyLink},
				{"Rename", rename},
				{"Archive", archive},
			} {
				menu.StyleMenuItem(parts.Item()).Label(action.label).
					Children(func() { ui.Text(action.label) }).OnClick(action.run)
			}
		})
	}

	// Icon-only menu button
	{
		parts := button.MenuButton(model.MoreOpen, "More actions", button.Options{
			Icon:  icons.Ellipsis,
			Style: button.Style{IconOnly: true},
		})
		parts.Popup(func(panel ui.Element) {
			menu.StyleMenuPanel(panel)
			for _, action := range []struct {
				label string
				run   func()
			}{
				{"Copy link", copyLink},
				{"Rename", rename},
				{"Archive", archive},
			} {
				menu.StyleMenuItem(parts.Item()).Label(action.label).
					Children(func() { ui.Text(action.label) }).OnClick(action.run)
			}
		})
	}
}

// Button07 demonstrates a split primary action paired with a secondary export menu.
//
//mila:example Button-07
func Button07(exportOpen *ui.Signal[bool], exportDefault, exportMarkdown, exportJSON func()) {
	// Initialize exportOpen with ui.NewSignal(false) on the owning model.
	action, parts := button.SplitButton(exportOpen, "Export", button.SplitOptions{
		Button:    button.Options{Icon: icons.Download},
		MenuLabel: prop.Str("More export options"),
	})
	action.OnClick(exportDefault)
	parts.Popup(func(panel ui.Element) {
		menu.StyleMenuPanel(panel)
		for _, item := range []struct {
			label string
			run   func()
		}{
			{"Export Markdown", exportMarkdown},
			{"Export JSON", exportJSON},
		} {
			menu.StyleMenuItem(parts.Item()).Label(item.label).
				Children(func() { ui.Text(item.label) }).OnClick(item.run)
		}
	}, ui.Placement{Side: ui.SideBottom, Align: style.End})
}
