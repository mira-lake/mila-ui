package timer_test

import (
	"strings"
	"testing"
	"time"
	_ "time/tzdata"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func TestRelativeTimePopoverCopyRemainsReachableInTightSpaceAndLongLabels(t *testing.T) {
	event := time.Date(2032, 6, 18, 12, 0, 0, 0, time.UTC)
	longLabel := strings.Repeat("Synchronization checkpoint timestamp detail label ", 8)

	assertCopyReachable := func(t *testing.T, tt *testkit.Harness, viewW, viewH float32) {
		t.Helper()
		copyBtn, ok := tt.AccessByRole(ui.RoleButton, "Copy full date")
		if !ok {
			t.Fatal("Copy full date button missing")
		}
		visible := func(b ui.Rect) bool {
			return b.W > 0 && b.H > 0 && b.Y >= 0 && b.Y+b.H <= viewH+1
		}
		if !visible(copyBtn.Bounds) {
			// Scroll inside the visible popover area to reach the copy button when content overflows.
			scrollPt := ui.Point{X: viewW / 2, Y: viewH / 2}
			if copyBtn.Bounds.X > 0 && copyBtn.Bounds.X < viewW {
				scrollPt.X = copyBtn.Bounds.X + 4
			}
			for range 12 {
				tt.Scroll(scrollPt, 0, 120)
				tt.Frame()
				copyBtn, _ = tt.AccessByRole(ui.RoleButton, "Copy full date")
				if visible(copyBtn.Bounds) {
					break
				}
			}
		}
		if !visible(copyBtn.Bounds) {
			t.Fatalf("Copy full date button remained clipped after scrolling: bounds=%+v viewport=(%g,%g)", copyBtn.Bounds, viewW, viewH)
		}
		tt.SetClipboard("")
		tt.ClickAt(testkit.AccessCenter(copyBtn))
		if got := tt.Clipboard(); got != "2032-06-18 12:00:00 +00:00 UTC" {
			t.Fatalf("clicked Copy full date clipboard = %q", got)
		}
	}

	t.Run("long-label-in-340x240", func(t *testing.T) {
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				timer.RelativeTime(constTime(event), constTime(event.Add(time.Hour)), timer.RelativeTimeOptions{
					Label: prop.Str(longLabel),
				})
			})
		}, testkit.WithSize(340, 240), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		if err := tt.Click(longLabel); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		assertCopyReachable(t, tt, 340, 240)
	})

	t.Run("small-viewport-180x115", func(t *testing.T) {
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(8)).Children(func() {
				timer.RelativeTime(constTime(event), constTime(event.Add(time.Hour)), timer.RelativeTimeOptions{
					Label: prop.Str("Updated"),
				})
			})
		}, testkit.WithSize(180, 115), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		if err := tt.Click("Updated"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		assertCopyReachable(t, tt, 180, 115)
	})

	t.Run("shrink-viewport-and-grow-label-while-open", func(t *testing.T) {
		labelSig := ui.NewSignal("Updated")
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(8)).Children(func() {
				timer.RelativeTime(constTime(event), constTime(event.Add(time.Hour)), timer.RelativeTimeOptions{
					Label: labelSig.Get,
				})
			})
		}, testkit.WithSize(340, 240), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		if err := tt.Click("Updated"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		labelSig.Set(longLabel)
		tt.Resize(180, 115)
		tt.Frame()
		assertCopyReachable(t, tt, 180, 115)
	})
}

