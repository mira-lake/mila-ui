package timer_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func constDuration(d time.Duration) func() time.Duration {
	return func() time.Duration { return d }
}

func constStatus(st timer.Status) func() timer.Status {
	return func() timer.Status { return st }
}

func constTime(t time.Time) func() time.Time {
	return func() time.Time { return t }
}

func TestDurationFormatting(t *testing.T) {
	for _, tc := range []struct {
		value  time.Duration
		format timer.Format
		want   string
	}{
		{0, timer.Clock, "00:00"}, {-time.Hour, timer.Decimal, "00.00"},
		{12809 * time.Millisecond, timer.Decimal, "12.80"}, {12349 * time.Millisecond, timer.Decimal, "12.34"}, {83450 * time.Millisecond, timer.Clock, "01:23"},
		{time.Hour, timer.Clock, "1:00:00"}, {27*time.Hour + 3*time.Second, timer.Hours, "27:00:03"},
		{time.Second, timer.Hours, "00:00:01"}, {time.Second, timer.Format(255), "00:01"},
		{time.Duration(1<<63 - 1), timer.Clock, "2562047:47:16"},
	} {
		if got := timer.FormatDuration(tc.value, tc.format); got != tc.want {
			t.Errorf("FormatDuration(%v,%v)=%q, want %q", tc.value, tc.format, got, tc.want)
		}
	}
}

func TestCompactElapsedAndRemaining(t *testing.T) {
	for _, tc := range []struct {
		value              time.Duration
		elapsed, remaining string
	}{
		{-time.Minute, "0m", "0m"},
		{0, "0m", "0m"},
		{time.Nanosecond, "0m", "1m"},
		{59*time.Minute + time.Second, "59m", "1h"},
		{time.Hour + time.Nanosecond, "1h", "1h 1m"},
		{2*time.Hour + 54*time.Minute, "2h 54m", "2h 54m"},
		{24*time.Hour - time.Nanosecond, "23h 59m", "1d"},
		{48*time.Hour + 20*time.Minute, "2d", "2d"},
		{(14*24 + 9) * time.Hour, "14d 9h", "14d 9h"},
		{time.Duration(1<<63 - 1), "106751d 23h", "106751d 23h"},
	} {
		if got := timer.FormatDuration(tc.value, timer.Compact); got != tc.elapsed {
			t.Errorf("elapsed %s = %q, want %q", tc.value, got, tc.elapsed)
		}
		if got := timer.FormatCountdown(tc.value, timer.Compact); got != tc.remaining {
			t.Errorf("remaining %s = %q, want %q", tc.value, got, tc.remaining)
		}
	}
	d := ui.NewSignal(61 * time.Second)
	tt := testkit.New(t, func() {
		timer.Timer(d.Get, timer.Options{Format: timer.Compact, Countdown: true})
	})
	if !tt.HasExactText("2m") {
		t.Fatal("compact countdown did not round up")
	}
	d.Set(0)
	tt.Frame()
	if !tt.HasExactText("0m") || tt.Timers() != 0 {
		t.Fatal("compact countdown must follow its host clock")
	}
}

