package pickerexamples_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	pickerexamples "github.com/mira-lake/mila-ui/examples/picker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func newPickerModel() *pickerexamples.Model {
	m := &pickerexamples.Model{
		Selected: ui.NewSignal("claude"),
		Multiple: ui.NewSignalFunc([]string{"claude", "openai"}, slices.Equal),
		Query:    ui.NewSignal(""),
	}
	m.Tree.SetExpanded("resources", true)
	m.Tree.SetExpanded("design", true)
	return m
}

func TestPickerExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	cases := []struct {
		name  string
		role  ui.AccessRole
		label string
		run   func(*pickerexamples.Model)
	}{
		{"Select-01", ui.RolePopUpButton, "Service provider", pickerexamples.Select01},
		{"Select-02", ui.RoleComboBox, "Service provider", pickerexamples.Select02},
		{"Select-03", ui.RoleComboBox, "Service provider", pickerexamples.Select03},
		{"Select-04", ui.RolePopUpButton, "Service provider", pickerexamples.Select04},
		{"Select-05", ui.RolePopUpButton, "Service provider", pickerexamples.Select05},
		{"Select-06", ui.RoleComboBox, "Service provider", pickerexamples.Select06},
		{"Select-07", ui.RoleComboBox, "Service provider", pickerexamples.Select07},
		{"Select-08", ui.RoleComboBox, "Service provider", pickerexamples.Select08},
		{"Select-09", ui.RolePopUpButton, "Channel", func(m *pickerexamples.Model) {
			pickerexamples.Select09(m, func() {})
		}},
		{"Select-10", ui.RoleComboBox, "Channel", func(m *pickerexamples.Model) {
			pickerexamples.Select10(m, func() {})
		}},
		{"Select-11", ui.RolePopUpButton, "Resource", pickerexamples.Select11},
		{"Select-12", ui.RolePopUpButton, "Resource", pickerexamples.Select12},
		{"Select-13", ui.RolePopUpButton, "Resource", pickerexamples.Select13},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			model := newPickerModel()
			if tc.name == "Select-09" || tc.name == "Select-10" {
				model.Selected.Set("stable")
			} else if tc.name == "Select-11" {
				model.Selected.Set("")
			} else if tc.name == "Select-12" || tc.name == "Select-13" {
				model.Multiple.Set([]string{"guidelines", "research", "platform", "shared"})
			}
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(style.Fill), style.MaxWidth(420), style.Padding(theme.SpaceGroup)).Children(func() {
					tc.run(model)
				})
			}, 520, 420)
			defer tt.Close()

			if _, ok := tt.AccessByRole(tc.role, tc.label); !ok {
				t.Fatalf("missing control role=%v label=%q", tc.role, tc.label)
			}
		})
	}
}
