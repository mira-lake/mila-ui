package gallery

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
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
					tt := newGalleryTester(t, func() {
						c := ui.Current()
						c.SetTheme(theme.Theme(dark))
						ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20)).Children(func() { renderRecorder(&d) })
					}, float32(width), 160)
					tt.SetLocale(language)
					start, cancel, finish := "开始录音", "取消录音", "完成录音"
					if language == "en" {
						start, cancel, finish = "Start recording", "Cancel recording", "Finish recording"
					}
					prefix := fmt.Sprintf("recorder-%s-%d-dark-%t", language, width, dark)
					shot(t, tt, prefix+"-idle")
					mustClick(t, tt, start)
					tt.Advance(3400 * time.Millisecond)
					if d.phase() != recorder.Recording || !tt.HasText("0:03") {
						t.Fatal("demo did not run its supplied clock and signal")
					}
					shot(t, tt, prefix+"-recording")
					if language == "zh-Hans" && width == 760 {
						d.Soft.Set(true)
						tt.Frame()
						shot(t, tt, prefix+"-soft")
					}
					mustClick(t, tt, finish)
					tt.Advance(200 * time.Millisecond)
					shot(t, tt, prefix+"-processing")
					tt.Advance(2 * time.Second)
					if d.phase() != recorder.Idle || d.Last.Peek() != "Done" || mediaFramePending(tt) {
						t.Fatal("demo receipt did not settle to an idle microphone")
					}
					mustClick(t, tt, start)
					tt.Advance(time.Second)
					mustClick(t, tt, cancel)
					tt.Advance(time.Second)
					if d.phase() != recorder.Idle || d.Last.Peek() != "Canceled" || mediaFramePending(tt) {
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
			tt := newGalleryTester(t, s.View, float32(width), 900)
			tt.SetLocale("zh-Hans")
			mustClick(t, tt, "开始录音")
			tt.Advance(2 * time.Second)
			shot(t, tt, fmt.Sprintf("recorder-route-%d-module-%t", width, strings.Contains(route, "module")))
			owner := &s.Recorders.Forms[0]
			other := &s.Recorders.Modules[0]
			if strings.Contains(route, "module") {
				owner, other = other, owner
			}
			if owner.phase() != recorder.Recording || other.phase() != recorder.Idle || s.Recorders.Previews[0].phase() != recorder.Idle {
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
    "github.com/egoist/mygo/style"
    "github.com/egoist/mygo/ui"
)
func TestCopiedRecorder(t *testing.T) {
    ui.TakeTurn(t)
`)
	for _, setting := range []recorderCodeKey{
		{},
		{Sliding: true},
		{Sliding: true, Placement: "left", Direction: "right"},
		{Sliding: true, Placement: "center", Direction: "left"},
		{Sliding: true, Placement: "left", Direction: "left"},
		{Sliding: true, Placement: "right", Direction: "right"},
		{InPlace: true, AppearanceKey: "quiet", SizeKey: "small"},
		{InPlace: true, AppearanceKey: "outline", SizeKey: "medium"},
		{InPlace: true, AppearanceKey: "soft", SizeKey: "default"},
	} {
		softOptions := []bool{false, true}
		if setting.InPlace {
			softOptions = []bool{false}
		}
		for _, soft := range softOptions {
			for _, disabled := range []bool{false, true} {
				for _, reduced := range []bool{false, true} {
					d := recorderDemo{InPlace: setting.InPlace, Sliding: setting.Sliding}
					d.seed()
					d.Soft.Set(soft)
					d.Disabled.Set(disabled)
					d.Reduced.Set(reduced)
					d.Placement.Set(setting.Placement)
					d.Direction.Set(setting.Direction)
					d.AppearanceKey.Set(setting.AppearanceKey)
					d.SizeKey.Set(setting.SizeKey)
					fmt.Fprintf(&source, "t.Run(%q, func(t *testing.T) {\n", fmt.Sprintf("inplace%t/sliding%t/%s/%s/%s/%s/soft%t/disabled%t/reduced%t", d.InPlace, d.Sliding, setting.Placement, setting.Direction, setting.AppearanceKey, setting.SizeKey, soft, disabled, reduced))
					source.WriteString(`
    phase, elapsed := ui.NewSignal(recorder.Idle), ui.NewSignal(3*time.Second)
    samples := ui.NewSignalFunc([]float32{.2,.8,.4},nil)
    startCapture := func() { phase.Set(recorder.Recording) }
    finishCapture := func() { phase.Set(recorder.Processing) }
    cancelCapture := func() { phase.Set(recorder.Idle) }
    sendMessage := func() {}
    _, _ = samples, sendMessage
    tt := ui.NewTester(func() {
        ui.Row().Style(style.Width(style.Fill)).Children(func() {
` + d.source() + `
        })
    }, 400, 100)
    defer func() {
        tt.Close()
        for _, issues := range [][]string{tt.Untracked(),tt.OwnedWrites(),tt.StoreWrites(),tt.StaticEffects()} {
            if len(issues)>0 { t.Fatal(issues) }
        }
    }()
    tt.SetLocale("en")
`)
					if disabled {
						source.WriteString(`
    _ = tt.Click("Start recording")
    if phase.Peek() != recorder.Idle { t.Fatal("disabled usage started capture") }
`)
					} else if d.InPlace {
						source.WriteString(`
    if err := tt.Click("Start recording"); err != nil { t.Fatal(err) }
    tt.Advance(time.Second)
    if err := tt.Click("Finish recording"); err != nil { t.Fatal(err) }
    tt.Advance(time.Second)
    if phase.Peek() != recorder.Processing { t.Fatal("usage omitted processing") }
    tt.Key(0, ui.KeyEscape)
    tt.Advance(time.Second)
    if phase.Peek() != recorder.Idle { t.Fatal("in-place usage did not cancel on Escape") }
`)
					} else {
						source.WriteString(`
    if err := tt.Click("Start recording"); err != nil { t.Fatal(err) }
    tt.Advance(time.Second)
    if err := tt.Click("Finish recording"); err != nil { t.Fatal(err) }
    tt.Advance(time.Second)
    if phase.Peek() != recorder.Processing { t.Fatal("usage omitted processing") }
    if err := tt.Click("Cancel recording"); err != nil { t.Fatal(err) }
    tt.Advance(time.Second)
    if phase.Peek() != recorder.Idle { t.Fatal("usage did not cancel") }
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
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				c.SetTheme(theme.Theme(dark))
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20)).Children(func() { renderRecorder(&d) })
			}, float32(width), 160)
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
			d.Muted.Set(true)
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
			if d.phase() != recorder.Idle || mediaFramePending(tt) {
				t.Fatal("sliding demo did not return and settle")
			}
		}
	}
	for _, route := range []string{"#components/Recorder-02", "#components/recorder-sliding", "#components/449"} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation(route)
		tt := newGalleryTester(t, s.View, 390, 900)
		tt.SetLocale("zh-Hans")
		mustClick(t, tt, "开始录音")
		tt.Advance(time.Second)
		if s.Recorders.Forms[1].phase() != recorder.Recording || s.Recorders.Forms[0].phase() != recorder.Idle {
			t.Fatal("sliding route mixed its independent state")
		}
		shot(t, tt, "recorder-slide-route")
		s.Close()
	}
}

