package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var segmentedIDs = []string{"segmented-basic", "segmented-icons", "segmented-icon-only", "segmented-block", "segmented-sizes", "segmented-round", "segmented-vertical", "segmented-menu"}

func segmentedIndex(id string) int { return stringIndex(segmentedIDs, id) }

func reverseSegmentOptions(opts []segmented.SegmentOption) {
	for i, j := 0, len(opts)-1; i < j; i, j = i+1, j-1 {
		opts[i], opts[j] = opts[j], opts[i]
	}
}
func segmentedCopy(locale, key string) string { return galleryText(locale, "segmented"+key) }

type segmentedCodeKey struct {
	Index                                        int
	Locale                                       string
	MenuKind                                     string
	Disabled, BlockLast, Reversed, Reduced, Long bool
}

type segmentedDemo struct {
	Selected, MenuKind                           *ui.Signal[string]
	MenuOpen                                     *ui.Signal[bool]
	Disabled, BlockLast, Reversed, Reduced, Long *ui.Signal[bool]
	code                                         exampleCodeCache
}

type segmentedFamily struct{ Forms, Modules, Previews [8]segmentedDemo }

func newSegmentedDemo(index int) segmentedDemo {
	selected := "week"
	switch index {
	case 1, 2, 6:
		selected = "list"
	case 7:
		selected = "chat"
	}
	return segmentedDemo{
		Selected: ui.NewSignal(selected), MenuKind: ui.NewSignal("agent"), MenuOpen: ui.NewSignal(false),
		Disabled: ui.NewSignal(false), BlockLast: ui.NewSignal(false), Reversed: ui.NewSignal(false),
		Reduced: ui.NewSignal(false), Long: ui.NewSignal(false),
	}
}

func newSegmentedFamily() segmentedFamily {
	var f segmentedFamily
	for i := range f.Forms {
		f.Forms[i], f.Modules[i], f.Previews[i] = newSegmentedDemo(i), newSegmentedDemo(i), newSegmentedDemo(i)
	}
	return f
}

func segmentedMenuLabel(kind, locale string) string {
	switch kind {
	case "shell":
		return segmentedCopy(locale, "MenuShell")
	case "container":
		return segmentedCopy(locale, "MenuContainer")
	default:
		return segmentedCopy(locale, "MenuAgent")
	}
}

func segmentedOptions(index int, d *segmentedDemo, locale string) []segmented.SegmentOption {
	if index == 7 {
		opts := []segmented.SegmentOption{
			{ID: "chat", Label: segmentedCopy(locale, "MenuChat")},
			{
				ID:         "terminal",
				Label:      segmentedMenuLabel(d.MenuKind.Get(), locale),
				Width:      112,
				Disabled:   d.BlockLast.Get(),
				MenuOpen:   d.MenuOpen,
				MenuLabel:  segmentedCopy(locale, "MenuTrigger"),
				RenderMenu: func(parts *ui.MenuParts) { renderSegmentMenu(parts, d, locale) },
			},
		}
		if d.Long.Get() {
			opts[1].Label = segmentedCopy(locale, "MenuContainer")
		}
		if d.Reversed.Get() {
			reverseSegmentOptions(opts)
		}
		return opts
	}
	opts := []segmented.SegmentOption{
		{ID: "day", Label: segmentedCopy(locale, "Day")},
		{ID: "week", Label: segmentedCopy(locale, "Week")},
		{ID: "month", Label: segmentedCopy(locale, "Month")},
	}
	if index == 1 || index == 2 || index == 6 {
		opts = []segmented.SegmentOption{
			{ID: "list", Label: segmentedCopy(locale, "List"), Icon: icons.List()},
			{ID: "grid", Label: segmentedCopy(locale, "Grid"), Icon: icons.LayoutGrid()},
			{ID: "columns", Label: segmentedCopy(locale, "Columns"), Icon: icons.Columns3()},
		}
	}
	if d.Long.Get() {
		opts[1].Label = segmentedCopy(locale, "Long")
	}
	opts[2].Disabled = d.BlockLast.Get()
	if d.Reversed.Get() {
		reverseSegmentOptions(opts)
	}
	return opts
}

func segmentedLabelKey(index int) string {
	label := "segmentedRange"
	if index == 1 || index == 2 || index == 6 {
		label = "segmentedGroup"
	} else if index == 7 {
		label = "segmentedMenuGroup"
	}
	return label
}

func segmentedSettings(index int) segmented.Options {
	return segmented.Options{Block: index == 3, IconOnly: index == 2, Round: index == 5, Vertical: index == 6}
}

