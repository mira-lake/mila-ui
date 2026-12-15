package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type checkboxCodeKey struct {
	index              int
	language           string
	disabled, reversed bool
}

type checkboxDemo struct {
	Values             [5]*ui.Signal[bool]
	Disabled, Reversed *ui.Signal[bool]
	code               exampleCodeCache
	statesCode         exampleCodeCache
}

type checkboxFamily struct {
	Forms, Modules, Previews [6]checkboxDemo
}

func checkboxDefaults(index int) [5]bool {
	if index == 2 {
		return [5]bool{true, true, true, true, true}
	}
	return [5]bool{true, false, false, true, false}
}

func newCheckboxFamily() checkboxFamily {
	var family checkboxFamily
	for i := range family.Forms {
		for _, d := range []*checkboxDemo{&family.Forms[i], &family.Modules[i], &family.Previews[i]} {
			d.Disabled, d.Reversed = ui.NewSignal(false), ui.NewSignal(false)
			for j, v := range checkboxDefaults(i) {
				d.Values[j] = ui.NewSignal(v)
			}
		}
	}
	return family
}

var checkboxIDs = []string{"checkbox", "checkbox-description", "checkbox-color", "checkbox-icon", "checkbox-all", "checkbox-nested"}

func checkboxIndex(id string) int { return stringIndex(checkboxIDs, id) }

func reverseCheckboxItems(items []checkbox.Item) {
	for i, j := 0, len(items)-1; i < j; i, j = i+1, j-1 {
		items[i], items[j] = items[j], items[i]
	}
}

func checkboxLabelKey(index int) string {
	if index == 1 {
		return "checkDescriptionLabel"
	}
	return "checkLabel"
}

type checkboxGroupSpec struct {
	label  string
	items  []checkbox.Item
	inline bool
}

func checkboxGroupSpecFor(d *checkboxDemo, language string, nested bool) checkboxGroupSpec {
	items := []checkbox.Item{
		{ID: "mail", Label: prop.Str(galleryText(language, "checkMail")), Checked: d.Values[0]},
		{ID: "desktop", Label: prop.Str(galleryText(language, "checkDesktop")), Checked: d.Values[1]},
		{ID: "locked", Label: prop.Str(galleryText(language, "checkLocked")), Checked: d.Values[3], Disabled: prop.True},
	}
	label := galleryText(language, "checkAllLabel")
	if nested {
		label = galleryText(language, "checkParentLabel")
		items = []checkbox.Item{
			{ID: "delivery", Label: prop.Str(galleryText(language, "checkDelivery")), Children: items[:2]},
			{ID: "system", Label: prop.Str(galleryText(language, "checkSystem")), Children: []checkbox.Item{
				{ID: "mention", Label: prop.Str(galleryText(language, "checkMention")), Checked: d.Values[2]},
				items[2],
			}},
		}
	}
	return checkboxGroupSpec{label: label, items: items, inline: !nested}
}

var checkboxIconKeys = [2]string{"checkFavorite", "checkBookmark"}

func iconCheckboxItems() [2]checkbox.IconCheckboxOptions {
	return [2]checkbox.IconCheckboxOptions{
		{Icon: icons.Heart, CheckedIcon: icons.HeartFilled},
		{Icon: icons.Bookmark, CheckedIcon: icons.BookmarkFilled},
	}
}

func renderCheckboxGroup(index int, d *checkboxDemo, preview bool) {
	c := ui.Current()
	nested := index == 5
	var curGroup checkboxGroupSpec
	groupVer := memoVersion(func() bool {
		o := checkboxGroupSpecFor(d, c.Locale(), nested)
		switch {
		case preview && nested:
			o.items = o.items[:1]
			o.items[0].Children = o.items[0].Children[:1]
		case preview:
			o.items = o.items[:2]
		case d.Reversed.Get():
			reverseCheckboxItems(o.items)
		}
		curGroup = o
		return true
	})
	getGroup := func() checkboxGroupSpec { groupVer.Get(); return curGroup }
	checkbox.CheckboxGroup(func() []checkbox.Item { return getGroup().items }, checkbox.CheckboxGroupOptions{
		Label:  func() string { return getGroup().label },
		Inline: !nested,
	}).Disabled(d.Disabled.Get)
}

