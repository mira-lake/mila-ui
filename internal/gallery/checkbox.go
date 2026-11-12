package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"github.com/mira-lake/mila-ui/icons"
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

func checkboxOptions(d *checkboxDemo, language string) mila.CheckboxOptions {
	return mila.CheckboxOptions{Label: galleryText(language, "checkLabel"), Disabled: d.Disabled}
}
func checkboxGroupOptions(d *checkboxDemo, language string, nested bool) mila.CheckboxGroupOptions {
	items := []mila.CheckboxItem{
		{ID: "mail", Label: galleryText(language, "checkMail"), Checked: &d.Values[0]},
		{ID: "desktop", Label: galleryText(language, "checkDesktop"), Checked: &d.Values[1]},
		{ID: "locked", Label: galleryText(language, "checkLocked"), Checked: &d.Values[3], Disabled: true},
	}
	label := galleryText(language, "checkAllLabel")
	if nested {
		label = galleryText(language, "checkParentLabel")
		items = []mila.CheckboxItem{
			{ID: "delivery", Label: galleryText(language, "checkDelivery"), Children: items[:2]},
			{ID: "system", Label: galleryText(language, "checkSystem"), Children: []mila.CheckboxItem{
				{ID: "mention", Label: galleryText(language, "checkMention"), Checked: &d.Values[2]},
				items[2],
			}},
		}
	}
	if d.Reversed {
		slices.Reverse(items)
	}
	return mila.CheckboxGroupOptions{Label: label, Items: items, Disabled: d.Disabled, Inline: !nested}
}

