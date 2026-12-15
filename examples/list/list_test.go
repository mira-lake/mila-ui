package listexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	listexamples "github.com/mira-lake/mila-ui/examples/list"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func newListModel() *listexamples.Model {
	return &listexamples.Model{
		Selected:  ui.NewSignal(""),
		Activated: ui.NewSignal(""),
		Pinned:    ui.NewSignal(""),
		Expanded:  ui.NewSignal(false),
	}
}

func TestListAndTimelineExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	t.Run("List-01", func(t *testing.T) {
		model := newListModel()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				listexamples.List01(model)
			})
		}, 480, 360)
		defer tt.Close()
		name, ok := tt.AccessByRole(ui.RoleButton, "Design notes")
		if !ok {
			t.Fatal("missing Design notes button")
		}
		tt.ClickAt(name.Bounds.Center())
		if model.Activated.Peek() != "item-0" {
			t.Fatalf("activated = %q, want item-0", model.Activated.Peek())
		}
	})

	t.Run("List-02", func(t *testing.T) {
		model := newListModel()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				listexamples.List02(model)
			})
		}, 480, 360)
		defer tt.Close()
		if err := tt.Click("Pin item · Design notes"); err != nil {
			t.Fatalf("click pin: %v", err)
		}
		if model.Pinned.Peek() != "item-0" {
			t.Fatalf("pinned = %q, want item-0", model.Pinned.Peek())
		}
	})

	t.Run("List-03", func(t *testing.T) {
		model := newListModel()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				listexamples.List03(model)
			})
		}, 480, 480)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()
		if err := tt.Click("3 more"); err != nil {
			t.Fatalf("click 3 more: %v", err)
		}
		if !model.Expanded.Peek() {
			t.Fatal("list did not expand")
		}
	})

	t.Run("Timeline-01", func(t *testing.T) {
		model := newListModel()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				listexamples.Timeline01(model)
			})
		}, 480, 360)
		defer tt.Close()
		if err := tt.Click("Pin item · Data import"); err != nil {
			t.Fatalf("click timeline pin: %v", err)
		}
		if model.Pinned.Peek() != "item-2" {
			t.Fatalf("pinned = %q, want item-2", model.Pinned.Peek())
		}
	})
}
