package stepper_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/stepper"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestStepperStateOriginalIDUpdatesAndAtomicReplace(t *testing.T) {
	var model stepper.StepperState
	source := []stepper.StepItem{{ID: "login", Title: "Same", State: status.StatusDone}, {ID: "verify", Title: "Same", State: status.StatusPending}}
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
	model.Update("verify", status.StatusState(255), "")
	if model.Items[1].Detail != "" {
		t.Fatal("explicit detail clear")
	}
	if err := model.Replace([]stepper.StepItem{model.Items[1], model.Items[0]}, "verify"); err != nil {
		t.Fatal(err)
	}
	if model.Items[0].ID != "verify" || model.Items[0].State != status.StatusState(255) {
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
		model := stepper.StepperState{Items: []stepper.StepItem{{ID: "login", Title: "Login", State: status.StatusDone}, {ID: "verify", Title: "Verification", State: status.StatusRunning, Icon: icons.BadgeCheck()}, {ID: "pay", Title: "Pay", State: status.StatusPending, Disabled: true}}, CurrentID: "verify"}
		interactive, disabled := false, false
		selected := ""
		calls := 0
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(12).Children(func() {
				ui.Button(c, "Before")
				o := stepper.StepperOptions{Vertical: vertical, Style: stepper.StepperIcons, CurrentID: model.CurrentID, ReduceMotion: true, Disabled: disabled}
				if interactive {
					o.OnSelect = func(id string) { selected = id; calls++ }
				}
				stepper.Stepper(c, model.Items, o)
				ui.Button(c, "After")
			})
		}, 900, 600)
		if _, ok := tt.AccessByRole(ui.RoleList, "步骤进度"); !ok {
			t.Fatal("native list missing")
		}
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("After") {
			t.Fatal("read-only steps took a Tab stop")
		}
		if calls != 0 {
			t.Fatal("render dispatched work")
		}
		interactive = true
		tt.Frame()
		if err := tt.Click("Login"); err != nil {
			t.Fatal(err)
		}
		if selected != "login" || calls != 1 || model.CurrentID != "verify" || model.Items[1].State != status.StatusRunning {
			t.Fatal("selection changed facts")
		}
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("Verification") {
			t.Fatal("native Tab navigation")
		}
		tt.Key(0, ui.KeySpace)
		if calls != 2 || selected != "verify" {
			t.Fatal("native Space activation")
		}
		tt.Click("Pay")
		if calls != 2 {
			t.Fatal("disabled step selected")
		}
		a, ok := tt.AccessByRole(ui.RoleButton, "Verification")
		if !ok || a.Current != ui.CurrentStep {
			t.Fatal("current-step metadata")
		}
		disabled = true
		tt.Frame()
		tt.Click("Login")
		tt.Key(0, ui.KeyEnter)
		if calls != 2 {
			t.Fatal("disabled group selected")
		}
	}
}
func TestStepperHostChangesUnknownAndNarrowGeometry(t *testing.T) {
	for _, style := range []stepper.StepperStyle{stepper.StepperNumbers, stepper.StepperIcons, stepper.StepperDots} {
		for _, vertical := range []bool{false, true} {
			var model stepper.StepperState
			model.Replace([]stepper.StepItem{{ID: "one", Title: strings.Repeat("原始步骤 ", 8), State: status.StatusDone, Icon: icons.UserRound()}, {ID: "two", Title: "Inspect", Detail: "Check original target", State: status.StatusPending}}, "two")
			builds := 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				ui.Column(c).Fill().Padding(12).Children(func() {
					stepper.Stepper(c, model.Items, stepper.StepperOptions{CurrentID: model.CurrentID, Style: style, Vertical: vertical, ReduceMotion: true})
				})
			}, 390, 844)
			model.Update("two", status.StatusFailed, "New failure detail")
			tt.Frame()
			if !tt.HasText("New failure detail") {
				t.Fatal("failed update did not reach original step")
			}
			model.Update("two", status.StatusState(255), "")
			tt.Frame()
			a, ok := tt.AccessByRole(ui.RoleListItem, "Inspect，状态未知")
			if !ok || a.Current != ui.CurrentStep {
				t.Fatalf("unknown state/current facts: %+v", a)
			}
			tt.SetLocale("en")
			tt.SetDirection(ui.RightToLeft)
			tt.Advance(time.Second)
			before := builds
			tt.Advance(time.Second)
			if builds != before || tt.FramePending() {
				t.Fatal("reduced/static stepper does not settle")
			}
		}
	}
}

func TestStepperBelowLabelsShareAvailableWidth(t *testing.T) {
	for _, width := range []int{890, 390} {
		items := []stepper.StepItem{
			{ID: "one", Title: "Login", Detail: "Sign into your account"},
			{ID: "two", Title: "Verify", Detail: "Check account ownership"},
			{ID: "three", Title: "Pay", Detail: "Choose a payment method"},
			{ID: "four", Title: "Finish", Detail: "Confirm the action and next steps."},
		}
		tt := ui.NewTester(func(c *ui.Context) {
			stepper.Stepper(c, items, stepper.StepperOptions{LabelsBelow: true, ReduceMotion: true})
		}, width, 400)
		first, _ := tt.AccessByRole(ui.RoleListItem, "Login，状态未知")
		last, ok := tt.AccessByRole(ui.RoleListItem, "Finish，状态未知")
		if !ok || first.Bounds.W <= 0 || last.Bounds.W != first.Bounds.W {
			t.Fatalf("width=%d first=%v last=%v ok=%v", width, first.Bounds, last.Bounds, ok)
		}
		if width == 890 && last.Bounds.X+last.Bounds.W > float32(width)+1 {
			t.Fatalf("last step clipped at desktop width: %v", last.Bounds)
		}
	}
}
