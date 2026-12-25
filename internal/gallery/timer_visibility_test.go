package gallery

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func assertTimerReadingCurrent(t *testing.T, tt *ui.Tester, index int, d *timerDemo, now time.Time) {
	t.Helper()
	elapsed := d.clock.Peek().elapsed(now)
	if index == 5 {
		remaining := max(0, d.Total.Peek()-elapsed)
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

func TestTimerLocaleSwitchKeepsMountedControls(t *testing.T) {
	for _, index := range []int{5, 6} {
		t.Run(timerCodes[index], func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + timerCodes[index])
			var now func() time.Time
			mounts := 0
			tt := newGalleryTester(t, func() {
				mounts++
				now = ui.Current().Now
				s.View()
			}, 1280, 900, ui.TesterOptions{ReduceMotion: true})
			body := s.Browser.detailBody
			d := &s.Timers.Forms[index]
			tt.UseScreenReader()
			if err := tt.Focus("开始计时"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeySpace)
			tt.Advance(1200 * time.Millisecond)

			switchLocale := func(locale, state, action string, wantTimers int) {
				t.Helper()
				clock := *d.clock.Peek()
				tt.SetLocale(locale)
				if mounts != 1 || !body.Valid() {
					t.Fatalf("switching to %s replaced timer page: mounts=%d", locale, mounts)
				}
				tt.Announcements()
				tt.Advance(1100 * time.Millisecond)
				if got := tt.Announcements(); len(got) != 0 {
					t.Fatalf("timer announced ticks: %v", got)
				}
				if *d.clock.Peek() != clock || tt.Timers() != wantTimers {
					t.Fatalf("%s: clock=%+v, want %+v, timers=%d, want %d", locale, d.clock.Peek(), clock, tt.Timers(), wantTimers)
				}
				title := timerCopy(locale, fmt.Sprintf("Title%d", index))
				if _, ok := tt.AccessByRole(ui.RoleHeading, title); !ok {
					t.Fatalf("missing heading %q", title)
				}
				name := timerCopy(locale, "ElapsedSeconds")
				caption := name
				if index == 5 {
					name, caption = timerCopy(locale, "RemainingLabel"), timerCopy(locale, "Remaining")
				}
				a, ok := tt.AccessByRole(ui.RoleTimer, name)
				wantDigits := a.Value
				if index == 6 {
					suffix := " 秒"
					if locale == "en" {
						suffix = " seconds"
					}
					var trimmed bool
					wantDigits, trimmed = strings.CutSuffix(a.Value, suffix)
					if !trimmed {
						t.Fatalf("%s: Decimal timer value %q missing localized unit suffix %q", locale, a.Value, suffix)
					}
				}
				if !ok || a.Description != state || !tt.HasExactText(wantDigits) || !tt.HasExactText(caption) || !tt.Focused(action) {
					t.Fatalf("%s: timer=%+v, want %q, %q, %q and focus on %q", locale, a, name, caption, state, action)
				}
				assertTimerReadingCurrent(t, tt, index, d, now())
			}
			switchLocale("en", "Running", "Pause timer", 1)
			switchLocale("zh-Hans", "运行中", "暂停计时", 1)
			tt.Key(0, ui.KeySpace)
			switchLocale("en", "Paused", "Resume timer", 0)
			switchLocale("zh-Hans", "已暂停", "继续计时", 0)
			tt.Key(0, ui.KeySpace)
			if d.clock.Peek().Phase != timer.Running || tt.Timers() != 1 {
				t.Fatal("resume did not start exactly one timer")
			}
			s.RestoreBrowserLocation("#components/Timer-01")
			tt.Frame()
			tt.Advance(time.Second)
			if body.Valid() || tt.Timers() != 0 {
				t.Fatalf("leaving timer page: valid=%t, timers=%d", body.Valid(), tt.Timers())
			}
		})
	}
}

