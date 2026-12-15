package gallery

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func hasButtonPreview(id string) bool {
	if id == slideConfirmID || id == pixelButtonID || isUndoButton(id) || isActionButton(id) {
		return true
	}
	switch id {
	case "button-hold-archive", "button-hold-delete", "button-hold-duration",
		"button", "button-icon-text", "button-icon", "button-toggle",
		"button-mode", "button-menu", "button-split", "button-loading", "button-motion":
		return true
	}
	return false
}

func selectButtonPreview(e CatalogEntry) previewSpec {
	if !hasButtonPreview(e.ID) {
		return previewSpec{}
	}
	return previewSpec{draw: previewButton, index: e.Index}
}

func previewButton(s *State, page int) {
	id := catalogEntry(page).ID
	switch {
	case id == slideConfirmID:
		renderSlideConfirmPreview(&s.SlideConfirms.Preview)
		return
	case id == pixelButtonID:
		renderPixelButtonPreview()
		return
	case isUndoButton(id):
		renderUndoButton(id, buttonExampleState(&s.ButtonFamily.Previews, id))
		return
	case isActionButton(id):
		renderActionButton(id, buttonExampleState(&s.ButtonFamily.Previews, id))
		return
	}

	d := buttonExampleState(&s.ButtonFamily.Previews, id)
	button.ActionGroup().Style(style.Gap(12)).Children(func() {
		renderButtonGroupPreview(s, id, d)
	})
}

func renderButtonGroupPreview(s *State, id string, d *buttonExample) {
	switch id {
	case "button-hold-archive", "button-hold-delete", "button-hold-duration":
		renderHoldButton(id, d)
	case "button":
		c := ui.Current()
		button.Button(galleryText(c.Locale(), "buttonFamilyPreview01"), button.Options{Style: button.Style{Variant: button.Primary}})
		button.Button(galleryText(c.Locale(), "buttonFamilyPreview02"), button.Options{})
	case "button-icon-text":
		c := ui.Current()
		button.Button(galleryText(c.Locale(), "buttonFamilyPreview03"), button.Options{Icon: icons.Plus})
	case "button-icon":
		for _, action := range iconActions[:2] {
			action.button(button.Style{})
		}
	case "button-toggle":
		button.ToggleButton(d.On, "Fast", button.Options{Icon: icons.Zap})
	case "button-mode":
		button.ModeButton(d.Build, [2]button.ButtonMode{
			{Label: prop.Str("Plan"), Icon: icons.Lightbulb},
			{Label: prop.Str("Build"), Icon: icons.Wrench, Variant: button.Primary},
		}, button.Style{})
	case "button-menu":
		c := ui.Current()
		s.buttonMenu(button.MenuButton(d.Open, galleryText(c.Locale(), "buttonFamilyPreview06"), button.Options{}), d)
	case "button-split":
		c := ui.Current()
		action, menu := button.SplitButton(d.Open, galleryText(c.Locale(), "buttonFamilyPreview07"), button.SplitOptions{
			MenuLabel: func() string { return galleryText(c.Locale(), "buttonFamilyPreview08") },
		})
		action.OnClick(setText(d.Last, "buttonFamilyPreview09"))
		s.buttonMenu(menu, d)
	case "button-loading":
		renderLoadingButton(d, icons.Download(), false)
	case "button-motion":
		c := ui.Current()
		button.Button(galleryText(c.Locale(), "buttonFamilyPreview11"), button.Options{Icon: icons.RefreshCw, IconAngle: d.Angle.Get}).OnClick(func() { d.Angle.Set(d.Angle.Peek() + 360) })
	}
}
