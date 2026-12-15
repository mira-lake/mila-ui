package splitexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	splitexamples "github.com/mira-lake/mila-ui/examples/split"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func pane(label string) func() {
	return func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12)).Children(func() {
			ui.Text(label)
		})
	}
}

func TestSplitExamplesSmoke(t *testing.T) {
	a, b, c := pane("Pane A"), pane("Pane B"), pane("Pane C")
	cases := []struct {
		name   string
		labels []string
		mount  func(*splitexamples.Model)
	}{
		{"Resizable-01", []string{"Pane A", "Pane B"}, func(m *splitexamples.Model) { splitexamples.Resizable01(m, a, b) }},
		{"Resizable-02", []string{"Pane A", "Pane B"}, func(m *splitexamples.Model) { splitexamples.Resizable02(m, a, b) }},
		{"Resizable-03", []string{"Pane A", "Pane B"}, func(m *splitexamples.Model) { splitexamples.Resizable03(m, a, b) }},
		{"Resizable-04", []string{"Pane A", "Pane B", "Pane C"}, func(m *splitexamples.Model) { splitexamples.Resizable04(m, a, b, c) }},
		{"Resizable-05", []string{"Pane A", "Pane B", "Pane C"}, func(m *splitexamples.Model) { splitexamples.Resizable05(m, a, b, c) }},
		{"Resizable-06", []string{"Pane A", "Pane B"}, func(m *splitexamples.Model) { splitexamples.Resizable06(m, a, b) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ui.TakeTurn(t)
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			model := splitexamples.NewModel()
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
					tc.mount(model)
				})
			}, 960, 640)
			defer tt.Close()
			tt.SetLocale("en")

			for _, label := range tc.labels {
				if !tt.HasText(label) {
					t.Fatalf("%s missing %q", tc.name, label)
				}
			}
			if tc.name == "Resizable-06" {
				model.Mode.Set(split.Main)
				tt.Frame()
				if tt.HasText("Pane B") {
					t.Fatal("Resizable-06 Main mode still rendered Pane B")
				}
				model.Mode.Set(split.Both)
				tt.Frame()
				if !tt.HasText("Pane B") {
					t.Fatal("Resizable-06 Both mode did not restore Pane B")
				}
			}
		})
	}
}
