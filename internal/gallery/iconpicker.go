package gallery

import (
	"fmt"
	"strings"
	"sync"

	"github.com/egoist/mygo/style"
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
	State             iconpicker.State
	Value             *ui.Signal[string]
	Disabled, Compact *ui.Signal[bool]
}
type iconPickerFamily struct{ Form, Module, Preview iconPickerExample }

func iconPickerCopy(lang, key string) string { return galleryText(lang, "iconPicker"+key) }

func (d *iconPickerExample) init() {
	if d.Value == nil {
		d.Value = ui.NewSignal("folder")
		d.Disabled = ui.NewSignal(false)
		d.Compact = ui.NewSignal(false)
	}
}

func (d *iconPickerExample) render() {
	d.init()
	c := ui.Current()
	ui.Column().Style(style.Align(style.Center), style.Gap(16)).Children(func() {
		ui.Row().Style(style.Gap(12), style.Align(style.Center)).Children(func() {
			glyph := ui.NewMemo(func() *ui.SVG { icon, _ := icons.ByName(d.Value.Get()); return icon })
			ui.Icon(glyph).Hidden(func() bool { return glyph.Get() == nil }).Style(style.Size(28, 28))
			ui.Text(pickerText("iconPickerProject")).Style(style.FontSize(16), style.FontWeight(600))
		})
		iconpicker.Picker(d.Value, &d.State, iconpicker.Options{
			LabelFunc: pickerText("iconPickerLabel"), SearchLabelFunc: pickerText("iconPickerSearch"),
			EmptyTextFunc: pickerText("iconPickerEmpty"), ClearLabelFunc: pickerText("iconPickerClear"),
			ClearSearchLabelFunc: pickerText("iconPickerClearSearch"), CountTextFunc: pickerText("iconPickerCount"),
			PlaceholderFunc: pickerText("iconPickerPlaceholder"), UnavailableTextFunc: pickerText("iconPickerUnavailable"),
			CatalogFunc: func() *iconpicker.Catalog { return iconPickerCatalogForLocale(c.Locale()) },
			Clearable:   true, DisabledFunc: d.Disabled.Get, IconOnlyFunc: d.Compact.Get,
		}).Style(style.Width(func() float32 {
			if d.Compact.Get() {
				return 36
			}
			return 240
		}), style.MaxWidth(240))
	})
}

func (s *State) iconPickerSections() documentDetail {
	d := &s.IconPickers.Form
	if s.Browser.ModuleStageOnly {
		d = &s.IconPickers.Module
	}
	d.init()
	return documentDetail{
		Stages: []documentStage{{
			ID:      "usage",
			Title:   iconPickerCopy(s.locale, "Title"),
			Preview: func(_ float32) { d.render() },
			Settings: func() {
				ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
					checkbox.Checkbox(d.Disabled, checkbox.Options{LabelFunc: pickerText("iconPickerDisabled")})
					checkbox.Checkbox(d.Compact, checkbox.Options{LabelFunc: pickerText("iconPickerCompact")})
				})
			},
		}},
		BuildCode: func() string { return d.sourceFor(s.locale) },
	}
}

func iconPickerCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 462, ID: "icon-picker", Name: iconPickerCopy("zh-Hans", "Title"), ShortName: iconPickerCopy("zh-Hans", "Title"), Purpose: iconPickerCopy("zh-Hans", "Purpose"), NavigationGroup: "基础控件", NavigationModule: "图标选择器", Category: "输入与选择", Topic: "icon-picker", Guide: "icon-picker", sourceFile: "iconpicker.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, sections: func(s *State) documentDetail { return s.iconPickerSections() }, render: func(s *State, d demoSize) {
		s.renderDocumentDetail(s.iconPickerSections(), d.ContentWidth)
	}}
}

func (d *iconPickerExample) source() string {
	return d.sourceFor("en")
}

func (d *iconPickerExample) sourceFor(locale string) string {
	d.init()
	sampleFiles := galleryText(locale, "iconPickerCat_files")
	return fmt.Sprintf(`import (
    "github.com/egoist/mygo/style"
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
    Icon    *ui.Signal[string]
}

func (m *IconExample) View() {
    if m.Icon == nil {
        m.Icon = ui.NewSignal("folder")
    }
    glyph := ui.NewMemo(func() *ui.SVG {
        icon, _ := icons.ByName(m.Icon.Get())
        return icon
    })
    ui.Icon(glyph).Hidden(func() bool { return glyph.Get() == nil }).Style(style.Size(28, 28))
    iconpicker.Picker(m.Icon, &m.Picker, iconpicker.Options{
        Label: %q, Catalog: m.Catalog, Clearable: true, Disabled: %t, IconOnly: %t,
    })
}`, sampleFiles, iconPickerCopy(locale, "Label"), d.Disabled.Get(), d.Compact.Get())
}