func TestRelativeTimeSubMinuteUTCOffsetFormattingAndCopy(t *testing.T) {
	paris, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		t.Fatal(err)
	}
	historical := time.Date(1900, 1, 6, 0, 0, 0, 0, paris)
	const wantParis = "1900-01-06 00:00:00 +00:09:21 PMT"

	tt := testkit.New(t, func() {
		timer.RelativeTime(constTime(historical), constTime(historical.Add(time.Hour)), timer.RelativeTimeOptions{
			Label: prop.Str("Recorded"),
		})
	}, testkit.WithSize(360, 220), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	if err := tt.Click("Recorded"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	a := tt.MustAccessByRole(ui.RoleButton, "Recorded")
	if a.Description != wantParis {
		t.Fatalf("historical zone description = %q, want %q", a.Description, wantParis)
	}
	if err := tt.Click("Copy full date"); err != nil {
		t.Fatal(err)
	}
	got := tt.Clipboard()
	if got != wantParis {
		t.Fatalf("copied historical date = %q, want %q", got, wantParis)
	}
	parsed, err := time.Parse("2006-01-02 15:04:05 -07:00:00 MST", got)
	if err != nil {
		t.Fatalf("copied date did not parse with second offset: %v", err)
	}
	if !parsed.Equal(historical) {
		t.Fatalf("round-trip instant mismatch: got %v want %v", parsed, historical)
	}

	// Negative sub-minute offset also retains seconds; whole-minute offset keeps -07:00.
	negZone := time.FixedZone("LMT", -(4*3600 + 56*60 + 2))
	negEvent := time.Date(1880, 5, 1, 10, 0, 0, 0, negZone)
	evSig := ui.NewSignalFunc(negEvent, nil)
	tt2 := testkit.New(t, func() {
		timer.RelativeTime(evSig.Get, constTime(negEvent.Add(time.Hour)), timer.RelativeTimeOptions{
			Label: prop.Str("ZoneCheck"),
		})
	}, testkit.WithSize(360, 220), testkit.WithReduceMotion(true))
	tt2.SetLocale("en")
	if err := tt2.Click("ZoneCheck"); err != nil {
		t.Fatal(err)
	}
	if err := tt2.Click("Copy full date"); err != nil {
		t.Fatal(err)
	}
	if got := tt2.Clipboard(); got != "1880-05-01 10:00:00 -04:56:02 LMT" {
		t.Fatalf("negative sub-minute offset = %q", got)
	}
	evSig.Set(time.Date(2032, 6, 18, 12, 0, 0, 0, time.FixedZone("NPT", 5*3600+45*60)))
	tt2.Frame()
	if err := tt2.Click("Copy full date"); err != nil {
		t.Fatal(err)
	}
	if got := tt2.Clipboard(); got != "2032-06-18 12:00:00 +05:45 NPT" {
		t.Fatalf("whole-minute offset = %q", got)
	}
}

func TestRelativeTimeUnchangedNowTickAvoidsReformattingAndUnknownSkipsNow(t *testing.T) {
	event := time.Date(2032, 6, 18, 9, 0, 0, 0, time.UTC)
	nowSig := ui.NewSignalFunc(event.Add(3*time.Hour), nil)
	unknownNowReads := 0

	tt := testkit.New(t, func() {
		ui.Column().Children(func() {
			for range 64 {
				timer.RelativeTime(constTime(event), nowSig.Get, timer.RelativeTimeOptions{
					Label: prop.Str("Updated"),
				})
			}
			timer.RelativeTime(constTime(time.Time{}), func() time.Time {
				unknownNowReads++
				return nowSig.Get()
			}, timer.RelativeTimeOptions{
				Label: prop.Str("UnknownEvent"),
			})
		})
	}, testkit.WithSize(340, 240), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	beforeUnknownReads := unknownNowReads
	step := time.Millisecond
	allocs := testing.AllocsPerRun(50, func() {
		nowSig.Set(nowSig.Peek().Add(step))
		tt.Frame()
	})
	if unknownNowReads != beforeUnknownReads {
		t.Fatalf("unknown RelativeTime kept reading now on clock ticks: %d -> %d", beforeUnknownReads, unknownNowReads)
	}
	if allocs > 64 {
		t.Fatalf("64 unchanged RelativeTime clock ticks allocated %.1f allocs/tick, want <= 64", allocs)
	}
}

func TestControlsPausedToIdleMidPressCancelsActivation(t *testing.T) {
	for _, input := range []string{"mouse", "space"} {
		for _, tc := range []struct {
			name      string
			target    timer.Status
			roundtrip bool
		}{
			{"paused-to-idle", timer.Idle, false},
			{"paused-to-finished", timer.Finished, false},
			{"paused-idle-paused-roundtrip", timer.Idle, true},
		} {
			t.Run(input+"/"+tc.name, func(t *testing.T) {
				st := ui.NewSignal(timer.Paused)
				starts := 0
				tt := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16)).Children(func() {
						timer.Controls(nil, timer.Options{Status: st.Get}, timer.ControlOptions{
							OnStart: func() { starts++ },
							OnPause: func() {},
						})
					})
				}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
				tt.SetLocale("en")
				tt.Frame()

				resume := tt.MustAccessByRole(ui.RoleButton, "Resume timer")
				pt := testkit.AccessCenter(resume)
				if input == "mouse" {
					tt.Press(pt, 0)
				} else {
					if err := tt.Focus("Resume timer"); err != nil {
						t.Fatal(err)
					}
					tt.KeyPress(0, ui.KeySpace)
				}
				st.Set(tc.target)
				tt.Frame()
				if tc.roundtrip {
					st.Set(timer.Paused)
					tt.Frame()
				}
				if input == "mouse" {
					tt.Release(pt)
				} else {
					tt.KeyRelease(0, ui.KeySpace)
				}
				if starts != 0 {
					t.Fatalf("%s/%s fired OnStart after action changed mid-press: starts=%d", input, tc.name, starts)
				}

				// A fresh activation after the settled transition succeeds once.
				if input == "mouse" {
					tt.ClickAt(pt)
				} else {
					tt.Key(0, ui.KeySpace)
				}
				if starts != 1 {
					t.Fatalf("%s/%s fresh activation failed: starts=%d, want 1", input, tc.name, starts)
				}
			})
		}
	}
}