func TestReadoutFactsNoClockAndStableTicks(t *testing.T) {
	value := ui.NewSignal(12800 * time.Millisecond)
	tt := testkit.New(t, func() {
		timer.Timer(value.Get, timer.Options{
			Label:  prop.Str("Task duration"),
			Format: timer.Decimal,
			Status: constStatus(timer.Running),
		})
	}, testkit.WithSize(390, 100), testkit.WithMode(theme.AppearanceLight))

	a, ok := tt.AccessByRole(ui.RoleTimer, "Task duration")
	if !ok || a.Value != "12.80 秒" || a.Focusable || a.Description == "" {
		t.Fatalf("incorrect timer semantics: %+v", a)
	}
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("readout scheduled its own clock: frameReq=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}
	tt.Advance(3 * time.Second)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("readout scheduled its own clock after advance: frameReq=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}
	for _, next := range []time.Duration{11800 * time.Millisecond, 88880 * time.Millisecond} {
		value.Set(next)
		tt.Frame()
		b, _ := tt.AccessByRole(ui.RoleTimer, "Task duration")
		if b.Bounds != a.Bounds || b.Value != timer.FormatDuration(next, timer.Decimal)+" 秒" {
			t.Fatalf("ordinary tick resized or lost value: before=%+v after=%+v", a, b)
		}
	}
}

func TestStatusesCountdownAndUnavailable(t *testing.T) {
	for _, tc := range []struct {
		status    timer.Status
		value     time.Duration
		format    timer.Format
		countdown bool
		want      string
	}{
		{timer.Idle, 0, timer.Clock, false, "00:00"},
		{timer.Finished, 15 * time.Second, timer.Clock, false, "00:15"},
		{timer.Running, time.Nanosecond, timer.Clock, true, "00:01"},
		{timer.Ending, 1250 * time.Millisecond, timer.Clock, true, "00:02"},
		{timer.Ending, time.Second, timer.Clock, true, "00:01"},
		{timer.Running, 1250 * time.Millisecond, timer.Decimal, true, "01.25 秒"},
		{timer.Running, time.Duration(1<<63 - 1), timer.Clock, true, "2562047:47:17"},
		{timer.Overdue, 12 * time.Second, timer.Clock, false, "+00:12"},
		{timer.Running, 1250 * time.Millisecond, timer.Format(255), true, "00:02"},
		{timer.Running, -time.Nanosecond, timer.Clock, true, "00:00"},
		{timer.Overdue, -time.Nanosecond, timer.Clock, true, "+00:00"},
		{timer.Unknown, 0, timer.Clock, false, "—"},
		{timer.Status(255), 12 * time.Second, timer.Clock, false, "—"},
	} {
		tt := testkit.New(t, func() {
			timer.Timer(constDuration(tc.value), timer.Options{
				Label:     prop.Str("Reading"),
				Format:    tc.format,
				Status:    constStatus(tc.status),
				Countdown: tc.countdown,
			})
		}, testkit.WithSize(390, 80))
		a, ok := tt.AccessByRole(ui.RoleTimer, "Reading")
		if !ok || a.Value != tc.want {
			t.Errorf("status %d, duration %v: %+v, want %s", tc.status, tc.value, a, tc.want)
		}
	}
}

func TestControlsKeyboardDisableAndFocusIdentity(t *testing.T) {
	status := ui.NewSignal(timer.Idle)
	disabled := ui.NewSignal(false)
	shown := ui.NewSignal(true)
	starts, pauses, resets := 0, 0, 0
	tt := testkit.New(t, func() {
		ui.Show(shown, func() {
			timer.Controls(nil, timer.Options{
				Label:  prop.Str("Clock"),
				Status: status.Get,
			}, timer.ControlOptions{
				OnStart: func() { starts++; status.Set(timer.Running) },
				OnPause: func() { pauses++; status.Set(timer.Paused) },
				OnReset: func() { resets++; status.Set(timer.Idle) },
			}).Disabled(disabled)
		})
	}, testkit.WithSize(390, 120), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Key(0, ui.KeyTab)
	tt.KeyPress(0, ui.KeyEnter)
	tt.KeyRepeat(0, ui.KeyEnter)
	tt.KeyRelease(0, ui.KeyEnter)
	if pauses != 0 {
		t.Fatal("held Enter paused the newly started timer")
	}
	if starts != 1 {
		t.Fatal("Tab/Enter did not start")
	}
	pause, ok := tt.AccessByRole(ui.RoleButton, "Pause timer")
	if !ok || !pause.Focused {
		t.Fatalf("toggle lost focus when label changed: %+v", pause)
	}
	tt.Key(0, ui.KeySpace)
	if pauses != 1 {
		t.Fatal("Space did not pause")
	}
	if err := tt.Click("Resume timer"); err != nil {
		t.Fatal(err)
	}
	if starts != 2 {
		t.Fatal("cannot resume")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if resets != 1 {
		t.Fatal("keyboard reset failed")
	}
	disabled.Set(true)
	tt.Frame()
	_ = tt.Click("Start timer")
	_ = tt.Click("Reset timer")
	if starts != 2 || resets != 1 {
		t.Fatal("disabled callbacks fired")
	}
	shown.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	shown.Set(true)
	disabled.Set(false)
	tt.Frame()
	if starts != 2 || pauses != 1 || resets != 1 {
		t.Fatal("rendering or remount dispatched action")
	}
}

func TestMissingActionsAndUnknownAreDisabled(t *testing.T) {
	calls := 0
	tt := testkit.New(t, func() {
		timer.Controls(nil, timer.Options{Status: constStatus(timer.Unknown)}, timer.ControlOptions{OnStart: func() { calls++ }})
	}, testkit.WithSize(390, 80))
	tt.SetLocale("en")
	for _, label := range []string{"Start timer", "Reset timer"} {
		a, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok || !a.Disabled {
			t.Fatalf("%s should be unavailable: %+v", label, a)
		}
		_ = tt.Click(label)
	}
	if calls != 0 {
		t.Fatal("unknown readout started a clock")
	}
}

func TestControlsActionChangesBeforeRelease(t *testing.T) {
	status := ui.NewSignal(timer.Ending)
	starts, pauses := 0, 0
	tt := testkit.New(t, func() {
		timer.Controls(nil, timer.Options{Status: status.Get}, timer.ControlOptions{
			OnStart: func() { starts++ },
			OnPause: func() { pauses++ },
		})
	}, testkit.WithSize(390, 120), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	pause, ok := tt.AccessByRole(ui.RoleButton, "Pause timer")
	if !ok {
		t.Fatal("Pause timer missing")
	}
	pt := ui.Point{X: pause.Bounds.X + pause.Bounds.W/2, Y: pause.Bounds.Y + pause.Bounds.H/2}
	tt.Press(pt, 0)
	status.Set(timer.Finished)
	tt.Frame()
	tt.Release(pt)
	if starts != 0 || pauses != 0 {
		t.Fatalf("stale pause gesture dispatched %d start and %d pause actions", starts, pauses)
	}
	if err := tt.Click("Start timer"); err != nil {
		t.Fatal(err)
	}
	if starts != 1 {
		t.Fatalf("fresh gesture dispatched %d start actions, want 1", starts)
	}
}

func TestReadoutLayoutMatrix(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, width := range []float32{390, 1280} {
			for _, size := range []timer.Size{timer.Small, timer.Medium, timer.Large} {
				t.Run(fmt.Sprintf("%v/%v/%d", mode, width, size), func(t *testing.T) {
					tt := testkit.New(t, func() {
						ui.Row().Style(s.Wrap(true), s.Gap(12)).Children(func() {
							for _, v := range []timer.Variant{timer.Soft, timer.Outline, timer.Plain} {
								timer.Timer(constDuration(90*time.Second), timer.Options{
									Label:     prop.Str(fmt.Sprint(v)),
									Caption:   prop.Str("剩余"),
									Countdown: true,
									Status:    constStatus(timer.Ending),
									Size:      size,
									Variant:   v,
								})
							}
						})
					}, testkit.WithSize(width, 180), testkit.WithMode(mode))
					wantHeight := float32(36)
					if size == timer.Small {
						wantHeight = 28
					} else if size == timer.Large {
						wantHeight = 44
					}
					for _, v := range []timer.Variant{timer.Soft, timer.Outline, timer.Plain} {
						a, ok := tt.AccessByRole(ui.RoleTimer, fmt.Sprint(v))
						if !ok || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > width+1 || a.Bounds.H != wantHeight {
							t.Fatalf("clipped or incorrect geometry: %+v", a)
						}
					}
				})
			}
		}
	}
}

func TestControlsMissingCallbacksInKnownStates(t *testing.T) {
	for _, status := range []timer.Status{timer.Idle, timer.Running, timer.Paused, timer.Ending, timer.Finished, timer.Overdue} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			resets := 0
			tt := testkit.New(t, func() {
				timer.Controls(nil, timer.Options{Status: constStatus(status)}, timer.ControlOptions{
					StartLabel: prop.Str("Run clock"),
					PauseLabel: prop.Str("Hold clock"),
					ResetLabel: prop.Str("Clear clock"),
					OnReset:    func() { resets++ },
				})
			}, testkit.WithSize(390, 100), testkit.WithReduceMotion(true))
			label := "Run clock"
			if status == timer.Running || status == timer.Ending {
				label = "Hold clock"
			}
			action, ok := tt.AccessByRole(ui.RoleButton, label)
			if !ok || !action.Disabled {
				t.Fatalf("missing callback should disable %q: %+v", label, action)
			}
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("Clear clock"); err != nil {
				t.Fatal(err)
			}
			if resets != 1 {
				t.Fatal("missing primary action affected independent reset")
			}
		})
	}
}

func TestTimerConstantClosuresEmitZeroStaticEffects(t *testing.T) {
	dis := ui.NewSignal(false)
	starts := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			timer.Controls(func() time.Duration { return 25 * time.Second }, timer.Options{
				Format:   timer.Clock,
				Status:   func() timer.Status { return timer.Idle },
				Label:    prop.Str("Dynamic"),
				Caption:  prop.Str("Cap"),
				HideIcon: false,
			}, timer.ControlOptions{
				OnStart: func() { starts++ },
			}).Disabled(dis)
		})
	}, testkit.WithSize(400, 120), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	a, ok := tt.AccessByRole(ui.RoleTimer, "Dynamic")
	if !ok || a.Value != "00:25" || a.Disabled {
		t.Fatalf("constant getters did not render cleanly: %+v", a)
	}
	if err := tt.Click("Start timer"); err != nil {
		t.Fatal(err)
	}
	if starts != 1 {
		t.Fatalf("OnStart did not fire: starts=%d", starts)
	}
}

