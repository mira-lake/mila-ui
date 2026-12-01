package gallery

import "fmt"

// Every excerpt names the actual public composition used by its specimen.
// State and callbacks below belong to the consuming host, not demo tools.
func buttonCode(id string, lang ...string) string {
	language := exampleLocale(lang)
	base := `// c.Key supplies stable identity; callbacks belong to the host.
`
	switch id {
	case "faces":
		return base + fmt.Sprintf(`for _, action := range []struct {
    key     string
    label   string
    variant button.Variant
    run     func()
}{
    {"variant-primary", %q, button.Primary, save},
    {"variant-neutral", %q, button.Neutral, cancel},
    {"variant-quiet", %q, button.Quiet, deferAction},
    {"variant-danger", %q, button.Danger, remove},
} {
    c.Key(action.key)
    button.Button(c, action.label, button.Options{
        Style: button.Style{Variant: action.variant, Disabled: disabled},
    }).OnClick(action.run)
}`,
			galleryText(language, "renderButtonFaces01"),
			galleryText(language, "renderButtonFaces02"),
			galleryText(language, "renderButtonFaces03"),
			galleryText(language, "renderButtonFaces04"),
		)
	case "sizes":
		return fmt.Sprintf(`for _, item := range []struct { key, label string; size button.Size }{
    {"size-small", %q, button.Small}, {"size-medium", %q, button.Medium}, {"size-large", %q, button.Large},
} {
    c.Key(item.key)
    button.Button(c, item.label, button.Options{
        Style: button.Style{Size: item.size},
    }).OnClick(run)
}`,
			galleryText(language, "renderButtonSizes01"),
			galleryText(language, "renderButtonSizes02"),
			galleryText(language, "renderButtonSizes03"),
		)
	case "disabled":
		return fmt.Sprintf(`c.Key("unavailable")
button.Button(c, %q, button.Options{
    Style: button.Style{Disabled: true},
})`, galleryText(language, "buttonSections07"))
	case "leading":
		return fmt.Sprintf(`c.Key("add-project")
button.Button(c, %q, button.Options{
    Icon: icons.Plus(),
    Style: button.Style{Disabled: disabled, ReduceMotion: reduced},
}).OnClick(addProject)`, galleryText(language, "buttonSections10"))
	case "trailing":
		return fmt.Sprintf(`c.Key("continue")
button.Button(c, %q, button.Options{
    EndIcon: icons.ArrowRight(),
    Style: button.Style{Disabled: disabled, ReduceMotion: reduced},
}).OnClick(continueAction)`, galleryText(language, "buttonSections14"))
	case "toggle":
		return `// fast is a persistent host-owned bool.
c.Key("fast")
button.ToggleButton(c, &fast, "Fast", button.Options{
    Icon: icons.Zap(),
    Style: button.Style{Disabled: disabled, ReduceMotion: reduced},
}) // Observe OnChange if needed; do not invert fast in OnClick.`
	case "star":
		return fmt.Sprintf(`// favorite is a persistent host-owned bool.
c.Key("favorite")
button.ToggleButton(c, &favorite, %q, button.Options{
    Icon: icons.Star(),
    Style: button.Style{IconOnly: true, Disabled: disabled, ReduceMotion: reduced},
})`, galleryText(language, "buttonSections30"))
	case "mode":
		return `// buildMode is persistent; false shows Plan, true shows Build.
c.Key("working-mode")
button.ModeButton(c, &buildMode,
    button.ButtonMode{Label: "Plan", Icon: icons.Lightbulb(), Variant: button.Neutral},
    button.ButtonMode{Label: "Build", Icon: icons.Wrench(), Variant: button.Primary},
    button.Style{Disabled: disabled, ReduceMotion: reduced},
) // Observe OnChange; this one control changes in place.`
	case "menu", "icon-menu":
		start := fmt.Sprintf(`parts := button.MenuButton(c, &menuOpen, %q, button.Options{
    Style: button.Style{Disabled: disabled, ReduceMotion: reduced},
})`, galleryText(language, "buttonSections35"))
		if id == "icon-menu" {
			start = fmt.Sprintf(`parts := button.MenuButton(c, &menuOpen, %q, button.Options{
    Icon: icons.Ellipsis(),
    Style: button.Style{IconOnly: true, Disabled: disabled, ReduceMotion: reduced},
})`, galleryText(language, "buttonSections38"))
		}
		return `// menuOpen is persistent.
c.Key("object-actions")
` + start + fmt.Sprintf(`
parts.Popup(func(panel ui.Element) {
    menu.StyleMenuPanel(c, panel)
    for i, action := range []struct { label string; run func() }{
        {%q, copyLink}, {%q, rename}, {%q, archive},
    } {
        c.Key(i)
        menu.StyleMenuItem(c, parts.Item()).Label(action.label).
            Children(func() { ui.Text(c, action.label) }).OnClick(action.run)
    }
})`, galleryText(language, "buttonMenu01"), galleryText(language, "buttonMenu02"), galleryText(language, "buttonMenu03"))
	case "split":
		return fmt.Sprintf(`// exportOpen is persistent; main and menu actions are independent.
c.Key("export")
action, parts := button.SplitButton(c, &exportOpen, %q, %q, button.Options{
    Icon: icons.Download(),
    Style: button.Style{Disabled: disabled, ReduceMotion: reduced},
})
action.OnClick(exportDefault)
parts.Popup(func(panel ui.Element) {
    menu.StyleMenuPanel(c, panel).
        AttachTo(parts.Trigger, ui.AnchorBottomEnd, ui.AnchorTopEnd)
    for i, action := range []struct { label string; run func() }{
        {%q, exportMarkdown}, {%q, exportJSON},
    } {
        c.Key(i)
        menu.StyleMenuItem(c, parts.Item()).Label(action.label).
            Children(func() { ui.Text(c, action.label) }).OnClick(action.run)
    }
})`, galleryText(language, "buttonSections41"), galleryText(language, "buttonSections42"), galleryText(language, "buttonSections44"), galleryText(language, "buttonSections45"))
	case "loading-text", "loading-replace", "loading-icon":
		return loadingButtonCode(id, &buttonExample{}, language)
	case "motion":
		return fmt.Sprintf(`// angle is persistent; only an explicit action changes its target.
c.Key("rotate-icon")
button.Button(c, %q, button.Options{
    Icon: icons.RefreshCw(), IconAngle: angle,
    Style: button.Style{Disabled: disabled, ReduceMotion: reduced},
}).OnClick(func() { angle += 360 })`, galleryText(language, "buttonSections56"))
	case "motion-toggle":
		return fmt.Sprintf(`// expanded is persistent. Both states keep the same control identity.
angle := float32(0)
if expanded { angle = 180 }
c.Key("expand-detail")
button.ToggleButton(c, &expanded, %q, button.Options{
    Icon: icons.ChevronDown(), IconAngle: angle,
    Style: button.Style{Disabled: disabled, ReduceMotion: reduced},
})`, galleryText(language, "buttonSections59"))
	}
	return ""
}
