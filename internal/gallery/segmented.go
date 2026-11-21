package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var segmentedIDs = []string{"segmented-basic", "segmented-icons", "segmented-icon-only", "segmented-block", "segmented-sizes", "segmented-round", "segmented-vertical"}

func segmentedIndex(id string) int            { return slices.Index(segmentedIDs, id) }
func segmentedCopy(locale, key string) string { return galleryText(locale, "segmented"+key) }

type segmentedCodeKey struct {
	Index                                        int
	Locale                                       string
	Disabled, BlockLast, Reversed, Reduced, Long bool
}
type segmentedDemo struct {
	Selected                                     string
	Disabled, BlockLast, Reversed, Reduced, Long bool
	code                                         exampleCodeCache[segmentedCodeKey]
}
type segmentedFamily struct{ Forms, Previews [7]segmentedDemo }

func newSegmentedFamily() segmentedFamily {
	var f segmentedFamily
	for i := range f.Forms {
		selected := "week"
		if i == 1 || i == 2 || i == 6 {
			selected = "list"
		}
		f.Forms[i].Selected = selected
		f.Previews[i].Selected = selected
	}
	return f
}
func segmentedOptions(index int, d *segmentedDemo, locale string) []segmented.SegmentOption {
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
func segmentedSettings(index int, d *segmentedDemo, locale string) segmented.SegmentedOptions {
	label := segmentedCopy(locale, "Range")
	if index == 1 || index == 2 || index == 6 {
		label = segmentedCopy(locale, "Group")
	}
	return segmented.SegmentedOptions{Label: label, Block: index == 3, IconOnly: index == 2, Round: index == 5, Vertical: index == 6, Disabled: d.Disabled, ReduceMotion: d.Reduced}
}
func renderSegmented(c *ui.Context, index int, d *segmentedDemo) {
	options := segmentedOptions(index, d, c.Locale())
	o := segmentedSettings(index, d, c.Locale())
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
func segmentedCode(index int, d *segmentedDemo, locale string) string {
	key := segmentedCodeKey{index, locale, d.Disabled, d.BlockLast, d.Reversed, d.Reduced, d.Long}
	return d.code.get(key, func() string {
		var b strings.Builder
		b.WriteString("// Retain model.Selected on the window model; initialize it outside View.\noptions := []segmented.SegmentOption{\n")
		for _, option := range segmentedOptions(index, d, locale) {
			fmt.Fprintf(&b, "    {ID: %q, Label: %q, Disabled: %t", option.ID, option.Label, option.Disabled)
			if option.Icon != nil {
				fmt.Fprintf(&b, ", Icon: icons.%s()", map[string]string{"list": "List", "grid": "LayoutGrid", "columns": "Columns3"}[option.ID])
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
		fmt.Fprintf(&b, "%ssegmented.Segmented(c, &model.Selected, options, segmented.SegmentedOptions{\n%s    Label: %q,\n", indent, indent, o.Label)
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
func (s *State) segmentedSections(index int) []documentSection {
	d := &s.Segmented.Forms[index]
	return []documentSection{
		{ID: "usage", Title: segmentedCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
			s.documentExample(c, documentExampleOptions{ID: "usage", Label: segmentedCopy(c.Locale(), "Usage"), Code: segmentedCode(index, d, c.Locale()), Preview: func() { renderSegmented(c, index, d) }, Settings: func() {
				ui.Row(c).Wrap().Gap(16).Children(func() {
					checkbox.Checkbox(c, &d.Disabled, checkbox.CheckboxOptions{Label: segmentedCopy(c.Locale(), "Disable")})
					checkbox.Checkbox(c, &d.BlockLast, checkbox.CheckboxOptions{Label: segmentedCopy(c.Locale(), "BlockLast")})
					checkbox.Checkbox(c, &d.Reduced, checkbox.CheckboxOptions{Label: segmentedCopy(c.Locale(), "Reduced")})
					checkbox.Checkbox(c, &d.Reversed, checkbox.CheckboxOptions{Label: segmentedCopy(c.Locale(), "Reverse")})
					if index != 2 {
						checkbox.Checkbox(c, &d.Long, checkbox.CheckboxOptions{Label: segmentedCopy(c.Locale(), "LongSetting")})
					}
				})
			}})
		}},
		{ID: "contract", Title: segmentedCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, segmentedCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
		}},
	}
}
func segmentedCatalogEntry(index int) CatalogEntry {
	name := segmentedCopy("zh-Hans", fmt.Sprintf("Title%d", index))
	return CatalogEntry{Index: 257 + index, ID: segmentedIDs[index], Name: name, ShortName: name, Purpose: segmentedCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: "基础控件", NavigationModule: "分段选择器", Category: "输入与选择", Doc: "docs/components/segmented.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.segmentedSections(index) },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.segmentedSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
