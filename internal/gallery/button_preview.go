package gallery

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func selectButtonPreview(id string) catalogCardRenderer {
	switch {
	case id == slideConfirmID:
		return func(s *State) { renderSlideConfirmPreview(&s.SlideConfirms.Preview) }
	case id == pixelButtonID:
		return func(_ *State) { renderPixelButtonPreview() }
	case isUndoButton(id):
		return func(s *State) {
			renderUndoButton(id, buttonExampleState(&s.ButtonFamily.Previews, id))
		}
	case isActionButton(id):
		return func(s *State) {
			renderActionButton(id, buttonExampleState(&s.ButtonFamily.Previews, id))
		}
	}

	var draw func(*State, *buttonExample)
	switch id {
	case "button-hold-archive", "button-hold-delete", "button-hold-duration":
		draw = func(s *State, d *buttonExample) {
			renderHoldButton(id, d)
		}
	case "button":
		draw = func(s *State, d *buttonExample) {
			c := ui.Current()
			button.Button(galleryText(c.Locale(), "buttonFamilyPreview01"), button.Options{Style: button.Style{Variant: button.Primary}})
			button.Button(galleryText(c.Locale(), "buttonFamilyPreview02"), button.Options{})
		}
	case "button-icon-text":
		draw = func(s *State, d *buttonExample) {
			c := ui.Current()
			button.Button(galleryText(c.Locale(), "buttonFamilyPreview03"), button.Options{Icon: icons.Plus})
		}
	case "button-icon":
		draw = func(s *State, d *buttonExample) {
			for _, action := range iconActions[:2] {
				action.button(button.Style{})
			}
		}
	case "button-toggle":
		draw = func(s *State, d *buttonExample) {
			button.ToggleButton(d.On, "Fast", button.Options{Icon: icons.Zap})
		}
	case "button-mode":
		draw = func(s *State, d *buttonExample) {
			button.ModeButton(d.Build, [2]button.ButtonMode{
				{Label: prop.Str("Plan"), Icon: icons.Lightbulb},
				{Label: prop.Str("Build"), Icon: icons.Wrench, Variant: button.Primary},
			}, button.Style{})
		}
	case "button-menu":
		draw = func(s *State, d *buttonExample) {
			c := ui.Current()
			s.buttonMenu(button.MenuButton(d.Open, galleryText(c.Locale(), "buttonFamilyPreview06"), button.Options{}), d)
		}
	case "button-split":
		draw = func(s *State, d *buttonExample) {
			c := ui.Current()
			action, menu := button.SplitButton(d.Open, galleryText(c.Locale(), "buttonFamilyPreview07"), button.SplitOptions{
				MenuLabel: func() string { return galleryText(c.Locale(), "buttonFamilyPreview08") },
			})
			action.OnClick(setText(d.Last, "buttonFamilyPreview09"))
			s.buttonMenu(menu, d)
		}
	case "button-loading":
		draw = func(s *State, d *buttonExample) {
			renderLoadingButton(d, icons.Download(), false)
		}
	case "button-motion":
		draw = func(s *State, d *buttonExample) {
			c := ui.Current()
			button.Button(galleryText(c.Locale(), "buttonFamilyPreview11"), button.Options{Icon: icons.RefreshCw, IconAngle: d.Angle.Get}).OnClick(func() { d.Angle.Set(d.Angle.Peek() + 360) })
		}
	default:
		return nil
	}
	return func(s *State) {
		d := buttonExampleState(&s.ButtonFamily.Previews, id)
		button.ActionGroup().Style(style.Gap(12)).Children(func() { draw(s, d) })
	}
}
