package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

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
	Values             [5]bool
	Disabled, Reversed bool
	code               exampleCodeCache[checkboxCodeKey]
	statesCode         exampleCodeCache[string]
}
type checkboxFamily struct {
	Forms    [6]checkboxDemo
	Previews [6]checkboxDemo
}

func newCheckboxFamily() checkboxFamily {
	var family checkboxFamily
	for i := range family.Forms {
		family.Forms[i].Values[0] = true
		family.Forms[i].Values[3] = true
		if i == 2 {
			family.Forms[i].Values = [5]bool{true, true, true, true, true}
		}
		family.Previews[i] = family.Forms[i]
	}
	return family
}

var checkboxIDs = []string{"checkbox", "checkbox-description", "checkbox-color", "checkbox-icon", "checkbox-all", "checkbox-nested"}

func checkboxIndex(id string) int { return slices.Index(checkboxIDs, id) }

func checkboxOptions(d *checkboxDemo, language string) checkbox.CheckboxOptions {
	return checkbox.CheckboxOptions{Label: galleryText(language, "checkLabel"), Disabled: d.Disabled}
}
func checkboxGroupOptions(d *checkboxDemo, language string, nested bool) checkbox.CheckboxGroupOptions {
	items := []checkbox.CheckboxItem{
		{ID: "mail", Label: galleryText(language, "checkMail"), Checked: &d.Values[0]},
		{ID: "desktop", Label: galleryText(language, "checkDesktop"), Checked: &d.Values[1]},
		{ID: "locked", Label: galleryText(language, "checkLocked"), Checked: &d.Values[3], Disabled: true},
	}
	label := galleryText(language, "checkAllLabel")
	if nested {
		label = galleryText(language, "checkParentLabel")
		items = []checkbox.CheckboxItem{
			{ID: "delivery", Label: galleryText(language, "checkDelivery"), Children: items[:2]},
			{ID: "system", Label: galleryText(language, "checkSystem"), Children: []checkbox.CheckboxItem{
				{ID: "mention", Label: galleryText(language, "checkMention"), Checked: &d.Values[2]},
				items[2],
			}},
		}
	}
	if d.Reversed {
		slices.Reverse(items)
	}
	return checkbox.CheckboxGroupOptions{Label: label, Items: items, Disabled: d.Disabled, Inline: !nested}
}

func renderCheckbox(c *ui.Context, index int, d *checkboxDemo) {
	o := checkboxOptions(d, c.Locale())
	switch index {
	case 0:
		checkbox.Checkbox(c, &d.Values[0], o)
	case 1:
		o.Label = galleryText(c.Locale(), "checkDescriptionLabel")
		o.Description = galleryText(c.Locale(), "checkDescriptionText")
		checkbox.Checkbox(c, &d.Values[0], o)
	case 2:
		ui.Row(c).Wrap().Gap(theme.SpaceControl).Children(func() {
			for i, color := range checkboxDemoColors {
				c.Key(i)
				checkbox.Checkbox(c, &d.Values[i], checkbox.CheckboxOptions{Label: galleryText(c.Locale(), fmt.Sprint("checkColor", i)), Color: ui.Hex(color), Disabled: d.Disabled})
			}
		})
	case 3:
		ui.Row(c).Gap(theme.SpaceControl).Children(func() {
			c.Key("favorite")
			checkbox.IconCheckbox(c, &d.Values[0], checkbox.IconCheckboxOptions{Label: galleryText(c.Locale(), "checkFavorite"), Icon: icons.Heart(), CheckedIcon: icons.HeartFilled(), Disabled: d.Disabled})
			c.Key("bookmark")
			checkbox.IconCheckbox(c, &d.Values[1], checkbox.IconCheckboxOptions{Label: galleryText(c.Locale(), "checkBookmark"), Icon: icons.Bookmark(), CheckedIcon: icons.BookmarkFilled(), Disabled: d.Disabled})
		})
	case 4, 5:
		checkbox.CheckboxGroup(c, checkboxGroupOptions(d, c.Locale(), index == 5))
	}
}

