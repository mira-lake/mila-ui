package gallery

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRecorderGalleryInteractionAndNativeEvidence(t *testing.T) {
	for _, language := range []string{"zh-Hans", "en"} {
		for _, dark := range []bool{false, true} {
			for _, width := range []int{300, 760} {
				t.Run(fmt.Sprintf("%s/%t/%d", language, dark, width), func(t *testing.T) {
					var d recorderDemo
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(theme.Theme(dark))
						ui.Column(c).Fill().Padding(20).Children(func() { renderRecorder(c, &d) })
					}, width, 160)
					tt.SetLocale(language)
					start, cancel, finish := "开始录音", "取消录音", "完成录音"
					if language == "en" {
						start, cancel, finish = "Start recording", "Cancel recording", "Finish recording"
					}
					prefix := fmt.Sprintf("recorder-%s-%d-dark-%t", language, width, dark)
					shot(t, tt, prefix+"-idle")
					mustClick(t, tt, start)
					tt.Advance(3400 * time.Millisecond)
					if d.Phase != recorder.Recording || !tt.HasText("0:03") {
						t.Fatal("demo did not run its supplied clock and signal")
					}
					shot(t, tt, prefix+"-recording")
					if language == "zh-Hans" && width == 760 {
						d.Soft = true
						tt.Frame()
						shot(t, tt, prefix+"-soft")
					}
					mustClick(t, tt, finish)
					tt.Advance(200 * time.Millisecond)
					shot(t, tt, prefix+"-processing")
					tt.Advance(2 * time.Second)
					if d.Phase != recorder.Idle || d.Last != "Done" || tt.FramePending() {
						t.Fatal("demo receipt did not settle to an idle microphone")
					}
					mustClick(t, tt, start)
					tt.Advance(time.Second)
					mustClick(t, tt, cancel)
					tt.Advance(time.Second)
					if d.Phase != recorder.Idle || d.Last != "Canceled" || tt.FramePending() {
						t.Fatal("second recording did not cancel and settle")
					}
				})
			}
		}
	}
}

func TestRecorderRoutesAndIndependentGalleryOwners(t *testing.T) {
	entry, ok := LookupCatalogCode("Recorder-01")
	if !ok || entry.ID != recorderID || entry.Index != 448 || entry.NavigationModule != "录音" {
		t.Fatal("missing stable recorder identity")
	}
	for _, route := range []string{"#components/Recorder-01", "#components/module/recorder"} {
		for _, width := range []int{390, 1280} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation(route)
			tt := ui.NewTester(s.View, width, 900)
			tt.SetLocale("zh-Hans")
			mustClick(t, tt, "开始录音")
			tt.Advance(2 * time.Second)
			shot(t, tt, fmt.Sprintf("recorder-route-%d-module-%t", width, strings.Contains(route, "module")))
			owner := &s.Recorders.Forms[0]
			other := &s.Recorders.Modules[0]
			if strings.Contains(route, "module") {
				owner, other = other, owner
			}
			if owner.Phase != recorder.Recording || other.Phase != recorder.Idle || s.Recorders.Previews[0].Phase != recorder.Idle {
				t.Fatal("form, module and directory preview share recording state")
			}
			s.Close()
		}
	}
}

