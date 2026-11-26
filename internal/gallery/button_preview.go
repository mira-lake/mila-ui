package gallery

import (
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
)

func selectButtonPreview(id string) catalogCardRenderer {
	switch {
	case id == slideConfirmID:
		return func(s *State, c *ui.Context) { renderSlideConfirmPreview(c, &s.SlideConfirms.Preview) }
	case id == pixelButtonID:
		return func(_ *State, c *ui.Context) { renderPixelButtonPreview(c) }
	case isUndoButton(id):
		return func(s *State, c *ui.Context) {
			renderUndoButton(c, id, buttonExampleState(&s.ButtonFamily.Previews, id), s.previewStageActive(c))
		}
	case isActionButton(id):
		return func(s *State, c *ui.Context) {
			renderActionButton(c, id, buttonExampleState(&s.ButtonFamily.Previews, id))
		}
	}

	var draw func(*State, *ui.Context, *buttonExample)
	switch id {
	case "button-hold-archive", "button-hold-delete", "button-hold-duration":
		draw = func(s *State, c *ui.Context, d *buttonExample) {
			renderHoldButton(c, id, d)
		}
	case "button":
		draw = func(s *State, c *ui.Context, d *buttonExample) {
			button.Button(c, galleryText(c.Locale(), "buttonFamilyPreview01"), button.Options{Style: button.Style{Variant: button.Primary}})
			button.Button(c, galleryText(c.Locale(), "buttonFamilyPreview02"), button.Options{})
		}
	case "button-icon-text":
		draw = func(s *State, c *ui.Context, d *buttonExample) {
			button.Button(c, galleryText(c.Locale(), "buttonFamilyPreview03"), button.Options{Icon: icons.Plus()})
		}
	case "button-icon":
		draw = func(s *State, c *ui.Context, d *buttonExample) {
			for _, action := range iconActions[:2] {
				action.button(c, button.Style{})
			}
		}
	case "button-toggle":
		draw = func(s *State, c *ui.Context, d *buttonExample) {
			button.ToggleButton(c, &d.On, "Fast", button.Options{Icon: icons.Zap()})
		}
	case "button-mode":
		draw = func(s *State, c *ui.Context, d *buttonExample) {
			button.ModeButton(c, &d.Build, button.ButtonMode{Label: "Plan", Icon: icons.Lightbulb()}, button.ButtonMode{Label: "Build", Icon: icons.Wrench(), Variant: button.Primary}, button.Style{})
		}
	case "button-menu":
		draw = func(s *State, c *ui.Context, d *buttonExample) {
			s.buttonMenu(c, button.MenuButton(c, &d.Open, galleryText(c.Locale(), "buttonFamilyPreview06"), button.Options{}), d)
		}
	case "button-split":
		draw = func(s *State, c *ui.Context, d *buttonExample) {
			action, menu := button.SplitButton(c, &d.Open, galleryText(c.Locale(), "buttonFamilyPreview07"), galleryText(c.Locale(), "buttonFamilyPreview08"), button.Options{})
			action.OnClick(func() { d.Last = "buttonFamilyPreview09" })
			s.buttonMenu(c, menu, d)
		}
	case "button-loading":
		draw = func(s *State, c *ui.Context, d *buttonExample) {
			renderLoadingButton(c, d, icons.Download(), false, s.previewStageActive(c))
		}
	case "button-motion":
		draw = func(s *State, c *ui.Context, d *buttonExample) {
			button.Button(c, galleryText(c.Locale(), "buttonFamilyPreview11"), button.Options{Icon: icons.RefreshCw(), IconAngle: d.Angle}).OnClick(func() { d.Angle += 360 })
		}
	default:
		return nil
	}
	return func(s *State, c *ui.Context) {
		d := buttonExampleState(&s.ButtonFamily.Previews, id)
		button.ActionGroup(c).Gap(12).Children(func() { draw(s, c, d) })
	}
}