var checkboxDemoColors = []string{"#3987be", "#9562b9", "#3e9266", "#c58021", "#be4774"}

func checkboxCode(index int, d *checkboxDemo, language string) string {
	key := checkboxCodeKey{index: index, language: language, disabled: d.Disabled, reversed: d.Reversed}
	return d.code.get(key, func() string { return buildCheckboxCode(index, d, language) })
}

func buildCheckboxCode(index int, d *checkboxDemo, language string) string {
	var b strings.Builder
	fmt.Fprint(&b, "// Keep selection.Values [5]bool in the caller model, outside the view.\nc.Key(\"choices\") // stable per instance and window\n")
	if index >= 4 {
		o := checkboxGroupOptions(d, language, index == 5)
		fmt.Fprintf(&b, "checkbox.CheckboxGroup(c, checkbox.CheckboxGroupOptions{\n    Label: %q, Disabled: %t, Inline: %t,\n    Items: []checkbox.CheckboxItem{\n", o.Label, o.Disabled, o.Inline)
		var writeItems func([]checkbox.CheckboxItem, string)
		writeItems = func(items []checkbox.CheckboxItem, indent string) {
			for _, item := range items {
				fmt.Fprintf(&b, "%s{ID: %q, Label: %q,", indent, item.ID, item.Label)
				if len(item.Children) > 0 {
					b.WriteString(" Children: []checkbox.CheckboxItem{\n")
					writeItems(item.Children, indent+"    ")
					fmt.Fprintf(&b, "%s}},\n", indent)
				} else {
					valueIndex := 0
					for i := range d.Values {
						if item.Checked == &d.Values[i] {
							valueIndex = i
						}
					}
					fmt.Fprintf(&b, " Checked: &selection.Values[%d], Disabled: %t},\n", valueIndex, item.Disabled)
				}
			}
		}
		writeItems(o.Items, "        ")
		b.WriteString("    },\n})")
		return b.String()
	}
	if index == 3 {
		b.WriteString("ui.Row(c).Gap(theme.SpaceControl).Children(func() {\n")
		for i, item := range []struct{ key, icon string }{{"checkFavorite", "Heart"}, {"checkBookmark", "Bookmark"}} {
			fmt.Fprintf(&b, "c.Key(%q)\ncheckbox.IconCheckbox(c, &selection.Values[%d], checkbox.IconCheckboxOptions{\n    Label: %q, Icon: icons.%s(), CheckedIcon: icons.%sFilled(), Disabled: %t,\n})\n", item.icon, i, galleryText(language, item.key), item.icon, item.icon, d.Disabled)
		}
		b.WriteString("})")
		return b.String()
	}
	if index == 2 {
		b.WriteString("ui.Row(c).Wrap().Gap(theme.SpaceControl).Children(func() {\n")
		for i, color := range checkboxDemoColors {
			fmt.Fprintf(&b, "c.Key(%d)\ncheckbox.Checkbox(c, &selection.Values[%d], checkbox.CheckboxOptions{\n    Label: %q, Color: ui.Hex(%q), Disabled: %t,\n})\n", i, i, galleryText(language, fmt.Sprint("checkColor", i)), color, d.Disabled)
		}
		b.WriteString("})")
		return b.String()
	}
	o := checkboxOptions(d, language)
	if index == 1 {
		o.Label = galleryText(language, "checkDescriptionLabel")
		o.Description = galleryText(language, "checkDescriptionText")
	}
	fmt.Fprintf(&b, "checkbox.Checkbox(c, &selection.Values[0], checkbox.CheckboxOptions{\n    Label: %q, Description: %q, Disabled: %t,\n})", o.Label, o.Description, o.Disabled)
	return b.String()
}

