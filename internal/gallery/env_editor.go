package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/enveditor"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type envEditorDemo struct {
	State                              enveditor.State
	Values                             []enveditor.Variable
	Seeded, Narrow, ReadOnly, Disabled bool
}
type envEditorFamily struct{ Form, Module, Preview envEditorDemo }

func envCopy(language, key string) string { return galleryText(language, "envEditor"+key) }
func (d *envEditorDemo) seed() {
	if d.Seeded {
		return
	}
	d.Seeded = true
	d.Values = []enveditor.Variable{{ID: "app", Key: "APP_URL", Value: "https://app.example.com"}, {ID: "region", Key: "REGION", Value: "eu-west"}, {ID: "level", Key: "LOG_LEVEL", Value: "info"}}
}
func renderEnvEditor(c *ui.Context, d *envEditorDemo) {
	d.seed()
	width := float32(680)
	if d.Narrow {
		width = 340
	}
	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(width).Children(func() {
		c.Key("environment")
		enveditor.Editor(c, &d.State, d.Values, enveditor.Options{Title: envCopy(c.Locale(), "Heading"), Description: envCopy(c.Locale(), "Description"), Environment: true, ReadOnly: d.ReadOnly, Disabled: d.Disabled, OnChange: func(next []enveditor.Variable) { d.Values = next }})
	})
}
func (s *State) envEditorSections() []documentSection {
	d := &s.EnvEditors.Form
	if s.Browser.ModuleStageOnly {
		d = &s.EnvEditors.Module
	}
	d.seed()
	return []documentSection{{ID: "usage", Title: envCopy(s.locale, "Title"), Body: func(c *ui.Context, _ float32) {
		s.documentExample(c, documentExampleOptions{ID: "env-editor", Label: envCopy(c.Locale(), "Title"), Code: fmt.Sprintf(`// Imports: MyGo ui; Mila ui/enveditor.
// Retain state and values on the window model; IDs survive renames.
type Example struct {
    State enveditor.State
    Values []enveditor.Variable
}
func (m *Example) View(c *ui.Context) {
    c.Key("environment")
    enveditor.Editor(c, &m.State, m.Values, enveditor.Options{
        Title: %q, Description: %q, Environment: true,
        ReadOnly: %t, Disabled: %t,
        OnChange: func(next []enveditor.Variable) { m.Values = next },
    })
}`, envCopy(s.locale, "Heading"), envCopy(s.locale, "Description"), d.ReadOnly, d.Disabled), Preview: func() { renderEnvEditor(c, d) }, Settings: func() {
			ui.Row(c).Wrap().Gap(16).Children(func() {
				checkbox.Checkbox(c, &d.Narrow, checkbox.Options{Label: envCopy(c.Locale(), "Narrow")})
				checkbox.Checkbox(c, &d.ReadOnly, checkbox.Options{Label: envCopy(c.Locale(), "ReadOnly")})
				checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: envCopy(c.Locale(), "Disabled")})
			})
			ui.Row(c).Wrap().Gap(8).Children(func() {
				for _, action := range []string{"External", "Long"} {
					c.Key(action)
					button.Button(c, envCopy(c.Locale(), action), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: true}}).OnClick(func() {
						for i := range d.Values {
							if action == "External" && d.Values[i].ID == "region" {
								d.Values[i].Value = "ap-southeast"
							}
							if action == "Long" && d.Values[i].ID == "app" {
								d.Values[i].Value = "https://app.example.com/projects/observability?region=eu-west&level=info#overview\nSecond line: \"release\""
							}
						}
					})
				}
			})
		}})
	}}, {ID: "contract", Title: envCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
		ui.Text(c, envCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.6)
	}}}
}
func envEditorCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 742, ID: "env-editor", Name: envCopy("zh-Hans", "Title"), ShortName: envCopy("zh-Hans", "Title"), Purpose: envCopy("zh-Hans", "Purpose"), NavigationGroup: "基础控件", NavigationModule: "输入框", Category: "输入与选择", Topic: "env-editor", sourceFile: "env_editor.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.envEditorSections() }, render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.envEditorSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		}}
}
