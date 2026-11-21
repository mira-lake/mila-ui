package gallery

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func assertTimerReadingCurrent(t *testing.T, tt *ui.Tester, index int, d *timerDemo) {
	t.Helper()
	elapsed := d.elapsed(tt.Now())
	if index == 5 {
		remaining := max(0, d.Total-elapsed)
		seconds := (remaining + time.Second - 1) / time.Second
		want := timer.FormatDuration(seconds*time.Second, timer.Clock)
		if !tt.HasText(want) {
			t.Fatalf("countdown did not catch up: want %s at %v", want, elapsed)
		}
		return
	}
	seconds := elapsed.Seconds()
	for _, text := range tt.Texts() {
		value, err := strconv.ParseFloat(text, 64)
		if err == nil && value >= seconds-.065 && value <= seconds+.01 {
			return
		}
	}
	t.Fatalf("stopwatch did not catch up at %v", elapsed)
}

func TestTimerViewportStopsAndResumes(t *testing.T) {
	for _, index := range []int{5, 6} {
		for _, module := range []bool{false, true} {
			for _, width := range []int{390, 1280} {
				t.Run(fmt.Sprintf("%d/module=%t/%d", index, module, width), func(t *testing.T) {
					s := New()
					defer s.Close()
					s.ComponentsOnly = true
					location := fmt.Sprintf("#components/Timer-%02d", index+1)
					if module {
						location = "#components/module/timer"
					}
					s.RestoreBrowserLocation(location)
					if !module {
						*s.documentState().collapsed(timerIDs[index]) = false
					}
					builds := 0
					tt := ui.NewTester(func(c *ui.Context) { builds++; s.View(c) }, width, 640)
					var scroll *ui.ScrollState
					d := &s.Timers.Forms[index]
					if module {
						scroll = &s.moduleDocumentState(s.Browser.Module).Scroll
						d = &s.Timers.Modules[index]
						scroll.Y = scroll.MaxY
					} else {
						scroll = &s.documentState().Scroll
					}
					tt.Frame()
					tt.Advance(time.Second)
					if index == 5 {
						d.Total = time.Minute
					}
					d.Phase, d.Started = timer.Running, tt.Now()
					tt.Frame()
					tt.Advance(1100 * time.Millisecond)
					assertTimerReadingCurrent(t, tt, index, d)
					visibleY := scroll.Y
					if module {
						scroll.Y = 0
					} else {
						scroll.Y = scroll.MaxY
					}
					tt.Frame()
					tt.Advance(time.Second)
					before := builds
					tt.Advance(3 * time.Second)
					if builds != before || tt.FramePending() {
						t.Fatalf("offscreen timer kept rebuilding: %d -> %d", before, builds)
					}
					if d.Phase != timer.Running {
						t.Fatal("visibility paused the clock model")
					}
					scroll.Y = visibleY
					tt.Frame()
					tt.Advance(1100 * time.Millisecond)
					if builds <= before+1 {
						t.Fatal("re-entered timer failed to resume scheduled frames")
					}
					assertTimerReadingCurrent(t, tt, index, d)
					mustClick(t, tt, "暂停计时")
					paused := d.Elapsed
					tt.Move(float32(width-5), 830)
					tt.Advance(time.Second)
					before = builds
					tt.Advance(time.Second)
					if builds != before || d.elapsed(tt.Now()) != paused {
						t.Fatal("paused clock changed or kept rebuilding")
					}
					mustClick(t, tt, "继续计时")
					tt.Advance(1100 * time.Millisecond)
					assertTimerReadingCurrent(t, tt, index, d)
				})
			}
		}
	}
}

