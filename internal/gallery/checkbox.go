package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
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

func checkboxIndex(id string) int { return slices.Index(checkboxIDs, id) }

func checkboxLabelKey(index int) string {
	if index == 1 {
		return "checkDescriptionLabel"
	}
	return "checkLabel"
}

func checkboxGroupOptions(d *checkboxDemo, language string, nested bool) checkbox.CheckboxGroupOptions {
	items := []checkbox.Item{
		{ID: "mail", Label: galleryText(language, "checkMail"), Checked: d.Values[0]},
		{ID: "desktop", Label: galleryText(language, "checkDesktop"), Checked: d.Values[1]},
		{ID: "locked", Label: galleryText(language, "checkLocked"), Checked: d.Values[3], Disabled: true},
	}
	label := galleryText(language, "checkAllLabel")
	if nested {
		label = galleryText(language, "checkParentLabel")
		items = []checkbox.Item{
			{ID: "delivery", Label: galleryText(language, "checkDelivery"), Children: items[:2]},
			{ID: "system", Label: galleryText(language, "checkSystem"), Children: []checkbox.Item{
				{ID: "mention", Label: galleryText(language, "checkMention"), Checked: d.Values[2]},
				items[2],
			}},
		}
	}
	return checkbox.CheckboxGroupOptions{Label: label, Items: items, DisabledFunc: d.Disabled.Get, Inline: !nested}
}

var checkboxIconKeys = [2]string{"checkFavorite", "checkBookmark"}

func iconCheckboxItems(d *checkboxDemo) [2]checkbox.IconCheckboxOptions {
	return [2]checkbox.IconCheckboxOptions{
		{Icon: icons.Heart(), CheckedIcon: icons.HeartFilled(), DisabledFunc: d.Disabled.Get},
		{Icon: icons.Bookmark(), CheckedIcon: icons.BookmarkFilled(), DisabledFunc: d.Disabled.Get},
	}
}

func renderCheckboxGroup(index int, d *checkboxDemo, preview bool) {
	c := ui.Current()
	nested := index == 5
	group := readers.MemoFunc(func() checkbox.CheckboxGroupOptions {
		o := checkboxGroupOptions(d, c.Locale(), nested)
		switch {
		case preview && nested:
			o.Items = o.Items[:1]
			o.Items[0].Children = o.Items[0].Children[:1]
		case preview:
			o.Items = o.Items[:2]
		case d.Reversed.Get():
			slices.Reverse(o.Items)
		}
		return o
	}, nil)
	checkbox.CheckboxGroup(checkbox.CheckboxGroupOptions{
		LabelFunc:    func() string { return group.Get().Label },
		ItemsFunc:    func() []checkbox.Item { return group.Get().Items },
		DisabledFunc: d.Disabled.Get, Inline: !nested,
	})
}

