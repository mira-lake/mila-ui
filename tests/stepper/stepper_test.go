package stepper_test

import (
	"reflect"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/stepper"
)

func TestStepperStateOriginalIDUpdatesAndAtomicReplace(t *testing.T) {
	var model stepper.State
	source := []stepper.StepItem{
		{ID: "login", Title: "Same", State: status.StatusDone},
		{ID: "verify", Title: "Same", State: status.StatusPending},
	}
	if err := model.Replace(source, "verify"); err != nil {
		t.Fatal(err)
	}
	source[0].Title = "source changed"
	if model.Items[0].Title != "Same" {
		t.Fatal("adopted slice aliases producer")
	}
	if !model.Update("verify", status.StatusRunning, "checking") || model.Items[0].State != status.StatusDone || model.CurrentID != "verify" {
		t.Fatal("update lost original target")
	}
	before := append([]stepper.StepItem(nil), model.Items...)
	if model.Update("Same", status.StatusDone, "") || model.SetCurrent("missing") || !reflect.DeepEqual(before, model.Items) || model.CurrentID != "verify" {
		t.Fatal("missing ID altered another step")
	}
	for _, bad := range [][]stepper.StepItem{{{ID: ""}}, {{ID: "a"}, {ID: "a"}}} {
		if model.Replace(bad, "") == nil || !reflect.DeepEqual(before, model.Items) || model.CurrentID != "verify" {
			t.Fatal("invalid replacement partially applied")
		}
	}
	if model.Replace([]stepper.StepItem{{ID: "new"}}, "missing") == nil || !reflect.DeepEqual(before, model.Items) {
		t.Fatal("invalid current snapshot partially applied")
	}
	if !model.SetCurrent("login") || model.Items[1].State != status.StatusRunning {
		t.Fatal("viewing changed completion")
	}
	model.Update("verify", status.StatusFailed, "failure")
	if model.CurrentID != "login" {
		t.Fatal("status update moved current step")
	}
	model.Update("verify", status.State(255), "")
	if model.Items[1].Detail != "" {
		t.Fatal("explicit detail clear")
	}
	if err := model.Replace([]stepper.StepItem{model.Items[1], model.Items[0]}, "verify"); err != nil {
		t.Fatal(err)
	}
	if model.Items[0].ID != "verify" || model.Items[0].State != status.State(255) {
		t.Fatal("reorder changed facts")
	}
	if !model.SetCurrent("") {
		t.Fatal("clear current")
	}
	if err := model.Replace(nil, ""); err != nil || len(model.Items) != 0 {
		t.Fatal("clear snapshot")
	}
}

func TestStepperReadOnlyFactsAndNativeSelection(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		model := stepper.State{
			Items: []stepper.StepItem{
				{ID: "login", Title: "Login", State: status.StatusDone},
				{ID: "verify", Title: "Verification", State: status.StatusRunning, Icon: icons.BadgeCheck()},
				{ID: "pay", Title: "Pay", State: status.StatusPending, Disabled: true},
			},
			CurrentID: "verify",
		}
		interactive := ui.NewSignal(false)
		disabled := ui.NewSignal(false)
		selected := ""
		calls := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
				ui.Button("Before")
				stepper.Stepper(model.StepItems, stepper.Options{
					Vertical:      vertical,
					Style:         stepper.StepperIcons,
					CurrentIDFunc: model.Current,
					ReduceMotion:  true,
					DisabledFunc:  disabled.Get,
					OnSelectFunc: func() func(string) {
						if !interactive.Get() {
							return nil
						}
						return func(id string) {
							selected = id
							calls++
						}
					},
				})
				ui.Button("After")
			})
		}, testkit.WithSize(900, 600))
		h.SettleFrames(2)
		if _, ok := h.AccessByRole(ui.RoleList, "步骤进度"); !ok {
			t.Fatal("native list missing")
		}
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyTab)
		if !h.Focused("After") {
			t.Fatal("read-only steps took a Tab stop")
		}
		if calls != 0 {
			t.Fatal("render dispatched work")
		}
		interactive.Set(true)
		h.SettleFrames(2)
		h.MustClick("Login")
		if selected != "login" || calls != 1 || model.CurrentID != "verify" || model.Items[1].State != status.StatusRunning {
			t.Fatalf("selection changed facts: selected=%q calls=%d current=%q", selected, calls, model.CurrentID)
		}
		h.Key(0, ui.KeyTab)
		if !h.Focused("Verification") {
			t.Fatal("native Tab navigation")
		}
		h.Key(0, ui.KeySpace)
		if calls != 2 || selected != "verify" {
			t.Fatalf("native Space activation: calls=%d selected=%q", calls, selected)
		}
		_ = h.Click("Pay")
		if calls != 2 {
			t.Fatal("disabled step selected")
		}
		a, ok := h.AccessByRole(ui.RoleButton, "Verification")
		if !ok || a.Current != ui.CurrentStep {
			t.Fatalf("current-step metadata: ok=%v a=%+v", ok, a)
		}
		disabled.Set(true)
		h.Frame()
		_ = h.Click("Login")
		h.Key(0, ui.KeyEnter)
		if calls != 2 {
			t.Fatal("disabled group selected")
		}
	}
}

