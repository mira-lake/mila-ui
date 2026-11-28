package meter_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/meter"
)

func TestContextPercentUpdatesJustBeyondClip(t *testing.T) {
	v := windowSnapshot(false)
	y := float32(0)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(140, 32).Clip().Children(func() {
			meter.ContextPercent(c, v).Absolute().Top(y)
		})
	}, 300, 160)
	y = 33
	tt.Frame()
	v = windowSnapshot(true)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("fully clipped percentage started rolling")
	}
	y = 0
	tt.Frame()
	if tt.FramePending() || !tt.HasText("25.7%") {
		t.Fatal("returning to view did not present the current percentage at rest")
	}
	v = windowSnapshot(false)
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("visible percentage did not resume rolling on the next change")
	}
}

func TestUsageMeterPinnedHighlightSurvivesClipping(t *testing.T) {
	o := usageMotionOptions()
	var scroll ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			ui.Button(c, "Outside")
			ui.Scroll(c).Fill().TrackScroll(&scroll).Scrollbars(false).Children(func() {
				ui.Column(c).FillWidth().Shrink(0).Children(func() { meter.UsageMeter(c, o) })
				ui.Box(c).Height(400).Shrink(0)
			})
		})
	}, 420, 240)
	node, ok := tt.AccessByRole(ui.RoleMeter, "")
	if !ok {
		t.Fatal("missing usage track")
	}
	b := node.Bounds
	x, y := b.X+b.W*.5, b.Y+b.H/2
	initial := usagePixel(tt.Image(), x, y)
	for _, name := range []string{"Documents, 4.0 GB", "Outside"} {
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
	}
	tt.Move(419, 239)
	tt.Advance(time.Second)
	pinned := usagePixel(tt.Image(), x, y)
	if initial == pinned || !tt.HasText("Documents · 占额度 40.0%") {
		t.Fatal("pin did not dim the other segment")
	}
	scroll.Y = scroll.MaxY
	tt.Frame()
	if tt.FramePending() || usagePixel(tt.Image(), x, y) == pinned {
		t.Fatal("pinned track did not scroll out of view at rest")
	}
	scroll.Y = 0
	tt.Frame()
	if tt.FramePending() || usagePixel(tt.Image(), x, y) != pinned || !tt.HasText("Documents · 占额度 40.0%") {
		t.Fatal("pinned highlight did not return at its settled opacity")
	}
}

func TestMeterUpdatesSettleWhileUnavailable(t *testing.T) {
	for _, form := range []string{"ring", "percent", "window", "usage", "context usage", "bar", "reading", "capacity reading"} {
		t.Run(form, func(t *testing.T) {
			var disabled, lateDisabled, updated bool
			var scroll ui.ScrollState
			initial, next := windowSnapshot(false), windowSnapshot(true)
			tt := ui.NewTester(func(c *ui.Context) {
				v := initial
				if updated {
					v = next
				}
				ui.Scroll(c).Fill().TrackScroll(&scroll).Scrollbars(false).Children(func() {
					ui.Column(c).FillWidth().Shrink(0).Disabled(disabled).Children(func() {
						switch form {
						case "ring":
							meter.ContextRing(c, v)
						case "percent":
							meter.ContextPercent(c, v)
						case "window":
							meter.ContextWindow(c, v, meter.ContextWindowOptions{})
						case "usage":
							meter.UsageMeter(c, meter.UsageMeterOptions{Used: v.Used.Amount, Limit: v.Window.Amount})
						case "context usage":
							meter.ContextUsage(c, v, nil)
						case "reading":
							meter.ReadingRow(c, meter.ReadingRowOptions{Bar: meter.CapacityBarOptions{Value: v.Used.Amount, Capacity: v.Window.Amount}})
						case "bar":
							meter.CapacityBar(c, meter.CapacityBarOptions{Value: v.Used.Amount, Capacity: v.Window.Amount})
						case "capacity reading":
							meter.CapacityReading(c, meter.CapacityReadingOptions{Bar: meter.CapacityBarOptions{Value: v.Used.Amount, Capacity: v.Window.Amount}})
						}
					}).Disabled(disabled || lateDisabled)
					ui.Box(c).Height(600).Shrink(0)
				})
			}, 360, 500)
			change := func(state string, moving bool) {
				t.Helper()
				updated = !updated
				tt.Frame()
				if tt.FramePending() != moving {
					t.Fatalf("%s update: pending = %v, want %v", state, tt.FramePending(), moving)
				}
			}
			checkSettled := func(state string) {
				t.Helper()
				if tt.FramePending() {
					t.Fatalf("%s retained a transition", state)
				}
			}
			change("visible", true)
			tt.Advance(50 * time.Millisecond)
			disabled = true
			tt.Frame()
			checkSettled("disabled mid-transition")
			change("disabled", false)
			disabled = false
			tt.Frame()
			checkSettled("enabled")
			change("enabled", true)
			lateDisabled = true
			tt.Frame()
			checkSettled("disabled after children")
			change("disabled after children", false)
			lateDisabled = false
			tt.Frame()
			checkSettled("enabled after children")
			change("enabled after children", true)
			tt.SetWindowActive(false)
			checkSettled("inactive")
			change("inactive", false)
			tt.SetWindowActive(true)
			checkSettled("reactivated")
			tt.SetWindowHidden(true)
			change("hidden", false)
			tt.SetWindowHidden(false)
			checkSettled("shown")
			scroll.Y = scroll.MaxY
			tt.Frame()
			change("offscreen", false)
			scroll.Y = 0
			tt.Frame()
			checkSettled("back in view")
			change("back in view", true)
			tt.Advance(2 * time.Second)
			checkSettled("finished")
		})
	}
}
