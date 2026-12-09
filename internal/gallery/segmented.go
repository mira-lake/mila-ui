package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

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
	Selected                                     string
	MenuKind                                     string
	MenuOpen                                     bool
	Disabled, BlockLast, Reversed, Reduced, Long bool
	code                                         exampleCodeCache[segmentedCodeKey]
}
type segmentedFamily struct{ Forms, Modules, Previews [8]segmentedDemo }

func newSegmentedFamily() segmentedFamily {
	var f segmentedFamily
	for i := range f.Forms {
		selected := "week"
		if i == 1 || i == 2 || i == 6 {
			selected = "list"
		} else if i == 7 {
			selected = "chat"
		}
		f.Forms[i].Selected = selected
		f.Modules[i].Selected = selected
		f.Previews[i].Selected = selected
		if i == 7 {
			f.Forms[i].MenuKind = "agent"
			f.Modules[i].MenuKind = "agent"
			f.Previews[i].MenuKind = "agent"
		}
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
		if d.MenuKind == "" {
			d.MenuKind = "agent"
		}
		opts := []segmented.SegmentOption{
			{ID: "chat", Label: segmentedCopy(locale, "MenuChat")},
			{
				ID:        "terminal",
				Label:     segmentedMenuLabel(d.MenuKind, locale),
				Width:     112,
				Disabled:  d.BlockLast,
				MenuOpen:  &d.MenuOpen,
				MenuLabel: segmentedCopy(locale, "MenuTrigger"),
			},
		}
		if d.Long {
			opts[1].Label = segmentedCopy(locale, "MenuContainer")
		}
		if d.Reversed {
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
	if d.Long {
		opts[1].Label = segmentedCopy(locale, "Long")
	}
	opts[2].Disabled = d.BlockLast
	if d.Reversed {
		slices.Reverse(opts)
	}
	return opts
}
func segmentedSettings(index int, d *segmentedDemo, locale string) segmented.Options {
	label := segmentedCopy(locale, "Range")
	if index == 1 || index == 2 || index == 6 {
		label = segmentedCopy(locale, "Group")
	} else if index == 7 {
		label = segmentedCopy(locale, "MenuGroup")
	}
	return segmented.Options{Label: label, Block: index == 3, IconOnly: index == 2, Round: index == 5, Vertical: index == 6, Disabled: d.Disabled, ReduceMotion: d.Reduced}
}
func renderSegmented(c *ui.Context, index int, d *segmentedDemo) {
	locale := c.Locale()
	options := segmentedOptions(index, d, locale)
	if index == 7 {
		menuTitle := segmentedCopy(locale, "MenuTrigger")
		for i := range options {
			if options[i].ID != "terminal" {
				continue
			}
			options[i].RenderMenu = func(parts ui.MenuParts) {
				parts.Popup(func(panel ui.Element) {
					tok := theme.TokensOf(c)
					panel.AttachTo(parts.Trigger, ui.AnchorBottomEnd, ui.AnchorTopEnd)
					menu.StyleMenuPanel(c, panel).Column().Gap(2).MinWidth(180).Label(menuTitle)
					for _, kind := range []string{"agent", "shell", "container"} {
						choiceKind := kind
						choiceLabel := segmentedMenuLabel(choiceKind, locale)
						c.Key("seg-menu-" + choiceKind)
						row := parts.RadioItem(d.MenuKind == choiceKind)
						menu.StyleMenuItem(c, row).Label(choiceLabel).Gap(theme.SpaceTight).MinHeight(32).
							AlignItems(ui.Center).OnClick(func() {
							d.Selected = "terminal"
							d.MenuKind = choiceKind
							d.MenuOpen = false
						}).Children(func() {
							ui.Text(c, choiceLabel).Grow(1).MinWidth(0).FontSize(tok.Typography.Label).
								SingleLine().Ellipsis("…").AccessHidden(true)
							ui.Box(c).Size(theme.IconSmall, theme.IconSmall).Shrink(0).Center().AccessHidden(true).Children(func() {
								if d.MenuKind == choiceKind {
									ui.Icon(c, icons.Check()).Size(theme.IconSmall, theme.IconSmall).TextColor(tok.Selection.Mark)
								}
							})
						})
					}
				})
			}
		}
	}
	o := segmentedSettings(index, d, locale)
	container := ui.Column(c).MinWidth(0).Gap(theme.SpaceControl).AlignItems(ui.Center)
	if o.Block {
		container.FillWidth()
	} else {
		container.MaxWidth(520)
	}
	container.Children(func() {
		if index == 4 {
			for _, size := range []button.Size{button.Small, button.Medium, button.Large} {
				c.Key(size)
				o.Size = size
				segmented.Segmented(c, &d.Selected, options, o)
			}
		} else {
			c.Key("choice")
			segmented.Segmented(c, &d.Selected, options, o)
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
	key := segmentedCodeKey{index, locale, d.MenuKind, d.Disabled, d.BlockLast, d.Reversed, d.Reduced, d.Long}
	return d.code.get(key, func() string {
		if index == 7 {
			opts := segmentedOptions(index, d, locale)
			var b strings.Builder
			b.WriteString("// Retain model.Selected, model.MenuKind, and model.MenuOpen on the host.\noptions := []segmented.SegmentOption{\n")
			for _, option := range opts {
				if option.ID == "terminal" {
					agentLabel := segmentedMenuLabel("agent", locale)
					shellLabel := segmentedMenuLabel("shell", locale)
					fmt.Fprintf(&b, "    {\n        ID: %q, Label: %q, Width: 112, Disabled: %t,\n        MenuOpen: &model.MenuOpen, MenuLabel: %q,\n        RenderMenu: func(parts ui.MenuParts) {\n            parts.Popup(func(panel ui.Element) {\n                panel.AttachTo(parts.Trigger, ui.AnchorBottomEnd, ui.AnchorTopEnd)\n                menu.StyleMenuPanel(c, panel).Column().Gap(2).MinWidth(180)\n                for _, item := range []struct{ id, label string }{{%q, %q}, {%q, %q}} {\n                    c.Key(item.id)\n                    row := parts.RadioItem(model.MenuKind == item.id)\n                    menu.StyleMenuItem(c, row).Label(item.label).OnClick(func() {\n                        model.Selected = %q\n                        model.MenuKind = item.id\n                        model.MenuOpen = false\n                    }).Children(func() { ui.Text(c, item.label).AccessHidden(true) })\n                }\n            })\n        },\n    },\n",
						option.ID, option.Label, option.Disabled, option.MenuLabel,
						"agent", agentLabel, "shell", shellLabel, option.ID)
					continue
				}
				fmt.Fprintf(&b, "    {ID: %q, Label: %q, Disabled: %t},\n", option.ID, option.Label, option.Disabled)
			}
			fmt.Fprintf(&b, "}\nc.Key(\"choice\")\nsegmented.Segmented(c, &model.Selected, options, segmented.Options{\n    Label: %q,\n    Disabled: %t, ReduceMotion: %t,\n})",
				segmentedCopy(locale, "MenuGroup"), d.Disabled, d.Reduced)
			return b.String()
		}
		var b strings.Builder
		b.WriteString("// Retain model.Selected on the window model; initialize it outside View.\noptions := []segmented.SegmentOption{\n")
		for _, option := range segmentedOptions(index, d, locale) {
			fmt.Fprintf(&b, "    {ID: %q, Label: %q, Disabled: %t", option.ID, option.Label, option.Disabled)
			if option.Icon != nil {
				fmt.Fprintf(&b, ", Icon: %s", iconSource(option.Icon))
			}
			b.WriteString("},\n")
		}
		b.WriteString("}\n")
		o := segmentedSettings(index, d, locale)
		indent := ""
		if index == 4 {
			b.WriteString("for _, size := range []button.Size{button.Small, button.Medium, button.Large} {\n    c.Key(size)\n")
			indent = "    "
		} else {
			b.WriteString("c.Key(\"choice\")\n")
		}
		fmt.Fprintf(&b, "%ssegmented.Segmented(c, &model.Selected, options, segmented.Options{\n%s    Label: %q,\n", indent, indent, o.Label)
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
		fmt.Fprintf(&b, "%s    Disabled: %t, ReduceMotion: %t,\n%s})", indent, d.Disabled, d.Reduced, indent)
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
			Preview: func(c *ui.Context, _ float32) {
				renderSegmented(c, index, d)
			},
			Settings: func(c *ui.Context) {
				ui.Row(c).Wrap().Gap(16).Children(func() {
					checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: segmentedCopy(c.Locale(), "Disable")})
					checkbox.Checkbox(c, &d.BlockLast, checkbox.Options{Label: segmentedCopy(c.Locale(), "BlockLast")})
					checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: segmentedCopy(c.Locale(), "Reduced")})
					checkbox.Checkbox(c, &d.Reversed, checkbox.Options{Label: segmentedCopy(c.Locale(), "Reverse")})
					if index != 2 {
						checkbox.Checkbox(c, &d.Long, checkbox.Options{Label: segmentedCopy(c.Locale(), "LongSetting")})
					}
				})
			},
		}},
		Code: segmentedCode(index, d, s.locale),
	}
}
func segmentedCatalogEntry(index int) CatalogEntry {
	name := segmentedCopy("zh-Hans", fmt.Sprintf("Title%d", index))
	purposeKey := fmt.Sprintf("segmentedPurpose%d", index)
	return CatalogEntry{Index: segmentedPageIndex(index), ID: segmentedIDs[index], Name: name, ShortName: name, Purpose: galleryText("zh-Hans", purposeKey), PurposeKey: purposeKey, NavigationGroup: "基础控件", NavigationModule: "分段选择器", Category: "输入与选择", Topic: "segmented", Guide: "segmented", sourceFile: "segmented.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.segmentedSections(index) },
		render: func(s *State, c *ui.Context, d demoSize) {
			s.renderDocumentDetail(c, s.segmentedSections(index), d.ContentWidth)
		},
	}
}
