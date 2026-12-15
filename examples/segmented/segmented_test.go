package segmentedexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	segmentedexamples "github.com/mira-lake/mila-ui/examples/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSegmentedExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	for _, tc := range []struct {
		name       string
		initial    string
		clickLabel string
		wantID     string
		view       func(*segmentedexamples.Model)
	}{
		{"Segmented01", "week", "Month", "month", segmentedexamples.Segmented01},
		{"Segmented02", "list", "Grid", "grid", segmentedexamples.Segmented02},
		{"Segmented03", "list", "Columns", "columns", segmentedexamples.Segmented03},
		{"Segmented04", "week", "Day", "day", segmentedexamples.Segmented04},
		{"Segmented05", "week", "Month", "month", segmentedexamples.Segmented05},
		{"Segmented06", "week", "Day", "day", segmentedexamples.Segmented06},
		{"Segmented07", "list", "Grid", "grid", segmentedexamples.Segmented07},
	} {
		t.Run(tc.name, func(t *testing.T) {
			model := &segmentedexamples.Model{
				Selected: ui.NewSignal(tc.initial),
				MenuKind: ui.NewSignal("agent"),
				MenuOpen: ui.NewSignal(false),
			}
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(480), style.Gap(theme.SpaceControl), style.Padding(theme.SpaceGroup)).Children(func() {
					tc.view(model)
				})
			}, 540, 320)
			defer tt.Close()

			if err := tt.Click(tc.clickLabel); err != nil {
				t.Fatalf("click %q: %v", tc.clickLabel, err)
			}
			if got := model.Selected.Peek(); got != tc.wantID {
				t.Fatalf("selected = %q, want %q", got, tc.wantID)
			}
		})
	}

	t.Run("Segmented08", func(t *testing.T) {
		model := &segmentedexamples.Model{
			Selected: ui.NewSignal("chat"),
			MenuKind: ui.NewSignal("agent"),
			MenuOpen: ui.NewSignal(false),
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				segmentedexamples.Segmented08(model)
			})
		}, 540, 320)
		defer tt.Close()

		if err := tt.Click("Terminal mode menu"); err != nil {
			t.Fatalf("click Terminal mode menu: %v", err)
		}
		if !model.MenuOpen.Peek() {
			t.Fatal("menu did not open")
		}
		if err := tt.Click("Plain shell"); err != nil {
			t.Fatalf("click Plain shell: %v", err)
		}
		if model.MenuOpen.Peek() || model.Selected.Peek() != "terminal" || model.MenuKind.Peek() != "shell" {
			t.Fatalf("menu choice failed: open=%v selected=%q kind=%q",
				model.MenuOpen.Peek(), model.Selected.Peek(), model.MenuKind.Peek())
		}
	})
}
