package tabsexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	tabsexamples "github.com/mira-lake/mila-ui/examples/tabs"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTabsExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	newModel := func() *tabsexamples.Model {
		pages := []tabsexamples.Page{
			{ID: "overview", Label: "Overview", Description: "Summary page", Draft: ui.NewSignal(""), Icon: icons.FileText()},
			{ID: "plan", Label: "Plan", Description: "Implementation plan", Draft: ui.NewSignal(""), Icon: icons.List()},
		}
		return &tabsexamples.Model{
			Pages:        ui.NewSignalFunc(pages, nil),
			SelectedID:   ui.NewSignal("overview"),
			RequestClose: func(string) {},
			AddPage:      func() {},
			MovePage:     func(string, int) {},
		}
	}

	for _, tc := range []struct {
		name string
		view func(*tabsexamples.Model)
	}{
		{"Tabs-01", tabsexamples.Tabs01},
		{"Tabs-02", tabsexamples.Tabs02},
		{"Tabs-03", tabsexamples.Tabs03},
		{"Tabs-04", tabsexamples.Tabs04},
	} {
		t.Run(tc.name, func(t *testing.T) {
			model := newModel()
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
					tc.view(model)
				})
			}, 560, 280)
			defer tt.Close()
			tt.SetLocale("en")

			if err := tt.Click("Plan"); err != nil {
				t.Fatalf("click Plan: %v", err)
			}
			if model.SelectedID.Peek() != "plan" {
				t.Fatalf("SelectedID = %q, want plan", model.SelectedID.Peek())
			}
		})
	}
}
