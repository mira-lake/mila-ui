package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/iconpicker"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type iconPickerExample struct {
	State                     iconpicker.State
	Value                     string
	Seeded, Disabled, Compact bool
}
type iconPickerFamily struct{ Form, Module, Preview iconPickerExample }

func iconPickerCopy(lang, key string) string { return galleryText(lang, "iconPicker"+key) }
func (d *iconPickerExample) render(c *ui.Context, app *theme.Appearance) {
	if !d.Seeded {
		d.Value = "folder"
		d.Seeded = true
	}
	ui.Column(c).AlignItems(ui.Center).Gap(16).Children(func() {
		ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
			glyph, ok := icons.ByName(d.Value)
			if ok {
				ui.Icon(c, glyph).Size(28, 28)
			}
			ui.Text(c, iconPickerCopy(c.Locale(), "Project")).FontSize(16).FontWeight(600)
		})
		c.Key("icon-picker")
		iconpicker.Picker(c, &d.Value, &d.State, iconpicker.Options{Label: iconPickerCopy(c.Locale(), "Label"), SearchLabel: iconPickerCopy(c.Locale(), "Search"), EmptyText: iconPickerCopy(c.Locale(), "Empty"), ClearLabel: iconPickerCopy(c.Locale(), "Clear"), ClearSearchLabel: iconPickerCopy(c.Locale(), "ClearSearch"), CountText: iconPickerCopy(c.Locale(), "Count"), Placeholder: iconPickerCopy(c.Locale(), "Placeholder"), UnavailableText: iconPickerCopy(c.Locale(), "Unavailable"), Clearable: true, Disabled: d.Disabled, IconOnly: d.Compact, Appearance: app}).Width(func() float32 {
			if d.Compact {
				return 36
			}
			return 240
		}()).MaxWidth(240)
	})
}
func (s *State) iconPickerSections() []documentSection {
	d := &s.IconPickers.Form
	if s.Browser.ModuleStageOnly {
		d = &s.IconPickers.Module
	}
	code := d.source()
	return []documentSection{{ID: "usage", Title: iconPickerCopy(s.locale, "Title"), Body: func(c *ui.Context, _ float32) {
		s.documentExample(c, documentExampleOptions{ID: "icon-picker", Label: iconPickerCopy(c.Locale(), "Title"), Code: code, Preview: func() { d.render(c, s.Appearance) }, Settings: func() {
			ui.Row(c).Wrap().Gap(16).Children(func() {
				checkbox.Checkbox(c, &d.Disabled, checkbox.CheckboxOptions{Label: iconPickerCopy(c.Locale(), "Disabled")})
				checkbox.Checkbox(c, &d.Compact, checkbox.CheckboxOptions{Label: iconPickerCopy(c.Locale(), "Compact")})
			})
		}})
	}}}
}
func iconPickerCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 462, ID: "icon-picker", Name: iconPickerCopy("zh-Hans", "Title"), ShortName: iconPickerCopy("zh-Hans", "Title"), Purpose: iconPickerCopy("zh-Hans", "Purpose"), NavigationGroup: "基础控件", NavigationModule: "图标选择器", Category: "输入与选择", Doc: "docs/components/icon-picker.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, sections: func(s *State) []documentSection { return s.iconPickerSections() }, render: func(s *State, c *ui.Context, d demoSize) {
		for _, sec := range s.iconPickerSections() {
			sec.Body(c, d.ContentWidth)
		}
	}}
}

func (d *iconPickerExample) source() string {
	return fmt.Sprintf(`import (
    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/iconpicker"
    "github.com/mira-lake/mila-ui/ui/icons"
)

type IconExample struct {
    Picker iconpicker.State
    Icon string
}

func (m *IconExample) View(c *ui.Context) {
    if glyph, ok := icons.ByName(m.Icon); ok { ui.Icon(c, glyph).Size(28, 28) }
    c.Key("project-icon")
    iconpicker.Picker(c, &m.Icon, &m.Picker, iconpicker.Options{
        Label: "Project icon", Clearable: true, Disabled: %t, IconOnly: %t,
    })
}`, d.Disabled, d.Compact)
}
