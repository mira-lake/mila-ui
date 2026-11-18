package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func TestTimerGalleryRegistrationSourceAndLayout(t *testing.T) {
	for index, id := range timerIDs {
		code := fmt.Sprintf("Timer-%02d", index+1)
		e, ok := LookupCatalogCode(code)
		if !ok || e.ID != id || e.NavigationModule != "计时器" {
			t.Fatalf("bad registration: %+v", e)
		}
		for _, language := range []string{"zh-Hans", "en"} {
			d := timerDemo{}
			source := d.source(index, language)
			// Full consumers and contextual statements are both syntax checked.
			code := "package example\n" + source
			if index < 5 {
				code = "package example\nfunc view(){\n" + source + "\n}"
			}
			if _, err := parser.ParseFile(token.NewFileSet(), "example.go", code, parser.AllErrors); err != nil {
				t.Fatal(err)
			}
			if allocs := testing.AllocsPerRun(10, func() { d.source(index, language) }); allocs != 0 {
				t.Fatalf("cached source allocated: %g", allocs)
			}
			d.Disabled = true
			if !strings.Contains(d.source(index, language), "Disabled: true") {
				t.Fatal("disabled setting not reflected")
			}
			if index == 5 {
				d.Total = time.Minute
				if !strings.Contains(d.source(index, language), "total := 60*time.Second") {
					t.Fatal("countdown source stale")
				}
			}
		}
		for _, width := range []int{390, 1280} {
			for _, dark := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%d/%t", code, width, dark), func(t *testing.T) {
					s := New()
					defer s.Close()
					s.ComponentsOnly = true
					s.Dark = dark
					s.RestoreBrowserLocation("#components/" + code)
					tt := ui.NewTester(s.View, width, 900)
					tt.Advance(time.Second)
					if !tt.HasText(code) {
						t.Fatal("missing identity")
					}
					a, ok := tt.AccessByRole(ui.RoleTimer, timerCopy("zh-Hans", "Label"))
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
			tt := ui.NewTester(func(c *ui.Context) { renderTimer(c, index, &d, false, true) }, 390, 100)
			tt.SetLocale("en")
			mustClick(t, tt, "Start timer")
			tt.Advance(1250 * time.Millisecond)
			value := d.options(index, tt.Now(), "en").Duration
			if index == 5 && (value <= 13*time.Second || value >= 15*time.Second) || index == 6 && value < time.Second {
				t.Fatalf("clock failed to advance: %v", value)
			}
			mustClick(t, tt, "Pause timer")
			paused := d.Elapsed
			tt.Move(380, 95)
			tt.Advance(time.Second)
			if d.elapsed(tt.Now()) != paused || tt.FramePending() {
				t.Fatal("paused clock moved or kept scheduling")
			}
			mustClick(t, tt, "Resume timer")
			tt.Advance(500 * time.Millisecond)
			if d.elapsed(tt.Now()) <= paused {
				t.Fatal("resume lost accumulated time")
			}
			if index == 5 {
				d.Started = tt.Now().Add(-16 * time.Second)
				tt.Frame()
				tt.Advance(time.Second)
				o := d.options(index, tt.Now(), "en")
				if o.Status != timer.Finished || o.Duration != 0 || tt.FramePending() {
					t.Fatal("countdown did not stop at completion")
				}
				mustClick(t, tt, "Start timer")
				if d.Elapsed != 0 || d.Phase != timer.Running {
					t.Fatal("finished countdown cannot restart")
				}
			}
			mustClick(t, tt, "Reset timer")
			tt.Move(380, 95)
			tt.Advance(time.Second)
			if d.Elapsed != 0 || d.Phase != timer.Idle || tt.FramePending() {
				t.Fatal("reset did not return to idle")
			}
		})
	}
}

