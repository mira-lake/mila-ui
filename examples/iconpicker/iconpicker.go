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
	Catalog *iconpicker.Catalog
	Icon    *ui.Signal[string]
}

// LocalizedCatalog builds a reusable icon catalog with localized category labels.
// Call once per locale outside View and store the result on Model.Catalog.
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
	// Initialize model.Icon with ui.NewSignal("folder") and retain model.Catalog
	// (built once outside View via iconpicker.DefaultCatalog() / iconpicker.NewCatalog)
	// on the owning model; call model.Picker.Close() when permanently retiring the owning window.
	glyph := ui.NewMemo(func() *ui.SVG {
		icon, _ := icons.ByName(model.Icon.Get())
		return icon
	})
	ui.Icon(glyph).Hidden(func() bool { return glyph.Get() == nil }).Style(style.Size(28, 28))
	iconpicker.Picker(model.Icon, &model.Picker, iconpicker.Options{
		Label:     prop.Str("Project icon"),
		Catalog:   func() *iconpicker.Catalog { return model.Catalog },
		Clearable: true,
	})
}