func (s *State) checkboxSections(index int) []documentSection {
	d := &s.Checkboxes.Forms[index]
	sections := []documentSection{{ID: "usage", Title: galleryText(s.locale, "checkUsage"), Body: func(c *ui.Context, width float32) {
		s.documentExample(c, documentExampleOptions{ID: "usage", Label: galleryText(c.Locale(), "checkUsage"), Code: checkboxCode(index, d, c.Locale()), Preview: func() {
			ui.Column(c).FillWidth().MaxWidth(480).MinWidth(0).Children(func() { renderCheckbox(c, index, d) })
		}, Settings: func() {
			ui.Column(c).Gap(theme.SpaceControl).Children(func() {
				ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
					checkbox.Checkbox(c, &d.Disabled, checkbox.CheckboxOptions{Label: galleryText(c.Locale(), "checkDisable")})
					if index >= 4 {
						checkbox.Checkbox(c, &d.Reversed, checkbox.CheckboxOptions{Label: galleryText(c.Locale(), "checkReverse")})
					}
				})
				documentTextButton(c, galleryText(c.Locale(), "checkReset"), ui.Start).OnClick(func() {
					disabled, reversed := d.Disabled, d.Reversed
					*d = newCheckboxFamily().Forms[index]
					d.Disabled, d.Reversed = disabled, reversed
				})
			})
		}})
	}}}
	if index == 0 {
		sections = append(sections, documentSection{ID: "states", Title: galleryText(s.locale, "checkStates"), Body: func(c *ui.Context, width float32) {
			statesSnippet := d.statesCode.get(c.Locale(), func() string {
				return fmt.Sprintf("on, off := true, false\ncheckbox.Checkbox(c, &on, checkbox.CheckboxOptions{Label: %q, Disabled: true})\ncheckbox.Checkbox(c, &off, checkbox.CheckboxOptions{Label: %q, Disabled: true})", galleryText(c.Locale(), "checkDisabledOn"), galleryText(c.Locale(), "checkDisabledOff"))
			})
			s.documentExample(c, documentExampleOptions{ID: "states", Label: galleryText(c.Locale(), "checkStates"), Code: statesSnippet, Preview: func() {
				on, off := true, false
				ui.Column(c).Gap(theme.SpaceControl).Children(func() {
					checkbox.Checkbox(c, &on, checkbox.CheckboxOptions{Label: galleryText(c.Locale(), "checkDisabledOn"), Disabled: true})
					checkbox.Checkbox(c, &off, checkbox.CheckboxOptions{Label: galleryText(c.Locale(), "checkDisabledOff"), Disabled: true})
				})
			}})
		}})
	}
	return append(sections, documentSection{ID: "contract", Title: galleryText(s.locale, "checkContractTitle"), Body: func(c *ui.Context, width float32) {
		key := "checkContract"
		if index >= 4 {
			key = "checkGroupContract"
		}
		ui.Text(c, galleryText(c.Locale(), key)).FontSize(theme.FontBody).LineHeight(1.7)
	}})
}
func checkboxCatalogEntry(index int, id string) CatalogEntry {
	group, module := "基础控件", "复选框"
	if index >= 4 {
		group, module = "场景组合", "复选组合"
	}
	return CatalogEntry{Index: 115 + index, ID: id, Name: galleryText("zh-Hans", "catalog_"+strings.ReplaceAll(id, "-", "_")+"_name"), ShortName: galleryText("zh-Hans", "catalog_"+strings.ReplaceAll(id, "-", "_")+"_name"), Purpose: galleryText("zh-Hans", "catalog_"+strings.ReplaceAll(id, "-", "_")+"_purpose"), NavigationGroup: group, NavigationModule: module, Category: "输入与选择", Doc: "docs/components/checkbox.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) {
		for _, section := range s.checkboxSections(index) {
			c.Key(section.ID)
			ui.Column(c).FillWidth().Gap(14).Children(func() {
				ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
				section.Body(c, d.ContentWidth)
			})
		}
	}, sections: func(s *State) []documentSection { return s.checkboxSections(index) }}
}

func (s *State) checkboxPreview(c *ui.Context, index int) {
	d := &s.Checkboxes.Previews[index]
	if index < 4 {
		renderCheckbox(c, index, d)
		return
	}
	o := checkboxGroupOptions(d, c.Locale(), index == 5)
	if index == 5 {
		o.Items = o.Items[:1]
		o.Items[0].Children = o.Items[0].Children[:1]
	} else {
		o.Items = o.Items[:2]
	}
	checkbox.CheckboxGroup(c, o)
}