func TestRecorderInPlaceGalleryAndRoute(t *testing.T) {
	entry, ok := LookupCatalogCode("Recorder-03")
	if !ok || entry.ID != recorderIDs[2] || entry.Index != 782 || entry.NavigationModule != "录音" {
		t.Fatalf("missing in-place identity: %+v ok=%v", entry, ok)
	}
	presets := []struct {
		name string
		opts theme.AppearanceOptions
	}{
		{"light", theme.AppearanceOptions{Mode: theme.AppearanceLight}},
		{"dark", theme.AppearanceOptions{Mode: theme.AppearanceDark}},
		{"oled", theme.AppearanceOptions{Mode: theme.AppearanceBlack}},
	}
	for _, preset := range presets {
		for _, width := range []int{300, 760} {
			t.Run(fmt.Sprintf("%s/%d", preset.name, width), func(t *testing.T) {
				d := recorderDemo{InPlace: true}
				tt := newGalleryTester(t, func() {
					c := ui.Current()
					c.SetTheme(theme.NewAppearance(preset.opts).Theme)
					ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20)).Children(func() { renderRecorder(&d) })
				}, float32(width), 160)
				tt.SetLocale("en")
				tt.Advance(time.Millisecond)
				mic, ok := tt.Find("Start recording")
				if !ok {
					t.Fatal("missing in-place microphone trigger")
				}
				send, ok := tt.Find("Send button (example)")
				if !ok {
					t.Fatal("missing adjacent send button")
				}
				prefix := fmt.Sprintf("recorder-inplace-%s-%d", preset.name, width)
				shot(t, tt, prefix+"-idle")

				mustClick(t, tt, "Start recording")
				tt.Advance(2100 * time.Millisecond)
				finish, ok := tt.Find("Finish recording")
				if !ok || finish != mic {
					t.Fatalf("recording bounds shifted: idle=%+v recording=%+v", mic, finish)
				}
				sendNow, _ := tt.Find("Send button (example)")
				if sendNow != send {
					t.Fatalf("send button shifted during recording: before=%+v after=%+v", send, sendNow)
				}
				if acc, ok := tt.AccessByRole(ui.RoleButton, "Finish recording"); !ok || acc.Value != "0:02" {
					t.Fatalf("recording readout = %+v (ok=%v)", acc, ok)
				}
				shot(t, tt, prefix+"-recording")

				mustClick(t, tt, "Finish recording")
				tt.Advance(200 * time.Millisecond)
				busy, ok := tt.Find("Processing")
				if !ok || busy != mic {
					t.Fatalf("processing bounds shifted: idle=%+v processing=%+v", mic, busy)
				}
				shot(t, tt, prefix+"-processing")

				tt.Advance(time.Second)
				if d.phase() != recorder.Idle || d.Last.Peek() != "Done" || mediaFramePending(tt) {
					t.Fatalf("in-place demo did not settle to idle: phase=%v last=%q pending=%v", d.phase(), d.Last.Peek(), mediaFramePending(tt))
				}

				mustClick(t, tt, "Start recording")
				tt.Advance(time.Second)
				tt.Key(0, ui.KeyEscape)
				tt.Advance(time.Second)
				if d.phase() != recorder.Idle || d.Last.Peek() != "Canceled" || mediaFramePending(tt) {
					t.Fatalf("Escape did not cancel in-place demo: phase=%v last=%q pending=%v", d.phase(), d.Last.Peek(), mediaFramePending(tt))
				}
			})
		}
	}
	for _, route := range []string{"#components/Recorder-03", "#components/recorder-inplace", "#components/782"} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation(route)
		tt := newGalleryTester(t, s.View, 390, 900)
		tt.SetLocale("zh-Hans")
		mustClick(t, tt, "开始录音")
		tt.Advance(time.Second)
		if s.Recorders.Forms[2].phase() != recorder.Recording ||
			s.Recorders.Forms[0].phase() != recorder.Idle ||
			s.Recorders.Forms[1].phase() != recorder.Idle ||
			s.Recorders.Modules[2].phase() != recorder.Idle ||
			s.Recorders.Previews[2].phase() != recorder.Idle {
			t.Fatal("in-place route mixed its independent state")
		}
		// Escape cancels active in-place capture on narrow viewports where the feedback row sits below the fold.
		tt.Key(0, ui.KeyEscape)
		tt.Advance(time.Second)
		if s.Recorders.Forms[2].phase() != recorder.Idle || s.Recorders.Forms[2].Last.Peek() != "Canceled" {
			t.Fatalf("Escape did not reset in-place form: %+v", s.Recorders.Forms[2])
		}
		shot(t, tt, "recorder-inplace-route")
		s.Close()
	}
	s := New()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Recorder-03")
	tt := newGalleryTester(t, s.View, 1280, 900)
	tt.SetLocale("zh-Hans")
	mustClick(t, tt, "开始录音")
	tt.Advance(time.Second)
	mustClick(t, tt, "取消录音")
	tt.Advance(time.Second)
	if s.Recorders.Forms[2].phase() != recorder.Idle || s.Recorders.Forms[2].Last.Peek() != "Canceled" {
		t.Fatalf("feedback cancel did not reset in-place form: %+v", s.Recorders.Forms[2])
	}
	s.Close()
}