func TestTimerCountdownDoesNotRestartOnStalePause(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Timer-06")
	tt := ui.NewTesterWith(s.View, 1280, 900, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	mustClick(t, tt, "开始计时")
	tt.Advance(14900 * time.Millisecond)
	pause, ok := tt.AccessByRole(ui.RoleButton, "暂停计时")
	if !ok || pause.Disabled || pause.Offscreen {
		t.Fatalf("pause action unavailable before deadline: %+v", pause)
	}
	x, y := pause.Bounds.X+pause.Bounds.W/2, pause.Bounds.Y+pause.Bounds.H/2
	tt.Press(x, y)
	tt.Advance(200 * time.Millisecond)
	tt.Release(x, y)
	a, ok := tt.AccessByRole(ui.RoleTimer, timerCopy("zh-Hans", "Label"))
	if !ok || a.Value != "00:00" || a.Description != "已结束" {
		t.Fatalf("releasing Pause after the deadline restarted the countdown: %+v", a)
	}
	mustClick(t, tt, "开始计时")
	a, ok = tt.AccessByRole(ui.RoleTimer, timerCopy("zh-Hans", "Label"))
	if !ok || a.Value != "00:15" {
		t.Fatalf("fresh Start did not restart countdown: %+v", a)
	}
}

func TestTimerOwnersAndHiddenClocks(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Timer-07")
	tt := ui.NewTester(s.View, 1280, 900)
	mustClick(t, tt, "开始计时")
	tt.Advance(200 * time.Millisecond)
	started := s.Timers.Forms[6].Started
	s.RestoreBrowserLocation("#components/module/timer")
	tt.Frame()
	tt.Advance(time.Second)
	if s.Timers.Modules[6].Phase != timer.Idle || s.Timers.Previews[6].Phase != timer.Idle || s.Timers.Forms[6].Started != started {
		t.Fatal("owners crossed")
	}
	if tt.FramePending() {
		t.Fatal("hidden detail clock kept requesting frames")
	}
	s.RestoreBrowserLocation("#components/Timer-07")
	tt.Frame()
	a, ok := tt.AccessByRole(ui.RoleTimer, timerCopy("zh-Hans", "Label"))
	if !ok || a.Value == "00.00" {
		t.Fatal("hidden running clock lost elapsed time")
	}
	mustClick(t, tt, "暂停计时")
	paused := s.Timers.Forms[6].Elapsed
	s.RestoreBrowserLocation("#components/Timer-01")
	tt.Frame()
	tt.Advance(time.Second)
	s.RestoreBrowserLocation("#components/Timer-07")
	tt.Frame()
	if s.Timers.Forms[6].Elapsed != paused {
		t.Fatal("paused clock changed after route visit")
	}
}

func TestTimerVisualSpecimen(t *testing.T) {
	dir := os.Getenv("MILA_EVIDENCE")
	if dir == "" {
		t.Skip("visual evidence requested explicitly")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	for _, dark := range []bool{false, true} {
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(dark))
			ui.Column(c).Fill().Padding(32).Gap(24).Background(c.Theme().Background).Children(func() {
				ui.Text(c, "Timer").FontSize(28).FontWeight(600)
				for _, index := range []int{0, 1, 2, 3, 4, 6} {
					c.Key(index)
					ui.Column(c).Gap(10).Children(func() {
						ui.Text(c, timerCopy("en", fmt.Sprintf("Title%d", index))).FontSize(14).FontWeight(500).TextColor(c.Theme().TextMuted)
						d := timerDemo{}
						renderTimer(c, index, &d, false, true)
					})
				}
			})
		}, 640, 790)
		tt.SetLocale("en")
		shot(t, tt, fmt.Sprintf("timer-specimen-dark-%t", dark))
	}
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("Timer native MyGo Tester render evidence. Component specimen and real gallery routes at narrow/wide widths in both themes. Generated during Timer component verification; review artifacts, not implementation sources.\n"), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestTimerZeroPauseKeepsExplicitState(t *testing.T) {
	d := timerDemo{Phase: timer.Paused}
	tt := ui.NewTester(func(c *ui.Context) { renderTimer(c, 6, &d, false, true) }, 390, 100)
	tt.SetLocale("en")
	a, ok := tt.AccessByRole(ui.RoleTimer, timerCopy("en", "Label"))
	if !ok || a.Value != "00.00" || a.Description != "Paused" {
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
		samples := timerSamples(4, language)
		statuses := []timer.Status{timer.Idle, timer.Running, timer.Paused, timer.Ending, timer.Finished, timer.Overdue, timer.Unknown}
		if len(samples) != len(captions) {
			t.Fatal("state sample removed")
		}
		for i, sample := range samples {
			if sample.Status != statuses[i] || sample.Caption != captions[i] {
				t.Fatalf("state order/caption changed: %+v", sample)
			}
		}
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Timer-06")
	tt := ui.NewTester(s.View, 1280, 900)
	d := &s.Timers.Forms[5]
	if d.Total != 15*time.Second {
		t.Fatal("default countdown changed")
	}
	mustClick(t, tt, "开始计时")
	tt.Advance(100 * time.Millisecond)
	mustClick(t, tt, "60 s")
	if d.Total != time.Minute || d.Elapsed != 0 || d.Phase != timer.Idle {
		t.Fatal("60-second preset did not reset to ready")
	}
	if !strings.Contains(d.source(5, "zh-Hans"), "total := 60*time.Second") {
		t.Fatal("preset and copied source differ")
	}
	mustClick(t, tt, "15 s")
	if d.Total != 15*time.Second || d.Elapsed != 0 || d.Phase != timer.Idle {
		t.Fatal("15-second preset did not reset to ready")
	}
	if !strings.Contains(d.source(5, "zh-Hans"), "total := 15*time.Second") {
		t.Fatal("default source did not return")
	}
}