func renderCheckbox(index int, d *checkboxDemo) {
	switch index {
	case 0, 1:
		o := checkbox.Options{Label: browserLabel(checkboxLabelKey(index))}
		if index == 1 {
			o.Description = browserLabel("checkDescriptionText")
		}
		checkbox.Checkbox(d.Values[0], o).Disabled(d.Disabled.Get)
	case 2:
		ui.Row().Style(style.Wrap(true), style.GapX(theme.SpaceSection), style.GapY(theme.SpaceTight)).Children(func() {
			for i, color := range checkboxDemoColors {
				checkbox.Checkbox(d.Values[i], checkbox.Options{Label: browserLabel(fmt.Sprint("checkColor", i)), Color: func() style.Color { return style.Hex(color) }}).Disabled(d.Disabled.Get)
			}
		})
	case 3:
		ui.Row().Style(style.Gap(theme.SpaceControl)).Children(func() {
			for i, item := range iconCheckboxItems() {
				item.Label = browserLabel(checkboxIconKeys[i])
				checkbox.IconCheckbox(d.Values[i], item).Disabled(d.Disabled.Get)
			}
		})
	case 4, 5:
		renderCheckboxGroup(index, d, false)
	}
}

var checkboxDemoColors = []string{"#3987be", "#9562b9", "#3e9266", "#c58021", "#be4774"}

func checkboxCode(index int, d *checkboxDemo, language string) string {
	key := checkboxCodeKey{index: index, language: language, disabled: d.Disabled.Get(), reversed: d.Reversed.Get()}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.store(key, buildCheckboxCode(index, d, language))
}

func buildCheckboxCode(index int, d *checkboxDemo, language string) string {
	var b strings.Builder
	b.WriteString("// Initialize each selection.Values entry with ui.NewSignal on the window model.\n")
	if index >= 4 {
		o := checkboxGroupSpecFor(d, language, index == 5)
		if d.Reversed.Get() {
			reverseCheckboxItems(o.items)
		}
		b.WriteString("checkbox.CheckboxGroup([]checkbox.Item{\n")
		var writeItems func([]checkbox.Item, string)
		writeItems = func(items []checkbox.Item, indent string) {
			for _, item := range items {
				fmt.Fprintf(&b, "%s{ID: %q, Label: prop.Str(%q),", indent, item.ID, prop.ReadText(item.Label))
				if len(item.Children) > 0 {
					b.WriteString(" Children: []checkbox.Item{\n")
					writeItems(item.Children, indent+"    ")
					fmt.Fprintf(&b, "%s}},\n", indent)
				} else {
					valueIndex := -1
					for vi, v := range d.Values[:] {
						if v == item.Checked {
							valueIndex = vi
							break
						}
					}
					if prop.ReadBool(item.Disabled) {
						fmt.Fprintf(&b, " Checked: selection.Values[%d], Disabled: prop.True},\n", valueIndex)
					} else {
						fmt.Fprintf(&b, " Checked: selection.Values[%d]},\n", valueIndex)
					}
				}
			}
		}
		writeItems(o.items, "    ")
		fmt.Fprintf(&b, "}, checkbox.CheckboxGroupOptions{\n    Label: prop.Str(%q), Inline: %t,\n}).Disabled(%t)", o.label, o.inline, d.Disabled.Get())
		return b.String()
	}
	if index == 3 {
		b.WriteString("ui.Row().Style(style.Gap(theme.SpaceControl)).Children(func() {\n")
		for i, o := range iconCheckboxItems() {
			fmt.Fprintf(&b, "    checkbox.IconCheckbox(selection.Values[%d], checkbox.IconCheckboxOptions{\n        Label: prop.Str(%q), Icon: %s, CheckedIcon: %s,\n    }).Disabled(%t)\n", i, galleryText(language, checkboxIconKeys[i]), iconFnSource(o.Icon), iconFnSource(o.CheckedIcon), d.Disabled.Get())
		}
		b.WriteString("})")
		return b.String()
	}
	if index == 2 {
		b.WriteString("ui.Row().Style(style.Wrap(true), style.GapX(theme.SpaceSection), style.GapY(theme.SpaceTight)).Children(func() {\n")
		for i, color := range checkboxDemoColors {
			fmt.Fprintf(&b, "    checkbox.Checkbox(selection.Values[%d], checkbox.Options{\n        Label: prop.Str(%q), Color: func() style.Color { return style.Hex(%q) },\n    }).Disabled(%t)\n", i, galleryText(language, fmt.Sprint("checkColor", i)), color, d.Disabled.Get())
		}
		b.WriteString("})")
		return b.String()
	}
	label := galleryText(language, checkboxLabelKey(index))
	description := ""
	if index == 1 {
		description = galleryText(language, "checkDescriptionText")
	}
	if description != "" {
		fmt.Fprintf(&b, "checkbox.Checkbox(selection.Values[0], checkbox.Options{\n    Label: prop.Str(%q), Description: prop.Str(%q),\n}).Disabled(%t)", label, description, d.Disabled.Get())
	} else {
		fmt.Fprintf(&b, "checkbox.Checkbox(selection.Values[0], checkbox.Options{\n    Label: prop.Str(%q),\n}).Disabled(%t)", label, d.Disabled.Get())
	}
	return b.String()
}

