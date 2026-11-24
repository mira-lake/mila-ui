package gallery

import (
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
)

// Directory instances keep their own state; trying a card never changes the
// document's example or navigates away. Only explicit usage links navigate.
func (s *State) buttonFamilyPreview(c *ui.Context, id string) {
	if id == pixelButtonID {
		renderPixelButtonPreview(c)
		return
	}
	d := buttonExampleState(&s.ButtonFamily.Previews, id)
	active := s.previewStageActive(c)
	if isUndoButton(id) {
		renderUndoButton(c, id, d, active)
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
			button.Button(c, galleryText(c.Locale(), "buttonFamilyPreview01"), button.Options{Style: button.Style{Variant: button.Primary}})
			button.Button(c, galleryText(c.Locale(), "buttonFamilyPreview02"), button.Options{})
		case "button-icon-text":
			button.Button(c, galleryText(c.Locale(), "buttonFamilyPreview03"), button.Options{Icon: icons.Plus()})
		case "button-icon":
			for _, action := range iconActions[:2] {
				action.button(c, button.Style{})
			}
		case "button-toggle":
			button.ToggleButton(c, &d.On, "Fast", button.Options{Icon: icons.Zap()})
		case "button-mode":
			button.ModeButton(c, &d.Build, button.ButtonMode{Label: "Plan", Icon: icons.Lightbulb()}, button.ButtonMode{Label: "Build", Icon: icons.Wrench(), Variant: button.Primary}, button.Style{})
		case "button-menu":
			s.buttonMenu(c, button.MenuButton(c, &d.Open, galleryText(c.Locale(), "buttonFamilyPreview06"), button.Options{}), d)
		case "button-split":
			action, menu := button.SplitButton(c, &d.Open, galleryText(c.Locale(), "buttonFamilyPreview07"), galleryText(c.Locale(), "buttonFamilyPreview08"), button.Options{})
			action.OnClick(func() { d.Last = "buttonFamilyPreview09" })
			s.buttonMenu(c, menu, d)
		case "button-loading":
			renderLoadingButton(c, d, icons.Download(), false, active)
		case "button-motion":
			button.Button(c, galleryText(c.Locale(), "buttonFamilyPreview11"), button.Options{Icon: icons.RefreshCw(), IconAngle: d.Angle}).OnClick(func() { d.Angle += 360 })
		}
	})
}
