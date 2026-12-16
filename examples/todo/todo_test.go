package todoexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	todoexamples "github.com/mira-lake/mila-ui/examples/todo"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTodoList01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	var popup checklist.TodoState
	defer popup.Dismiss()

	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
			todoexamples.TodoList01(&popup)
		})
	}, 960, 640)
	defer tt.Close()
	tt.SetLocale("en")

	if err := tt.Click("Todos"); err != nil {
		t.Fatalf("click Todos: %v", err)
	}
	if !popup.IsOpen() {
		t.Fatal("todo popover did not open")
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Adjusting layout and spacing, In progress"); !ok {
		t.Fatal("missing in-progress todo item in opened popover")
	}
}
