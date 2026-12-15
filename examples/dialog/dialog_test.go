package dialogexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	dialogexamples "github.com/mira-lake/mila-ui/examples/dialog"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDialogExamplesSmoke(t *testing.T) {
	cases := []struct {
		name  string
		role  ui.AccessRole
		title string
		mount func(*dialogexamples.Model)
	}{
		{"Dialog-01", ui.RoleDialog, "Dialog title", dialogexamples.Dialog01},
		{"Dialog-02", ui.RoleDialog, "A little more context", dialogexamples.Dialog02},
		{"Dialog-04", ui.RoleDialog, "Read the full content", dialogexamples.Dialog04},
		{"Dialog-05", ui.RoleAlertDialog, "Confirm this action?", dialogexamples.Dialog05},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ui.TakeTurn(t)
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			model := dialogexamples.NewModel()
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
					tc.mount(model)
				})
			}, 960, 640)
			defer tt.Close()
			tt.SetLocale("en")

			if err := tt.Click("Open dialog"); err != nil {
				t.Fatalf("click Open dialog: %v", err)
			}
			if _, ok := tt.AccessByRole(tc.role, tc.title); !ok {
				t.Fatalf("%s: missing %v %q", tc.name, tc.role, tc.title)
			}
			tt.Key(0, ui.KeyEscape)
			if model.Open.Peek() || model.Confirmed.Peek() {
				t.Fatalf("%s: Escape did not dismiss cleanly (open=%v confirmed=%v)", tc.name, model.Open.Peek(), model.Confirmed.Peek())
			}
		})
	}
}

func TestDialog03FormValidationAndSubmit(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	model := dialogexamples.NewModel()
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
			dialogexamples.Dialog03(model)
		})
	}, 960, 640)
	defer tt.Close()
	tt.SetLocale("en")

	if err := tt.Click("Open dialog"); err != nil {
		t.Fatalf("click Open dialog: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	if !model.Open.Peek() || !tt.HasText("Enter a value.") {
		t.Fatal("Dialog-03 did not reject empty submission")
	}
	tt.Type("Release checklist")
	tt.Key(0, ui.KeyEnter)
	if model.Open.Peek() || !model.Confirmed.Peek() || model.Value.Peek() != "Release checklist" {
		t.Fatalf("Dialog-03 submit state: open=%v confirmed=%v value=%q", model.Open.Peek(), model.Confirmed.Peek(), model.Value.Peek())
	}
}

func TestDialog06NestedLayeredEscape(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	model := dialogexamples.NewModel()
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
			dialogexamples.Dialog06(model)
		})
	}, 960, 640)
	defer tt.Close()
	tt.SetLocale("en")

	if err := tt.Click("Open dialog"); err != nil {
		t.Fatalf("click Open dialog: %v", err)
	}
	if err := tt.Click("Open child dialog"); err != nil {
		t.Fatalf("click Open child dialog: %v", err)
	}
	if !model.Open.Peek() || !model.Child.Peek() {
		t.Fatalf("nested dialog did not open: open=%v child=%v", model.Open.Peek(), model.Child.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	if !model.Open.Peek() || model.Child.Peek() {
		t.Fatalf("first Escape did not close only child: open=%v child=%v", model.Open.Peek(), model.Child.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	if model.Open.Peek() || model.Child.Peek() {
		t.Fatalf("second Escape did not close parent: open=%v child=%v", model.Open.Peek(), model.Child.Peek())
	}
}