func TestControlsSiblingSecondaryPressAndAncestorDisable(t *testing.T) {
	ancestorDis := ui.NewSignal(false)
	starts, resets := 0, 0
	tt := testkit.New(t, func() {
		ui.Column().Disabled(ancestorDis).Children(func() {
			timer.Controls(nil, timer.Options{Status: constStatus(timer.Idle)}, timer.ControlOptions{
				OnStart: func() { starts++ },
				OnReset: func() { resets++ },
			})
		})
	}, testkit.WithSize(390, 120), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	startBtn := tt.MustAccessByRole(ui.RoleButton, "Start timer")
	resetBtn := tt.MustAccessByRole(ui.RoleButton, "Reset timer")
	sp := ui.Point{X: startBtn.Bounds.X + startBtn.Bounds.W/2, Y: startBtn.Bounds.Y + startBtn.Bounds.H/2}
	rp := ui.Point{X: resetBtn.Bounds.X + resetBtn.Bounds.W/2, Y: resetBtn.Bounds.Y + resetBtn.Bounds.H/2}

	// Secondary press on sibling steals capture before primary release -> no stale click on sibling.
	tt.Press(sp, 0)
	tt.PressButton(rp, 2, 1)
	tt.Release(rp)
	if starts != 0 || resets != 0 {
		t.Fatalf("secondary press capture transfer triggered click: starts=%d resets=%d", starts, resets)
	}

	// Same-turn ancestor disable between press and release blocks activation.
	tt.Press(sp, 0)
	ancestorDis.Set(true)
	tt.Release(sp)
	if starts != 0 {
		t.Fatalf("same-turn ancestor disable fired OnStart: %d", starts)
	}

	// Re-enabling keeps keyboard activation unpoisoned.
	ancestorDis.Set(false)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if starts != 1 {
		t.Fatalf("keyboard activation poisoned after blocked release: starts=%d", starts)
	}
}

func TestTimerDisabledContract(t *testing.T) {
	t.Run("Timer", func(t *testing.T) {
		dur := ui.NewSignal(15 * time.Second)
		st := ui.NewSignal(timer.Running)
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return timer.Timer(dur.Get, timer.Options{
					Label:  prop.Str("Build duration"),
					Status: st.Get,
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				dur.Set(30 * time.Second)
				st.Set(timer.Ending)
			},
		})
	})

	t.Run("Controls", func(t *testing.T) {
		dur := ui.NewSignal(15 * time.Second)
		st := ui.NewSignal(timer.Idle)
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return timer.Controls(dur.Get, timer.Options{
					Label:  prop.Str("Run clock"),
					Status: st.Get,
				}, timer.ControlOptions{
					StartLabel: prop.Str("Start"),
					PauseLabel: prop.Str("Pause"),
					ResetLabel: prop.Str("Reset"),
					OnStart:    func() { fires++ },
					OnPause:    func() { fires++ },
					OnReset:    func() { fires++ },
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				dur.Set(25 * time.Second)
				st.Set(timer.Paused)
			},
			Trigger: func(h *testkit.Harness) {
				_ = h.Click("Start")
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("RelativeTime", func(t *testing.T) {
		base := time.Date(2032, 6, 18, 12, 0, 0, 0, time.UTC)
		nowSig := ui.NewSignalFunc(base.Add(time.Hour), nil)
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return timer.RelativeTime(constTime(base), nowSig.Get, timer.RelativeTimeOptions{
					Label: prop.Str("Updated"),
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				nowSig.Set(base.Add(2 * time.Hour))
			},
		})
	})
}

func TestControlsPhaseChangeAndRoundTripRejectMouseAndSpace(t *testing.T) {
	for _, input := range []string{"mouse", "space"} {
		for _, scenario := range []string{"running-to-finished", "running-finished-running-roundtrip"} {
			t.Run(input+"/"+scenario, func(t *testing.T) {
				dur := ui.NewSignal(10 * time.Second)
				st := ui.NewSignal(timer.Running)
				starts, pauses := 0, 0
				h := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16)).Children(func() {
						timer.Controls(dur.Get, timer.Options{
							Status: st.Get,
						}, timer.ControlOptions{
							OnStart: func() { starts++ },
							OnPause: func() { pauses++ },
							OnReset: func() {},
						})
					})
				}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				pauseInfo := h.MustAccessByRole(ui.RoleButton, "Pause timer")
				pt := testkit.AccessCenter(pauseInfo)

				if input == "mouse" {
					h.Press(pt, 0)
				} else {
					if err := h.Focus("Pause timer"); err != nil {
						t.Fatal(err)
					}
					h.KeyPress(0, ui.KeySpace)
				}

				st.Set(timer.Finished)
				h.Frame()
				if scenario == "running-finished-running-roundtrip" {
					st.Set(timer.Running)
					h.Frame()
				}

				if input == "mouse" {
					h.Release(pt)
				} else {
					h.KeyRelease(0, ui.KeySpace)
				}
				h.Frame()

				if starts != 0 || pauses != 0 {
					t.Fatalf("%s/%s fired stale callback: starts=%d pauses=%d", input, scenario, starts, pauses)
				}

				// Fresh activation after phase settled still works cleanly.
				if scenario == "running-to-finished" {
					if input == "mouse" {
						h.ClickAt(pt)
					} else {
						h.KeyPress(0, ui.KeySpace)
						h.KeyRelease(0, ui.KeySpace)
					}
					if starts != 1 || pauses != 0 {
						t.Fatalf("%s/%s fresh Start failed: starts=%d pauses=%d", input, scenario, starts, pauses)
					}
				} else {
					if input == "mouse" {
						h.ClickAt(pt)
					} else {
						h.KeyPress(0, ui.KeySpace)
						h.KeyRelease(0, ui.KeySpace)
					}
					if pauses != 1 || starts != 0 {
						t.Fatalf("%s/%s fresh Pause failed: starts=%d pauses=%d", input, scenario, starts, pauses)
					}
				}
			})
		}
	}
}

