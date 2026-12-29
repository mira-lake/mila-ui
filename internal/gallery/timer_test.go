package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"math"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func TestTimerGalleryRegistrationSourceAndLayout(t *testing.T) {
	for index, id := range timerIDs {
		code := fmt.Sprintf("Timer-%02d", index+1)
		e, ok := LookupCatalogCode(code)
		if !ok || e.key != id || e.NavigationModule != "计时器" {
			t.Fatalf("bad registration: %+v", e)
		}
		wantCode := compiledExample(code)
		if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc view() {\n"+wantCode+"\n}", parser.AllErrors); err != nil {
			t.Fatal(err)
		}
		state := New()
		for _, language := range []string{"zh-Hans", "en"} {
			state.locale = language
			detail := state.timerSections(index)
			if detail.BuildCode != nil || detail.resolveCode() != wantCode {
				t.Fatalf("%s expected static compiled example in %s: dynamic=%v", code, language, detail.BuildCode != nil)
			}
		}
		state.Timers.Forms[index].Disabled.Set(true)
		if index == 5 {
			state.Timers.Forms[index].Total.Set(time.Minute)
			if !strings.Contains(wantCode, "total := 15 * time.Second") {
				t.Fatal("Timer-06 compiled snippet missing 15s countdown default")
			}
		}
		if got := state.timerSections(index).resolveCode(); got != wantCode {
			t.Fatalf("%s compiled snippet drifted across settings", code)
		}
		state.Close()
		for _, width := range []int{390, 1280} {
			for _, dark := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%d/%t", code, width, dark), func(t *testing.T) {
					s := New()
					t.Cleanup(s.Close)
					s.ComponentsOnly = true
					s.Dark = dark
					s.RestoreBrowserLocation("#components/" + code)
					tt := newGalleryTester(t, s.View, float32(width), 900)
					tt.Advance(time.Second)
					if !tt.HasText(code) {
						t.Fatal("missing identity")
					}
					label := timerCopy("zh-Hans", "Label")
					switch index {
					case 5:
						label = "剩余时间"
					case 6:
						label = timerCopy("zh-Hans", "ElapsedSeconds")
						if !tt.HasExactText(label) {
							t.Fatalf("stopwatch missing visible seconds label %q", label)
						}
					}
					a, ok := tt.AccessByRole(ui.RoleTimer, label)
					if !ok || a.Bounds.W <= 0 || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > float32(width)+1 || a.Bounds.Y > 600 {
						t.Fatalf("readout not usable in first viewport: %+v", a)
					}
					if dir := os.Getenv("MILA_EVIDENCE"); dir != "" {
						shot(t, tt, fmt.Sprintf("%s-%d-dark-%t", code, width, dark))
					}
				})
			}
		}
	}
}

func TestTimerCountdownAndStopwatchInteractions(t *testing.T) {
	for _, index := range []int{5, 6} {
		t.Run(timerIDs[index], func(t *testing.T) {
			d := timerDemo{}
			var now func() time.Time
			tt := newGalleryTester(t, func() { now = ui.Current().Now; renderTimer(index, &d, false, true) }, 390, 100)
			tt.SetLocale("en")
			mustClick(t, tt, "Start timer")
			tt.Advance(1250 * time.Millisecond)
			value := d.clock.Peek().reading(now(), index == 5, d.Total.Peek()).Duration
			if index == 5 && (value <= 13*time.Second || value >= 15*time.Second) || index == 6 && value < time.Second {
				t.Fatalf("clock failed to advance: %v", value)
			}
			assertTimerReadingCurrent(t, tt, index, &d, now())
			mustClick(t, tt, "Pause timer")
			paused := d.clock.Peek().Elapsed
			tt.MoveTo(ui.Point{X: 380, Y: 95})
			tt.Advance(time.Second)
			if d.clock.Peek().elapsed(now()) != paused || tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatal("paused clock moved or kept scheduling")
			}
			mustClick(t, tt, "Resume timer")
			tt.Advance(500 * time.Millisecond)
			if d.clock.Peek().elapsed(now()) <= paused {
				t.Fatal("resume lost accumulated time")
			}
			if index == 5 {
				tt.Advance(16 * time.Second)
				tt.Frame()
				tt.Advance(time.Second)
				o := d.clock.Peek().reading(now(), index == 5, d.Total.Peek())
				a, ok := tt.AccessByRole(ui.RoleTimer, "Remaining time")
				if !ok || a.Value != "00:00" || o.Status != timer.Finished || o.Duration != 0 || tt.FrameRequested() || tt.Timers() != 0 {
					t.Fatal("countdown did not stop at completion")
				}
				mustClick(t, tt, "Start timer")
				if d.clock.Peek().Elapsed != 0 || d.clock.Peek().Phase != timer.Running {
					t.Fatal("finished countdown cannot restart")
				}
			}
			mustClick(t, tt, "Reset timer")
			tt.MoveTo(ui.Point{X: 380, Y: 95})
			tt.Advance(time.Second)
			if d.clock.Peek().Elapsed != 0 || d.clock.Peek().Phase != timer.Idle || tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatal("reset did not return to idle")
			}
		})
	}
}