func renderSegmentMenu(parts *ui.MenuParts, d *segmentedDemo, locale string) {
	parts.Popup(func(panel ui.Element) {
		menu.StyleMenuPanel(panel).Style(style.Direction(style.Vertical), style.Gap(2), style.MinWidth(180)).Label(segmentedCopy(locale, "MenuTrigger"))
		for _, kind := range []string{"agent", "shell", "container"} {
			label := segmentedMenuLabel(kind, locale)
			row := parts.RadioItem(d.MenuKind, kind)
			menu.StyleMenuItem(row).Label(label).Style(style.Gap(theme.SpaceTight), style.MinHeight(32), style.Align(style.Center)).OnClick(func() {
				d.Selected.Set("terminal")
				d.MenuOpen.Set(false)
			}).Children(func() {
				ui.Text(label).Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"),
					paintutil.LabelSize(theme.TokensOf())).AccessHidden(true)
				ui.Box().Style(style.Size(theme.IconSmall), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center)).AccessHidden(true).Children(func() {
					ui.Show(func() bool { return d.MenuKind.Get() == kind }, func() {
						ui.Icon(icons.Check()).Style(style.Size(theme.IconSmall), theme.Style(func(t *theme.Tokens) style.Attr { return style.TextColor(t.Selection.Mark) }))
					})
				})
			})
		}
	}, ui.Placement{Side: ui.SideBottom, Align: style.End})
}

func renderSegmented(index int, d *segmentedDemo) {
	c := ui.Current()
	if index == 7 {
		// Navigation can remove the trigger without dismissing the popup.
		open := d.MenuOpen
		ui.OnCleanup(func() {
			if d.MenuOpen == open {
				open.Set(false)
			}
		})
	}
	var curOptions []segmented.SegmentOption
	optionsVer := memoVersion(func() bool {
		curOptions = segmentedOptions(index, d, c.Locale())
		return true
	})
	options := func() []segmented.SegmentOption { optionsVer.Get(); return curOptions }
	o := segmentedSettings(index)
	o.Label = browserLabel(segmentedLabelKey(index))
	container := ui.Column().Style(style.MinWidth(0), style.Gap(theme.SpaceControl), style.Align(style.Center))
	if o.Block {
		container.Style(style.Width(style.Fill))
	} else {
		container.Style(style.MaxWidth(520))
	}
	container.Children(func() {
		galleryWithReduced(d.Reduced.Get, func() {
			if index == 4 {
				ui.Column().Style(style.MinWidth(0), style.Gap(theme.SpaceControl), style.Align(style.Center)).Children(func() {
					for _, size := range []button.Size{button.Small, button.Medium, button.Large} {
						o.Size = size
						segmented.Segmented(d.Selected, options, o).Disabled(d.Disabled.Get)
					}
				})
			} else {
				segmented.Segmented(d.Selected, options, o).Disabled(d.Disabled.Get)
			}
		}, func() style.Attr {
			if o.Block {
				return style.Width(style.Fill)
			}
			return style.Of()
		}())
	})
}

func segmentedPageIndex(index int) int {
	if index == 7 {
		return 830
	}
	return 257 + index
}