func TestDecimalTimerRendersSecondsUnitInsideCapsule(t *testing.T) {
	statusSig := ui.NewSignal(timer.Running)
	durSig := ui.NewSignal(12800 * time.Millisecond)

	tt := testkit.New(t, func() {
		ui.Box().Style(s.Padding(16)).Children(func() {
			timer.Timer(durSig.Get, timer.Options{
				Label:   prop.Str("Elapsed time"),
				Format:  timer.Decimal,
				Variant: timer.Outline,
				Status:  statusSig.Get,
			})
		})
	}, testkit.WithSize(320, 100), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	tt.Frame()

	capsule := tt.MustAccessByRole(ui.RoleTimer, "Elapsed time")
	if capsule.Value != "12.80 秒" {
		t.Fatalf("RoleTimer.Value = %q, want 12.80 秒", capsule.Value)
	}
	unitRect, ok := tt.Find("s")
	if !ok {
		t.Fatalf("Decimal timer missing inline seconds unit 's'; texts=%v", tt.Texts())
	}
	digitsRect, ok := tt.Find("12.80")
	if !ok {
		t.Fatalf("Decimal timer missing digits; texts=%v", tt.Texts())
	}
	if unitRect.X < digitsRect.X+digitsRect.W ||
		unitRect.X < capsule.Bounds.X ||
		unitRect.X+unitRect.W > capsule.Bounds.X+capsule.Bounds.W+0.5 ||
		unitRect.Y < capsule.Bounds.Y ||
		unitRect.Y+unitRect.H > capsule.Bounds.Y+capsule.Bounds.H+0.5 {
		t.Fatalf("Decimal seconds unit 's' escaped capsule bounds: capsule=%+v digits=%+v unit=%+v",
			capsule.Bounds, digitsRect, unitRect)
	}

	// Unknown status shows a dash without a dangling seconds unit.
	statusSig.Set(timer.Unknown)
	tt.Frame()
	if tt.HasExactText("s") {
		t.Fatalf("Unknown Decimal timer still showed seconds unit: texts=%v", tt.Texts())
	}
}

func TestDecimalTimerAccessibleValueIncludesLocalizedSeconds(t *testing.T) {
	statusSig := ui.NewSignal(timer.Running)
	durSig := ui.NewSignal(12800 * time.Millisecond)

	tt := testkit.New(t, func() {
		timer.Timer(durSig.Get, timer.Options{
			Label:  prop.Str("Elapsed time"),
			Format: timer.Decimal,
			Status: statusSig.Get,
		})
	}, testkit.WithSize(320, 100), testkit.WithReduceMotion(true))

	tt.SetLocale("zh-Hans")
	tt.Frame()
	zh := tt.MustAccessByRole(ui.RoleTimer, "Elapsed time")
	if zh.Value != "12.80 秒" {
		t.Fatalf("zh-Hans Decimal RoleTimer.Value = %q (desc=%q), want %q", zh.Value, zh.Description, "12.80 秒")
	}

	tt.SetLocale("en")
	tt.Frame()
	en := tt.MustAccessByRole(ui.RoleTimer, "Elapsed time")
	if en.Value != "12.80 seconds" {
		t.Fatalf("en Decimal RoleTimer.Value = %q (desc=%q), want %q", en.Value, en.Description, "12.80 seconds")
	}

	// Unknown status must expose plain em-dash without a dangling seconds unit.
	statusSig.Set(timer.Unknown)
	tt.Frame()
	unk := tt.MustAccessByRole(ui.RoleTimer, "Elapsed time")
	if unk.Value != "—" {
		t.Fatalf("Unknown Decimal RoleTimer.Value = %q, want —", unk.Value)
	}
}