func TestRelativeTimeCopyMidPressEventSwapCancelsCopy(t *testing.T) {
	eventA := time.Date(2032, 6, 18, 12, 0, 0, 0, time.UTC)
	eventB := time.Date(2032, 6, 17, 15, 30, 0, 0, time.UTC)

	for _, input := range []string{"mouse", "space"} {
		for _, scenario := range []string{"zero-frame-swap", "frame-swap", "roundtrip-swap"} {
			t.Run(input+"/"+scenario, func(t *testing.T) {
				evSig := ui.NewSignalFunc(eventA, nil)
				tt := testkit.New(t, func() {
					ui.Column().Style(s.Padding(12)).Children(func() {
						timer.RelativeTime(evSig.Get, constTime(eventA.Add(time.Hour)), timer.RelativeTimeOptions{
							Label: prop.Str("Updated"),
						})
					})
				}, testkit.WithSize(360, 220), testkit.WithReduceMotion(true))
				tt.SetLocale("en")
				tt.SetClipboard("before")
				if err := tt.Click("Updated"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()

				copyBtn := tt.MustAccessByRole(ui.RoleButton, "Copy full date")
				pt := testkit.AccessCenter(copyBtn)
				if input == "mouse" {
					tt.Press(pt, 0)
				} else {
					if err := tt.Focus("Copy full date"); err != nil {
						t.Fatal(err)
					}
					tt.KeyPress(0, ui.KeySpace)
				}
				wantFresh := "2032-06-17 15:30:00 +00:00 UTC"
				switch scenario {
				case "zero-frame-swap":
					evSig.Set(eventB)
				case "frame-swap":
					evSig.Set(eventB)
					tt.Frame()
				case "roundtrip-swap":
					evSig.Set(eventB)
					tt.Frame()
					evSig.Set(eventA)
					tt.Frame()
					wantFresh = "2032-06-18 12:00:00 +00:00 UTC"
				}
				if input == "mouse" {
					tt.Release(pt)
				} else {
					tt.KeyRelease(0, ui.KeySpace)
				}
				if got := tt.Clipboard(); got != "before" {
					t.Fatalf("%s/%s copied after event changed mid-press: clipboard=%q", input, scenario, got)
				}

				// A fresh copy after cancellation copies the current event's date.
				tt.Frame()
				if input == "mouse" {
					tt.ClickAt(pt)
				} else {
					tt.Key(0, ui.KeySpace)
				}
				if got := tt.Clipboard(); got != wantFresh {
					t.Fatalf("%s/%s fresh copy = %q, want %q", input, scenario, got, wantFresh)
				}
			})
		}
	}
}

func TestRelativeTimeCopySubSecondSwapCancelsAndEquivalentReemitStillCopies(t *testing.T) {
	base := time.Date(2032, 6, 18, 12, 0, 0, 100_000_000, time.UTC)
	sameSecondOther := time.Date(2032, 6, 18, 12, 0, 0, 900_000_000, time.UTC)
	const wantDate = "2032-06-18 12:00:00 +00:00 UTC"

	for _, input := range []string{"mouse", "space"} {
		for _, scenario := range []string{"subsecond-zero-frame", "subsecond-frame", "subsecond-roundtrip"} {
			t.Run(input+"/"+scenario, func(t *testing.T) {
				evSig := ui.NewSignalFunc(base, nil)
				tt := testkit.New(t, func() {
					ui.Column().Style(s.Padding(12)).Children(func() {
						timer.RelativeTime(evSig.Get, constTime(base.Add(time.Hour)), timer.RelativeTimeOptions{
							Label: prop.Str("Updated"),
						})
					})
				}, testkit.WithSize(360, 220), testkit.WithReduceMotion(true))
				tt.SetLocale("en")
				tt.SetClipboard("before")
				if err := tt.Click("Updated"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()

				copyBtn := tt.MustAccessByRole(ui.RoleButton, "Copy full date")
				pt := testkit.AccessCenter(copyBtn)
				if input == "mouse" {
					tt.Press(pt, 0)
				} else {
					if err := tt.Focus("Copy full date"); err != nil {
						t.Fatal(err)
					}
					tt.KeyPress(0, ui.KeySpace)
				}
				switch scenario {
				case "subsecond-zero-frame":
					evSig.Set(sameSecondOther)
				case "subsecond-frame":
					evSig.Set(sameSecondOther)
					tt.Frame()
				case "subsecond-roundtrip":
					evSig.Set(sameSecondOther)
					tt.Frame()
					evSig.Set(base)
					tt.Frame()
				}
				if input == "mouse" {
					tt.Release(pt)
				} else {
					tt.KeyRelease(0, ui.KeySpace)
				}
				if got := tt.Clipboard(); got != "before" {
					t.Fatalf("%s/%s copied after subsecond event swap: clipboard=%q", input, scenario, got)
				}
			})
		}

		t.Run(input+"/equivalent-monotonic-reemit", func(t *testing.T) {
			// Two time.Time values representing the exact same instant and zone
			// with different monotonic clock readings must still allow copying.
			first := time.Now().UTC()
			sameInstantNoMono := first.Round(0)
			want := sameInstantNoMono.Format("2006-01-02 15:04:05 -07:00 MST")
			evSig := ui.NewSignalFunc(first, nil)
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(12)).Children(func() {
					timer.RelativeTime(evSig.Get, constTime(sameInstantNoMono.Add(time.Hour)), timer.RelativeTimeOptions{
						Label: prop.Str("Updated"),
					})
				})
			}, testkit.WithSize(360, 220), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.SetClipboard("before")
			if err := tt.Click("Updated"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()

			copyBtn := tt.MustAccessByRole(ui.RoleButton, "Copy full date")
			pt := testkit.AccessCenter(copyBtn)
			if input == "mouse" {
				tt.Press(pt, 0)
			} else {
				if err := tt.Focus("Copy full date"); err != nil {
					t.Fatal(err)
				}
				tt.KeyPress(0, ui.KeySpace)
			}
			evSig.Set(sameInstantNoMono)
			tt.Frame()
			if input == "mouse" {
				tt.Release(pt)
			} else {
				tt.KeyRelease(0, ui.KeySpace)
			}
			if got := tt.Clipboard(); got != want {
				t.Fatalf("%s equivalent event re-emit blocked copy: got %q want %q", input, got, want)
			}
		})
	}
	_ = wantDate
}

func TestRelativeTimeCopyTargetChanges(t *testing.T) {
	base := time.Date(2023, 11, 14, 22, 13, 20, 0, time.UTC)
	stamp := ui.NewSignal(base)
	submit := 0
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEnter, func() { submit++ })
		ui.Column().Children(func() {
			timer.RelativeTime(stamp.Get, func() time.Time { return base.Add(time.Hour) }, timer.RelativeTimeOptions{Label: prop.Str("Event")})
			ui.Button("Next").OnClick(func() {})
		})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeyTab)
	if !h.Focused("Copy full date") {
		t.Fatal("expected focus on Copy full date")
	}

	h.KeyPress(0, ui.KeyEnter)
	h.Advance(100 * time.Millisecond)
	before := h.Clipboard()
	if before == "" {
		t.Fatal("initial Enter did not copy date")
	}
	stamp.Set(base.Add(8 * time.Second))
	h.Advance(400 * time.Millisecond)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	if h.Clipboard() != before {
		t.Errorf("held Enter overwrote clipboard: %q -> %q", before, h.Clipboard())
	}

	stamp.Set(time.Time{})
	h.Advance(200 * time.Millisecond)
	if !h.Focused("Event") {
		t.Error("trigger did not receive focus")
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("Next") {
		t.Fatal("disabled copy trapped Tab")
	}
	h.Key(ui.Shift, ui.KeyTab)
	if !h.Focused("Event") {
		t.Fatal("Shift+Tab skipped the trigger")
	}
	h.Key(0, ui.KeyEnter)
	if submit != 0 {
		t.Fatal("window took Enter after copy was disabled")
	}
}