func TestStepperHostChangesUnknownAndNarrowGeometry(t *testing.T) {
	for _, style := range []stepper.Style{stepper.StepperNumbers, stepper.StepperIcons, stepper.StepperDots} {
		for _, vertical := range []bool{false, true} {
			var model stepper.State
			if err := model.Replace([]stepper.StepItem{
				{ID: "one", Title: strings.Repeat("原始步骤 ", 8), State: status.StatusDone, Icon: icons.UserRound()},
				{ID: "two", Title: "Inspect", Detail: "Check original target", State: status.StatusPending},
			}, "two"); err != nil {
				t.Fatal(err)
			}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
					stepper.Stepper(model.StepItems, stepper.Options{
						CurrentIDFunc: model.Current,
						Style:         style,
						Vertical:      vertical,
						ReduceMotion:  true,
					})
				})
			}, testkit.WithSize(390, 844))
			h.SettleFrames(2)
			model.Update("two", status.StatusFailed, "New failure detail")
			h.SettleFrames(2)
			if !h.HasText("New failure detail") {
				t.Fatal("failed update did not reach original step")
			}
			model.Update("two", status.State(255), "")
			h.SettleFrames(2)
			a, ok := h.AccessByRole(ui.RoleListItem, "Inspect，状态未知")
			if !ok || a.Current != ui.CurrentStep {
				t.Fatalf("unknown state/current facts: ok=%v %+v", ok, a)
			}
			h.SetLocale("en")
			h.SetDirection(ui.RightToLeft)
			h.Advance(time.Second)
			h.AssertBudget("settled-static", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
				h.Advance(time.Second)
			})
			if h.FrameRequested() || h.Animating() || h.Timers() != 0 {
				t.Fatalf("reduced/static stepper did not settle: frame=%v anim=%v timers=%d", h.FrameRequested(), h.Animating(), h.Timers())
			}
		}
	}
}

func TestStepperBelowLabelsShareAvailableWidth(t *testing.T) {
	for _, width := range []float32{890, 390} {
		items := []stepper.StepItem{
			{ID: "one", Title: "Login", Detail: "Sign into your account"},
			{ID: "two", Title: "Verify", Detail: "Check account ownership"},
			{ID: "three", Title: "Pay", Detail: "Choose a payment method"},
			{ID: "four", Title: "Finish", Detail: "Confirm the action and next steps."},
		}
		h := testkit.New(t, func() {
			stepper.Stepper(items, stepper.Options{LabelsBelow: true, ReduceMotion: true})
		}, testkit.WithSize(width, 400))
		h.SettleFrames(2)
		first, okFirst := h.AccessByRole(ui.RoleListItem, "Login，状态未知")
		if !okFirst || first.Bounds.W <= 0 {
			t.Fatalf("width=%v first=%v ok=%v", width, first.Bounds, okFirst)
		}
		if width == 390 {
			h.Scroll(ui.Point{X: 100, Y: 20}, 400, 0)
			h.Frame()
		}
		last, ok := h.AccessByRole(ui.RoleListItem, "Finish，状态未知")
		if !ok || last.Bounds.W != first.Bounds.W {
			t.Fatalf("width=%v first=%v last=%v ok=%v", width, first.Bounds, last.Bounds, ok)
		}
		if width == 890 && last.Bounds.X+last.Bounds.W > width+1 {
			t.Fatalf("last step clipped at desktop width: %v", last.Bounds)
		}
	}
}
