package goal_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/goal"
)

func TestGoalIdleAndUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	var state goal.State
	h := testkit.New(t, func() {
		ui.Show(mounted, func() {
			goal.Popover(&state, goal.Options{Status: testkit.Fixed(goal.Active), Title: prop.Str("Review changes")})
		})
	}, testkit.WithSize(640, 480))
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
