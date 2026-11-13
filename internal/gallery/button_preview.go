package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"github.com/mira-lake/mila-ui/icons"
)

// Directory instances keep their own state; trying a card never changes the
// document's example or navigates away. Only explicit usage links navigate.
func (s *State) buttonFamilyPreview(c *ui.Context, id string) {
	d := buttonExampleState(&s.ButtonFamily.Previews, id)
	if isActionButton(id) {
		renderActionButton(c, id, d)
		return
	}
	mila.ActionGroup(c).Gap(12).Children(func() {
		switch id {
		case "button-hold-archive", "button-hold-delete", "button-hold-duration":
			renderHoldButton(c, id, d)
		case "button":
			mila.Button(c, galleryText(c.Locale(), "buttonFamilyPreview01"), mila.ButtonOptions{Style: mila.ButtonStyle{Variant: mila.Primary}})
			mila.Button(c, galleryText(c.Locale(), "buttonFamilyPreview02"), mila.ButtonOptions{})
		case "button-icon-text":
			mila.Button(c, galleryText(c.Locale(), "buttonFamilyPreview03"), mila.ButtonOptions{Icon: icons.Plus()})
		case "button-icon":
			mila.IconButton(c, galleryText(c.Locale(), "buttonFamilyPreview04"), icons.Copy(), mila.ButtonStyle{Variant: mila.Quiet})
			mila.IconButton(c, galleryText(c.Locale(), "buttonFamilyPreview05"), icons.RefreshCw(), mila.ButtonStyle{Variant: mila.Quiet})
		case "button-toggle":
			mila.ToggleButton(c, &d.On, "Fast", mila.ButtonOptions{Icon: icons.Zap()})
		case "button-mode":
			mila.ModeButton(c, &d.Build, mila.ButtonMode{Label: "Plan", Icon: icons.Lightbulb()}, mila.ButtonMode{Label: "Build", Icon: icons.Wrench(), Variant: mila.Primary}, mila.ButtonStyle{})
		case "button-menu":
			s.buttonMenu(c, mila.MenuButton(c, &d.Open, galleryText(c.Locale(), "buttonFamilyPreview06"), mila.ButtonOptions{}), d)
		case "button-split":
			action, menu := mila.SplitButton(c, &d.Open, galleryText(c.Locale(), "buttonFamilyPreview07"), galleryText(c.Locale(), "buttonFamilyPreview08"), mila.ButtonOptions{})
			action.OnClick(func() { d.Last, d.LastArgs = "buttonFamilyPreview09", nil })
			s.buttonMenu(c, menu, d)
		case "button-loading":
			mila.LoadingButton(c, galleryText(c.Locale(), "buttonFamilyPreview10"), mila.ButtonOptions{Style: mila.ButtonStyle{Busy: true, Variant: mila.Primary}, Icon: icons.Download()})
		case "button-motion":
			mila.Button(c, galleryText(c.Locale(), "buttonFamilyPreview11"), mila.ButtonOptions{Icon: icons.RefreshCw(), IconAngle: d.Angle}).OnClick(func() { d.Angle += 360 })
		}
	})
}
