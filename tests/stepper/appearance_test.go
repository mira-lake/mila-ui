package stepper_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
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
	"github.com/mira-lake/mila-ui/x/todo"
)

func TestStepperRunningArcPaintsWithoutRebuilding(t *testing.T) {
	for _, style := range []stepper.Style{stepper.Numbers, stepper.Icons, stepper.Dots} {
		for _, reduced := range []bool{false, true} {
			items := ui.NewSignalFunc([]stepper.StepItem{{ID: "run", Title: "Running", State: status.Running}}, slices.Equal)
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
				if bytes.Equal(pixels, h.Image().Pix) || items.Peek()[0].State != status.Running {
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
			items.Set([]stepper.StepItem{{ID: "run", Title: "Running", State: status.Done}})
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
			todo  todo.Status
			name  string
		}{
			{status.Pending, todo.Pending, "Task，等待中"},
			{status.Running, todo.InProgress, "Task，处理中"},
			{status.Done, todo.Completed, "Task，已完成"},
		} {
			refY := ui.NewSignal([3]float32{})
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(300), s.Gap(20)).Children(func() {
					// Match each marker's fractional origin so antialiasing is identical.
					for i := range 3 {
						status.TaskMarker(func() status.State { return phase.state }, status.TaskMarkerOptions{}).Style(
							s.Position(s.Absolute), s.Left(300), s.Top(func() float32 { return refY.Get()[i] }))
					}
					stepper.Stepper([]stepper.StepItem{{ID: "task", Title: "Task", State: phase.state}}, stepper.Options{Style: stepper.Icons})
					checklist.TaskChecklist([]checklist.TaskChecklistItem{{ID: "task", Title: "Task", State: phase.state}}, checklist.TaskChecklistOptions{Title: prop.Str("Checklist")})
					todo.List([]todo.Item{{ID: "task", Title: "Todo", Status: phase.todo}}, todo.Options{})
				})
			}, testkit.WithSize(320, 400), testkit.WithMode(mode))
			h.SettleFrames(2)
			todoName := "Todo，待办"
			switch phase.todo {
			case todo.InProgress:
				todoName = "Todo，进行中"
			case todo.Completed:
				todoName = "Todo，已完成"
			}
			step := h.MustAccessByRole(ui.RoleListItem, phase.name).Bounds
			row := h.MustAccessByRole(ui.RoleStatus, phase.name).Bounds
			item := h.MustAccessByRole(ui.RoleListItem, todoName).Bounds
			positions := [3]ui.Point{
				{X: step.X + 6, Y: step.Y + (button.Medium.Height()-status.TaskMarkerSize)/2},
				{X: row.X, Y: row.Y + 6},
				{X: item.X, Y: item.Y + 9},
			}
			refY.Set([3]float32{positions[0].Y, positions[1].Y, positions[2].Y})
			if phase.state == status.Running {
				const orbit = 1200 * time.Millisecond
				h.Advance(orbit - time.Duration(h.Now().UnixNano()%int64(orbit)))
				h.Frame()
			} else {
				h.Advance(300 * time.Millisecond)
			}

			pixels := h.Image()
			for i, pos := range positions {
				y := int(math.Round(float64(pos.Y)))
				x := int(math.Round(float64(pos.X)))
				for dy := range int(status.TaskMarkerSize) {
					for dx := range int(status.TaskMarkerSize) {
						if pixels.RGBAAt(x+dx, y+dy) != pixels.RGBAAt(300+dx, y+dy) {
							t.Fatalf("mode=%v phase=%v: %s differs from shared marker at %d,%d", mode, phase.state, []string{"Stepper", "Checklist", "Todo"}[i], dx, dy)
						}
					}
				}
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
						{ID: "done", Title: "Done", State: status.Done},
						{ID: "failed", Title: "Failed", State: status.Failed},
					}, stepper.Options{Style: stepper.Dots, Vertical: true})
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