func TestTimerCountdownReadingAcrossLocales(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Timer-06")
	tt := newGalleryTester(t, s.View, 1280, 900)
	tt.UseScreenReader()
	check := func(name, value, state string) {
		t.Helper()
		a, ok := tt.AccessByRole(ui.RoleTimer, name)
		if !ok || a.Value != value || a.Description != state {
			t.Fatalf("want %q at %s (%s), got %+v (found %t)", name, value, state, a, ok)
		}
	}
	check("剩余时间", "00:15", "就绪")
	mustClick(t, tt, "60 s")
	check("剩余时间", "01:00", "就绪")
	mustClick(t, tt, "开始计时")
	tt.Advance(1200 * time.Millisecond)
	check("剩余时间", "00:59", "运行中")
	mustClick(t, tt, "暂停计时")
	tt.SetLocale("en")
	tt.Advance(time.Second)
	check("Remaining time", "00:59", "Paused")
	mustClick(t, tt, "Resume timer")
	tt.Announcements()
	tt.Advance(54 * time.Second)
	check("Remaining time", "00:05", "Ending soon")
	tt.Advance(time.Second)
	check("Remaining time", "00:04", "Ending soon")
	if got := tt.Announcements(); len(got) != 0 {
		t.Fatalf("countdown announced ticks: %v", got)
	}
	tt.Advance(4 * time.Second)
	check("Remaining time", "00:00", "Finished")
	mustClick(t, tt, "Start timer")
	check("Remaining time", "01:00", "Running")
}

