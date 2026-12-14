package stepper_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/stepper"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestStepperRunningArcPaintsWithoutRebuilding(t *testing.T) {
	for _, style := range []stepper.Style{stepper.StepperNumbers, stepper.StepperIcons, stepper.StepperDots} {
		for _, reduced := range []bool{false, true} {
			items := ui.NewSignalFunc([]stepper.StepItem{{ID: "run", Title: "Running", State: status.StatusRunning}}, slices.Equal)
			h := testkit.New(t, func() {
				stepper.Stepper(items, stepper.Options{Style: style})
			}, testkit.WithSize(300, 100), testkit.WithReduceMotion(reduced))
			h.SettleFrames(2)
			pixels := bytes.Clone(h.Image().Pix)
			h.AssertBudget("running-orbit", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
				h.Advance(300 * time.Millisecond)
			})
			if reduced {
				if !bytes.Equal(pixels, h.Image().Pix) || h.Timers() != 0 || h.FrameRequested() {
					t.Fatalf("style=%v reduced=true: expected static mark with zero timers/frames, timers=%d frame=%v", style, h.Timers(), h.FrameRequested())
				}
			} else {
				if bytes.Equal(pixels, h.Image().Pix) || items.Peek()[0].State != status.StatusRunning {
					t.Fatalf("style=%v reduced=false: orbit stopped or changed supplied facts", style)
				}
			}
			if _, ok := h.AccessByRole(ui.RoleProgress, "加载中"); ok {
				t.Fatal("decorative spinner announced a second status")
			}
			h.SetWindowActive(false)
			h.Advance(time.Second)
			pixels = bytes.Clone(h.Image().Pix)
			h.Advance(time.Second)
			if h.FrameRequested() || h.Timers() != 0 || !bytes.Equal(pixels, h.Image().Pix) {
				t.Fatalf("inactive stepper kept painting: frame=%v timers=%d", h.FrameRequested(), h.Timers())
			}
			items.Set([]stepper.StepItem{{ID: "run", Title: "Running", State: status.StatusDone}})
			h.SetWindowActive(true)
			h.Frame()
			h.Advance(time.Second)
			pixels = bytes.Clone(h.Image().Pix)
			h.AssertBudget("done-settled", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
				h.Advance(time.Second)
			})
			if h.FrameRequested() || h.Timers() != 0 || !bytes.Equal(pixels, h.Image().Pix) {
				t.Fatalf("completed stepper did not settle: frame=%v timers=%d", h.FrameRequested(), h.Timers())
			}
		}
	}
}

func TestStepperAndChecklistsShareTaskMarkers(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, phase := range []struct {
			state status.State
			todo  checklist.TodoStatus
			name  string
		}{
			{status.StatusPending, checklist.TodoPending, "Task，等待中"},
			{status.StatusRunning, checklist.TodoInProgress, "Task，处理中"},
			{status.StatusDone, checklist.TodoCompleted, "Task，已完成"},
		} {
			var markerEl ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(300), s.Gap(20)).Children(func() {
					markerEl = status.TaskMarker(func() status.State { return phase.state }, status.TaskMarkerOptions{})
					stepper.Stepper([]stepper.StepItem{{ID: "task", Title: "Task", State: phase.state}}, stepper.Options{Style: stepper.StepperIcons})
					checklist.TaskChecklist([]checklist.TaskChecklistItem{{ID: "task", Title: "Task", State: phase.state}}, checklist.TaskChecklistOptions{Title: prop.Str("Checklist")})
					checklist.TodoList([]checklist.TodoItem{{ID: "task", Title: "Todo", Status: phase.todo}}, checklist.TodoOptions{})
				})
			}, testkit.WithSize(320, 400), testkit.WithMode(mode))
			h.SettleFrames(2)
			if phase.state == status.StatusRunning {
				const orbit = 1200 * time.Millisecond
				h.Advance(orbit - time.Duration(h.Now().UnixNano()%int64(orbit)))
				h.Frame()
			} else {
				h.Advance(300 * time.Millisecond)
			}
			rect := markerEl.Bounds()
			pixels := h.Image()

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
			step, ok := h.AccessByRole(ui.RoleListItem, phase.name)
			if !ok || !bytes.Equal(want, crop(step.Bounds.X+6, step.Bounds.Y+(button.Medium.Height()-16)/2)) {
				t.Fatalf("mode=%v phase=%v: Stepper mark differs from shared task marker: ref=%v step=%v", mode, phase.state, rect, step.Bounds)
			}
			row, ok := h.AccessByRole(ui.RoleStatus, phase.name)
			if !ok || !bytes.Equal(want, crop(row.Bounds.X, row.Bounds.Y+6)) {
				t.Fatalf("mode=%v phase=%v: Checklist mark differs from shared task marker", mode, phase.state)
			}
			todoName := "Todo，待办"
			switch phase.todo {
			case checklist.TodoInProgress:
				todoName = "Todo，进行中"
			case checklist.TodoCompleted:
				todoName = "Todo，已完成"
			}
			todo, ok := h.AccessByRole(ui.RoleListItem, todoName)
			if !ok || !bytes.Equal(want, crop(todo.Bounds.X, todo.Bounds.Y+9)) {
				t.Fatalf("mode=%v phase=%v: Todo mark differs: %+v", mode, phase.state, todo)
			}
			saveStepperEvidence(t, phase.name+"-"+string(mode), pixels)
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
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		name := string(o.Mode)
		if o.HighContrast {
			name += "-high-contrast"
		}
		t.Run(name, func(t *testing.T) {
			tok := theme.ResolveOptions(o, false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
					stepper.Stepper([]stepper.StepItem{
						{ID: "done", Title: "Done", State: status.StatusDone},
						{ID: "failed", Title: "Failed", State: status.StatusFailed},
					}, stepper.Options{Style: stepper.StepperDots, Vertical: true})
				})
			}, testkit.WithSize(320, 220), testkit.WithAppearanceOptions(o))
			h.SetLocale("en")
			h.Frame()
			for _, item := range []struct {
				name string
				mark s.Color
			}{
				{"Done, Completed", tok.Status.Success.Mark},
				{"Failed, Failed", tok.Status.Danger.Mark},
			} {
				node, ok := h.AccessByRole(ui.RoleListItem, item.name)
				if !ok {
					t.Fatalf("missing %q status: %v", item.name, h.Texts())
				}
				r := node.Bounds
				p := h.Image().RGBAAt(int(r.X+14), int(r.Y+button.Medium.Height()/2))
				want := color.RGBA{R: item.mark.R, G: item.mark.G, B: item.mark.B, A: 255}
				if p != want {
					t.Errorf("%s marker = %v, want %v", item.name, p, want)
				}
			}
		})
	}
}
