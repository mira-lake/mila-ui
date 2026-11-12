package mila_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

func TestWorkingActivityPaintClockAndStoppedStates(t *testing.T) {
	for variant := mila.WorkingCodex; variant <= mila.WorkingParticleRing; variant++ {
		t.Run(fmt.Sprint(variant), func(t *testing.T) {
			o := mila.WorkingActivityOptions{Variant: variant, Active: true}
			builds, hidden := 0, false
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				c.SetTheme(mila.Theme(true))
				ui.Column(c).Fill().Padding(8).Hidden(hidden).Children(func() { mila.WorkingActivity(c, o) })
			}, 80, 50)
			region := ui.Rect{X: 8, Y: 8, W: 28, H: 20}
			if variant == mila.WorkingOrb || variant == mila.WorkingParticles || variant == mila.WorkingParticleRing {
				region.H = 28
			}
			before := encodeSubImage(t, tt.Image(), region)
			count := builds
			changed := false
			for range 10 {
				tt.Advance(240 * time.Millisecond)
				changed = changed || !bytes.Equal(before, encodeSubImage(t, tt.Image(), region))
			}
			if !changed {
				t.Fatal("active marker did not change pixels")
			}
			if builds != count {
				t.Fatalf("paint animation rebuilt the view: before=%d after=%d", count, builds)
			}
			for _, reason := range []string{"paused", "instance-reduced", "system-reduced", "inactive", "hidden"} {
				o.Active, o.ReduceMotion, hidden = true, false, false
				tt.SetWindowActive(true)
				tt.SetPreferences(ui.Preferences{})
				switch reason {
				case "paused":
					o.Active = false
				case "instance-reduced":
					o.ReduceMotion = true
				case "system-reduced":
					tt.SetPreferences(ui.Preferences{ReduceMotion: true})
				case "inactive":
					tt.SetWindowActive(false)
				case "hidden":
					hidden = true
				}
				tt.Frame()
				if reason == "paused" {
					tt.Advance(350 * time.Millisecond)
				}
				before = encodeSubImage(t, tt.Image(), region)
				count = builds
				tt.Advance(1100 * time.Millisecond)
				after := encodeSubImage(t, tt.Image(), region)
				if !bytes.Equal(before, after) || builds != count || tt.FramePending() {
					t.Fatalf("%s did not settle", reason)
				}
				if variant == mila.WorkingKimi && reason == "paused" {
					pixel := tt.Image().RGBAAt(22, 18)
					if pixel.R < 210 || pixel.G < 200 || pixel.B < 170 {
						t.Fatalf("static moon lost its light surface: %+v", pixel)
					}
				}
			}
		})
	}
}

func TestWorkingBarDetailUpdateHideAndOriginalScope(t *testing.T) {
	ref := mila.MetricsRef{Session: "s", Thread: "t", Round: "4", Window: "w"}
	o := mila.WorkingBarOptions{Visible: true, Status: "Working", AnimateActivity: true, MetricsOptions: mila.MetricsOptions{Slot: ref, Snapshot: mila.MetricsSnapshot{Ref: ref, Metrics: []mila.Metric{{ID: "total", Label: "Total", Value: "999", Known: true}}}}}
	for _, width := range []int{240, 390, 1280} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			var bar ui.Handle
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(mila.Theme(false))
				ui.Column(c).Fill().Children(func() {
					mila.WorkingBar(c, o).Bind(&bar)
					ui.Button(c, "Host action")
				})
			}, width, 500)
			detail, ok := tt.Find("详情")
			if !ok || detail.X < 0 || detail.X+detail.W > float32(width) {
				t.Fatalf("detail escaped narrow viewport: %v", detail)
			}
			host, _ := tt.Find("Host action")
			if err := tt.Click("详情"); err != nil {
				t.Fatal(err)
			}
			o.Snapshot.Metrics[0].Value = "1000"
			tt.Frame()
			if !tt.HasText("1000") {
				t.Fatal("value update closed original detail")
			}
			tt.Key(0, ui.KeyEscape)
			next, _ := tt.Find("详情")
			if next != detail {
				t.Fatal("value update moved detail")
			}
			o.Visible = false
			tt.Frame()
			next, _ = tt.Find("Host action")
			if next != host || tt.HasText("详情") {
				t.Fatal("hidden bar moved surrounding content or retained detail")
			}
			o.Visible = true
			o.Slot.Round = "other"
			tt.Frame()
			if tt.HasText("Working") || tt.HasText("详情") {
				t.Fatal("wrong round showed original readings")
			}
			o.Slot = ref
			tt.Frame()
			if !tt.HasText("Working") {
				t.Fatal("restored original scope did not show bar")
			}
			if tt.HasText("第 4 轮") {
				t.Fatal("hidden detail reopened without user intent")
			}
		})
	}
}