func segmentedCode(index int, d *segmentedDemo, locale string) string {
	key := segmentedCodeKey{index, locale, d.MenuKind.Get(), d.Disabled.Get(), d.BlockLast.Get(), d.Reversed.Get(), d.Reduced.Get(), d.Long.Get()}
	if d.code.matches(key) {
		return d.code.text
	}
	if index == 7 {
		var b strings.Builder
		b.WriteString("// Keep Selected and MenuKind as string signals and MenuOpen as a bool signal on model.\n")
		fmt.Fprintf(&b, "// Current menu choice: %s\n", segmentedMenuLabel(key.MenuKind, locale))
		fmt.Fprintf(&b, "choices := []struct{ id, label string }{{\"agent\", %q}, {\"shell\", %q}, {\"container\", %q}}\n", segmentedMenuLabel("agent", locale), segmentedMenuLabel("shell", locale), segmentedMenuLabel("container", locale))
		b.WriteString("open := model.MenuOpen\nui.OnCleanup(func() { if model.MenuOpen == open { open.Set(false) } })\n")
		b.WriteString("options := func() []segmented.SegmentOption {\n")
		if key.Long {
			fmt.Fprintf(&b, "    label := %q\n", segmentedMenuLabel("container", locale))
		} else {
			b.WriteString("    label := choices[0].label\n    for _, choice := range choices {\n        if choice.id == model.MenuKind.Get() { label = choice.label }\n    }\n")
		}
		b.WriteString("    return []segmented.SegmentOption{\n")
		for _, option := range segmentedOptions(index, d, locale) {
			if option.ID != "terminal" {
				fmt.Fprintf(&b, "        {ID: %q, Label: %q},\n", option.ID, option.Label)
				continue
			}
			fmt.Fprintf(&b, `        {
            ID: %q, Label: label, Width: 112, Disabled: %t,
            MenuOpen: model.MenuOpen, MenuLabel: %q,
            RenderMenu: func(parts *ui.MenuParts) {
                parts.Popup(func(panel ui.Element) {
                    menu.StyleMenuPanel(panel).Style(style.Direction(style.Vertical), style.Gap(2), style.MinWidth(180))
                    for _, choice := range choices {
                        row := parts.RadioItem(model.MenuKind, choice.id)
                        menu.StyleMenuItem(row).Label(choice.label).OnClick(func() {
                            model.Selected.Set("terminal")
                            model.MenuOpen.Set(false)
                        }).Children(func() { ui.Text(choice.label).AccessHidden(true) })
                    }
                }, ui.Placement{Side: ui.SideBottom, Align: style.End})
            },
        },
`, option.ID, option.Disabled, option.MenuLabel)
		}
		call := fmt.Sprintf("segmented.Segmented(model.Selected, options, segmented.Options{\n    Label: prop.Str(%q),\n}).Disabled(%t)", segmentedCopy(locale, "MenuGroup"), key.Disabled)
		if key.Reduced {
			call = "theme.WithReducedMotion(ui.NewSignal(true), func() {\n    " + strings.ReplaceAll(call, "\n", "\n    ") + "\n})"
		}
		fmt.Fprintf(&b, "    }\n}\n%s", call)
		return d.code.store(key, b.String())
	}
	var b strings.Builder
	b.WriteString("// Initialize model.Selected with ui.NewSignal and the initial ID.\noptions := []segmented.SegmentOption{\n")
	for _, option := range segmentedOptions(index, d, locale) {
		fmt.Fprintf(&b, "    {ID: %q, Label: %q, Disabled: %t", option.ID, option.Label, option.Disabled)
		if option.Icon != nil {
			fmt.Fprintf(&b, ", Icon: %s", iconSource(option.Icon))
		}
		b.WriteString("},\n")
	}
	b.WriteString("}\n")
	o := segmentedSettings(index)
	label := galleryText(locale, segmentedLabelKey(index))
	var call strings.Builder
	indent := ""
	if index == 4 {
		call.WriteString("for _, size := range []button.Size{button.Small, button.Medium, button.Large} {\n")
		indent = "    "
	}
	fmt.Fprintf(&call, "%ssegmented.Segmented(model.Selected, options, segmented.Options{\n%s    Label: prop.Str(%q),\n", indent, indent, label)
	if index == 4 {
		fmt.Fprintf(&call, "%s    Size: size,\n", indent)
	}
	if o.Block {
		fmt.Fprintf(&call, "%s    Block: true,\n", indent)
	}
	if o.IconOnly {
		fmt.Fprintf(&call, "%s    IconOnly: true,\n", indent)
	}
	if o.Round {
		fmt.Fprintf(&call, "%s    Round: true,\n", indent)
	}
	if o.Vertical {
		fmt.Fprintf(&call, "%s    Vertical: true,\n", indent)
	}
	fmt.Fprintf(&call, "%s}).Disabled(%t)", indent, d.Disabled.Get())
	if index == 4 {
		call.WriteString("\n}")
	}
	body := call.String()
	if d.Reduced.Get() {
		body = "theme.WithReducedMotion(ui.NewSignal(true), func() {\n    " + strings.ReplaceAll(body, "\n", "\n    ") + "\n})"
	}
	b.WriteString(body)
	return d.code.store(key, b.String())

}

func (s *State) segmentedSections(index int) documentDetail {
	d := &s.Segmented.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.Segmented.Modules[index]
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: segmentedCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				renderSegmented(index, d)
			},
			Settings: func() {
				ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
					checkbox.Checkbox(d.Disabled, checkbox.Options{Label: browserLabel("segmentedDisable")})
					checkbox.Checkbox(d.BlockLast, checkbox.Options{Label: browserLabel("segmentedBlockLast")})
					checkbox.Checkbox(d.Reduced, checkbox.Options{Label: browserLabel("segmentedReduced")})
					checkbox.Checkbox(d.Reversed, checkbox.Options{Label: browserLabel("segmentedReverse")})
					if index != 2 {
						checkbox.Checkbox(d.Long, checkbox.Options{Label: browserLabel("segmentedLongSetting")})
					}
				})
			},
		}},
		BuildCode: func() string { return segmentedCode(index, d, s.locale) },
	}
}

func segmentedCatalogEntry(index int) CatalogEntry {
	name := segmentedCopy("zh-Hans", fmt.Sprintf("Title%d", index))
	purposeKey := fmt.Sprintf("segmentedPurpose%d", index)
	return CatalogEntry{Index: segmentedPageIndex(index), ID: segmentedIDs[index], Name: name, ShortName: name, Purpose: galleryText("zh-Hans", purposeKey), PurposeKey: purposeKey, NavigationGroup: "基础控件", NavigationModule: "分段选择器", Category: "输入与选择", Topic: "segmented", Guide: "segmented", sourceFile: "segmented.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.segmentedSections(index) },
	}
}
