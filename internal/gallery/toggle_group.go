package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var toggleGroupIDs = []string{"toggle-group-formatting", "toggle-group-labels", "toggle-group-sizes"}

func toggleGroupIndex(id string) int            { return slices.Index(toggleGroupIDs, id) }
func toggleGroupCopy(locale, key string) string { return galleryText(locale, "toggleGroup"+key) }

type toggleGroupCodeKey struct {
	Index                                  int
	Locale                                 string
	Disabled, BlockLast, Reversed, Reduced bool
}

type toggleGroupDemo struct {
	Bold, Italic, Underline, Strikethrough bool
	MatchCase, WholeWord, Regex            bool
	Disabled, BlockLast, Reversed, Reduced bool
	code                                   exampleCodeCache[toggleGroupCodeKey]
}

type toggleGroupFamily struct {
	Forms, Previews [3]toggleGroupDemo
}

func newToggleGroupFamily() toggleGroupFamily {
	var f toggleGroupFamily
	for i := range f.Forms {
		initToggleGroupDemo(&f.Forms[i])
		initToggleGroupDemo(&f.Previews[i])
	}
	return f
}

func initToggleGroupDemo(d *toggleGroupDemo) {
	d.Bold = true
	d.Italic = true
	d.MatchCase = true
	d.WholeWord = true
}

func toggleGroupFormatItems(d *toggleGroupDemo, locale string) []button.ToggleItem {
	items := []button.ToggleItem{
		{ID: "bold", Label: toggleGroupCopy(locale, "Bold"), Icon: icons.Bold(), On: &d.Bold},
		{ID: "italic", Label: toggleGroupCopy(locale, "Italic"), Icon: icons.Italic(), On: &d.Italic},
		{ID: "underline", Label: toggleGroupCopy(locale, "Underline"), Icon: icons.Underline(), On: &d.Underline},
		{ID: "strike", Label: toggleGroupCopy(locale, "Strike"), Icon: icons.Strikethrough(), On: &d.Strikethrough, Disabled: d.BlockLast},
	}
	if d.Reversed {
		slices.Reverse(items)
	}
	return items
}

func toggleGroupSearchItems(d *toggleGroupDemo, locale string) []button.ToggleItem {
	items := []button.ToggleItem{
		{ID: "case", Label: toggleGroupCopy(locale, "MatchCase"), Icon: icons.CaseSensitive(), On: &d.MatchCase},
		{ID: "word", Label: toggleGroupCopy(locale, "WholeWord"), Icon: icons.WholeWord(), On: &d.WholeWord},
		{ID: "regex", Label: toggleGroupCopy(locale, "Regex"), Icon: icons.Regex(), On: &d.Regex, Disabled: d.BlockLast},
	}
	if d.Reversed {
		slices.Reverse(items)
	}
	return items
}

func toggleGroupFormatSummary(d *toggleGroupDemo, locale string) string {
	var active []string
	if d.Bold {
		active = append(active, toggleGroupCopy(locale, "Bold"))
	}
	if d.Italic {
		active = append(active, toggleGroupCopy(locale, "Italic"))
	}
	if d.Underline {
		active = append(active, toggleGroupCopy(locale, "Underline"))
	}
	if d.Strikethrough {
		active = append(active, toggleGroupCopy(locale, "Strike"))
	}
	if len(active) == 0 {
		return toggleGroupCopy(locale, "NoneActive")
	}
	return strings.Join(active, " · ")
}

func toggleGroupSearchSummary(d *toggleGroupDemo, locale string) string {
	var active []string
	if d.MatchCase {
		active = append(active, toggleGroupCopy(locale, "MatchCase"))
	}
	if d.WholeWord {
		active = append(active, toggleGroupCopy(locale, "WholeWord"))
	}
	if d.Regex {
		active = append(active, toggleGroupCopy(locale, "Regex"))
	}
	if len(active) == 0 {
		return toggleGroupCopy(locale, "DefaultSearch")
	}
	return strings.Join(active, " · ")
}