func TestRecorderCopiedUsageTracksSettings(t *testing.T) {
	var source strings.Builder
	source.WriteString(`package input_test
import (
    "testing"
    "time"
    "github.com/egoist/mygo/ui"
)
func TestCopiedRecorder(t *testing.T) {
`)
	for _, setting := range []recorderDemo{{}, {Sliding: true}, {Sliding: true, Placement: "left", Direction: "right"}, {Sliding: true, Placement: "center", Direction: "left"}, {Sliding: true, Placement: "left", Direction: "left"}, {Sliding: true, Placement: "right", Direction: "right"}} {
		for _, soft := range []bool{false, true} {
			for _, disabled := range []bool{false, true} {
				for _, reduced := range []bool{false, true} {
					d := setting
					d.Soft, d.Disabled, d.Reduced = soft, disabled, reduced
					fmt.Fprintf(&source, "t.Run(%q, func(t *testing.T) {\n", fmt.Sprintf("sliding%t/%s/%s/soft%t/disabled%t/reduced%t", d.Sliding, d.Placement, d.Direction, soft, disabled, reduced))
					source.WriteString(`
    phase, elapsed, samples := recorder.Idle, 3*time.Second, []float32{.2,.8,.4}
    startCapture := func() { phase = recorder.Recording }
    finishCapture := func() { phase = recorder.Processing }
    cancelCapture := func() { phase = recorder.Idle }
    tt := ui.NewTester(func(c *ui.Context) {
        ui.Row(c).FillWidth().Children(func() {
` + d.source() + `
        })
    }, 400, 100)
    tt.SetLocale("en")
`)
					if disabled {
						source.WriteString(`
    _ = tt.Click("Start recording")
    if phase != recorder.Idle { t.Fatal("disabled usage started capture") }
`)
					} else {
						source.WriteString(`
    if err := tt.Click("Start recording"); err != nil { t.Fatal(err) }
    tt.Advance(time.Second)
    if err := tt.Click("Finish recording"); err != nil { t.Fatal(err) }
    tt.Advance(time.Second)
    if phase != recorder.Processing { t.Fatal("usage omitted processing") }
    if err := tt.Click("Cancel recording"); err != nil { t.Fatal(err) }
    tt.Advance(time.Second)
    if phase != recorder.Idle { t.Fatal("usage did not cancel") }
`)
					}
					source.WriteString("})\n")
				}
			}
		}
	}
	source.WriteString("}\n")
	testCopiedUsage(t, source.String(), "TestCopiedRecorder")
}

func TestRecorderSlidingGalleryAndNativeEvidence(t *testing.T) {
	entry, ok := LookupCatalogCode("Recorder-02")
	if !ok || entry.ID != recorderIDs[1] || entry.Index != 449 {
		t.Fatal("missing sliding identity")
	}
	for _, dark := range []bool{false, true} {
		for _, width := range []int{300, 760} {
			d := recorderDemo{Sliding: true}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(dark))
				ui.Column(c).Fill().Padding(20).Children(func() { renderRecorder(c, &d) })
			}, width, 160)
			tt.SetLocale("zh-Hans")
			prefix := fmt.Sprintf("recorder-slide-%d-dark-%t", width, dark)
			shot(t, tt, prefix+"-idle")
			mustClick(t, tt, "开始录音")
			shot(t, tt, prefix+"-opening-0")
			tt.Advance(40 * time.Millisecond)
			shot(t, tt, prefix+"-opening")
			tt.Advance(60 * time.Millisecond)
			shot(t, tt, prefix+"-opening-100")
			tt.Advance(2940 * time.Millisecond)
			shot(t, tt, prefix+"-recording")
			d.Muted = true
			tt.Frame()
			tt.Advance(120 * time.Millisecond)
			shot(t, tt, prefix+"-silence")
			mustClick(t, tt, "完成录音")
			tt.Advance(200 * time.Millisecond)
			shot(t, tt, prefix+"-processing")
			tt.Advance(560 * time.Millisecond)
			shot(t, tt, prefix+"-closing")
			tt.Advance(time.Second)
			shot(t, tt, prefix+"-returned")
			if d.Phase != recorder.Idle || tt.FramePending() {
				t.Fatal("sliding demo did not return and settle")
			}
		}
	}
	for _, route := range []string{"#components/Recorder-02", "#components/recorder-sliding", "#components/449"} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation(route)
		tt := ui.NewTester(s.View, 390, 900)
		tt.SetLocale("zh-Hans")
		mustClick(t, tt, "开始录音")
		tt.Advance(time.Second)
		if s.Recorders.Forms[1].Phase != recorder.Recording || s.Recorders.Forms[0].Phase != recorder.Idle {
			t.Fatal("sliding route mixed its independent state")
		}
		shot(t, tt, "recorder-slide-route")
		s.Close()
	}
}