func TestUnavailableCopyRespectsHostFocus(t *testing.T) {
	stamp := ui.NewSignal(time.Unix(1, 0))
	var after ui.Element
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			timer.RelativeTime(stamp.Get, stamp.Get, timer.RelativeTimeOptions{Label: prop.Str("Event")})
			after = ui.Button("After")
		})
	}, testkit.WithSize(480, 360))
	h.SetLocale("en")
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	h.MustFocus("Copy full date")
	after.Focus()
	stamp.Set(time.Time{})
	h.Frame()
	if !h.Focused("After") {
		t.Fatal("copy handoff stole host focus")
	}
}

func TestUnknownEventCopyHasNoHoverFeedback(t *testing.T) {
	tt := testkit.New(t, func() {
		timer.RelativeTime(constTime(time.Time{}), constTime(time.Unix(1, 0)), timer.RelativeTimeOptions{Label: prop.Str("Event")})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.MustClick("Event")
	tt.MoveTo(ui.Point{X: 470, Y: 350})
	tt.Frame()
	idle := tt.SnapshotRGBA()
	if err := tt.Hover("Copy full date"); err != nil {
		t.Fatal(err)
	}
	if !testkit.ImagesEqual(idle, tt.Image()) {
		t.Fatal("unavailable copy action still responds to hover")
	}
}

func TestRelativeTimeKeyboardRingsSurviveScrollClipping(t *testing.T) {
	event := constTime(time.Unix(1, 0))
	tt := testkit.New(t, func() {
		timer.RelativeTime(event, event, timer.RelativeTimeOptions{Label: prop.Str("Event")})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.MustClick("Event")
	tt.Key(0, ui.KeyTab)
	r := tt.MustAccessByRole(ui.RoleButton, "Copy full date").Bounds
	for _, edge := range []ui.Rect{
		{X: r.X - 6, Y: r.Y + r.H/2, W: 10, H: 2},
		{X: r.X + r.W/2, Y: r.Y + r.H - 4, W: 2, H: 10},
	} {
		if !tt.AreaHasColor(edge, tt.Tokens().Peek().Focus.Ring, 1) {
			t.Errorf("copy button missing keyboard ring at %v", edge)
		}
	}
}

func TestRelativeTimeCopyRingSurvivesNativeThemeSwitch(t *testing.T) {
	var ctx *ui.Context
	event := constTime(time.Unix(1, 0))
	tt := testkit.New(t, func() {
		ctx = ui.Current()
		ctx.SetTheme(ui.LightTheme())
		timer.RelativeTime(event, event, timer.RelativeTimeOptions{Label: prop.Str("Event")})
	}, testkit.WithSize(480, 360), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.MustClick("Event")
	dark := *ui.DarkTheme()
	dark.Focus.A = 255 // Match the ring independently of the surface underneath.
	ctx.SetTheme(&dark)
	tt.Frame()
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	r := tt.MustAccessByRole(ui.RoleButton, "Copy full date").Bounds
	if !tt.AreaHasColor(ui.Rect{X: r.X, Y: r.Y + r.H/2, W: 3, H: 2}, dark.Focus, 1) {
		t.Error("copy button lost the left edge of its ring after a theme switch")
	}
}
