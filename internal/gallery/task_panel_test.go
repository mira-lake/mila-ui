package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestG08TaskPanelConsumer(t *testing.T) {
	d := newTaskPanelDemo()
	tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(mila.Theme(false)); d.View(c) }, 390, 844)
	ref := d.Tasks.Rows[0][2].Inputs[0].Ref
	d.Panel.Selected = ref
	d.Panel.Detail = true
	tt.Frame()
	if !tt.HasText("需要你的回答") {
		t.Fatal("original QuestionCard missing")
	}
	if len(d.Tasks.Intents) != 0 {
		t.Fatal("opening executed")
	}
	shot(t, tt, "g08-task-question")
	d.Tasks.Questions[ref].Draft.Values["area"].Text = "retained"
	d.Panel.Detail = false
	tt.Frame()
	d.Panel.Detail = true
	tt.Frame()
	if d.Tasks.Questions[ref].Draft.Values["area"].Text != "retained" {
		t.Fatal("lost original draft")
	}
}

func TestG08SizesThemes(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, width := range []int{1280, 390} {
			task := newTaskPanelDemo()
			runtime := newRuntimeDemo()
			notification := newNotificationInboxDemo()
			operation := newOperationFeedbackDemo()
			views := []struct {
				name string
				view func(*ui.Context)
			}{{"task", task.View}, {"runtime", runtime.View}, {"notification", notification.View}, {"operation", operation.View}}
			height := 900
			if width == 390 {
				height = 844
			}
			for _, v := range views {
				tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(mila.Theme(dark)); v.view(c) }, width, height)
				tt.Frame()
				shot(t, tt, fmt.Sprintf("g08-%s-%t-%d", v.name, dark, width))
			}
		}
	}
}
