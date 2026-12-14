package working_test

import (
	"bytes"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/working"
)

func TestWorkingStatusRippleStopsAndResumes(t *testing.T) {
	checkWorkingMotion(t, func() ui.Element {
		return working.WorkingBar(barData(working.BarData{
			Visible: true, Status: "Working", AnimateActivity: true,
		}), working.BarOptions{HideActivity: true})
	})
}

func TestWorkingMotionGeometryAndStop(t *testing.T) {
	ref := working.MetricsRef{Round: "r", Window: "w"}
	snap := working.MetricsSnapshot{Ref: ref, Metrics: []working.Metric{{ID: "total", Known: true, Label: "Token", Value: "100"}, {ID: "speed", Label: "速度", Missing: "未知"}}}
	active := true
	var detail ui.Rect
	observe := func() working.BarData {
		return working.BarData{Snapshot: snap, Slot: ref, Visible: true, Status: "工作中", AnimateActivity: active}
	}
	data := ui.NewSignalFunc(observe(), nil)
	tt := newWindow(t, func() {
		ui.Current().SetTheme(theme.Theme(true))
		working.WorkingBar(data.Get, working.BarOptions{})
	}, 390, 100)
	detail, _ = tt.Find("详情")
	snap.Metrics[0].Value = "101"
	data.Set(observe())
	tt.Frame()
	next, _ := tt.Find("详情")
	if detail != next {
		t.Fatal("numeric update moved fixed detail")
	}
	active = false
	data.Set(observe())
	tt.Frame()
	tt.Advance(2*time.Second - refresh)
	if pending(tt) {
		t.Fatal("stopped wave still requests frames")
	}
	active = true
	data.Set(observe())
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	tt.Advance(time.Second - refresh)
	if pending(tt) {
		t.Fatal("reduced wave")
	}
	tt.SetPreferences(ui.Preferences{})
	snap.Terminal = true
	data.Set(observe())
	tt.Frame()
	tt.Advance(time.Second - refresh)
	if pending(tt) {
		t.Fatal("terminal wave")
	}
}

func BenchmarkWorkingFrame13(b *testing.B) {
	for _, active := range []bool{false, true} {
		b.Run(fmt.Sprint("active=", active), func(b *testing.B) {
			ref := working.MetricsRef{Round: "r", Window: "w"}
			snap := working.MetricsSnapshot{Ref: ref}
			ids := []string{}
			for i := 0; i < 13; i++ {
				id := fmt.Sprint(i)
				ids = append(ids, id)
				snap.Metrics = append(snap.Metrics, working.Metric{ID: id, Known: true, Label: id, Value: "12345"})
			}
			tt := newWindow(b, func() {
				working.WorkingBar(barData(working.BarData{Snapshot: snap, Slot: ref, Visible: true, Status: "Working", AnimateActivity: active}), working.BarOptions{MetricsOptions: working.MetricsOptions{IDs: ids}})
			}, 1280, 100)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Advance(34*time.Millisecond - refresh)
				tt.Frame()
			}
		})
	}
}

func TestWorkingAllVariantsRippleOnlyStatus(t *testing.T) {
	for variant := working.ActivityCodex; variant <= working.ActivityParticleRing; variant++ {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d-dark-%v", variant, dark), func(t *testing.T) {
				ref := working.MetricsRef{Round: "1", Window: "wave"}
				active, builds := true, 0
				phase := working.OrbWorking
				if variant < working.ActivityOrb {
					phase = working.OrbResting // Unused phases must not change non-orb presentations.
				}
				observe := func() working.BarData {
					return working.BarData{Visible: true, Status: "Working", OrbPhase: phase, AnimateActivity: active, Slot: ref, Snapshot: working.MetricsSnapshot{Ref: ref, Metrics: []working.Metric{{ID: "total", Label: "Total", Value: "24.8k", Unit: "Token", Known: true}}}}
				}
				data := ui.NewSignalFunc(observe(), nil)
				tt := newWindow(t, func() {
					builds++
					ui.Current().SetTheme(theme.Theme(dark))
					working.WorkingBar(data.Get, working.BarOptions{Activity: variant})
				}, 640, 60)
				status, ok := tt.Find("Working")
				if !ok {
					t.Fatal("missing status")
				}
				metricGroup, ok := tt.AccessByRole(ui.RoleGroup, "Total 24.8k Token")
				metric := metricGroup.Bounds
				if !ok {
					t.Fatal("missing reading")
				}
				initial := append([]byte(nil), tt.Image().Pix...)
				regionChanged := func(r ui.Rect) bool {
					img := tt.Image()
					for y := int(r.Y); y < int(r.Y+r.H); y++ {
						for x := int(r.X); x < int(r.X+r.W); x++ {
							i := img.PixOffset(x, y)
							if !bytes.Equal(initial[i:i+4], img.Pix[i:i+4]) {
								return true
							}
						}
					}
					return false
				}
				count := builds
				statusChanged, metricChanged := false, false
				edge := tt.Image().RGBAAt(0, 18)
				for frame := range 76 {
					tt.Advance(50*time.Millisecond - refresh)
					if path := os.Getenv("WORKING_TEXT_EVIDENCE"); path != "" && frame%10 == 0 {
						writeWorkingTextFrame(t, tt.Image(), filepath.Join(path, fmt.Sprintf("wave-%d-dark-%v-%02d.png", variant, dark, frame)))
					}
					statusChanged = statusChanged || regionChanged(status)
					metricChanged = metricChanged || regionChanged(metric)
					if tt.Image().RGBAAt(0, 18) != edge {
						t.Fatal("steady working border pulsed")
					}
				}
				if !statusChanged || metricChanged || builds != count {
					t.Fatalf("status wave or stable readings failed: status=%v metric=%v builds=%d/%d", statusChanged, metricChanged, count, builds)
				}
				active = false
				data.Set(observe())
				tt.Frame()
				tt.Advance(time.Second - refresh)
				still := image.NewRGBA(tt.Image().Bounds())
				copy(still.Pix, tt.Image().Pix)
				tt.Advance(time.Second - refresh)
				if !bytes.Equal(still.Pix, tt.Image().Pix) || pending(tt) {
					t.Fatal("quiet face or wave failed to settle")
				}
			})
		}
	}
}

func TestHiddenActivityMarkAllowsStatusHandoffAfterIdle(t *testing.T) {
	d := working.BarData{Visible: true, AnimateActivity: true, Execution: working.ExecutionWaiting, Status: "Waiting"}
	data := ui.NewSignalFunc(d, nil)
	tt := newWindow(t, func() { working.WorkingBar(data.Get, working.BarOptions{Minimal: true, HideActivity: true}) }, 240, 46)
	tt.Advance(time.Second - refresh)
	d.Status = "Ready"
	data.Set(d)
	tt.Frame()
	if !pending(tt) {
		t.Fatal("new status omitted its handoff frames")
	}
	tt.Advance(time.Second - refresh)
	if pending(tt) {
		t.Fatal("completed handoff continued repainting")
	}
}
