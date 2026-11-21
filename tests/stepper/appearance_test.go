package stepper_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/stepper"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestStepperRunningArcPaintsWithoutRebuilding(t *testing.T) {
	for _, style := range []stepper.StepperStyle{stepper.StepperNumbers, stepper.StepperIcons, stepper.StepperDots} {
		for _, reduced := range []bool{false, true} {
			builds := 0
			items := []stepper.StepItem{{ID: "run", Title: "Running", State: status.StatusRunning}}
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				stepper.Stepper(c, items, stepper.StepperOptions{Style: style, ReduceMotion: reduced})
			}, 300, 100)
			before := builds
			pixels := bytes.Clone(tt.Image().Pix)
			tt.Advance(300 * time.Millisecond)
			if builds != before || bytes.Equal(pixels, tt.Image().Pix) || items[0].State != status.StatusRunning {
				t.Fatalf("style=%v reduced=%v: orbit stopped, rebuilt or changed supplied facts", style, reduced)
			}
			if _, ok := tt.AccessByRole(ui.RoleProgress, "加载中"); ok {
				t.Fatal("decorative spinner announced a second status")
			}
			tt.SetWindowActive(false)
			tt.Advance(time.Second)
			pixels = bytes.Clone(tt.Image().Pix)
			tt.Advance(time.Second)
			if tt.FramePending() || !bytes.Equal(pixels, tt.Image().Pix) {
				t.Fatal("inactive stepper kept painting")
			}
			items[0].State = status.StatusDone
			tt.SetWindowActive(true)
			tt.Frame()
			tt.Advance(time.Second)
			before = builds
			pixels = bytes.Clone(tt.Image().Pix)
			tt.Advance(time.Second)
			if builds != before || tt.FramePending() || !bytes.Equal(pixels, tt.Image().Pix) {
				t.Fatal("completed stepper did not settle")
			}
		}
	}
}

func TestStepperAndChecklistsShareTaskMarkers(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, phase := range []struct {
			state status.StatusState
			todo  checklist.TodoStatus
			name  string
		}{
			{status.StatusPending, checklist.TodoPending, "Task，等待中"},
			{status.StatusRunning, checklist.TodoInProgress, "Task，处理中"},
			{status.StatusDone, checklist.TodoCompleted, "Task，已完成"},
		} {
			var rect ui.Rect
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(dark))
				ui.Column(c).Width(300).Gap(20).Children(func() {
					rect = status.TaskMarker(c, status.TaskMarkerOptions{State: phase.state}).Bounds()
					stepper.Stepper(c, []stepper.StepItem{{ID: "task", Title: "Task", State: phase.state}}, stepper.StepperOptions{Style: stepper.StepperIcons})
					checklist.TaskChecklist(c, checklist.TaskChecklistOptions{Title: "Checklist", Items: []checklist.TaskChecklistItem{{ID: "task", Title: "Task", State: phase.state}}})
					checklist.TodoList(c, checklist.TodoOptions{Items: []checklist.TodoItem{{ID: "task", Title: "Todo", Status: phase.todo}}})
				})
			}, 320, 400)
			if phase.state == status.StatusRunning {
				// Compare the four arcs at a fixed point in the spinner's orbit.
				// The tester starts at wall time and Advance may end between paints.
				const orbit = 1200 * time.Millisecond
				tt.Advance(orbit - time.Duration(tt.Now().UnixNano()%int64(orbit)))
				tt.Frame()
			} else {
				tt.Advance(300 * time.Millisecond)
			}
			pixels := tt.Image()

			crop := func(x, y float32) []byte {
				var data []byte
				for row := range 16 {
					for col := range 16 {
						p := pixels.RGBAAt(int(x)+col, int(y)+row)
						data = append(data, p.R, p.G, p.B, p.A)
					}
				}
				return data
			}
			want := crop(rect.X, rect.Y)
			step, ok := tt.AccessByRole(ui.RoleListItem, phase.name)
			if !ok || !bytes.Equal(want, crop(step.Bounds.X+6, step.Bounds.Y+(button.Medium.Height()-16)/2)) {
				t.Fatalf("dark=%v phase=%v: Stepper mark differs from shared task marker: ref=%v step=%v", dark, phase.state, rect, step.Bounds)
			}
			row, ok := tt.AccessByRole(ui.RoleStatus, phase.name)
			if !ok || !bytes.Equal(want, crop(row.Bounds.X, row.Bounds.Y+6)) {
				t.Fatalf("dark=%v phase=%v: Checklist mark differs from shared task marker", dark, phase.state)
			}
			todoName := "Todo，待办"
			switch phase.todo {
			case checklist.TodoInProgress:
				todoName = "Todo，进行中"
			case checklist.TodoCompleted:
				todoName = "Todo，已完成"
			}
			todo, ok := tt.AccessByRole(ui.RoleListItem, todoName)
			if !ok || !bytes.Equal(want, crop(todo.Bounds.X, todo.Bounds.Y+9)) {
				t.Fatalf("dark=%v phase=%v: Todo mark differs: %+v", dark, phase.state, todo)
			}
			saveStepperEvidence(t, phase.name+map[bool]string{true: "-dark", false: "-light"}[dark], pixels)

		}
	}
}

func saveStepperEvidence(t *testing.T, name string, img *image.RGBA) {
	t.Helper()
	if dir := os.Getenv("MILA_STEPPER_EVIDENCE"); dir != "" {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
	}
}

func TestStepperDotStatusColors(t *testing.T) {
	for _, o := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight}, {Mode: theme.AppearanceDark}, {Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		name := string(o.Mode)
		if o.HighContrast {
			name += "-high-contrast"
		}
		t.Run(name, func(t *testing.T) {
			a := theme.NewAppearance(o)
			tok := theme.TokensForAppearance(a)
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(a.Theme)
				ui.Column(c).Fill().Padding(16).Children(func() {
					stepper.Stepper(c, []stepper.StepItem{
						{ID: "done", Title: "Done", State: status.StatusDone},
						{ID: "failed", Title: "Failed", State: status.StatusFailed},
					}, stepper.StepperOptions{Style: stepper.StepperDots, Vertical: true})
				})
			}, 320, 220)
			tt.SetLocale("en")
			for _, item := range []struct {
				name string
				mark ui.Color
			}{
				{"Done, Completed", tok.Status.Success.Mark},
				{"Failed, Failed", tok.Status.Danger.Mark},
			} {
				node, ok := tt.AccessByRole(ui.RoleListItem, item.name)
				if !ok {
					t.Fatalf("missing %q status: %v", item.name, tt.Texts())
				}
				r := node.Bounds
				p := tt.Image().RGBAAt(int(r.X+14), int(r.Y+button.Medium.Height()/2))
				want := color.RGBA{R: item.mark.R, G: item.mark.G, B: item.mark.B, A: 255}
				if p != want {
					t.Errorf("%s marker = %v, want %v", item.name, p, want)
				}
			}
		})
	}
}