func TestRecorderToolbarPlacementEvidence(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, width := range []int{300, 760} {
			for _, placement := range []string{"left", "center", "right"} {
				d := recorderDemo{Sliding: true, Placement: placement}
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(dark))
					ui.Column(c).Fill().Padding(20).Children(func() { renderRecorder(c, &d) })
				}, width, 160)
				tt.SetLocale("zh-Hans")
				tt.Advance(time.Millisecond)
				send, _ := tt.Find("发送按钮（示意）")
				add, _ := tt.Find("添加工具（示意）")
				model, hasModel := tt.Find("模型 ▾")
				mic, _ := tt.Find("开始录音")
				prefix := fmt.Sprintf("recorder-toolbar-%s-%d-dark-%t", placement, width, dark)
				shot(t, tt, prefix+"-idle")
				mustClick(t, tt, "开始录音")
				tt.Advance(40 * time.Millisecond)
				shot(t, tt, prefix+"-opening")
				tt.Advance(time.Second)
				finish, _ := tt.Find("完成录音")
				current, _ := tt.Find("发送按钮（示意）")
				currentAdd, _ := tt.Find("添加工具（示意）")
				currentModel, modelPresent := tt.Find("模型 ▾")
				if send != current || finish.X+finish.W/2 != mic.X+mic.W/2 {
					t.Fatal("toolbar layout or microphone moved")
				}
				if add != currentAdd || modelPresent != hasModel || hasModel && currentModel != model {
					t.Fatal("utility controls moved or disappeared during recording")
				}
				cancel, _ := tt.Find("取消录音")
				if cancel.X+cancel.W > send.X || cancel.X < 20 {
					t.Fatalf("reveal covered Send or left the area: %+v send=%+v", cancel, send)
				}
				left, right := min(finish.X, cancel.X), max(finish.X+finish.W, cancel.X+cancel.W)
				for _, utility := range []ui.Rect{add, model} {
					if utility.W > 0 && left < utility.X+utility.W && right > utility.X {
						t.Fatal("recording capsule covered a utility control")
					}
				}
				shot(t, tt, prefix+"-recording")
				mustClick(t, tt, "完成录音")
				tt.Advance(200 * time.Millisecond)
				shot(t, tt, prefix+"-processing")
				mustClick(t, tt, "取消录音")
				tt.Advance(time.Second)
				shot(t, tt, prefix+"-returned")
			}
		}
	}
}

func TestRecorderGalleryResumesSyntheticClockAfterRemount(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Recorder-01")
	tt := ui.NewTesterWith(s.View, 1280, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	mustClick(t, tt, "开始录音")
	tt.Advance(time.Second)
	d := &s.Recorders.Forms[0]
	if d.Phase != recorder.Recording || d.Elapsed < 900*time.Millisecond {
		t.Fatalf("synthetic capture did not start: phase=%v elapsed=%v", d.Phase, d.Elapsed)
	}

	tt.SetWindowHidden(true)
	frozen := d.Elapsed
	tt.Advance(time.Second)
	if tt.FramePending() || d.Elapsed != frozen {
		t.Fatal("hidden gallery kept updating the synthetic recorder")
	}
	tt.SetWindowHidden(false)
	tt.Advance(time.Second)
	if d.Elapsed <= frozen {
		t.Fatal("visible gallery did not resume updating its synthetic recorder")
	}
	s.RestoreBrowserLocation("#components/Button-01")
	tt.Frame()
	tt.Advance(time.Second)
	frozen = d.Elapsed
	tt.Advance(time.Second)
	if d.Elapsed != frozen {
		t.Fatal("unmounted gallery recorder kept updating its elapsed readout")
	}
	s.RestoreBrowserLocation("#components/Recorder-01")
	tt.Frame()
	resumed := d.Elapsed
	tt.Advance(time.Second)
	if d.Phase != recorder.Recording || d.Elapsed <= resumed {
		t.Fatalf("remounted recorder did not resume its synthetic clock: phase=%v elapsed=%v remount=%v", d.Phase, d.Elapsed, resumed)
	}
	mustClick(t, tt, "取消录音")
	tt.Advance(time.Second)
	if d.Phase != recorder.Idle || tt.FramePending() {
		t.Fatal("cancelled synthetic recorder did not settle")
	}
}
