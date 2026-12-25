package checklist_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTodoPopoverCloseButtonCompetingPressStealAndImmediateEnter(t *testing.T) {
	st := checklist.NewTodoState()
	st.SetOpen(true)
	items := []checklist.TodoItem{
		{ID: "t1", Title: "First task", Status: checklist.TodoInProgress},
	}
	var ctx *ui.Context
	tt := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Box().Style(s.Padding(24)).Children(func() {
			checklist.TodoPopover(st, items, checklist.TodoOptions{
				Title: prop.Str("Tasks"),
			})
		})
	}, testkit.WithSize(460, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	if !st.IsOpen() {
		t.Fatal("TodoPopover did not open")
	}
	closeBtn := tt.MustAccessByRole(ui.RoleButton, "Close todos")
	closePt := closeBtn.Bounds.Center()
	taskPt := tt.MustFind("First task").Center()

	// Left-press an item inside the popover, right-press Close (competing capture steal),
	// release Left on Close: must NOT dismiss, and an immediate Enter queued before
	// Release's Post cleanup must still dismiss cleanly.
	tt.Press(taskPt, 0)
	tt.PressButton(closePt, 1, 1)
	openBeforeEnter := false
	ctx.Post(func() {
		openBeforeEnter = st.IsOpen()
		tt.MustFocus("Close todos")
		tt.Key(0, ui.KeyEnter)
	})
	tt.Release(closePt)
	tt.ReleaseButton(closePt, 1)
	if !openBeforeEnter {
		t.Fatal("competing secondary press hijack dismissed TodoPopover")
	}
	if st.IsOpen() {
		t.Fatal("immediate Enter on Close todos after competing press did not dismiss TodoPopover")
	}
}