func TestTimerWindowHideResizeAndRemount(t *testing.T) {
	d := timerDemo{}
	shown, active := true, true
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		if shown {
			ui.Column(c).Padding(40, 0, 0, 0).Children(func() { renderTimer(c, 6, &d, false, active) })
		}
	}, 390, 160)
	tt.SetLocale("en")
	mustClick(t, tt, "Start timer")
	tt.Advance(time.Second)
	tt.SetWindowHidden(true)
	tt.Advance(time.Second)
	before := builds
	tt.Advance(4 * time.Second)
	if builds != before {
		t.Fatal("hidden window kept rebuilding")
	}
	tt.SetWindowHidden(false)
	tt.Advance(200 * time.Millisecond)
	assertTimerReadingCurrent(t, tt, 6, &d)
	before = builds
	tt.Advance(200 * time.Millisecond)
	if builds <= before {
		t.Fatal("shown window did not resume")
	}
	// A page can remain mounted under Hidden while inactive.
	active = false
	tt.Frame()
	tt.Advance(time.Second)
	before = builds
	tt.Advance(time.Second)
	if builds != before {
		t.Fatal("inactive page kept rebuilding")
	}
	active = true
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	assertTimerReadingCurrent(t, tt, 6, &d)
	// Card unmount/remount keeps the caller's clock and gets fresh UI local state.
	shown = false
	tt.Frame()
	tt.Advance(2 * time.Second)
	shown = true
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	assertTimerReadingCurrent(t, tt, 6, &d)
	before = builds
	tt.Advance(200 * time.Millisecond)
	if builds <= before {
		t.Fatal("remounted clock did not resume")
	}
	tt.SetSize(390, 10)
	tt.Advance(time.Second)
	before = builds
	tt.Advance(time.Second)
	if builds != before {
		t.Fatal("vertically clipped timer kept rebuilding")
	}
	tt.SetSize(390, 160)
	tt.Advance(200 * time.Millisecond)
	assertTimerReadingCurrent(t, tt, 6, &d)
}

func TestCountdownExpiresWhileOffscreen(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Timer-06")
	*s.documentState().collapsed(timerIDs[5]) = false
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) { builds++; s.View(c) }, 1280, 640)
	mustClick(t, tt, "开始计时")
	tt.Advance(time.Second)
	scroll := &s.documentState().Scroll
	scroll.Y = scroll.MaxY
	tt.Frame()
	tt.Advance(time.Second)
	before := builds
	tt.Advance(20 * time.Second)
	if builds != before {
		t.Fatal("offscreen countdown kept rebuilding until deadline")
	}
	scroll.Y = 0
	tt.Frame()
	tt.Advance(time.Second)
	a, ok := tt.AccessByRole(ui.RoleTimer, timerCopy("zh-Hans", "Label"))
	if !ok || a.Value != "00:00" || a.Description != "已结束" {
		t.Fatalf("expired countdown returned stale: %+v", a)
	}
	before = builds
	tt.Advance(time.Second)
	if builds != before || tt.FramePending() {
		t.Fatal("finished countdown kept rebuilding")
	}
	mustClick(t, tt, "开始计时")
	tt.Advance(time.Second)
	if s.Timers.Forms[5].elapsed(tt.Now()) > 2*time.Second {
		t.Fatal("expired hidden countdown failed to restart")
	}
}

func TestTimerControlSourceEvidence(t *testing.T) {
	dir := os.Getenv("MILA_EVIDENCE")
	if dir == "" {
		t.Skip("source consumer evidence requested explicitly")
	}
	for _, index := range []int{5, 6} {
		folder := filepath.Join(dir, timerIDs[index])
		if err := os.MkdirAll(folder, 0755); err != nil {
			t.Fatal(err)
		}
		d := timerDemo{}
		source := "package consumer\n\nimport (\"time\"; \"github.com/egoist/mygo/ui\"; \"github.com/mira-lake/mila-ui/ui/timer\")\n\n" + d.source(index, "en")
		if err := os.WriteFile(filepath.Join(folder, "example.go"), []byte(source), 0644); err != nil {
			t.Fatal(err)
		}
	}
}