func renderCheckbox(index int, d *checkboxDemo) {
	switch index {
	case 0, 1:
		o := checkbox.Options{LabelFunc: browserLabel(checkboxLabelKey(index)), DisabledFunc: d.Disabled.Get}
		if index == 1 {
			o.DescriptionFunc = browserLabel("checkDescriptionText")
		}
		checkbox.Checkbox(d.Values[0], o)
	case 2:
		ui.Row().Style(style.Wrap(true), style.GapX(theme.SpaceSection), style.GapY(theme.SpaceTight)).Children(func() {
			for i, color := range checkboxDemoColors {
				checkbox.Checkbox(d.Values[i], checkbox.Options{LabelFunc: browserLabel(fmt.Sprint("checkColor", i)), Color: style.Hex(color), DisabledFunc: d.Disabled.Get})
			}
		})
	case 3:
		ui.Row().Style(style.Gap(theme.SpaceControl)).Children(func() {
			for i, item := range iconCheckboxItems(d) {
				item.LabelFunc = browserLabel(checkboxIconKeys[i])
				checkbox.IconCheckbox(d.Values[i], item)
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
		o := checkboxGroupOptions(d, language, index == 5)
		if d.Reversed.Get() {
			slices.Reverse(o.Items)
		}
		fmt.Fprintf(&b, "checkbox.CheckboxGroup(checkbox.CheckboxGroupOptions{\n    Label: %q, Disabled: %t, Inline: %t,\n    Items: []checkbox.Item{\n", o.Label, d.Disabled.Get(), o.Inline)
		var writeItems func([]checkbox.Item, string)
		writeItems = func(items []checkbox.Item, indent string) {
			for _, item := range items {
				fmt.Fprintf(&b, "%s{ID: %q, Label: %q,", indent, item.ID, item.Label)
				if len(item.Children) > 0 {
					b.WriteString(" Children: []checkbox.Item{\n")
					writeItems(item.Children, indent+"    ")
					fmt.Fprintf(&b, "%s}},\n", indent)
				} else {
					valueIndex := slices.IndexFunc(d.Values[:], func(v *ui.Signal[bool]) bool { return v == item.Checked })
					fmt.Fprintf(&b, " Checked: selection.Values[%d], Disabled: %t},\n", valueIndex, item.Disabled)
				}
			}
		}
		writeItems(o.Items, "        ")
		b.WriteString("    },\n})")
		return b.String()
	}
	if index == 3 {
		b.WriteString("ui.Row().Style(style.Gap(theme.SpaceControl)).Children(func() {\n")
		for i, o := range iconCheckboxItems(d) {
			fmt.Fprintf(&b, "checkbox.IconCheckbox(selection.Values[%d], checkbox.IconCheckboxOptions{\n    Label: %q, Icon: %s, CheckedIcon: %s, Disabled: %t,\n})\n", i, galleryText(language, checkboxIconKeys[i]), iconSource(o.Icon), iconSource(o.CheckedIcon), d.Disabled.Get())
		}
		b.WriteString("})")
		return b.String()
	}
	if index == 2 {
		b.WriteString("ui.Row().Style(style.Wrap(true), style.GapX(theme.SpaceSection), style.GapY(theme.SpaceTight)).Children(func() {\n")
		for i, color := range checkboxDemoColors {
			fmt.Fprintf(&b, "checkbox.Checkbox(selection.Values[%d], checkbox.Options{\n    Label: %q, Color: style.Hex(%q), Disabled: %t,\n})\n", i, galleryText(language, fmt.Sprint("checkColor", i)), color, d.Disabled.Get())
		}
		b.WriteString("})")
		return b.String()
	}
	label := galleryText(language, checkboxLabelKey(index))
	description := ""
	if index == 1 {
		description = galleryText(language, "checkDescriptionText")
	}
	fmt.Fprintf(&b, "checkbox.Checkbox(selection.Values[0], checkbox.Options{\n    Label: %q, Description: %q, Disabled: %t,\n})", label, description, d.Disabled.Get())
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
					checkbox.Checkbox(d.Disabled, checkbox.Options{LabelFunc: browserLabel("checkDisable")})
					if index >= 4 {
						checkbox.Checkbox(d.Reversed, checkbox.Options{LabelFunc: browserLabel("checkReverse")})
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
					checkbox.Checkbox(on, checkbox.Options{LabelFunc: browserLabel("checkDisabledOn"), Disabled: true})
					checkbox.Checkbox(off, checkbox.Options{LabelFunc: browserLabel("checkDisabledOff"), Disabled: true})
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
				return fmt.Sprintf("on, off := ui.NewSignal(true), ui.NewSignal(false)\ncheckbox.Checkbox(on, checkbox.Options{Label: %q, Disabled: true})\ncheckbox.Checkbox(off, checkbox.Options{Label: %q, Disabled: true})", galleryText(s.locale, "checkDisabledOn"), galleryText(s.locale, "checkDisabledOff"))
			})
			return "// Interactive checkbox\n" + code + "\n\n// Disabled states\n" + statesSnippet
		}
	}
	return detail
}

func checkboxCatalogEntry(index int, id string) CatalogEntry {
	return CatalogEntry{Index: 115 + index, ID: id, Name: galleryText("zh-Hans", "catalog_"+strings.ReplaceAll(id, "-", "_")+"_name"), ShortName: galleryText("zh-Hans", "catalog_"+strings.ReplaceAll(id, "-", "_")+"_name"), Purpose: galleryText("zh-Hans", "catalog_"+strings.ReplaceAll(id, "-", "_")+"_purpose"), NavigationGroup: "基础控件", NavigationModule: "复选框", Category: "输入与选择", Topic: "checkbox", Guide: "checkbox", sourceFile: "checkbox.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, d demoSize) {
		s.renderDocumentDetail(s.checkboxDetail(index), d.ContentWidth)
	}, sections: func(s *State) documentDetail { return s.checkboxDetail(index) }}
}

func (s *State) checkboxPreview(index int) {
	d := &s.Checkboxes.Previews[index]
	if index < 4 {
		renderCheckbox(index, d)
		return
	}
	renderCheckboxGroup(index, d, true)
}
