package gallery

import (
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
)

// Directory instances keep their own state; trying a card never changes the
// document's example or navigates away. Only explicit usage links navigate.
func (s *State) buttonFamilyPreview(c *ui.Context, id string) {
	d := buttonExampleState(&s.ButtonFamily.Previews, id)
	if isUndoButton(id) {
		renderUndoButton(c, id, d)
		return
	}
	if isActionButton(id) {
		renderActionButton(c, id, d)
		return
	}
	button.ActionGroup(c).Gap(12).Children(func() {
		switch id {
		case "button-hold-archive", "button-hold-delete", "button-hold-duration":
			renderHoldButton(c, id, d)
		case "button":
			button.Button(c, galleryText(c.Locale(), "buttonFamilyPreview01"), button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Primary}})
			button.Button(c, galleryText(c.Locale(), "buttonFamilyPreview02"), button.ButtonOptions{})
		case "button-icon-text":
			button.Button(c, galleryText(c.Locale(), "buttonFamilyPreview03"), button.ButtonOptions{Icon: icons.Plus()})
		case "button-icon":
			button.IconButton(c, galleryText(c.Locale(), "buttonFamilyPreview04"), icons.Copy(), button.ButtonStyle{Variant: button.Quiet})
			button.IconButton(c, galleryText(c.Locale(), "buttonFamilyPreview05"), icons.RefreshCw(), button.ButtonStyle{Variant: button.Quiet})
		case "button-toggle":
			button.ToggleButton(c, &d.On, "Fast", button.ButtonOptions{Icon: icons.Zap()})
		case "button-mode":
			button.ModeButton(c, &d.Build, button.ButtonMode{Label: "Plan", Icon: icons.Lightbulb()}, button.ButtonMode{Label: "Build", Icon: icons.Wrench(), Variant: button.Primary}, button.ButtonStyle{})
		case "button-menu":
			s.buttonMenu(c, button.MenuButton(c, &d.Open, galleryText(c.Locale(), "buttonFamilyPreview06"), button.ButtonOptions{}), d)
		case "button-split":
			action, menu := button.SplitButton(c, &d.Open, galleryText(c.Locale(), "buttonFamilyPreview07"), galleryText(c.Locale(), "buttonFamilyPreview08"), button.ButtonOptions{})
			action.OnClick(func() { d.Last, d.LastArgs = "buttonFamilyPreview09", nil })
			s.buttonMenu(c, menu, d)
		case "button-loading":
			button.LoadingButton(c, galleryText(c.Locale(), "buttonFamilyPreview10"), button.ButtonOptions{Style: button.ButtonStyle{Busy: true, Variant: button.Primary}, Icon: icons.Download()})
		case "button-motion":
			button.Button(c, galleryText(c.Locale(), "buttonFamilyPreview11"), button.ButtonOptions{Icon: icons.RefreshCw(), IconAngle: d.Angle}).OnClick(func() { d.Angle += 360 })
		}
	})
}