func TestTimerCountdownDoesNotRestartOnStalePause(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Timer-06")
	tt := newGalleryTester(t, s.View, 1280, 900, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	assertTimerDeadlineRelease(t, tt)
}

func TestTimerStageDeadlineRelease(t *testing.T) {
	var d timerDemo
	tt := newGalleryTester(t, func() { renderTimer(5, &d, false, true) }, 390, 100, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("zh-Hans")
	assertTimerDeadlineRelease(t, tt)
}

func assertTimerDeadlineRelease(t *testing.T, tt *ui.Tester) {
	t.Helper()
	mustClick(t, tt, "开始计时")
	tt.Advance(14900 * time.Millisecond)
	pause, ok := tt.AccessByRole(ui.RoleButton, "暂停计时")
	if !ok || pause.Disabled || pause.Offscreen {
		t.Fatalf("pause action unavailable before deadline: %+v", pause)
	}
	x, y := pause.Bounds.X+pause.Bounds.W/2, pause.Bounds.Y+pause.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Advance(200 * time.Millisecond)
	tt.Release(ui.Point{X: x, Y: y})
	a, ok := tt.AccessByRole(ui.RoleTimer, "剩余时间")
	if !ok || a.Value != "00:00" || a.Description != "已结束" {
		t.Fatalf("releasing Pause after the deadline restarted the countdown: %+v", a)
	}
	mustClick(t, tt, "开始计时")
	a, ok = tt.AccessByRole(ui.RoleTimer, "剩余时间")
	if !ok || a.Value != "00:15" {
		t.Fatalf("fresh Start did not restart countdown: %+v", a)
	}
}

func TestTimerOwnersAndHiddenClocks(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Timer-07")
	tt := newGalleryTester(t, s.View, 1280, 900)
	mustClick(t, tt, "开始计时")
	tt.Advance(200 * time.Millisecond)
	started := s.Timers.Forms[6].clock.Peek().Started
	s.RestoreBrowserLocation("#components/module/timer")
	tt.Frame()
	tt.Advance(time.Second)
	mod, card := s.Timers.Modules[6].clock, s.Timers.Previews[6].clock
	if (mod != nil && mod.Peek().Phase != timer.Idle) || (card != nil && card.Peek().Phase != timer.Idle) || s.Timers.Forms[6].clock.Peek().Started != started {
		t.Fatal("owners crossed")
	}
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("hidden detail clock kept requesting frames")
	}
	s.RestoreBrowserLocation("#components/Timer-07")
	tt.Frame()
	a, ok := tt.AccessByRole(ui.RoleTimer, timerCopy("zh-Hans", "ElapsedSeconds"))
	if !ok || strings.HasPrefix(a.Value, "00.00") {
		t.Fatal("hidden running clock lost elapsed time")
	}
	mustClick(t, tt, "暂停计时")
	paused := s.Timers.Forms[6].clock.Peek().Elapsed
	s.RestoreBrowserLocation("#components/Timer-01")
	tt.Frame()
	tt.Advance(time.Second)
	s.RestoreBrowserLocation("#components/Timer-07")
	tt.Frame()
	if s.Timers.Forms[6].clock.Peek().Elapsed != paused {
		t.Fatal("paused clock changed after route visit")
	}
}

func TestTimerZeroPauseKeepsExplicitState(t *testing.T) {
	d := timerDemo{}
	d.ensure()
	d.clock.Set(&timerClock{Phase: timer.Paused})
	tt := newGalleryTester(t, func() { renderTimer(6, &d, false, true) }, 390, 100)
	tt.SetLocale("en")
	a, ok := tt.AccessByRole(ui.RoleTimer, "Elapsed (s)")
	if !ok || a.Value != "00.00 seconds" || a.Description != "Paused" {
		t.Fatalf("zero pause was inferred as idle: %+v", a)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Resume timer"); !ok {
		t.Fatal("zero pause lost resume")
	}
}

func TestTimerStateCaptionsAndCountdownPresets(t *testing.T) {
	for _, language := range []string{"en", "zh-Hans"} {
		captions := []string{"Ready", "Running", "Paused", "Ending", "Finished", "Overdue", "Unavailable"}
		if language == "zh-Hans" {
			captions = []string{"就绪", "运行", "暂停", "即将结束", "结束", "超时", "不可用"}
		}
		samples := timerSamples(4)
		statuses := []timer.Status{timer.Idle, timer.Running, timer.Paused, timer.Ending, timer.Finished, timer.Overdue, timer.Unknown}
		if len(samples) != len(captions) {
			t.Fatal("state sample removed")
		}
		for i, sample := range samples {
			if sample.status != statuses[i] || timerCopy(language, sample.captionKey) != captions[i] {
				t.Fatalf("state order/caption changed: %+v", sample)
			}
		}
	}
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Timer-06")
	tt := newGalleryTester(t, s.View, 1280, 900)
	d := &s.Timers.Forms[5]
	if d.Total.Peek() != 15*time.Second {
		t.Fatal("default countdown changed")
	}
	mustClick(t, tt, "开始计时")
	tt.Advance(100 * time.Millisecond)
	wantCode := compiledExample("Timer-06")
	mustClick(t, tt, "60 s")
	if d.Total.Peek() != time.Minute || d.clock.Peek().Elapsed != 0 || d.clock.Peek().Phase != timer.Idle {
		t.Fatal("60-second preset did not reset to ready")
	}
	if !tt.HasText("01:00") {
		t.Fatal("60-second preset did not update live countdown readout")
	}
	mustClick(t, tt, "15 s")
	if d.Total.Peek() != 15*time.Second || d.clock.Peek().Elapsed != 0 || d.clock.Peek().Phase != timer.Idle {
		t.Fatal("15-second preset did not reset to ready")
	}
	if detail := s.timerSections(5); detail.BuildCode != nil || detail.resolveCode() != wantCode {
		t.Fatal("Timer-06 compiled snippet drifted across presets")
	}
}

func TestTimerInactiveWindowResumesFromClock(t *testing.T) {
	for _, index := range []int{5, 6} {
		t.Run(timerIDs[index], func(t *testing.T) {
			var d timerDemo
			var now func() time.Time
			tt := newGalleryTester(t, func() {
				now = ui.Current().Now
				renderTimer(index, &d, false, true)
			}, 420, 110, ui.TesterOptions{ReduceMotion: true})
			tt.SetLocale("en")
			mustClick(t, tt, "Start timer")
			tt.MoveTo(ui.Point{X: -1, Y: -1})
			tt.Advance(time.Second)
			if tt.Timers() == 0 {
				t.Fatal("timer did not start")
			}
			start := d.clock.Peek().Started
			tt.SetWindowActive(false)
			tt.Frame()
			frames := tt.Stats().Frames
			tt.Advance(3 * time.Second)
			if tt.Stats().Frames != frames || galleryPending(tt) {
				t.Fatalf("inactive window kept ticking: %d timers, %d frames", tt.Timers(), tt.Stats().Frames-frames)
			}
			tt.SetWindowActive(true)
			tt.Frame()
			if d.clock.Peek().Started != start || tt.Timers() == 0 {
				t.Fatal("activation reset the clock or failed to resume")
			}
			assertTimerReadingCurrent(t, tt, index, &d, now())
			if !strings.Contains(compiledExample(timerCodes[index]), "active.Get() && !hidden.Get() && inView.Get()") {
				t.Fatal("copied timer lacks window activity tracking")
			}
		})
	}
}

func TestTimerDecimalSamplesShowSeconds(t *testing.T) {
	for _, tc := range []struct {
		index, units int
		compact      bool
	}{
		{0, 1, false}, {1, 3, false}, {2, 3, false}, {3, 1, false},
		{4, 6, false}, {4, 3, true},
	} {
		t.Run(fmt.Sprintf("%s/compact=%t", timerCodes[tc.index], tc.compact), func(t *testing.T) {
			var d timerDemo
			width := float32(760)
			if tc.compact {
				width = 320
			}
			tt := newGalleryTester(t, func() { renderTimer(tc.index, &d, tc.compact, true) }, width, 144)
			tt.SetLocale("en")
			tt.Frame()
			units := 0
			for _, txt := range tt.Texts() {
				if txt == "s" {
					units++
				}
			}
			if units != tc.units {
				t.Fatalf("got %d seconds labels, want %d: %v", units, tc.units, tt.Texts())
			}
			for _, n := range tt.AccessAll() {
				if n.Role == ui.RoleText && n.Name == "s" {
					t.Fatalf("seconds unit leaked outside timer capsule into accessibility tree: %+v", n)
				}
			}
		})
	}
}

func TestTimer04DecimalUnitAndTimer05GroupedStateRows(t *testing.T) {
	t.Run("Timer-04-unit", func(t *testing.T) {
		for _, locale := range []string{"en", "zh-Hans"} {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.locale = locale
			s.RestoreBrowserLocation("#components/Timer-04")
			tt := newGalleryTester(t, s.View, 1280, 900, ui.TesterOptions{ReduceMotion: true})
			tt.SetLocale(locale)
			tt.Frame()

			if !tt.HasExactText("1h 2m") {
				t.Fatalf("missing compact duration in %s", locale)
			}
			decBounds, okDec := tt.Find("3723.00")
			hrsBounds, okHrs := tt.Find("01:02:03")
			unitBounds, okUnit := tt.Find("s")
			if !okDec || !okHrs || !okUnit {
				t.Fatalf("Timer-04 (%s) missing decimal/hours/unit: dec=%v hrs=%v unit=%v texts=%v", locale, okDec, okHrs, okUnit, tt.Texts())
			}
			var decCapsule ui.Rect
			foundCapsule := false
			for _, n := range tt.AccessAll() {
				if n.Role == ui.RoleTimer && strings.HasPrefix(n.Value, "3723.00") {
					decCapsule = n.Bounds
					foundCapsule = true
					break
				}
			}
			if !foundCapsule {
				t.Fatalf("Timer-04 (%s) missing decimal RoleTimer capsule", locale)
			}
			if unitBounds.X < decBounds.X+decBounds.W || unitBounds.X+unitBounds.W > decCapsule.X+decCapsule.W+0.5 || unitBounds.X >= hrsBounds.X {
				t.Fatalf("Timer-04 (%s) unit 's' not contained inside decimal capsule: capsule=%+v dec=%+v unit=%+v hrs=%+v", locale, decCapsule, decBounds, unitBounds, hrsBounds)
			}
			decMidY := decBounds.Y + decBounds.H/2
			unitMidY := unitBounds.Y + unitBounds.H/2
			if math.Abs(float64(unitMidY-decMidY)) > 8 {
				t.Fatalf("Timer-04 (%s) unit 's' vertically misaligned with decimal reading: dec=%+v unit=%+v", locale, decBounds, unitBounds)
			}
			mustClick(t, tt, timerCopy(locale, "Disabled"))
			if !tt.HasExactText("s") {
				t.Fatalf("Timer-04 (%s) unit 's' vanished when disabled", locale)
			}
		}
	})

	t.Run("Timer-05-two-rows", func(t *testing.T) {
		for _, locale := range []string{"en", "zh-Hans"} {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.locale = locale
			s.RestoreBrowserLocation("#components/Timer-05")
			tt := newGalleryTester(t, s.View, 1280, 900, ui.TesterOptions{ReduceMotion: true})
			tt.SetLocale(locale)
			tt.Frame()

			row1 := []string{timerCopy(locale, "State0"), timerCopy(locale, "State1"), timerCopy(locale, "State2"), timerCopy(locale, "State6")}
			row2 := []string{timerCopy(locale, "State3"), timerCopy(locale, "State4"), timerCopy(locale, "State5")}

			var row1Y, row2Y float32
			var prevX float32
			for i, capText := range row1 {
				b, ok := tt.Find(capText)
				if !ok {
					t.Fatalf("Timer-05 (%s) missing row1 caption %q", locale, capText)
				}
				if i == 0 {
					row1Y = b.Y
				} else {
					if math.Abs(float64(b.Y-row1Y)) > 1.5 {
						t.Fatalf("Timer-05 (%s) row1 caption %q misaligned vertically: got %.2f want %.2f", locale, capText, b.Y, row1Y)
					}
					if b.X <= prevX {
						t.Fatalf("Timer-05 (%s) row1 order broken at %q: x=%.2f prevX=%.2f", locale, capText, b.X, prevX)
					}
				}
				prevX = b.X
			}
			prevX = 0
			for i, capText := range row2 {
				b, ok := tt.Find(capText)
				if !ok {
					t.Fatalf("Timer-05 (%s) missing row2 caption %q", locale, capText)
				}
				if i == 0 {
					row2Y = b.Y
					if row2Y <= row1Y+20 {
						t.Fatalf("Timer-05 (%s) row2 not placed below row1: row1Y=%.2f row2Y=%.2f", locale, row1Y, row2Y)
					}
				} else {
					if math.Abs(float64(b.Y-row2Y)) > 1.5 {
						t.Fatalf("Timer-05 (%s) row2 caption %q misaligned vertically: got %.2f want %.2f", locale, capText, b.Y, row2Y)
					}
					if b.X <= prevX {
						t.Fatalf("Timer-05 (%s) row2 order broken at %q: x=%.2f prevX=%.2f", locale, capText, b.X, prevX)
					}
				}
				prevX = b.X
			}

			// Narrow viewport wraps cleanly inside bounds with all 7 states visible.
			sNarrow := New()
			t.Cleanup(sNarrow.Close)
			sNarrow.ComponentsOnly = true
			sNarrow.locale = locale
			sNarrow.RestoreBrowserLocation("#components/Timer-05")
			ttNarrow := newGalleryTester(t, sNarrow.View, 390, 900, ui.TesterOptions{ReduceMotion: true})
			ttNarrow.SetLocale(locale)
			ttNarrow.Frame()
			for _, capText := range append(append([]string{}, row1...), row2...) {
				b, ok := ttNarrow.Find(capText)
				if !ok || b.X < 0 || b.X+b.W > 391 {
					t.Fatalf("Timer-05 (%s) narrow caption %q clipped or missing: ok=%v bounds=%+v", locale, capText, ok, b)
				}
			}
		}
	})
}
