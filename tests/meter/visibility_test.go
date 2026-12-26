package meter_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestUsageMeterPinnedHighlightSurvivesClipping(t *testing.T) {
	o := usageMotionOptions()
	scroll := ui.NewScrollState()
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Button("Outside")
			ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.Basis(0), s.MinHeight(0)).TrackScroll(scroll).Scrollbars(false).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.NoShrink(true)).Children(func() { meter.UsageMeter(6.0, 10.0, o) })
				ui.Box().Style(s.Height(400), s.NoShrink(true))
			})
		})
	}, testkit.WithSize(420, 240), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	tt.Frame()
	node, ok := tt.AccessByRole(ui.RoleMeter, "")
	if !ok {
		t.Fatal("missing usage track")
	}
	b := node.Bounds
	x, y := b.X+b.W*.5, b.Y+b.H/2
	initial := testkit.UsagePixel(tt.Image(), x, y)
	for _, name := range []string{"Documents, 4.0 GB", "Outside"} {
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
	}
	tt.MoveTo(ui.Point{X: 419, Y: 239})
	tt.Advance(time.Second)
	pinned := testkit.UsagePixel(tt.Image(), x, y)
	if initial == pinned || !tt.HasText("Documents · 占额度 40.0%") {
		t.Fatal("pin did not dim the other segment")
	}
	scroll.ScrollTo(0, scroll.MaxY())
	tt.Frame()
	if testkit.HasPendingWork(tt) || testkit.UsagePixel(tt.Image(), x, y) == pinned {
		t.Fatal("pinned track did not scroll out of view at rest")
	}
	scroll.ScrollTo(0, 0)
	tt.Frame()
	if testkit.HasPendingWork(tt) || testkit.UsagePixel(tt.Image(), x, y) != pinned || !tt.HasText("Documents · 占额度 40.0%") {
		t.Fatal("pinned highlight did not return at its settled opacity")
	}
}

func TestMeterUpdatesSettleWhileUnavailable(t *testing.T) {
	for _, form := range []string{"usage", "bar", "reading", "capacity reading"} {
		t.Run(form, func(t *testing.T) {
			used := ui.NewSignal(318400.0)
			testkit.AssertMeterAvailability(t, func() {
				switch form {
				case "usage":
					meter.UsageMeter(used, 475000.0, meter.UsageMeterOptions{})
				case "reading":
					meter.ReadingRow(used, 475000.0, meter.ReadingRowOptions{})
				case "bar":
					meter.CapacityBar(used, 475000.0, meter.CapacityBarOptions{})
				case "capacity reading":
					meter.CapacityReading(used, 475000.0, meter.CapacityReadingOptions{})
				}
			}, func() {
				if used.Peek() == 318400 {
					used.Set(122000)
				} else {
					used.Set(318400)
				}
			})
		})
	}
}
