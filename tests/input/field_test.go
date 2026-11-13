package input_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
	"testing"
)

func TestSettingRowAssociatesAndPreservesEdit(t *testing.T) {
	draft := "old"
	failure := ""
	stack := false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		input.SettingsGroup(c, "Preferences", "", func() {
			c.Key("name-row")
			input.SettingRow(c, input.FieldOptions{Label: "Name", Help: "Required", Error: failure, Stacked: stack}, func() ui.Element { c.Key("name"); return input.StyleInput(c, ui.TextInput(c, &draft)) })
		})
	}, 900, 400)
	tt.Click("Name")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("edited")
	failure = "Rejected"
	stack = true
	tt.SetSize(390, 400)
	info, ok := tt.AccessByRole(ui.RoleTextField, "Name")
	if !ok || !info.Invalid || info.Description == "" || draft != "edited" {
		t.Fatalf("field binding or association lost: %+v", info)
	}
	if info.Bounds.X < 20 || info.Bounds.X+info.Bounds.W > 370 {
		t.Fatalf("narrow field escaped padding: %+v", info.Bounds)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Type(" again")
	if draft != "edited again" {
		t.Fatal("key identity lost on stacking")
	}
}
func ExampleSettingRow() {
	var name string
	view := func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		input.SettingsGroup(c, "偏好", "由调用方保存。", func() {
			c.Key("name-row")
			input.SettingRow(c, input.FieldOptions{Label: "名称", Stacked: true}, func() ui.Element {
				c.Key("name")
				return input.StyleInput(c, ui.TextInput(c, &name))
			})
		})
	}
	_ = view
}
