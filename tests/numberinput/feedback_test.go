package numberinput_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/numberinput"
)

func TestStepLimitFeedback(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		mounted, locked, disabled := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
		value := ui.NewSignal("1")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(260)).Disabled(disabled).Children(func() {
				ui.Show(mounted, func() {
					numberinput.NumberInput(value, numberinput.NumberOptions{Min: "0", Max: "2", ReadOnly: locked.Get})
				})
			})
		}, testkit.WithSize(300, 100), testkit.WithReduceMotion(reduce))
		h.SetLocale("en")
		for _, name := range []string{"Increase", "Decrease"} {
			h.MustClick(name)
			h.SettleFrames(40)
			atLimit := value.Peek()
			for _, lock := range []*ui.Signal[bool]{nil, locked, disabled} {
				if lock != nil {
					lock.Set(true)
				}
				h.SettleFrames(4)
				r := h.MustAccessByRole(ui.RoleButton, name).Bounds
				h.ClickAt(r.Center())
				h.SettleFrames(2)
				mid := h.Image()
				h.SettleFrames(24)
				if value.Peek() != atLimit || testkit.ImagesEqual(mid, h.Image()) != (reduce || lock != nil) {
					t.Fatalf("%s limit feedback, reduced=%t locked=%t value=%q", name, reduce, lock != nil, value.Peek())
				}
				if lock != nil {
					lock.Set(false)
				}
			}
			value.Set("1")
			h.SettleFrames(40)
		}
		h.AssertZeroIdleRepaints(100)
		h.MustClick("Increase")
		h.AssertCleanUnmount(mounted)
	}
}