func TestRecorderToolbarPlacementEvidence(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, width := range []int{300, 760} {
			for _, placement := range []string{"left", "center", "right"} {
				d := recorderDemo{Sliding: true}
				d.seed()
				d.Placement.Set(placement)
				tt := newGalleryTester(t, func() {
					c := ui.Current()
					c.SetTheme(theme.Theme(dark))
					ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20)).Children(func() { renderRecorder(&d) })
				}, float32(width), 160)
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
	tt := newGalleryTester(t, s.View, 1280, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	mustClick(t, tt, "开始录音")
	tt.Advance(time.Second)
	d := &s.Recorders.Forms[0]
	if d.phase() != recorder.Recording || d.Elapsed.Peek() < 900*time.Millisecond {
		t.Fatalf("synthetic capture did not start: phase=%v elapsed=%v", d.phase(), d.Elapsed.Peek())
	}

	tt.SetWindowHidden(true)
	frozen := d.Elapsed.Peek()
	tt.Advance(time.Second)
	if mediaFramePending(tt) || d.Elapsed.Peek() != frozen {
		t.Fatal("hidden gallery kept updating the synthetic recorder")
	}
	tt.SetWindowHidden(false)
	tt.Advance(time.Second)
	if d.Elapsed.Peek() <= frozen {
		t.Fatal("visible gallery did not resume updating its synthetic recorder")
	}
	s.RestoreBrowserLocation("#components/Button-01")
	tt.Frame()
	tt.Advance(time.Second)
	frozen = d.Elapsed.Peek()
	tt.Advance(time.Second)
	if d.Elapsed.Peek() != frozen {
		t.Fatal("unmounted gallery recorder kept updating its elapsed readout")
	}
	s.RestoreBrowserLocation("#components/Recorder-01")
	tt.Frame()
	resumed := d.Elapsed.Peek()
	tt.Advance(time.Second)
	if d.phase() != recorder.Recording || d.Elapsed.Peek() <= resumed {
		t.Fatalf("remounted recorder did not resume its synthetic clock: phase=%v elapsed=%v remount=%v", d.phase(), d.Elapsed.Peek(), resumed)
	}
	mustClick(t, tt, "取消录音")
	tt.Advance(time.Second)
	if d.phase() != recorder.Idle || mediaFramePending(tt) {
		t.Fatal("cancelled synthetic recorder did not settle")
	}
}

func mediaFramePending(tt *ui.Tester) bool {
	return tt.Animating() || tt.FrameRequested() || tt.Timers() != 0
}

func TestRecorderClockVisibilityAndCancel(t *testing.T) {
	var d recorderDemo
	show := ui.NewSignal(true)
	tt := newGalleryTester(t, func() {
		ui.Show(show, func() { renderRecorder(&d) })
	}, 500, 160, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	mustClick(t, tt, "Start recording")
	tt.Advance(time.Second)
	before := d.Elapsed.Peek()
	tt.SetWindowHidden(true)
	if before < 900*time.Millisecond || tt.Timers() != 0 {
		t.Fatalf("hidden clock elapsed=%s timers=%d", before, tt.Timers())
	}
	tt.Advance(time.Second)
	if d.Elapsed.Peek() != before {
		t.Fatal("hidden clock advanced")
	}
	tt.SetWindowHidden(false)
	tt.Advance(time.Second)
	if d.Elapsed.Peek() <= before {
		t.Fatal("clock did not resume")
	}
	mustClick(t, tt, "Finish recording")
	show.Set(false)
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatal("processing timer outlived the mount")
	}
	tt.Advance(time.Second)
	show.Set(true)
	tt.Advance(time.Second)
	if d.phase() != recorder.Idle || d.Last.Peek() != "Done" || mediaFramePending(tt) {
		t.Fatal("processing did not finish on remount")
	}
}
