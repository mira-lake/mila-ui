package gallery

// Every excerpt names the actual public composition used by its specimen.
// State and callbacks below belong to the consuming host, not demo tools.
func buttonCode(id string) string {
	base := `// c.Key supplies stable identity; callbacks belong to the host.
`
	switch id {
	case "faces":
		return base + `for i, action := range []struct {
    label string
    variant button.Variant
    run func()
}{
    {"保存", button.Primary, save},
    {"取消", button.Neutral, cancel},
    {"稍后处理", button.Quiet, deferAction},
    {"移除", button.Danger, remove},
} {
    c.Key(i)
    button.Button(c, action.label, button.ButtonOptions{
        Style: button.ButtonStyle{Variant: action.variant, Disabled: disabled},
    }).OnClick(action.run)
}`
	case "sizes":
		return `for i, item := range []struct { label string; size button.Size }{
    {"紧凑", button.Small}, {"标准", button.Medium}, {"宽松", button.Large},
} {
    c.Key(i)
    button.Button(c, item.label, button.ButtonOptions{
        Style: button.ButtonStyle{Size: item.size},
    }).OnClick(run)
}`
	case "disabled":
		return `c.Key("unavailable")
button.Button(c, "暂不可保存", button.ButtonOptions{
    Style: button.ButtonStyle{Disabled: true},
})`
	case "leading":
		return `c.Key("add-project")
button.Button(c, "添加项目", button.ButtonOptions{
    Icon: icons.Plus(),
    Style: button.ButtonStyle{Disabled: disabled, ReduceMotion: reduced},
}).OnClick(addProject)`
	case "trailing":
		return `c.Key("continue")
button.Button(c, "继续", button.ButtonOptions{
    EndIcon: icons.ArrowRight(),
    Style: button.ButtonStyle{Disabled: disabled, ReduceMotion: reduced},
}).OnClick(continueAction)`
	case "icon":
		return `for i, action := range []struct {
    label string; icon *ui.SVG; variant button.Variant; run func()
}{
    {"复制示例", icons.Copy(), button.Quiet, copyAction},
    {"刷新示例", icons.RefreshCw(), button.Quiet, refresh},
    {"撤销示例", icons.Undo2(), button.Quiet, undo},
    {"重做示例", icons.Redo2(), button.Quiet, redo},
    {"移除示例", icons.Trash(), button.Danger, remove},
} {
    c.Key(i)
    button.IconButton(c, action.label, action.icon, button.ButtonStyle{
        Variant: action.variant, Disabled: disabled, ReduceMotion: reduced,
    }).OnClick(action.run)
}`
	case "toggle":
		return `// fast is a persistent host-owned bool.
c.Key("fast")
button.ToggleButton(c, &fast, "Fast", button.ButtonOptions{
    Icon: icons.Zap(),
    Style: button.ButtonStyle{Disabled: disabled, ReduceMotion: reduced},
}) // Observe OnChange if needed; do not invert fast in OnClick.`
	case "star":
		return `// favorite is a persistent host-owned bool.
c.Key("favorite")
button.ToggleButton(c, &favorite, "收藏", button.ButtonOptions{
    Icon: icons.Star(),
    Style: button.ButtonStyle{IconOnly: true, Disabled: disabled, ReduceMotion: reduced},
})`
	case "mode":
		return `// buildMode is persistent; false shows Plan, true shows Build.
c.Key("working-mode")
button.ModeButton(c, &buildMode,
    button.ButtonMode{Label: "Plan", Icon: icons.Lightbulb(), Variant: button.Neutral},
    button.ButtonMode{Label: "Build", Icon: icons.Wrench(), Variant: button.Primary},
    button.ButtonStyle{Disabled: disabled, ReduceMotion: reduced},
) // Observe OnChange; this one control changes in place.`
	case "menu", "icon-menu":
		start := `menu := button.MenuButton(c, &menuOpen, "操作", button.ButtonOptions{
    Style: button.ButtonStyle{Disabled: disabled, ReduceMotion: reduced},
})`
		if id == "icon-menu" {
			start = `menu := button.MenuButton(c, &menuOpen, "更多操作", button.ButtonOptions{
    Icon: icons.Ellipsis(),
    Style: button.ButtonStyle{IconOnly: true, Disabled: disabled, ReduceMotion: reduced},
})`
		}
		return `// menuOpen is persistent; appearance is the host's shared appearance.
c.Key("object-actions")
` + start + `
menu.Popup(func(panel ui.Element) {
    menu.StyleMenuPanel(c, panel, appearance)
    for i, action := range []struct { label string; run func() }{
        {"复制链接", copyLink}, {"重命名", rename}, {"归档", archive},
    } {
        c.Key(i)
        menu.StyleMenuItem(c, menu.Item()).Label(action.label).
            Children(func() { ui.Text(c, action.label) }).OnClick(action.run)
    }
})`
	case "split":
		return `// exportOpen is persistent; main and menu actions are independent.
c.Key("export")
action, menu := button.SplitButton(c, &exportOpen, "导出", "其他导出选项", button.ButtonOptions{
    Icon: icons.Download(),
    Style: button.ButtonStyle{Disabled: disabled, ReduceMotion: reduced},
})
action.OnClick(exportDefault)
menu.Popup(func(panel ui.Element) {
    menu.StyleMenuPanel(c, panel, appearance)
    for i, action := range []struct { label string; run func() }{
        {"导出 Markdown", exportMarkdown}, {"导出 JSON", exportJSON},
    } {
        c.Key(i)
        menu.StyleMenuItem(c, menu.Item()).Label(action.label).
            Children(func() { ui.Text(c, action.label) }).OnClick(action.run)
    }
})`
	case "loading-text", "loading-replace", "loading-icon":
		icon, square := "", ""
		if id != "loading-text" {
			icon = "    Icon: icons.Download(),\n"
		}
		if id == "loading-icon" {
			icon = "    Icon: icons.RefreshCw(),\n"
			square = "IconOnly: true, "
		}
		return `// busy is persistent; start owns the real job and its eventual outcome.
c.Key("submit")
button.LoadingButton(c, "提交", button.ButtonOptions{
` + icon + `    Style: button.ButtonStyle{Variant: button.Primary, ` + square + `Busy: busy, ReduceMotion: reduced},
}).AlignSelf(ui.Start).OnClick(start)`
	case "motion":
		return `// angle is persistent; only an explicit action changes its target.
c.Key("rotate-icon")
button.Button(c, "转动图标", button.ButtonOptions{
    Icon: icons.RefreshCw(), IconAngle: angle,
    Style: button.ButtonStyle{Disabled: disabled, ReduceMotion: reduced},
}).OnClick(func() { angle += 360 })`
	case "motion-toggle":
		return `// expanded is persistent. Both states keep the same control identity.
angle := float32(0)
if expanded { angle = 180 }
c.Key("expand-detail")
button.ToggleButton(c, &expanded, "展开详情", button.ButtonOptions{
    Icon: icons.ChevronDown(), IconAngle: angle,
    Style: button.ButtonStyle{Disabled: disabled, ReduceMotion: reduced},
})`
	}
	return ""
}
