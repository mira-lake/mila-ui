package stepper_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/stepper"
)

// A host watch that disables a step from the same handler must block the
// activation that follows it.
func TestStepActivationWithPendingLock(t *testing.T) {
	var c *ui.Context
	locked := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	calls := 0
	h := testkit.New(t, func() {
		c = ui.Current()
		ui.Watch(locked.Get, func(v, _ bool) { disabled.Set(v) })
		stepper.Stepper(func() []stepper.StepItem {
			return []stepper.StepItem{{ID: "a", Title: "Alpha", Disabled: disabled.Get()}}
		}, stepper.Options{OnSelect: func(string) { calls++ }})
	}, testkit.WithSize(640, 260), testkit.WithReduceMotion(true))
	h.SettleFrames(2)
	if err := h.Focus("Alpha"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeySpace)
	if calls != 1 {
		t.Fatalf("control activation count = %d", calls)
	}
	c.Post(func() {
		locked.Set(true)
		h.Key(0, ui.KeySpace)
	})
	h.Frame()
	if calls != 1 {
		t.Fatalf("locked step activated, calls = %d", calls)
	}
}

func TestStepActivationAfterHostChange(t *testing.T) {
	for _, change := range []string{"unmount", "disable", "hide", "ignore"} {
		t.Run(change, func(t *testing.T) {
			var c *ui.Context
			locked, shown, off := ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(false)
			calls := 0
			h := testkit.New(t, func() {
				c = ui.Current()
				ui.Watch(locked.Get, func(v, _ bool) {
					if change == "unmount" {
						shown.Set(!v)
					} else {
						off.Set(v)
					}
				})
				host := ui.Column()
				switch change {
				case "hide":
					host.Hidden(off)
				case "ignore":
					host.IgnoreInput(off)
				default:
					host.Disabled(off)
				}
				host.Children(func() {
					ui.Show(shown, func() {
						stepper.Stepper([]stepper.StepItem{{ID: "a", Title: "Alpha"}}, stepper.Options{OnSelect: func(string) { calls++ }})
					})
				})
			}, testkit.WithSize(640, 260), testkit.WithReduceMotion(true))
			h.MustFocus("Alpha")
			c.Post(func() { locked.Set(true); h.Key(0, ui.KeyEnter) })
			h.Frame()
			if calls != 0 {
				t.Fatalf("step activated after %s", change)
			}
		})
	}
}
