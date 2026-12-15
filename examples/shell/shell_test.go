package shellexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	shellexamples "github.com/mira-lake/mila-ui/examples/shell"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func slot(label string) func() {
	return func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(8)).Children(func() {
			ui.Text(label)
		})
	}
}

func TestShellLayoutExamplesSmoke(t *testing.T) {
	cases := []struct {
		name      string
		wantTitle string
		mount     func(*shellexamples.Model)
	}{
		{"ShellLayout-01", "Windows TitleBar", func(m *shellexamples.Model) {
			shellexamples.ShellLayout01(m, slot("Windows TitleBar"), slot("A1"), slot("A2"), slot("B1"), slot("B2"), slot("C1"))
		}},
		{"ShellLayout-02", "macOS TitleBar", func(m *shellexamples.Model) {
			shellexamples.ShellLayout02(m, slot("macOS TitleBar"), slot("A1"), slot("A2"), slot("B1"), slot("B2"), slot("C1"))
		}},
		{"ShellLayout-03", "", func(m *shellexamples.Model) {
			shellexamples.ShellLayout03(m, slot("A1"), slot("A2"), slot("B1"), slot("B2"), slot("C1"))
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ui.TakeTurn(t)
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			model := shellexamples.NewModel()
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
					tc.mount(model)
				})
			}, 1280, 720)
			defer tt.Close()
			tt.SetLocale("en")

			for _, region := range []string{"A1", "A2", "B1", "B2", "C1"} {
				if !tt.HasText(region) {
					t.Fatalf("%s missing region %q", tc.name, region)
				}
			}
			if tc.wantTitle != "" && !tt.HasText(tc.wantTitle) {
				t.Fatalf("%s missing title bar %q", tc.name, tc.wantTitle)
			}
			model.NavigationClosed.Set(true)
			model.ToolClosed.Set(true)
			tt.Frame()
		})
	}
}
