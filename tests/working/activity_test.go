package working_test

import (
	"bytes"
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/workingcore"
	"github.com/mira-lake/mila-ui/ui/theme"
	"image"
	"image/png"
	"math"
	"testing"
	"time"
)

func TestWorkingActivityPaintClockAndStoppedStates(t *testing.T) {
	for variant := workingcore.WorkingCodex; variant <= workingcore.WorkingParticleRing; variant++ {
		t.Run(fmt.Sprint(variant), func(t *testing.T) {
			o := workingcore.WorkingActivityOptions{Variant: variant, Active: true}
			builds, hidden := 0, false
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				c.SetTheme(theme.Theme(true))
				ui.Column(c).Fill().Padding(8).Hidden(hidden).Children(func() { workingcore.WorkingActivity(c, o) })
			}, 80, 50)
			region := ui.Rect{X: 8, Y: 8, W: 28, H: 20}
			if variant == workingcore.WorkingOrb || variant == workingcore.WorkingParticles || variant == workingcore.WorkingParticleRing {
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
				if variant == workingcore.WorkingKimi && reason == "paused" {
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
	ref := workingcore.MetricsRef{Session: "s", Thread: "t", Round: "4", Window: "w"}
	o := workingcore.WorkingBarOptions{Visible: true, Status: "Working", AnimateActivity: true, MetricsOptions: workingcore.MetricsOptions{Slot: ref, Snapshot: workingcore.MetricsSnapshot{Ref: ref, Metrics: []workingcore.Metric{{ID: "total", Label: "Total", Value: "999", Known: true}}}}}
	for _, width := range []int{240, 390, 1280} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			var bar ui.Handle
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Fill().Children(func() {
					workingcore.WorkingBar(c, o).Bind(&bar)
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

func encodeSubImage(t *testing.T, img image.Image, r ui.Rect) []byte {
	t.Helper()
	bounds := image.Rect(int(r.X), int(r.Y), int(math.Ceil(float64(r.X+r.W))), int(math.Ceil(float64(r.Y+r.H))))
	rgba := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			rgba.Set(x-bounds.Min.X, y-bounds.Min.Y, img.At(x, y))
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, rgba); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