func renderToggleGroup(c *ui.Context, index int, d *toggleGroupDemo) {
	locale := c.Locale()
	t := c.Theme()
	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(560).Gap(theme.SpaceControl).AlignItems(ui.Start).Children(func() {
		switch index {
		case 0:
			c.Key("formatting")
			button.ToggleGroup(c, toggleGroupFormatItems(d, locale), button.ToggleGroupOptions{
				Label:        toggleGroupCopy(locale, "FormatGroup"),
				IconOnly:     true,
				Disabled:     d.Disabled,
				ReduceMotion: d.Reduced,
			})
			c.Key("specimen")
			ui.Column(c).FillWidth().MinWidth(0).Gap(6).Padding(12, 14).
				Radius(t.Radius).
				Background(t.Surface.Alpha(.55)).
				Border(1, t.Border.Alpha(.65)).
				Children(func() {
					sample := ui.Text(c, toggleGroupCopy(locale, "Specimen")).
						FontSize(theme.FontReading).
						LineHeight(theme.LineHeightBody).
						TextColor(t.Text)
					if d.Bold {
						sample.FontWeight(700)
					}
					if d.Italic {
						sample.Italic()
					}
					if d.Underline {
						sample.Underline()
					}
					if d.Strikethrough {
						sample.Strikethrough()
					}
					ui.Text(c, toggleGroupFormatSummary(d, locale)).
						FontSize(theme.FontCaption).
						TextColor(t.TextMuted)
				})
		case 1:
			c.Key("search-flags")
			button.ToggleGroup(c, toggleGroupSearchItems(d, locale), button.ToggleGroupOptions{
				Label:        toggleGroupCopy(locale, "SearchGroup"),
				Disabled:     d.Disabled,
				ReduceMotion: d.Reduced,
			})
			ui.Text(c, toggleGroupSearchSummary(d, locale)).
				FontSize(theme.FontCaption).
				TextColor(t.TextMuted)
		default:
			for _, size := range []button.Size{button.Small, button.Medium, button.Large} {
				c.Key(size)
				button.ToggleGroup(c, toggleGroupFormatItems(d, locale), button.ToggleGroupOptions{
					Label:        toggleGroupCopy(locale, "FormatGroup"),
					Size:         size,
					IconOnly:     true,
					Disabled:     d.Disabled,
					ReduceMotion: d.Reduced,
				})
			}
			c.Key("toolbar-row")
			ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
				c.Key("style")
				button.ToggleGroup(c, toggleGroupFormatItems(d, locale)[:3], button.ToggleGroupOptions{
					Label:        toggleGroupCopy(locale, "FormatGroup"),
					Size:         button.Small,
					IconOnly:     true,
					Disabled:     d.Disabled,
					ReduceMotion: d.Reduced,
				})
				c.Key("flags")
				button.ToggleGroup(c, toggleGroupSearchItems(d, locale), button.ToggleGroupOptions{
					Label:        toggleGroupCopy(locale, "SearchGroup"),
					Size:         button.Small,
					Disabled:     d.Disabled,
					ReduceMotion: d.Reduced,
				})
			})
		}
	})
}

