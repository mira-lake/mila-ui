package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var segmentedIDs = []string{"segmented-basic", "segmented-icons", "segmented-icon-only", "segmented-block", "segmented-sizes", "segmented-round", "segmented-vertical", "segmented-menu"}

func segmentedIndex(id string) int            { return slices.Index(segmentedIDs, id) }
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
			slices.Reverse(opts)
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
		slices.Reverse(opts)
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

func segmentedSettings(index int, d *segmentedDemo) segmented.Options {
	return segmented.Options{Block: index == 3, IconOnly: index == 2, Round: index == 5, Vertical: index == 6, DisabledFunc: d.Disabled.Get, ReduceMotionFunc: d.Reduced.Get}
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
	options := readers.MemoFunc(func() []segmented.SegmentOption { return segmentedOptions(index, d, c.Locale()) }, nil)
	o := segmentedSettings(index, d)
	o.LabelFunc = browserLabel(segmentedLabelKey(index))
	container := ui.Column().Style(style.MinWidth(0), style.Gap(theme.SpaceControl), style.Align(style.Center))
	if o.Block {
		container.Style(style.Width(style.Fill))
	} else {
		container.Style(style.MaxWidth(520))
	}
	container.Children(func() {
		if index == 4 {
			for _, size := range []button.Size{button.Small, button.Medium, button.Large} {
				o.Size = size
				segmented.Segmented(d.Selected, options.Get, o)
			}
		} else {
			segmented.Segmented(d.Selected, options.Get, o)
		}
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
	return d.code.build(key, func() string {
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
			fmt.Fprintf(&b, "    }\n}\nsegmented.Segmented(model.Selected, options, segmented.Options{\n    Label: %q,\n    Disabled: %t, ReduceMotion: %t,\n})", segmentedCopy(locale, "MenuGroup"), key.Disabled, key.Reduced)
			return b.String()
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
		o := segmentedSettings(index, d)
		o.Label = galleryText(locale, segmentedLabelKey(index))
		indent := ""
		if index == 4 {
			b.WriteString("for _, size := range []button.Size{button.Small, button.Medium, button.Large} {\n")
			indent = "    "
		}
		fmt.Fprintf(&b, "%ssegmented.Segmented(model.Selected, options, segmented.Options{\n%s    Label: %q,\n", indent, indent, o.Label)
		if index == 4 {
			fmt.Fprintf(&b, "%s    Size: size,\n", indent)
		}
		if o.Block {
			fmt.Fprintf(&b, "%s    Block: true,\n", indent)
		}
		if o.IconOnly {
			fmt.Fprintf(&b, "%s    IconOnly: true,\n", indent)
		}
		if o.Round {
			fmt.Fprintf(&b, "%s    Round: true,\n", indent)
		}
		if o.Vertical {
			fmt.Fprintf(&b, "%s    Vertical: true,\n", indent)
		}
		fmt.Fprintf(&b, "%s    Disabled: %t, ReduceMotion: %t,\n%s})", indent, d.Disabled.Get(), d.Reduced.Get(), indent)
		if index == 4 {
			b.WriteString("\n}")
		}
		return b.String()
	})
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
					checkbox.Checkbox(d.Disabled, checkbox.Options{LabelFunc: browserLabel("segmentedDisable")})
					checkbox.Checkbox(d.BlockLast, checkbox.Options{LabelFunc: browserLabel("segmentedBlockLast")})
					checkbox.Checkbox(d.Reduced, checkbox.Options{LabelFunc: browserLabel("segmentedReduced")})
					checkbox.Checkbox(d.Reversed, checkbox.Options{LabelFunc: browserLabel("segmentedReverse")})
					if index != 2 {
						checkbox.Checkbox(d.Long, checkbox.Options{LabelFunc: browserLabel("segmentedLongSetting")})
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
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.segmentedSections(index), d.ContentWidth)
		},
	}
}
