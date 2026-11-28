//go:build mila_enhanced

package working_test

import (
	"bytes"
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/working"
	"image"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWorkingStatusWaveStopsAndResumes(t *testing.T) {
	checkWorkingMotion(t, func(c *ui.Context) ui.Element {
		return working.WorkingBar(c, working.WorkingBarOptions{
			Visible: true, Status: "Working", AnimateActivity: true, HideActivity: true,
		})
	})
}

func TestWorkingMotionGeometryAndStop(t *testing.T) {
	ref := working.MetricsRef{Round: "r", Window: "w"}
	snap := working.MetricsSnapshot{Ref: ref, Metrics: []working.Metric{{ID: "total", Known: true, Label: "Token", Value: "100"}, {ID: "speed", Label: "速度", Missing: "未知"}}}
	active := true
	var detail ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		working.WorkingBar(c, working.WorkingBarOptions{MetricsOptions: working.MetricsOptions{Snapshot: snap, Slot: ref}, Visible: true, Status: "工作中", AnimateActivity: active})
	}, 390, 100)
	detail, _ = tt.Find("详情")
	snap.Metrics[0].Value = "101"
	tt.Frame()
	next, _ := tt.Find("详情")
	if detail != next {
		t.Fatal("numeric update moved fixed detail")
	}
	active = false
	tt.Frame()
	tt.Advance(2 * time.Second)
	if tt.FramePending() {
		t.Fatal("stopped wave still requests frames")
	}
	active = true
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("reduced wave")
	}
	tt.SetPreferences(ui.Preferences{})
	snap.Terminal = true
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FramePending() {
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
			tt := ui.NewTester(func(c *ui.Context) {
				working.WorkingBar(c, working.WorkingBarOptions{MetricsOptions: working.MetricsOptions{Snapshot: snap, Slot: ref, IDs: ids}, Visible: true, Status: "Working", AnimateActivity: active})
			}, 1280, 100)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Advance(34 * time.Millisecond)
				tt.Frame()
			}
		})
	}
}

func TestWorkingAllVariantsWaveOnlyStatus(t *testing.T) {
	for variant := working.WorkingCodex; variant <= working.WorkingParticleRing; variant++ {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d-dark-%v", variant, dark), func(t *testing.T) {
				ref := working.MetricsRef{Round: "1", Window: "wave"}
				active, builds := true, 0
				phase := working.OrbWorking
				if variant < working.WorkingOrb {
					phase = working.OrbResting // Unused phases must not change non-orb presentations.
				}
				tt := ui.NewTester(func(c *ui.Context) {
					builds++
					c.SetTheme(theme.Theme(dark))
					working.WorkingBar(c, working.WorkingBarOptions{Visible: true, Status: "Working", Activity: variant, OrbPhase: phase, AnimateActivity: active, MetricsOptions: working.MetricsOptions{Slot: ref, Snapshot: working.MetricsSnapshot{Ref: ref, Metrics: []working.Metric{{ID: "total", Label: "Total", Value: "24.8k", Unit: "Token", Known: true}}}}})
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
					tt.Advance(50 * time.Millisecond)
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
				tt.Frame()
				tt.Advance(time.Second)
				still := image.NewRGBA(tt.Image().Bounds())
				copy(still.Pix, tt.Image().Pix)
				tt.Advance(time.Second)
				if !bytes.Equal(still.Pix, tt.Image().Pix) || tt.FramePending() {
					t.Fatal("quiet face or wave failed to settle")
				}
			})
		}
	}
}

func TestHiddenActivityMarkAllowsStatusHandoffAfterIdle(t *testing.T) {
	o := working.WorkingBarOptions{Visible: true, Minimal: true, HideActivity: true, AnimateActivity: true, Execution: working.ExecutionWaiting, Status: "Waiting"}
	tt := ui.NewTester(func(c *ui.Context) { working.WorkingBar(c, o) }, 240, 46)
	tt.Advance(time.Second)
	o.Status = "Ready"
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("new status omitted its handoff frames")
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("completed handoff continued repainting")
	}
}
