package badge_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBadgeBoxExitDoesNotRemountIndicatorSubtree(t *testing.T) {
	measure := func(decorative bool) float64 {
		count := ui.NewSignal(5)
		tt := testkit.New(t, func() {
			ui.Box().Style(s.Padding(24)).Children(func() {
				badge.Box(count.Get, badge.Options{Decorative: decorative}, func() {
					ui.Box().Style(s.Width(40), s.Height(40))
				})
			})
		}, testkit.WithSize(200, 120), testkit.WithMode(theme.AppearanceLight))
		tt.Frame()
		tt.Frame()
		// Measure full enter/exit oscillation without settling to 0 so ui.Show stays
		// mounted throughout; remounting inside mount.KeyedInt spikes allocations.
		step := 0
		return testing.AllocsPerRun(10, func() {
			step++
			if step%2 == 1 {
				count.Set(0)
			} else {
				count.Set(5)
			}
			tt.Advance(16 * time.Millisecond)
		})
	}
	decorAllocs := measure(true)
	nonDecorAllocs := measure(false)
	t.Logf("badge.Box exit/reenter allocs: decorative=%g nonDecorative=%g", decorAllocs, nonDecorAllocs)
	if nonDecorAllocs > decorAllocs+20 {
		t.Fatalf("non-decorative badge.Box remounted indicator subtree on exit: decorative=%g nonDecorative=%g", decorAllocs, nonDecorAllocs)
	}
}
