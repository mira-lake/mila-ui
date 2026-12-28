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
	triggerBounds := func() ui.Rect {
		t.Helper()
		trigger, ok := tt.AccessByRole(ui.RoleButton, "Open dialog")
		if !ok || trigger.Bounds.W <= 0 || trigger.Bounds.W >= 480 {
			t.Fatalf("expected a content-sized dialog trigger, got %v", trigger.Bounds)
		}
		return trigger.Bounds
	}
	initial := triggerBounds()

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
	if model.Attempted.Peek() || !tt.HasExactText("Last simulated submission: Release checklist") {
		t.Fatal("a valid submission should replace the error and record the value")
	}
	if err := tt.Click("Open dialog"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Revised checklist")
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	if model.Value.Peek() != "Revised checklist" || !tt.HasExactText("Resume draft: Revised checklist") ||
		!tt.HasExactText("Last simulated submission: Release checklist") {
		t.Fatal("cancel should preserve the draft and the previous submission separately")
	}
	if err := tt.Click("Open dialog"); err != nil {
		t.Fatal(err)
	}
	model.Busy.Set(true)
	tt.Frame()
	wait, ok := tt.AccessByRole(ui.RoleButton, "Submitting…")
	if !ok || !wait.Disabled || !wait.Busy {
		t.Fatal("expected a disabled submission in progress")
	}
	model.Busy.Set(false)
	tt.Frame()
	if err := tt.Click("Submit"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("Last simulated submission: Revised checklist") || tt.HasText("Resume draft") {
		t.Fatal("resubmission should replace the receipt and clear the draft reminder")
	}
	if b := triggerBounds(); b != initial {
		t.Fatalf("receipt moved trigger from %v to %v", initial, b)
	}
	if err := tt.Click("Open dialog"); err != nil {
		t.Fatal(err)
	}
	tt.Type(" with detailed notes for every participant and a separate checklist for each release platform and architecture")
	tt.Key(0, ui.KeyEscape)
	if b := triggerBounds(); b != initial {
		t.Fatalf("long draft moved trigger from %v to %v", initial, b)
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
