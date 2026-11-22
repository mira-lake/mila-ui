package input_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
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

func TestSettingRowWrapsAtContainerWidth(t *testing.T) {
	width := float32(560)
	opts := input.FieldOptions{Label: "Workspace", Help: "Shown on your profile"}
	var draft string
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(width).Padding(10).Children(func() {
			input.SettingRow(c.Key("row"), opts, func() ui.Element {
				return input.StyleInput(c, ui.TextInput(c.Key("field"), &draft))
			})
		})
	}, 900, 220)
	check := func(stacked bool) {
		t.Helper()
		label, labelOK := tt.Find("Workspace")
		field, fieldOK := tt.AccessByRole(ui.RoleTextField, "Workspace")
		if !labelOK || !fieldOK || field.Description != opts.Help {
			t.Fatalf("missing label, control or help: label=%+v field=%+v", label, field)
		}
		r := field.Bounds
		if stacked {
			if r.X != label.X || r.Y < label.Y+label.H || r.W != width-20 {
				t.Errorf("width %g: stacked label=%+v field=%+v", width, label, r)
			}
		} else if label.W != 220 || r.Y != label.Y || r.X != label.X+220+theme.SpaceControl || r.X+r.W != width-10 {
			t.Errorf("width %g: side-by-side label=%+v field=%+v", width, label, r)
		}
	}
	check(false)
	tt.Key(0, ui.KeyTab)
	tt.Type("first")
	for _, narrow := range []float32{340, 140} {
		width = narrow
		tt.Frame()
		check(true)
	}
	tt.Type(" second")
	if draft != "first second" {
		t.Fatalf("typing after automatic stack lost focus or the draft: %q", draft)
	}
	width = 560
	tt.Frame()
	check(false)
	opts.Stacked = true
	tt.Frame()
	check(true)
	opts.Stacked, opts.FullWidth = false, true
	tt.Frame()
	check(true)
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
