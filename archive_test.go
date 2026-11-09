package mila

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestLifecycleActionsBySegment(t *testing.T) {
	for _, state := range []LifecycleState{LifecycleUnknown, LifecycleRunning, LifecycleSucceeded, LifecycleFailed} {
		t.Run(string(rune('A'+state)), func(t *testing.T) {
			retries, checks := 0, 0
			parts := []LifecyclePart{{ID: "segment", Name: "本家", Status: "caller status", Detail: "original target / rules", State: state, RetryLabel: "retry", CheckLabel: "check", Retry: func() { retries++ }, Check: func() { checks++ }}}
			tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(Theme(true)); LifecycleResults(c, "snapshot", parts) }, 390, 844)
			if state == LifecycleFailed {
				if err := tt.Click("retry"); err != nil {
					t.Fatal(err)
				}
			}
			if state == LifecycleUnknown {
				if err := tt.Click("check"); err != nil {
					t.Fatal(err)
				}
			}
			if state != LifecycleFailed && tt.HasText("retry") {
				t.Fatal("retry offered without explicit failure")
			}
			if state != LifecycleUnknown && tt.HasText("check") {
				t.Fatal("check offered outside unknown")
			}
			if retries+checks != 1 && (state == LifecycleFailed || state == LifecycleUnknown) {
				t.Fatal("intent not invoked")
			}
			if (state == LifecycleSucceeded || state == LifecycleRunning) && retries+checks != 0 {
				t.Fatal("successful or active segment repeated")
			}
		})
	}
}
