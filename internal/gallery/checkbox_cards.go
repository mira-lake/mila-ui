package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/checkboxcard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var checkboxCardIDs = []string{"checkbox-cards-icons", "checkbox-cards-meta", "checkbox-cards-list"}

func checkboxCardIndex(id string) int { return slices.Index(checkboxCardIDs, id) }

type checkboxCardCodeKey struct {
	Index                       int
	Locale                      string
	Disabled, Reversed, Reduced bool
}

type checkboxCardForm struct {
	code                        exampleCodeCache[checkboxCardCodeKey]
	Desktop, Email, Mobile      bool
	Disabled, Reversed, Reduced bool
}
type checkboxCardFamily struct{ Forms, Previews [3]checkboxCardForm }

func newCheckboxCardFamily() checkboxCardFamily {
	var family checkboxCardFamily
	for i := range family.Forms {
		family.Forms[i] = checkboxCardForm{Desktop: true, Email: true}
		family.Previews[i] = family.Forms[i]
	}
	return family
}
func checkboxCardCopy(locale, key string) string { return galleryText(locale, "checkboxCard"+key) }
func checkboxCardOptions(index int, d *checkboxCardForm, locale string) []checkboxcard.Option {
	items := []checkboxcard.Option{
		{ID: "desktop", Label: checkboxCardCopy(locale, "Desktop"), Description: checkboxCardCopy(locale, "DesktopDescription"), Checked: &d.Desktop},
		{ID: "email", Label: checkboxCardCopy(locale, "Email"), Description: checkboxCardCopy(locale, "EmailDescription"), Checked: &d.Email},
		{ID: "mobile", Label: checkboxCardCopy(locale, "Mobile"), Description: checkboxCardCopy(locale, "MobileDescription"), Checked: &d.Mobile},
	}
	if index == 0 {
		items[0].Icon, items[1].Icon, items[2].Icon = icons.Monitor(), icons.Mail(), icons.Smartphone()
	}
	if index > 0 {
		items[0].Meta, items[1].Meta, items[2].Meta = checkboxCardCopy(locale, "Instant"), checkboxCardCopy(locale, "Daily"), checkboxCardCopy(locale, "Away")
	}
	if index == 2 {
		items[2].DisabledReason = checkboxCardCopy(locale, "Unavailable")
	}
	if d.Reversed {
		slices.Reverse(items)
	}
	return items
}
func renderCheckboxCards(c *ui.Context, index int, d *checkboxCardForm) {
	options := checkboxCardOptions(index, d, c.Locale())
	o := checkboxcard.Options{Label: checkboxCardCopy(c.Locale(), "Group"), Disabled: d.Disabled, ReduceMotion: d.Reduced}
	if index == 2 {
		o.Layout = checkboxcard.List
	}
	c.Key("channels")
	checkboxcard.CheckboxCards(c, options, o)
	var selected []string
	for _, item := range options {
		if *item.Checked {
			selected = append(selected, item.Label)
		}
	}
	result := checkboxCardCopy(c.Locale(), "None")
	if len(selected) > 0 {
		result = checkboxCardCopy(c.Locale(), "Selected") + strings.Join(selected, ", ")
	}
	ui.Text(c, result).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).Margin(12, 0, 0, 0)
}
func checkboxCardCode(index int, d *checkboxCardForm, locale string) string {
	return d.code.get(checkboxCardCodeKey{index, locale, d.Disabled, d.Reversed, d.Reduced}, func() string {
		var b strings.Builder
		b.WriteString("// Keep bool values on the window model, outside View.\noptions := []checkboxcard.Option{\n")
		fields := map[string]string{"desktop": "Desktop", "email": "Email", "mobile": "Mobile"}
		icons := map[string]string{"desktop": "Monitor", "email": "Mail", "mobile": "Smartphone"}
		for _, item := range checkboxCardOptions(index, d, locale) {
			fmt.Fprintf(&b, "    {ID: %q, Label: %q, Description: %q, Meta: %q, Checked: &model.%s, DisabledReason: %q", item.ID, item.Label, item.Description, item.Meta, fields[item.ID], item.DisabledReason)
			if index == 0 {
				fmt.Fprintf(&b, ", Icon: icons.%s()", icons[item.ID])
			}
			b.WriteString("},\n")
		}
		b.WriteString("}\nc.Key(\"channels\")\ncheckboxcard.CheckboxCards(c, options, checkboxcard.Options{\n")
		fmt.Fprintf(&b, "    Label: %q, Disabled: %t, ReduceMotion: %t,\n", checkboxCardCopy(locale, "Group"), d.Disabled, d.Reduced)
		if index == 2 {
			b.WriteString("    Layout: checkboxcard.List,\n")
		}
		b.WriteString("})")
		return b.String()
	})
}
func (s *State) checkboxCardSections(index int) []documentSection {
	d := &s.CheckboxCards.Forms[index]
	return []documentSection{
		{ID: "usage", Title: checkboxCardCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
			s.documentExample(c, documentExampleOptions{ID: "usage", Label: checkboxCardCopy(c.Locale(), "Usage"), Code: checkboxCardCode(index, d, c.Locale()), Preview: func() {
				ui.Column(c).FillWidth().MaxWidth(720).MinWidth(0).Children(func() { renderCheckboxCards(c, index, d) })
			}, Settings: func() {
				ui.Row(c).Wrap().Gap(16).Children(func() {
					checkbox.Checkbox(c, &d.Disabled, checkbox.CheckboxOptions{Label: checkboxCardCopy(c.Locale(), "Disable")})
					checkbox.Checkbox(c, &d.Reduced, checkbox.CheckboxOptions{Label: checkboxCardCopy(c.Locale(), "Reduced")})
					checkbox.Checkbox(c, &d.Reversed, checkbox.CheckboxOptions{Label: checkboxCardCopy(c.Locale(), "Reverse")})
				})
			}})
		}},
		{ID: "contract", Title: checkboxCardCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, checkboxCardCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
		}},
	}
}
func checkboxCardCatalogEntry(index int) CatalogEntry {
	title := checkboxCardCopy("zh-Hans", fmt.Sprintf("Title%d", index))
	return CatalogEntry{Index: 704 + index, ID: checkboxCardIDs[index], Name: title, ShortName: title,
		Purpose: checkboxCardCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: "基础控件", NavigationModule: "多选卡片", Category: "输入与选择", Doc: "docs/components/checkbox-cards.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.checkboxCardSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		}, sections: func(s *State) []documentSection { return s.checkboxCardSections(index) }}
}
