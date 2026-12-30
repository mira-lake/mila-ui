package filterexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	filterexamples "github.com/mira-lake/mila-ui/examples/filter"
	"github.com/mira-lake/mila-ui/ui/filter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func newFilterModel() *filterexamples.Model {
	return &filterexamples.Model{
		Conditions: ui.NewSignalFunc([]filter.Condition{
			{ID: "a", Field: "status", Operator: "in", Values: []string{"running"}},
			{ID: "b", Field: "unread", Operator: "eq", Values: []string{"true"}},
		}, nil),
	}
}

func TestFilterExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	cases := []struct {
		name string
		fn   func(*filterexamples.Model)
	}{
		{"Filter-01", filterexamples.Filter01},
		{"Filter-02", filterexamples.Filter02},
		{"Filter-03", filterexamples.Filter03},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			model := newFilterModel()
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
					tc.fn(model)
				})
			}, 720, 420)
			defer tt.Close()
			tt.SetLocale("en")
			tt.Frame()

			if _, ok := tt.AccessByRole(ui.RoleButton, "Add filter"); !ok {
				t.Fatal("missing Add filter button")
			}
			if err := tt.Click("Run status · Running"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("Idle"); err != nil {
				t.Fatal(err)
			}
			if got := model.Conditions.Peek()[0]; got.ID != "a" || got.Values[0] != "idle" {
				t.Fatalf("changed condition = %+v", got)
			}
			if err := tt.Click("Clear all"); err != nil {
				t.Fatalf("click Clear all: %v", err)
			}
			if got := len(model.Conditions.Peek()); got != 0 {
				t.Fatalf("conditions after Clear all = %d, want 0", got)
			}
		})
	}
}
