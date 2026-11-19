//go:build mila_enhanced

package working_test

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/working"
)

func TestWorkingTextTransitionRetainsCurrentStatusAndGeometry(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, width := range []int{390, 780} {
			t.Run(fmt.Sprintf("dark=%v/width=%d", dark, width), func(t *testing.T) {
				ref := working.MetricsRef{Round: "4", Window: "text"}
				o := working.WorkingBarOptions{Visible: true, Status: "Working…", Execution: working.ExecutionWorking, AnimateActivity: true,
					MetricsOptions: working.MetricsOptions{Slot: ref, Snapshot: working.MetricsSnapshot{Ref: ref, Metrics: []working.Metric{{ID: "total", Label: "Total", Value: "24.8k", Known: true}}}}}
				builds := 0
				tt := ui.NewTester(func(c *ui.Context) {
					builds++
					c.SetTheme(theme.Theme(dark))
					working.WorkingBar(c, o)
				}, width, 80)
				detail, _ := tt.AccessByRole(ui.RoleButton, "详情")
				for _, label := range []string{"Thinking…", "正在分析资料…", "Cafe\u0301 👩\u200d💻", "A very long status that must remain on one line"} {
					tt.Advance(33 * time.Millisecond)
					o.Status = label
					tt.Frame()
					if _, ok := tt.AccessByRole(ui.RoleStatus, label); !ok {
						t.Fatal("animation delayed the authoritative accessible status")
					}
					count := builds
					first := append([]byte(nil), tt.Image().Pix...)
					for frame := range 12 {
						tt.Advance(33 * time.Millisecond)
						if path := os.Getenv("WORKING_TEXT_EVIDENCE"); path != "" && label == "正在分析资料…" && width == 780 {
							writeWorkingTextFrame(t, tt.Image(), filepath.Join(path, fmt.Sprintf("change-dark-%v-%02d.png", dark, frame)))
						}
					}
					next, _ := tt.AccessByRole(ui.RoleButton, "详情")
					if builds != count || detail.Bounds != next.Bounds || bytes.Equal(first, tt.Image().Pix) {
						t.Fatal("transition failed, rebuilt the view, or moved Details")
					}
				}
				o.Status, o.Execution = "Completed", working.ExecutionCompleted
				tt.Frame()
				for range 15 {
					tt.Advance(33 * time.Millisecond)
				}
				if tt.FramePending() {
					t.Fatal("completed status kept animating")
				}
				still := append([]byte(nil), tt.Image().Pix...)
				tt.Advance(time.Second)
				if !bytes.Equal(still, tt.Image().Pix) {
					t.Fatal("settled status changed without a host observation")
				}
			})
		}
	}
}

func TestWorkingTextReduceMotionAndInterruptionSettleImmediately(t *testing.T) {
	for _, mode := range []string{"option", "preference", "inactive", "disconnected", "hidden"} {
		t.Run(mode, func(t *testing.T) {
			o := working.WorkingBarOptions{Visible: true, Status: "Working", Execution: working.ExecutionWorking, AnimateActivity: true}
			tt := ui.NewTester(func(c *ui.Context) { working.WorkingBar(c, o) }, 390, 80)
			tt.Advance(33 * time.Millisecond)
			o.Status = "Thinking"
			tt.Frame()
			tt.Advance(33 * time.Millisecond)
			switch mode {
			case "option":
				o.ReduceMotion = true
			case "preference":
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			case "inactive":
				tt.SetWindowActive(false)
			case "disconnected":
				o.Disconnected = true
			case "hidden":
				o.Visible = false
			}
			tt.Frame()
			// The existing face transition can settle independently of glyphs.
			tt.Advance(400 * time.Millisecond)
			still := append([]byte(nil), tt.Image().Pix...)
			tt.Advance(time.Second)
			if tt.FramePending() || !bytes.Equal(still, tt.Image().Pix) {
				t.Fatal("interrupted text retained motion")
			}
		})
	}
}

func TestWorkingReadingsDoNotRestartStatusWave(t *testing.T) {
	ref := working.MetricsRef{Round: "1", Window: "updates"}
	o := working.WorkingBarOptions{Visible: true, Status: "正在工作…", Execution: working.ExecutionWorking, AnimateActivity: true,
		MetricsOptions: working.MetricsOptions{Slot: ref, Snapshot: working.MetricsSnapshot{Ref: ref, Metrics: []working.Metric{{ID: "total", Label: "Total", Value: "100", Known: true}}}}}
	view := func(options *working.WorkingBarOptions) func(*ui.Context) {
		return func(c *ui.Context) { c.SetTheme(theme.Theme(true)); working.WorkingBar(c, *options) }
	}
	unchanged := o
	unchanged.Snapshot.Metrics = append([]working.Metric(nil), o.Snapshot.Metrics...)
	control := ui.NewTester(view(&unchanged), 640, 80)
	updated := ui.NewTester(view(&o), 640, 80)
	r, _ := updated.Find(o.Status)
	for i := range 20 {
		control.Advance(50 * time.Millisecond)
		updated.Advance(50 * time.Millisecond)
		o.Snapshot.Metrics[0].Value = fmt.Sprint(101 + i)
		updated.Frame()
		// Compare both owners at the same presentation time, even when a
		// limited repaint skipped the control's most recent deadline.
		control.Frame()
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				if control.Image().RGBAAt(x, y) != updated.Image().RGBAAt(x, y) {
					t.Fatal("a reading update restarted or changed status-text motion")
				}
			}
		}
	}
}