func (s *State) checkboxDetail(index int) documentDetail {
	d := &s.Checkboxes.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.Checkboxes.Modules[index]
	}
	stages := []documentStage{{
		ID:    "usage",
		Title: galleryText(s.locale, "checkUsage"),
		Preview: func(_ float32) {
			ui.Column().Style(style.MaxWidth(480), style.MinWidth(0)).Children(func() { renderCheckbox(index, d) })
		},
		Settings: func() {
			c := ui.Current()
			ui.Column().Style(style.Gap(theme.SpaceControl)).Children(func() {
				ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
					checkbox.Checkbox(d.Disabled, checkbox.Options{Label: browserLabel("checkDisable")})
					if index >= 4 {
						checkbox.Checkbox(d.Reversed, checkbox.Options{Label: browserLabel("checkReverse")})
					}
				})
				ui.DynamicOn(c.Locale, func(locale string) {
					documentTextButton(galleryText(locale, "checkReset"), style.Start).OnClick(func() {
						for i, v := range checkboxDefaults(index) {
							d.Values[i].Set(v)
						}
					})
				})
			})
		},
	}}
	if index == 0 {
		stages = append(stages, documentStage{
			ID:    "states",
			Title: galleryText(s.locale, "checkStates"),
			Preview: func(_ float32) {
				on, off := ui.NewSignal(true), ui.NewSignal(false)
				ui.Column().Style(style.Gap(theme.SpaceControl)).Children(func() {
					checkbox.Checkbox(on, checkbox.Options{Label: browserLabel("checkDisabledOn")}).Disabled(true)
					checkbox.Checkbox(off, checkbox.Options{Label: browserLabel("checkDisabledOff")}).Disabled(true)
				})
			},
		})
	}
	detail := documentDetail{Stages: stages}
	if !s.Browser.ModuleStageOnly {
		detail.BuildCode = func() string {
			code := checkboxCode(index, d, s.locale)
			if index != 0 {
				return code
			}
			statesSnippet := d.statesCode.get(s.locale, func() string {
				return fmt.Sprintf("on, off := ui.NewSignal(true), ui.NewSignal(false)\ncheckbox.Checkbox(on, checkbox.Options{Label: prop.Str(%q)}).Disabled(true)\ncheckbox.Checkbox(off, checkbox.Options{Label: prop.Str(%q)}).Disabled(true)", galleryText(s.locale, "checkDisabledOn"), galleryText(s.locale, "checkDisabledOff"))
			})
			return "// Interactive checkbox\n" + code + "\n\n// Disabled states\n" + statesSnippet
		}
	}
	return detail
}

func checkboxCatalogEntry(index int, id string) CatalogEntry {
	return CatalogEntry{Index: 115 + index, ID: id, Name: galleryText("zh-Hans", "catalog_"+strings.ReplaceAll(id, "-", "_")+"_name"), ShortName: galleryText("zh-Hans", "catalog_"+strings.ReplaceAll(id, "-", "_")+"_name"), Purpose: galleryText("zh-Hans", "catalog_"+strings.ReplaceAll(id, "-", "_")+"_purpose"), NavigationGroup: "基础控件", NavigationModule: "复选框", Category: "输入与选择", Topic: "checkbox", Guide: "checkbox", sourceFile: "checkbox.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, sections: func(s *State) documentDetail { return s.checkboxDetail(index) }}
}

func (s *State) checkboxPreview(index int) {
	d := &s.Checkboxes.Previews[index]
	if index < 4 {
		renderCheckbox(index, d)
		return
	}
	renderCheckboxGroup(index, d, true)
}
