package gallery

// Every excerpt names the actual public composition used by its specimen.
// State and callbacks below belong to the consuming host, not demo tools.
func buttonCode(id string) string {
	base := `// c.Key supplies stable identity; callbacks belong to the host.
`
	switch id {
	case "faces":
		return base + `for _, action := range []struct {
    label string
    variant mila.Variant
    run func()
}{
    {"保存", mila.Primary, save},
    {"取消", mila.Neutral, cancel},
    {"稍后处理", mila.Quiet, deferAction},
    {"移除", mila.Danger, remove},
} {
    c.Key(action.label)
    mila.Button(c, action.label, mila.ButtonOptions{
        Style: mila.ButtonStyle{Variant: action.variant, Disabled: disabled},
    }).OnClick(action.run)
}`
	case "sizes":
		return `for _, item := range []struct { label string; size mila.Size }{
    {"紧凑", mila.Small}, {"标准", mila.Medium}, {"宽松", mila.Large},
} {
    c.Key(item.label)
    mila.Button(c, item.label, mila.ButtonOptions{
        Style: mila.ButtonStyle{Size: item.size},
    }).OnClick(run)
}`
	case "disabled":
		return `c.Key("unavailable")
mila.Button(c, "暂不可保存", mila.ButtonOptions{
    Style: mila.ButtonStyle{Disabled: true},
})`
	case "leading":
		return `c.Key("add-project")
mila.Button(c, "添加项目", mila.ButtonOptions{
    Icon: icons.Plus(),
    Style: mila.ButtonStyle{Disabled: disabled, ReduceMotion: reduced},
}).OnClick(addProject)`
	case "trailing":
		return `c.Key("continue")
mila.Button(c, "继续", mila.ButtonOptions{
    EndIcon: icons.ArrowRight(),
    Style: mila.ButtonStyle{Disabled: disabled, ReduceMotion: reduced},
}).OnClick(continueAction)`
	case "icon":
		return `for _, action := range []struct {
    label string; icon *ui.SVG; variant mila.Variant; run func()
}{
    {"复制示例", icons.Copy(), mila.Quiet, copyAction},
    {"刷新示例", icons.RefreshCw(), mila.Quiet, refresh},
    {"撤销示例", icons.Undo2(), mila.Quiet, undo},
    {"重做示例", icons.Redo2(), mila.Quiet, redo},
    {"移除示例", icons.Trash(), mila.Danger, remove},
} {
    c.Key(action.label)
    mila.IconButton(c, action.label, action.icon, mila.ButtonStyle{
        Variant: action.variant, Disabled: disabled, ReduceMotion: reduced,
    }).OnClick(action.run)
}`
	case "toggle":
		return `// fast is a persistent host-owned bool.
c.Key("fast")
mila.ToggleButton(c, &fast, "Fast", mila.ButtonOptions{
    Icon: icons.Zap(),
    Style: mila.ButtonStyle{Disabled: disabled, ReduceMotion: reduced},
}) // Observe OnChange if needed; do not invert fast in OnClick.`
	case "star":
		return `// favorite is a persistent host-owned bool.
c.Key("favorite")
mila.ToggleButton(c, &favorite, "收藏", mila.ButtonOptions{
    Icon: icons.Star(),
    Style: mila.ButtonStyle{IconOnly: true, Disabled: disabled, ReduceMotion: reduced},
})`
	case "mode":
		return `// buildMode is persistent; false shows Plan, true shows Build.
c.Key("working-mode")
mila.ModeButton(c, &buildMode,
    mila.ButtonMode{Label: "Plan", Icon: icons.Lightbulb(), Variant: mila.Neutral},
    mila.ButtonMode{Label: "Build", Icon: icons.Wrench(), Variant: mila.Primary},
    mila.ButtonStyle{Disabled: disabled, ReduceMotion: reduced},
) // Observe OnChange; this one control changes in place.`
	case "menu", "icon-menu":
		start := `menu := mila.MenuButton(c, &menuOpen, "操作", mila.ButtonOptions{
    Style: mila.ButtonStyle{Disabled: disabled, ReduceMotion: reduced},
})`
		if id == "icon-menu" {
			start = `menu := mila.MenuButton(c, &menuOpen, "更多操作", mila.ButtonOptions{
    Icon: icons.Ellipsis(),
    Style: mila.ButtonStyle{IconOnly: true, Disabled: disabled, ReduceMotion: reduced},
})`
		}
		return `// menuOpen is persistent; appearance is the host's shared appearance.
c.Key("object-actions")
` + start + `
menu.Popup(func(panel ui.Element) {
    mila.StyleMenuPanel(c, panel, appearance)
    for _, action := range []struct { label string; run func() }{
        {"复制链接", copyLink}, {"重命名", rename}, {"归档", archive},
    } {
        c.Key(action.label)
        mila.StyleMenuItem(c, menu.Item()).Label(action.label).
            Children(func() { ui.Text(c, action.label) }).OnClick(action.run)
    }
})`
	case "split":
		return `// exportOpen is persistent; main and menu actions are independent.
c.Key("export")
action, menu := mila.SplitButton(c, &exportOpen, "导出", "其他导出选项", mila.ButtonOptions{
    Icon: icons.Download(),
    Style: mila.ButtonStyle{Disabled: disabled, ReduceMotion: reduced},
})
action.OnClick(exportDefault)
menu.Popup(func(panel ui.Element) {
    mila.StyleMenuPanel(c, panel, appearance)
    for _, action := range []struct { label string; run func() }{
        {"导出 Markdown", exportMarkdown}, {"导出 JSON", exportJSON},
    } {
        c.Key(action.label)
        mila.StyleMenuItem(c, menu.Item()).Label(action.label).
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
mila.LoadingButton(c, "提交", mila.ButtonOptions{
` + icon + `    Style: mila.ButtonStyle{Variant: mila.Primary, ` + square + `Busy: busy, ReduceMotion: reduced},
}).AlignSelf(ui.Start).OnClick(start)`
	case "motion":
		return `// angle is persistent; only an explicit action changes its target.
c.Key("rotate-icon")
mila.Button(c, "转动图标", mila.ButtonOptions{
    Icon: icons.RefreshCw(), IconAngle: angle,
    Style: mila.ButtonStyle{Disabled: disabled, ReduceMotion: reduced},
}).OnClick(func() { angle += 360 })`
	case "motion-toggle":
		return `// expanded is persistent. Both states keep the same control identity.
angle := float32(0)
if expanded { angle = 180 }
c.Key("expand-detail")
mila.ToggleButton(c, &expanded, "展开详情", mila.ButtonOptions{
    Icon: icons.ChevronDown(), IconAngle: angle,
    Style: mila.ButtonStyle{Disabled: disabled, ReduceMotion: reduced},
})`
	}
	return ""
}
