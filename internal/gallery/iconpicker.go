package gallery

import (
	"fmt"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/iconpicker"
	"github.com/mira-lake/mila-ui/ui/icons"
)

var (
	localizedIconCatalogZH = sync.OnceValue(func() *iconpicker.Catalog {
		return buildLocalizedIconCatalog("zh-Hans")
	})
	localizedIconCatalogEN = sync.OnceValue(func() *iconpicker.Catalog {
		return buildLocalizedIconCatalog("en")
	})
)

func buildLocalizedIconCatalog(locale string) *iconpicker.Catalog {
	base := iconpicker.DefaultCatalog()
	cats := base.Categories()
	for i := range cats {
		key := "iconPickerCat_" + strings.ReplaceAll(cats[i].ID, "-", "_")
		if label := galleryText(locale, key); label != "" && label != key {
			cats[i].Label = label
		}
	}
	cat, err := iconpicker.NewCatalog(base.Entries(), cats)
	if err != nil {
		return base
	}
	return cat
}

func iconPickerCatalogForLocale(locale string) *iconpicker.Catalog {
	if strings.HasPrefix(locale, "en") {
		return localizedIconCatalogEN()
	}
	return localizedIconCatalogZH()
}

type iconPickerExample struct {
	State                     iconpicker.State
	Value                     string
	Seeded, Disabled, Compact bool
}
type iconPickerFamily struct{ Form, Module, Preview iconPickerExample }

func iconPickerCopy(lang, key string) string { return galleryText(lang, "iconPicker"+key) }
func (d *iconPickerExample) render(c *ui.Context) {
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
		iconpicker.Picker(c, &d.Value, &d.State, iconpicker.Options{Label: iconPickerCopy(c.Locale(), "Label"), SearchLabel: iconPickerCopy(c.Locale(), "Search"), EmptyText: iconPickerCopy(c.Locale(), "Empty"), ClearLabel: iconPickerCopy(c.Locale(), "Clear"), ClearSearchLabel: iconPickerCopy(c.Locale(), "ClearSearch"), CountText: iconPickerCopy(c.Locale(), "Count"), Placeholder: iconPickerCopy(c.Locale(), "Placeholder"), UnavailableText: iconPickerCopy(c.Locale(), "Unavailable"), Catalog: iconPickerCatalogForLocale(c.Locale()), Clearable: true, Disabled: d.Disabled, IconOnly: d.Compact}).Width(func() float32 {
			if d.Compact {
				return 36
			}
			return 240
		}()).MaxWidth(240)
	})
}
func (s *State) iconPickerSections() documentDetail {
	d := &s.IconPickers.Form
	if s.Browser.ModuleStageOnly {
		d = &s.IconPickers.Module
	}
	code := d.sourceFor(s.locale)
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: iconPickerCopy(s.locale, "Title"),
			Preview: func(c *ui.Context, _ float32) {
				d.render(c)
			},
			Settings: func(c *ui.Context) {
				ui.Row(c).Wrap().Gap(16).Children(func() {
					checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: iconPickerCopy(c.Locale(), "Disabled")})
					checkbox.Checkbox(c, &d.Compact, checkbox.Options{Label: iconPickerCopy(c.Locale(), "Compact")})
				})
			},
		}},
		Code: code,
	}
}
func iconPickerCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 462, ID: "icon-picker", Name: iconPickerCopy("zh-Hans", "Title"), ShortName: iconPickerCopy("zh-Hans", "Title"), Purpose: iconPickerCopy("zh-Hans", "Purpose"), NavigationGroup: "基础控件", NavigationModule: "图标选择器", Category: "输入与选择", Topic: "icon-picker", Guide: "icon-picker", sourceFile: "iconpicker.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, sections: func(s *State) documentDetail { return s.iconPickerSections() }, render: func(s *State, c *ui.Context, d demoSize) {
		s.renderDocumentDetail(c, s.iconPickerSections(), d.ContentWidth)
	}}
}

func (d *iconPickerExample) source() string {
	return d.sourceFor("en")
}

func (d *iconPickerExample) sourceFor(locale string) string {
	sampleFiles := galleryText(locale, "iconPickerCat_files")
	return fmt.Sprintf(`import (
    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/iconpicker"
    "github.com/mira-lake/mila-ui/ui/icons"
)

// Build and retain a localized Catalog once per locale outside View.
func localizedIconCatalog(labels map[string]string) *iconpicker.Catalog {
    base := iconpicker.DefaultCatalog()
    cats := base.Categories()
    for i := range cats {
        if label := labels[cats[i].ID]; label != "" {
            cats[i].Label = label
        }
    }
    cat, err := iconpicker.NewCatalog(base.Entries(), cats)
    if err != nil {
        return base
    }
    return cat
}

type IconExample struct {
    Picker  iconpicker.State
    Catalog *iconpicker.Catalog // e.g. localizedIconCatalog(map[string]string{"files": %q})
    Icon    string
}

func (m *IconExample) View(c *ui.Context) {
    if glyph, ok := icons.ByName(m.Icon); ok { ui.Icon(c, glyph).Size(28, 28) }
    c.Key("project-icon")
    iconpicker.Picker(c, &m.Icon, &m.Picker, iconpicker.Options{
        Label: %q, Catalog: m.Catalog, Clearable: true, Disabled: %t, IconOnly: %t,
    })
}`, sampleFiles, iconPickerCopy(locale, "Label"), d.Disabled, d.Compact)
}