func TestTimerViewportStopsAndResumes(t *testing.T) {
	for _, index := range []int{5, 6} {
		for _, module := range []bool{false, true} {
			for _, width := range []int{390, 1280} {
				t.Run(fmt.Sprintf("%d/module=%t/%d", index, module, width), func(t *testing.T) {
					s := New()
					t.Cleanup(s.Close)
					s.ComponentsOnly = true
					location := fmt.Sprintf("#components/Timer-%02d", index+1)
					if module {
						location = "#components/module/timer"
					}
					s.RestoreBrowserLocation(location)
					if !module {
						*s.documentState().collapsed("go-code") = false
					}
					builds := 0
					var now func() time.Time
					tt := newGalleryTester(t, func() { now = ui.Current().Now; builds++; s.View() }, float32(width), 640)

					var doc *documentState
					d := &s.Timers.Forms[index]
					if module {
						doc = s.moduleDocumentState(s.Browser.Module)
						d = &s.Timers.Modules[index]
						doc.Scroll.ScrollTo(0, doc.Scroll.MaxY())
					} else {
						doc = s.documentState()
					}
					tt.Frame()
					tt.Advance(time.Second)
					d.ensure()
					if index == 5 {
						d.Total.Set(time.Minute)
					}
					d.clock.Set(&timerClock{Phase: timer.Running, Started: now()})
					tt.Frame()
					tt.Advance(1100 * time.Millisecond)
					assertTimerReadingCurrent(t, tt, index, d, now())
					visibleY := doc.Scroll.Y()
					if module {
						doc.Scroll.ScrollTo(0, 0)
					} else {
						doc.Scroll.ScrollTo(0, doc.Scroll.MaxY())
					}
					tt.Frame()
					tt.Advance(time.Second)
					before := builds
					tt.Advance(3 * time.Second)
					if builds != before || tt.Timers() != 0 || tt.FrameRequested() {
						t.Fatalf("offscreen timer kept rebuilding: %d -> %d", before, builds)
					}
					if d.clock.Peek().Phase != timer.Running {
						t.Fatal("visibility paused the clock model")
					}
					doc.Scroll.ScrollTo(0, visibleY)
					tt.Frame()
					tt.Advance(1100 * time.Millisecond)
					if builds != before || tt.Timers() == 0 {
						t.Fatal("re-entered timer failed to resume scheduled frames")
					}
					assertTimerReadingCurrent(t, tt, index, d, now())
					mustClick(t, tt, "暂停计时")
					paused := d.clock.Peek().Elapsed
					tt.MoveTo(ui.Point{X: float32(width - 5), Y: 830})
					tt.Advance(time.Second)
					before = builds
					tt.Advance(time.Second)
					if builds != before || tt.Timers() != 0 || d.clock.Peek().elapsed(now()) != paused {
						t.Fatal("paused clock changed or kept rebuilding")
					}
					mustClick(t, tt, "继续计时")
					tt.Advance(1100 * time.Millisecond)
					assertTimerReadingCurrent(t, tt, index, d, now())
				})
			}
		}
	}
}

func TestTimerWindowHideResizeAndRemount(t *testing.T) {
	d := timerDemo{}
	shown, active := ui.NewSignal(true), ui.NewSignal(true)
	var now func() time.Time
	builds := 0
	tt := newGalleryTester(t, func() {
		builds++
		now = ui.Current().Now
		ui.Show(shown, func() {
			ui.Column().Hidden(func() bool { return !active.Get() }).Style(style.Padding(40, 0, 0, 0)).Children(func() {
				renderTimer(6, &d, false, true)
			})
		})
	}, 390, 160)
	tt.SetLocale("en")
	mustClick(t, tt, "Start timer")
	tt.Advance(time.Second)
	tt.SetWindowHidden(true)
	tt.Advance(time.Second)
	before := builds
	tt.Advance(4 * time.Second)
	if builds != before || tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatal("hidden window kept rebuilding")
	}
	tt.SetWindowHidden(false)
	tt.Advance(200 * time.Millisecond)
	assertTimerReadingCurrent(t, tt, 6, &d, now())
	before = builds
	tt.Advance(200 * time.Millisecond)
	assertTimerReadingCurrent(t, tt, 6, &d, now())
	if builds != before || tt.Timers() == 0 {
		t.Fatal("shown window did not resume")
	}
	// A page can remain mounted under Hidden while inactive.
	active.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	before = builds
	tt.Advance(time.Second)
	if builds != before || tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatal("inactive page kept rebuilding")
	}
	active.Set(true)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	assertTimerReadingCurrent(t, tt, 6, &d, now())
	// Card unmount/remount keeps the caller's clock and gets fresh UI local state.
	shown.Set(false)
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatal("unmounted clock kept a timer")
	}
	tt.Advance(2 * time.Second)
	shown.Set(true)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	assertTimerReadingCurrent(t, tt, 6, &d, now())
	before = builds
	tt.Advance(200 * time.Millisecond)
	assertTimerReadingCurrent(t, tt, 6, &d, now())
	if builds != before || tt.Timers() == 0 {
		t.Fatal("remounted clock did not resume")
	}
	tt.Resize(390, 10)
	tt.Advance(time.Second)
	before = builds
	tt.Advance(time.Second)
	if builds != before || tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatal("vertically clipped timer kept rebuilding")
	}
	tt.Resize(390, 160)
	tt.Advance(200 * time.Millisecond)
	assertTimerReadingCurrent(t, tt, 6, &d, now())
}