func TestWorkingTextChangeAfterVisibleWaitStillTransitions(t *testing.T) {
	o := working.WorkingBarOptions{Visible: true, Status: "Waiting", Execution: working.ExecutionWaiting, AnimateActivity: true}
	tt := ui.NewTester(func(c *ui.Context) { working.WorkingBar(c, o) }, 390, 80)
	tt.Advance(2 * time.Second)
	o.Status, o.Execution = "Ready", working.ExecutionReady
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("a long visible wait suppressed the new label's transition")
	}
	first := append([]byte(nil), tt.Image().Pix...)
	for range 15 {
		tt.Advance(33 * time.Millisecond)
	}
	if tt.FramePending() || bytes.Equal(first, tt.Image().Pix) {
		t.Fatal("the quiet-to-quiet text transition did not paint and settle")
	}
}

func TestWorkingEmptyStatusDoesNotRetainOutgoingWord(t *testing.T) {
	o := working.WorkingBarOptions{Visible: true, Status: "Working", AnimateActivity: true}
	tt := ui.NewTester(func(c *ui.Context) { working.WorkingBar(c, o) }, 390, 80)
	r, _ := tt.Find(o.Status)
	tt.Advance(33 * time.Millisecond)
	o.Status = ""
	tt.Frame()
	background := tt.Image().RGBAAt(int(r.X+r.W-1), int(r.Y))
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if tt.Image().RGBAAt(x, y) != background {
				t.Fatal("clearing a status retained the outgoing word's ink")
			}
		}
	}
}

func TestWorkingOutgoingStatusRetainsSingleLineDisplay(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, item := range []struct{ name, text string }{
			{"long", "A very long status that must remain on one line"},
			{"bidi", "جارٍ إعداد الرد مع تفاصيل إضافية 123"},
			{"multiline", "第一行\n第二行\n第三行"},
		} {
			for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
				t.Run(fmt.Sprintf("%s/dark=%v/direction=%s", item.name, dark, direction), func(t *testing.T) {
					o := working.WorkingBarOptions{Visible: true, Status: item.text, Execution: working.ExecutionWaiting, AnimateActivity: true}
					view := func(options *working.WorkingBarOptions) func(*ui.Context) {
						return func(c *ui.Context) {
							c.SetTheme(theme.Theme(dark))
							ui.Column(c).FillWidth().Direction(direction).Children(func() { working.WorkingBar(c, *options) })
						}
					}
					original := o
					tt := ui.NewTester(view(&o), 390, 80)
					before := append([]byte(nil), tt.Image().Pix...)
					if path := os.Getenv("WORKING_TEXT_EVIDENCE"); path != "" {
						writeWorkingTextFrame(t, tt.Image(), filepath.Join(path, fmt.Sprintf("outgoing-%s-dark-%v-%s-before.png", item.name, dark, direction)))
					}
					o.Status, o.Execution = "Ready", working.ExecutionReady
					tt.Frame()
					if path := os.Getenv("WORKING_TEXT_EVIDENCE"); path != "" {
						writeWorkingTextFrame(t, tt.Image(), filepath.Join(path, fmt.Sprintf("outgoing-%s-dark-%v-%s-start.png", item.name, dark, direction)))
					}
					if !bytes.Equal(before, tt.Image().Pix) {
						t.Fatal("the outgoing word changed its displayed layout before its exit began")
					}
					if _, ok := tt.AccessByRole(ui.RoleStatus, "Ready"); !ok {
						t.Fatal("the outgoing drawing replaced the authoritative status")
					}
					tt.SetSize(780, 80)
					wide := ui.NewTester(view(&original), 780, 80)
					if !bytes.Equal(wide.Image().Pix, tt.Image().Pix) {
						t.Fatal("widening the bar during the exit changed the outgoing layout")
					}
				})
			}
		}
	}
}

func writeWorkingTextFrame(t *testing.T, img image.Image, path string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func TestWorkingStatusWaveStopsJustOutsideClip(t *testing.T) {
	// The status starts after the 9-DIP pad, 28-DIP marker and 7-DIP gap.
	const statusX = 44
	o := working.WorkingBarOptions{Visible: true, Execution: working.ExecutionWorking, Status: "Working", AnimateActivity: true}
	// Hide the marker on the opposite side of the clip so the status wave
	// alone determines whether another frame is requested.
	offset := -statusX + 2
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(140, 36).Clip().Children(func() {
			working.WorkingBar(c, o).Width(240).Absolute().Left(float32(offset)).Top(0)
		})
	}, 180, 70)
	if !tt.FramePending() {
		t.Fatal("visible status did not schedule a frame")
	}
	// Leave the text box's trailing edge two DIPs outside the clip.
	offset = -statusX - 92 - 2
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("a fully clipped status kept scheduling frames")
	}
	offset = -statusX + 2
	tt.Frame()
	visible := append([]byte(nil), tt.Image().Pix...)
	tt.Advance(200 * time.Millisecond)
	if !tt.FramePending() || bytes.Equal(visible, tt.Image().Pix) {
		t.Fatal("the returning visible status did not resume its wave")
	}
}
