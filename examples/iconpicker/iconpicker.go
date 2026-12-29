// Package iconpickerexamples contains canonical, compilable Mila UI icon picker usage examples.
package iconpickerexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/iconpicker"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// Model holds host-owned state for icon picker examples.
type Model struct {
	Picker  iconpicker.State
	Catalog *ui.Signal[*iconpicker.Catalog]
	Icon    *ui.Signal[string]
}

// LocalizedCatalog builds a reusable icon catalog with localized category labels.
// Call once per locale outside View and publish the result with model.Catalog.Set.
func LocalizedCatalog(labels map[string]string) *iconpicker.Catalog {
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

// IconPicker01 demonstrates a searchable categorized icon picker paired with a live preview icon.
//
//mila:example IconPicker-01
func IconPicker01(model *Model) {
	// Initialize model.Icon with ui.NewSignal("folder") and model.Catalog with
	// ui.NewSignal(catalog) outside View; publish catalog replacements with
	// model.Catalog.Set and call model.Picker.Dismiss() to close the popover.
	glyph := ui.NewMemo(func() *ui.SVG {
		icon, _ := icons.ByName(model.Icon.Get())
		return icon
	})
	ui.Icon(glyph).Hidden(func() bool { return glyph.Get() == nil }).Style(style.Size(28, 28))
	iconpicker.Picker(model.Icon, &model.Picker, iconpicker.Options{
		Label: prop.Str("Project icon"),
		Catalog: func() *iconpicker.Catalog {
			if model.Catalog == nil {
				return nil
			}
			return model.Catalog.Get()
		},
		Clearable: true,
	})
}