func toggleGroupCode(index int, d *toggleGroupDemo, locale string) string {
	key := toggleGroupCodeKey{index, locale, d.Disabled, d.BlockLast, d.Reversed, d.Reduced}
	return d.code.get(key, func() string {
		var b strings.Builder
		b.WriteString("// Retain caller-owned *bool fields on the window model outside View.\n")
		if index == 1 {
			b.WriteString("items := []button.ToggleItem{\n")
			iconNames := map[string]string{"case": "CaseSensitive", "word": "WholeWord", "regex": "Regex"}
			fieldNames := map[string]string{"case": "MatchCase", "word": "WholeWord", "regex": "Regex"}
			for _, item := range toggleGroupSearchItems(d, locale) {
				fmt.Fprintf(&b, "    {ID: %q, Label: %q, Icon: icons.%s(), On: &model.%s, Disabled: %t},\n",
					item.ID, item.Label, iconNames[item.ID], fieldNames[item.ID], item.Disabled)
			}
			b.WriteString("}\nc.Key(\"search-flags\")\n")
			fmt.Fprintf(&b, "button.ToggleGroup(c, items, button.ToggleGroupOptions{\n    Label: %q,\n    Disabled: %t, ReduceMotion: %t,\n})",
				toggleGroupCopy(locale, "SearchGroup"), d.Disabled, d.Reduced)
			return b.String()
		}

		b.WriteString("items := []button.ToggleItem{\n")
		iconNames := map[string]string{"bold": "Bold", "italic": "Italic", "underline": "Underline", "strike": "Strikethrough"}
		fieldNames := map[string]string{"bold": "Bold", "italic": "Italic", "underline": "Underline", "strike": "Strikethrough"}
		for _, item := range toggleGroupFormatItems(d, locale) {
			fmt.Fprintf(&b, "    {ID: %q, Label: %q, Icon: icons.%s(), On: &model.%s, Disabled: %t},\n",
				item.ID, item.Label, iconNames[item.ID], fieldNames[item.ID], item.Disabled)
		}
		b.WriteString("}\n")
		if index == 2 {
			b.WriteString("for _, size := range []button.Size{button.Small, button.Medium, button.Large} {\n    c.Key(size)\n")
			fmt.Fprintf(&b, "    button.ToggleGroup(c, items, button.ToggleGroupOptions{\n        Label: %q,\n        Size: size,\n        IconOnly: true,\n        Disabled: %t, ReduceMotion: %t,\n    })\n}",
				toggleGroupCopy(locale, "FormatGroup"), d.Disabled, d.Reduced)
			return b.String()
		}
		b.WriteString("c.Key(\"formatting\")\n")
		fmt.Fprintf(&b, "button.ToggleGroup(c, items, button.ToggleGroupOptions{\n    Label: %q,\n    IconOnly: true,\n    Disabled: %t, ReduceMotion: %t,\n})",
			toggleGroupCopy(locale, "FormatGroup"), d.Disabled, d.Reduced)
		return b.String()
	})
}

func (s *State) toggleGroupSections(index int) []documentSection {
	d := &s.ToggleGroup.Forms[index]
	return []documentSection{
		{ID: "usage", Title: toggleGroupCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
			s.documentExample(c, documentExampleOptions{
				ID:      "usage",
				Label:   toggleGroupCopy(c.Locale(), "Usage"),
				Code:    toggleGroupCode(index, d, c.Locale()),
				Preview: func() { renderToggleGroup(c, index, d) },
				Settings: func() {
					ui.Row(c).Wrap().Gap(16).Children(func() {
						checkbox.Checkbox(c, &d.Disabled, checkbox.CheckboxOptions{Label: toggleGroupCopy(c.Locale(), "Disable")})
						checkbox.Checkbox(c, &d.BlockLast, checkbox.CheckboxOptions{Label: toggleGroupCopy(c.Locale(), "BlockLast")})
						checkbox.Checkbox(c, &d.Reduced, checkbox.CheckboxOptions{Label: toggleGroupCopy(c.Locale(), "Reduced")})
						checkbox.Checkbox(c, &d.Reversed, checkbox.CheckboxOptions{Label: toggleGroupCopy(c.Locale(), "Reverse")})
					})
				},
			})
		}},
		{ID: "contract", Title: toggleGroupCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, toggleGroupCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
		}},
	}
}

func toggleGroupCatalogEntry(index int) CatalogEntry {
	name := toggleGroupCopy("zh-Hans", fmt.Sprintf("Title%d", index))
	return CatalogEntry{
		Index:            615 + index,
		ID:               toggleGroupIDs[index],
		Name:             name,
		ShortName:        name,
		Purpose:          toggleGroupCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)),
		NavigationGroup:  "基础控件",
		NavigationModule: "切换按钮组",
		Category:         "输入与选择",
		Doc:              "docs/components/toggle-group.md",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.toggleGroupSections(index) },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.toggleGroupSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
