package gallery

import (
	"fmt"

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
var segmentedCodes = []string{"Segmented-01", "Segmented-02", "Segmented-03", "Segmented-04", "Segmented-05", "Segmented-06", "Segmented-07", "Segmented-08"}

func segmentedIndex(id string) int { return stringIndex(segmentedIDs, id) }

func reverseSegmentOptions(opts []segmented.SegmentOption) {
	for i, j := 0, len(opts)-1; i < j; i, j = i+1, j-1 {
		opts[i], opts[j] = opts[j], opts[i]
	}
}
func segmentedCopy(locale, key string) string { return galleryText(locale, "segmented"+key) }

type segmentedDemo struct {
	Selected, MenuKind                           *ui.Signal[string]
	MenuOpen                                     *ui.Signal[bool]
	Disabled, BlockLast, Reversed, Reduced, Long *ui.Signal[bool]
}

type segmentedFamily struct {
	initialized              bool
	Forms, Modules, Previews [8]segmentedDemo
}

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

func (f *segmentedFamily) ensure() *segmentedFamily {
	if f.initialized {
		return f
	}
	for i := range f.Forms {
		f.Forms[i], f.Modules[i], f.Previews[i] = newSegmentedDemo(i), newSegmentedDemo(i), newSegmentedDemo(i)
	}
	f.initialized = true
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
		} else if d.MenuKind.Get() == "container" {
			opts[1].Label = segmentedCopy(locale, "MenuContainerShort")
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

func segmentedLabelKeys(index int) (group, disable string) {
	switch index {
	case 1, 2, 6:
		return "segmentedGroup", "segmentedBlockColumns"
	case 7:
		return "segmentedMenuGroup", "segmentedBlockTerminal"
	default:
		return "segmentedRange", "segmentedBlockMonth"
	}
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
	group, _ := segmentedLabelKeys(index)
	o.Label = browserLabel(group)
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

func (s *State) segmentedSections(index int) documentDetail {
	s.Segmented.ensure()
	_, disable := segmentedLabelKeys(index)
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
					checkbox.Checkbox(d.BlockLast, checkbox.Options{Label: browserLabel(disable)})
					checkbox.Checkbox(d.Reduced, checkbox.Options{Label: browserLabel("segmentedReduced")})
					checkbox.Checkbox(d.Reversed, checkbox.Options{Label: browserLabel("segmentedReverse")})
					if index != 2 {
						checkbox.Checkbox(d.Long, checkbox.Options{Label: browserLabel("segmentedLongSetting")})
					}
				})
			},
		}},
		Code: compiledExample(segmentedCodes[index]),
	}
}

func segmentedCatalogEntry(index int) CatalogEntry {
	name := segmentedCopy("zh-Hans", fmt.Sprintf("Title%d", index))
	purposeKey := fmt.Sprintf("segmentedPurpose%d", index)
	return CatalogEntry{Index: segmentedPageIndex(index), ID: segmentedIDs[index], Name: name, ShortName: name, Purpose: galleryText("zh-Hans", purposeKey), PurposeKey: purposeKey, NavigationGroup: "基础控件", NavigationModule: "分段选择器", Category: "输入与选择", Topic: "segmented", Guide: "segmented", sourceFile: "segmented.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.segmentedSections(index) },
	}
}
