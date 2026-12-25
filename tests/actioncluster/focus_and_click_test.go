package actioncluster_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/actioncluster"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestClusterOverlayItemMidPressDisableResurrectionBlocked(t *testing.T) {
	open := ui.NewSignal(true)
	itemDis := ui.NewSignal(false)
	activated := 0
	items := func() []actioncluster.Item {
		return []actioncluster.Item{
			{
				ID:       "run",
				Label:    "Run Task",
				Disabled: itemDis.Get(),
				OnAction: func() { activated++ },
			},
		}
	}

	tt := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(120)).Children(func() {
			actioncluster.Cluster(open, items, actioncluster.Options{
				Label: prop.Str("Quick Actions"),
			})
		})
	}, testkit.WithSize(520, 360), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.Frame()

	btn := tt.MustFind("Run Task").Center()
	tt.Press(btn, 0)
	itemDis.Set(true)
	tt.Frame()
	itemDis.Set(false)
	tt.Frame()
	tt.Release(btn)
	tt.Frame()

	if activated != 0 {
		t.Fatalf("cluster item activated on release after being disabled and re-enabled mid-press: activated=%d", activated)
	}
}

func TestClusterTriggerHitSlopReleaseOpens(t *testing.T) {
	open := ui.NewSignal(false)
	items := []actioncluster.Item{
		{ID: "run", Label: "Run Task"},
	}

	tt := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(120)).Children(func() {
			actioncluster.Cluster(open, items, actioncluster.Options{
				Label: prop.Str("Quick Actions"),
			}).Style(s.HitSlop(12))
		})
	}, testkit.WithSize(520, 360), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.Frame()

	r := tt.MustFind("Quick Actions")
	center := r.Center()
	inSlop := ui.Point{X: r.X + r.W + 6, Y: center.Y}

	// Releasing inside s.HitSlop outside the trigger's layout box must still open.
	tt.Press(center, 0)
	tt.MoveTo(inSlop)
	tt.Release(inSlop)
	tt.Frame()

	if !open.Peek() {
		t.Fatal("Cluster trigger rejected a primary release inside HitSlop beyond its layout box")
	}
}

func TestClusterNaNOrbitMatchesDefaultLayout(t *testing.T) {
	measure := func(orbit float32) ui.Rect {
		open := ui.NewSignal(true)
		tt := testkit.New(t, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(120)).Children(func() {
				actioncluster.Cluster(open, []actioncluster.Item{
					{ID: "a", Label: "Alpha"},
					{ID: "b", Label: "Beta"},
				}, actioncluster.Options{
					Label: prop.Str("Quick Actions"),
					Orbit: orbit,
				})
			})
		}, testkit.WithSize(420, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt.Frame()
		return tt.MustFind("Alpha")
	}

	def := measure(0)
	nan := measure(float32(math.NaN()))
	if nan != def {
		t.Fatalf("NaN orbit layout=%v, want default %v", nan, def)
	}
}
