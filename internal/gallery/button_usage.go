package gallery

import "fmt"

// Every excerpt names the actual public composition used by its specimen.
// State and callbacks below belong to the consuming host, not demo tools.
func buttonCode(id string, lang ...string) string {
	return buildButtonCode(actionCodeKey{id: id, language: exampleLocale(lang)})
}

func (d *buttonExample) configuredButtonCode(id, language string) string {
	key := actionCodeKey{id, language, d.Disabled.Get(), d.Reduced.Get()}
	if d.actionSource.matches(key) {
		return d.actionSource.text
	}
	return d.actionSource.store(key, buildButtonCode(key))
}

func buildButtonCode(key actionCodeKey) string {
	id, language := key.id, key.language
	disabled := fmt.Sprintf(".Disabled(%t)", key.disabled)
	wrapReduced := func(body string) string {
		return fmt.Sprintf("theme.WithReducedMotion(ui.NewSignal(%t), func() {\n%s\n})", key.reduced, body)
	}
	switch id {
	case "faces":
		return wrapReduced(fmt.Sprintf(`for _, action := range []struct {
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
    button.Button(action.label, button.Options{
        Style: button.Style{Variant: action.variant},
    }).Key(action.key)`+disabled+`.OnClick(action.run)
}`,
			galleryText(language, "renderButtonFaces01"),
			galleryText(language, "renderButtonFaces02"),
			galleryText(language, "renderButtonFaces03"),
			galleryText(language, "renderButtonFaces04"),
		))
	case "sizes":
		return fmt.Sprintf(`for _, item := range []struct { key, label string; size button.Size }{
    {"size-small", %q, button.Small}, {"size-medium", %q, button.Medium}, {"size-large", %q, button.Large},
} {
    button.Button(item.label, button.Options{
        Style: button.Style{Size: item.size},
    }).Key(item.key).OnClick(run)
}`,
			galleryText(language, "renderButtonSizes01"),
			galleryText(language, "renderButtonSizes02"),
			galleryText(language, "renderButtonSizes03"),
		)
	case "disabled":
		return fmt.Sprintf(`button.Button(%q, button.Options{}).Disabled(true)`, galleryText(language, "buttonSections07"))
	case "leading":
		return wrapReduced(fmt.Sprintf(`button.Button(%q, button.Options{
    Icon: icons.Plus,
})`+disabled+`.OnClick(addProject)`, galleryText(language, "buttonSections10")))
	case "trailing":
		return wrapReduced(fmt.Sprintf(`button.Button(%q, button.Options{
    EndIcon: icons.ArrowRight,
})`+disabled+`.OnClick(continueAction)`, galleryText(language, "buttonSections14")))
	case "toggle":
		return wrapReduced(`fast := ui.NewSignal(false)
button.ToggleButton(fast, "Fast", button.Options{
    Icon: icons.Zap,
})` + disabled + ` // Observe changes with OnChange.`)
	case "star":
		return wrapReduced(fmt.Sprintf(`favorite := ui.NewSignal(false)
button.ToggleButton(favorite, %q, button.Options{
    Icon: icons.Star,
    Style: button.Style{IconOnly: true},
})`+disabled, galleryText(language, "buttonSections30")))
	case "mode":
		return wrapReduced(`buildMode := ui.NewSignal(false) // false shows Plan, true shows Build
button.ModeButton(buildMode, [2]button.ButtonMode{
    {Label: prop.Str("Plan"), Icon: icons.Lightbulb, Variant: button.Neutral},
    {Label: prop.Str("Build"), Icon: icons.Wrench, Variant: button.Primary},
}, button.Style{})` + disabled + ` // Observe changes with OnChange.`)
	case "menu", "icon-menu":
		start := fmt.Sprintf(`parts := button.MenuButton(menuOpen, %q, button.Options{})
parts.Trigger`+disabled, galleryText(language, "buttonSections35"))
		if id == "icon-menu" {
			start = fmt.Sprintf(`parts := button.MenuButton(menuOpen, %q, button.Options{
    Icon: icons.Ellipsis,
    Style: button.Style{IconOnly: true},
})
parts.Trigger`+disabled, galleryText(language, "buttonSections38"))
		}
		return wrapReduced(`menuOpen := ui.NewSignal(false)
` + start + fmt.Sprintf(`
parts.Popup(func(panel ui.Element) {
    menu.StyleMenuPanel(panel)
    for _, action := range []struct { label string; run func() }{
        {%q, copyLink}, {%q, rename}, {%q, archive},
    } {
        menu.StyleMenuItem(parts.Item()).Label(action.label).
            Children(func() { ui.Text(action.label) }).OnClick(action.run)
    }
})`, galleryText(language, "buttonMenu01"), galleryText(language, "buttonMenu02"), galleryText(language, "buttonMenu03")))
	case "split":
		return wrapReduced(fmt.Sprintf(`exportOpen := ui.NewSignal(false)
action, parts := button.SplitButton(exportOpen, %q, button.SplitOptions{
    Button: button.Options{Icon: icons.Download},
    MenuLabel: prop.Str(%q),
})
action`+disabled+`.OnClick(exportDefault)
parts.Trigger`+disabled+`
parts.Popup(func(panel ui.Element) {
    menu.StyleMenuPanel(panel)
    for _, action := range []struct { label string; run func() }{
        {%q, exportMarkdown}, {%q, exportJSON},
    } {
        menu.StyleMenuItem(parts.Item()).Label(action.label).
            Children(func() { ui.Text(action.label) }).OnClick(action.run)
    }
}, ui.Placement{Side: ui.SideBottom, Align: style.End})`, galleryText(language, "buttonSections41"), galleryText(language, "buttonSections42"), galleryText(language, "buttonSections44"), galleryText(language, "buttonSections45")))
	case "loading-text", "loading-replace", "loading-icon":
		return loadingButtonCode(id, newButtonExample(), language)
	case "motion":
		return wrapReduced(fmt.Sprintf(`angle := ui.NewSignal(float32(0))
button.Button(%q, button.Options{
    Icon: icons.RefreshCw, IconAngle: angle.Get,
})`+disabled+`.OnClick(func() { angle.Set(angle.Peek() + 360) })`, galleryText(language, "buttonSections56")))
	case "motion-toggle":
		return wrapReduced(fmt.Sprintf(`expanded := ui.NewSignal(false)
chevronAngle := func() float32 {
    if expanded.Get() { return 180 }
    return 0
}
button.ToggleButton(expanded, %q, button.Options{
    Icon: icons.ChevronDown, IconAngle: chevronAngle,
})`+disabled, galleryText(language, "buttonSections59")))
	}
	return ""
}
