package terrain_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/terrain"
)

func TestTerrainZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	st := terrainFixture(t)
	st.SetSelected("hour-37")

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			ui.Show(mounted, func() {
				terrain.ActivityTerrain(st, terrain.ActivityTerrainOptions{
					Unit:        prop.Str("runs"),
					ShowSummary: true,
					Height:      320,
					OnSelect:    func(terrain.TerrainHour) {},
				}).Key("terrain-idle")
			})
		})
	}, testkit.WithSize(780, 520))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Toggle top-view camera transition and change selected hour, then verify camera settles cleanly.
	st.SetTopView(true)
	st.SetSelected("hour-84")
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Return to isometric camera and verify zero idle repaints before unmount.
	st.SetTopView(false)
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
