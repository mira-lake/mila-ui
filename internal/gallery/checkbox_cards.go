package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
	code                        exampleCodeCache
	Desktop, Email, Mobile      *ui.Signal[bool]
	Disabled, Reversed, Reduced *ui.Signal[bool]
}

type checkboxCardFamily struct{ Forms, Modules, Previews [3]checkboxCardForm }

func newCheckboxCardFamily() checkboxCardFamily {
	var family checkboxCardFamily
	for i := range family.Forms {
		for _, d := range []*checkboxCardForm{&family.Forms[i], &family.Modules[i], &family.Previews[i]} {
			d.Desktop, d.Email, d.Mobile = ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(false)
			d.Disabled, d.Reversed, d.Reduced = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
		}
	}
	return family
}

func checkboxCardCopy(locale, key string) string { return galleryText(locale, "checkboxCard"+key) }
func checkboxCardOptions(index int, d *checkboxCardForm, locale string) []checkboxcard.Option {
	items := []checkboxcard.Option{
		{ID: "desktop", Label: checkboxCardCopy(locale, "Desktop"), Description: checkboxCardCopy(locale, "DesktopDescription"), Checked: d.Desktop},
		{ID: "email", Label: checkboxCardCopy(locale, "Email"), Description: checkboxCardCopy(locale, "EmailDescription"), Checked: d.Email},
		{ID: "mobile", Label: checkboxCardCopy(locale, "Mobile"), Description: checkboxCardCopy(locale, "MobileDescription"), Checked: d.Mobile},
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
	if d.Reversed.Get() {
		slices.Reverse(items)
	}
	return items
}

func renderCheckboxCards(index int, d *checkboxCardForm) {
	c := ui.Current()
	options := readers.MemoFunc(func() []checkboxcard.Option { return checkboxCardOptions(index, d, c.Locale()) }, nil)
	o := checkboxcard.Options{Label: browserLabel("checkboxCardGroup")}
	if index == 2 {
		o.Layout = checkboxcard.List
	}
	galleryWithReduced(d.Reduced, func() {
		checkboxcard.CheckboxCards(options.Get, o).Disabled(d.Disabled)
	}, style.Width(style.Fill))
	ui.Text(func() string {
		locale := c.Locale()
		var selected []string
		for _, item := range options.Get() {
			if item.Checked.Get() {
				selected = append(selected, item.Label)
			}
		}
		if len(selected) == 0 {
			return checkboxCardCopy(locale, "None")
		}
		return checkboxCardCopy(locale, "Selected") + strings.Join(selected, ", ")
	}).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted), style.Margin(12, 0, 0, 0))
}

func checkboxCardCode(index int, d *checkboxCardForm, locale string) string {
	cacheKey := checkboxCardCodeKey{index, locale, d.Disabled.Get(), d.Reversed.Get(), d.Reduced.Get()}
	if d.code.matches(cacheKey) {
		return d.code.text
	}
	return d.code.build(cacheKey, func() string {
		var b strings.Builder
		b.WriteString("// Initialize each window model field with ui.NewSignal(true) or ui.NewSignal(false).\noptions := []checkboxcard.Option{\n")
		fields := map[string]string{"desktop": "Desktop", "email": "Email", "mobile": "Mobile"}
		for _, item := range checkboxCardOptions(index, d, locale) {
			fmt.Fprintf(&b, "    {ID: %q, Label: %q, Description: %q, Meta: %q, Checked: model.%s, DisabledReason: %q", item.ID, item.Label, item.Description, item.Meta, fields[item.ID], item.DisabledReason)
			if item.Icon != nil {
				fmt.Fprintf(&b, ", Icon: %s", iconSource(item.Icon))
			}
			b.WriteString("},\n")
		}
		b.WriteString("}\n")
		indent := ""
		if d.Reduced.Get() {
			b.WriteString("theme.WithReducedMotion(ui.NewSignal(true), func() {\n")
			indent = "    "
		}
		fmt.Fprintf(&b, "%scheckboxcard.CheckboxCards(options, checkboxcard.Options{\n", indent)
		fmt.Fprintf(&b, "%s    Label: prop.Str(%q),\n", indent, checkboxCardCopy(locale, "Group"))
		if index == 2 {
			fmt.Fprintf(&b, "%s    Layout: checkboxcard.List,\n", indent)
		}
		fmt.Fprintf(&b, "%s})", indent)
		if d.Disabled.Get() {
			b.WriteString(".Disabled(true)")
		}
		if d.Reduced.Get() {
			b.WriteString("\n})")
		}
		return b.String()
	})
}

func (s *State) checkboxCardSections(index int) documentDetail {
	d := &s.CheckboxCards.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.CheckboxCards.Modules[index]
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: checkboxCardCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				ui.Column().Style(style.Width(style.Fill), style.MaxWidth(720), style.MinWidth(0)).Children(func() { renderCheckboxCards(index, d) })
			},
			Settings: func() {
				ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
					checkbox.Checkbox(d.Disabled, checkbox.Options{Label: browserLabel("checkboxCardDisable")})
					checkbox.Checkbox(d.Reduced, checkbox.Options{Label: browserLabel("checkboxCardReduced")})
					checkbox.Checkbox(d.Reversed, checkbox.Options{Label: browserLabel("checkboxCardReverse")})
				})
			},
		}},
		BuildCode: func() string { return checkboxCardCode(index, d, s.locale) },
	}
}

func checkboxCardCatalogEntry(index int) CatalogEntry {
	title := checkboxCardCopy("zh-Hans", fmt.Sprintf("Title%d", index))
	return CatalogEntry{Index: 704 + index, ID: checkboxCardIDs[index], Name: title, ShortName: title,
		Purpose: checkboxCardCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: "基础控件", NavigationModule: "多选卡片", Category: "输入与选择", Topic: "checkbox-cards", Guide: "checkbox-cards", sourceFile: "checkbox_cards.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.checkboxCardSections(index), d.ContentWidth)
		}, sections: func(s *State) documentDetail { return s.checkboxCardSections(index) }}
}