func renderCheckbox(c *ui.Context, index int, d *checkboxDemo) {
	o := checkboxOptions(d, c.Locale())
	switch index {
	case 0:
		mila.Checkbox(c, &d.Values[0], o)
	case 1:
		o.Label = galleryText(c.Locale(), "checkDescriptionLabel")
		o.Description = galleryText(c.Locale(), "checkDescriptionText")
		mila.Checkbox(c, &d.Values[0], o)
	case 2:
		ui.Row(c).Wrap().Gap(mila.SpaceControl).Children(func() {
			for i, color := range checkboxDemoColors {
				c.Key(i)
				mila.Checkbox(c, &d.Values[i], mila.CheckboxOptions{Label: galleryText(c.Locale(), fmt.Sprint("checkColor", i)), Color: ui.Hex(color), Disabled: d.Disabled})
			}
		})
	case 3:
		ui.Row(c).Gap(mila.SpaceControl).Children(func() {
			c.Key("favorite")
			mila.IconCheckbox(c, &d.Values[0], mila.IconCheckboxOptions{Label: galleryText(c.Locale(), "checkFavorite"), Icon: icons.Heart(), CheckedIcon: icons.HeartFilled(), Disabled: d.Disabled})
			c.Key("bookmark")
			mila.IconCheckbox(c, &d.Values[1], mila.IconCheckboxOptions{Label: galleryText(c.Locale(), "checkBookmark"), Icon: icons.Bookmark(), CheckedIcon: icons.BookmarkFilled(), Disabled: d.Disabled})
		})
	case 4, 5:
		mila.CheckboxGroup(c, checkboxGroupOptions(d, c.Locale(), index == 5))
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
		fmt.Fprintf(&b, "mila.CheckboxGroup(c, mila.CheckboxGroupOptions{\n    Label: %q, Disabled: %t, Inline: %t,\n    Items: []mila.CheckboxItem{\n", o.Label, o.Disabled, o.Inline)
		var writeItems func([]mila.CheckboxItem, string)
		writeItems = func(items []mila.CheckboxItem, indent string) {
			for _, item := range items {
				fmt.Fprintf(&b, "%s{ID: %q, Label: %q,", indent, item.ID, item.Label)
				if len(item.Children) > 0 {
					b.WriteString(" Children: []mila.CheckboxItem{\n")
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
		b.WriteString("ui.Row(c).Gap(mila.SpaceControl).Children(func() {\n")
		for i, item := range []struct{ key, icon string }{{"checkFavorite", "Heart"}, {"checkBookmark", "Bookmark"}} {
			fmt.Fprintf(&b, "c.Key(%q)\nmila.IconCheckbox(c, &selection.Values[%d], mila.IconCheckboxOptions{\n    Label: %q, Icon: icons.%s(), CheckedIcon: icons.%sFilled(), Disabled: %t,\n})\n", item.icon, i, galleryText(language, item.key), item.icon, item.icon, d.Disabled)
		}
		b.WriteString("})")
		return b.String()
	}
	if index == 2 {
		b.WriteString("ui.Row(c).Wrap().Gap(mila.SpaceControl).Children(func() {\n")
		for i, color := range checkboxDemoColors {
			fmt.Fprintf(&b, "c.Key(%d)\nmila.Checkbox(c, &selection.Values[%d], mila.CheckboxOptions{\n    Label: %q, Color: ui.Hex(%q), Disabled: %t,\n})\n", i, i, galleryText(language, fmt.Sprint("checkColor", i)), color, d.Disabled)
		}
		b.WriteString("})")
		return b.String()
	}
	o := checkboxOptions(d, language)
	if index == 1 {
		o.Label = galleryText(language, "checkDescriptionLabel")
		o.Description = galleryText(language, "checkDescriptionText")
	}
	fmt.Fprintf(&b, "mila.Checkbox(c, &selection.Values[0], mila.CheckboxOptions{\n    Label: %q, Description: %q, Disabled: %t,\n})", o.Label, o.Description, o.Disabled)
	return b.String()
}

func (s *State) checkboxSections(index int) []documentSection {
	d := &s.Checkboxes.Forms[index]
	sections := []documentSection{{ID: "usage", Title: galleryText(s.locale, "checkUsage"), Body: func(c *ui.Context, width float32) {
		s.documentExample(c, documentExampleOptions{ID: "usage", Label: galleryText(c.Locale(), "checkUsage"), Code: checkboxCode(index, d, c.Locale()), Preview: func() {
			ui.Column(c).FillWidth().MaxWidth(480).MinWidth(0).Children(func() { renderCheckbox(c, index, d) })
		}, Settings: func() {
			ui.Column(c).Gap(mila.SpaceControl).Children(func() {
				ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
					mila.Checkbox(c, &d.Disabled, mila.CheckboxOptions{Label: galleryText(c.Locale(), "checkDisable")})
					if index >= 4 {
						mila.Checkbox(c, &d.Reversed, mila.CheckboxOptions{Label: galleryText(c.Locale(), "checkReverse")})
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
				return fmt.Sprintf("on, off := true, false\nmila.Checkbox(c, &on, mila.CheckboxOptions{Label: %q, Disabled: true})\nmila.Checkbox(c, &off, mila.CheckboxOptions{Label: %q, Disabled: true})", galleryText(c.Locale(), "checkDisabledOn"), galleryText(c.Locale(), "checkDisabledOff"))
			})
			s.documentExample(c, documentExampleOptions{ID: "states", Label: galleryText(c.Locale(), "checkStates"), Code: statesSnippet, Preview: func() {
				on, off := true, false
				ui.Column(c).Gap(mila.SpaceControl).Children(func() {
					mila.Checkbox(c, &on, mila.CheckboxOptions{Label: galleryText(c.Locale(), "checkDisabledOn"), Disabled: true})
					mila.Checkbox(c, &off, mila.CheckboxOptions{Label: galleryText(c.Locale(), "checkDisabledOff"), Disabled: true})
				})
			}})
		}})
	}
	return append(sections, documentSection{ID: "contract", Title: galleryText(s.locale, "checkContractTitle"), Body: func(c *ui.Context, width float32) {
		key := "checkContract"
		if index >= 4 {
			key = "checkGroupContract"
		}
		ui.Text(c, galleryText(c.Locale(), key)).FontSize(mila.FontBody).LineHeight(1.7)
	}})
}
func checkboxCatalogEntry(index int, id string) CatalogEntry {
	group, module := "基础控件", "复选框"
	if index >= 4 {
		group, module = "场景组合", "复选组合"
	}
	return CatalogEntry{Index: 115 + index, ID: id, Name: galleryText("zh-Hans", "catalog_"+strings.ReplaceAll(id, "-", "_")+"_name"), ShortName: galleryText("zh-Hans", "catalog_"+strings.ReplaceAll(id, "-", "_")+"_name"), Purpose: galleryText("zh-Hans", "catalog_"+strings.ReplaceAll(id, "-", "_")+"_purpose"), NavigationGroup: group, NavigationModule: module, Category: "输入与选择", Doc: "docs/checkbox.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) {
		for _, section := range s.checkboxSections(index) {
			c.Key(section.ID)
			ui.Column(c).FillWidth().Gap(14).Children(func() {
				ui.Text(c, section.Title).FontSize(mila.FontSection).FontWeight(600)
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
	mila.CheckboxGroup(c, o)
}