func TestCountdownExpiresWhileOffscreen(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Timer-06")
	*s.documentState().collapsed("go-code") = false
	builds := 0
	var now func() time.Time
	tt := newGalleryTester(t, func() { now = ui.Current().Now; builds++; s.View() }, 1280, 640)
	mustClick(t, tt, "开始计时")
	tt.Advance(time.Second)
	doc := s.documentState()
	doc.Scroll.ScrollTo(0, doc.Scroll.MaxY())
	tt.Frame()
	tt.Advance(time.Second)
	before := builds
	tt.Advance(20 * time.Second)
	if builds != before || tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatal("offscreen countdown kept rebuilding until deadline")
	}
	doc.Scroll.ScrollTo(0, 0)
	tt.Frame()
	tt.Advance(time.Second)
	a, ok := tt.AccessByRole(ui.RoleTimer, "剩余时间")
	if !ok || a.Value != "00:00" || a.Description != "已结束" {
		t.Fatalf("expired countdown returned stale: %+v", a)
	}
	before = builds
	tt.Advance(time.Second)
	if builds != before || tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatal("finished countdown kept rebuilding")
	}
	mustClick(t, tt, "开始计时")
	tt.Advance(time.Second)
	if s.Timers.Forms[5].clock.Peek().elapsed(now()) > 2*time.Second {
		t.Fatal("expired hidden countdown failed to restart")
	}
}

func TestTimerPreviewStopsAtViewportAndDeadline(t *testing.T) {
	for _, index := range []int{5, 6} {
		t.Run(timerIDs[index], func(t *testing.T) {
			var d timerDemo
			var now func() time.Time
			scroll := ui.NewScrollState()
			tt := newGalleryTester(t, func() {
				now = ui.Current().Now
				ui.ScrollView().Scrollbars(false).TrackScroll(scroll).Style(style.Height(120)).Children(func() {
					renderTimer(index, &d, true, true)
					ui.Column().Style(style.Height(400), style.NoShrink(true))
				})
			}, 500, 120, ui.TesterOptions{ReduceMotion: true})
			tt.SetLocale("en")
			tt.Frame()
			if tt.Timers() != 0 {
				t.Fatalf("idle timers = %d", tt.Timers())
			}
			d.clock.Set(&timerClock{Started: now(), Phase: timer.Running})
			tt.Frame()
			if tt.Timers() != 1 {
				t.Fatalf("running timers = %d", tt.Timers())
			}
			tt.Advance(1100 * time.Millisecond)
			assertTimerReadingCurrent(t, tt, index, &d, now())
			scroll.ScrollTo(0, scroll.MaxY())
			tt.Frame()
			if tt.Timers() != 0 {
				t.Fatalf("offscreen timers = %d", tt.Timers())
			}
			tt.Advance(20 * time.Second)
			scroll.ScrollTo(0, 0)
			tt.Frame()
			tt.Frame()
			assertTimerReadingCurrent(t, tt, index, &d, now())
			if index == 5 {
				a, ok := tt.AccessByRole(ui.RoleTimer, "Remaining time")
				if !ok || a.Value != "00:00" || tt.Timers() != 0 {
					t.Fatalf("expired preview = %+v, timers = %d", a, tt.Timers())
				}
			} else if tt.Timers() != 1 {
				t.Fatalf("resumed timers = %d", tt.Timers())
			}
			d.clock.Set(&timerClock{})
			if tt.Timers() != 0 {
				t.Fatalf("reset timers = %d", tt.Timers())
			}
		})
	}
}
