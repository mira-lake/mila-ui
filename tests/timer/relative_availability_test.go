package timer_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func TestRelativeTimeDetailRetiresWhenUnavailable(t *testing.T) {
	event := time.Date(2032, 11, 7, 1, 30, 0, 0, time.FixedZone("EST", -5*3600))
	opts := timer.RelativeTimeOptions{Label: prop.Str("Updated")}

	for _, mode := range []string{"ancestor-disabled", "chained-disabled", "window-hidden", "route-hidden"} {
		t.Run(mode, func(t *testing.T) {
			ancestorDisabled := ui.NewSignal(false)
			chainedDisabled := ui.NewSignal(false)
			routeHidden := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16)).
					Disabled(ancestorDisabled).
					Hidden(routeHidden).
					Children(func() {
						timer.RelativeTime(constTime(event), constTime(event.Add(time.Hour)), opts).Disabled(chainedDisabled)
					})
			}, testkit.WithSize(360, 260))
			tt.SetLocale("en")

			if err := tt.Click("Updated"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !tt.HasText("Copy full date") {
				t.Fatal("RelativeTime detail popover did not open")
			}

			switch mode {
			case "ancestor-disabled":
				ancestorDisabled.Set(true)
			case "chained-disabled":
				chainedDisabled.Set(true)
			case "window-hidden":
				tt.SetWindowHidden(true)
			case "route-hidden":
				routeHidden.Set(true)
			}
			tt.Frame()
			_ = tt.Image()
			tt.Frame()

			if tt.HasText("Copy full date") {
				t.Fatalf("RelativeTime popover stayed open after %s", mode)
			}
			if mode == "ancestor-disabled" || mode == "chained-disabled" {
				if btn, ok := tt.AccessByRole(ui.RoleButton, "Updated"); !ok || btn.Expanded {
					t.Fatalf("disabled trigger stayed expanded (%s): %+v", mode, btn)
				}
			}

			// Restoring visibility/enablement must NOT resurrect the retired popover.
			ancestorDisabled.Set(false)
			chainedDisabled.Set(false)
			routeHidden.Set(false)
			tt.SetWindowHidden(false)
			tt.Frame()
			if tt.HasText("Copy full date") {
				t.Fatalf("retired RelativeTime popover reopened automatically after recovering from %s", mode)
			}
			if tt.Clipboard() != "" {
				t.Fatalf("unexpected clipboard write during retirement: %q", tt.Clipboard())
			}
		})
	}
}

func TestRelativeTimeCopyBlockedOnSameBuildLateDisable(t *testing.T) {
	event := time.Date(2032, 6, 18, 12, 0, 0, 0, time.UTC)
	opts := timer.RelativeTimeOptions{Label: prop.Str("Updated")}

	for _, tc := range []struct {
		name    string
		chained bool
		byEnter bool
	}{
		{name: "chained-disabled-click", chained: true, byEnter: false},
		{name: "late-ancestor-disabled-click", chained: false, byEnter: false},
		{name: "late-ancestor-disabled-enter", chained: false, byEnter: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			disableNow := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				route := ui.Column().Style(s.Size(s.Fill), s.Padding(16))
				if !tc.chained {
					route.Disabled(disableNow)
				}
				route.Children(func() {
					el := timer.RelativeTime(constTime(event), constTime(event.Add(time.Hour)), opts)
					if tc.chained {
						el.Disabled(disableNow)
					}
				})
			}, testkit.WithSize(360, 260))
			tt.SetLocale("en")
			tt.SetClipboard("before")

			if err := tt.Click("Updated"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			copyBtn, ok := tt.AccessByRole(ui.RoleButton, "Copy full date")
			if !ok {
				t.Fatal("missing Copy full date button")
			}
			cx, cy := copyBtn.Bounds.X+copyBtn.Bounds.W/2, copyBtn.Bounds.Y+copyBtn.Bounds.H/2
			if tc.byEnter {
				tt.Key(0, ui.KeyTab)
				for range 6 {
					if tt.Focused("Copy full date") {
						break
					}
					tt.Key(0, ui.KeyTab)
				}
				if !tt.Focused("Copy full date") {
					t.Fatal("could not focus Copy full date button")
				}
				disableNow.Set(true)
				tt.Key(0, ui.KeyEnter)
			} else {
				tt.Press(ui.Point{X: cx, Y: cy}, 0)
				disableNow.Set(true)
				tt.Release(ui.Point{X: cx, Y: cy})
			}
			if got := tt.Clipboard(); got != "before" {
				t.Fatalf("%s overwrote clipboard: got %q, want %q", tc.name, got, "before")
			}
		})
	}
}

func TestRelativeTimeCopyPreservesFocusWithoutBlurChurn(t *testing.T) {
	event := time.Date(2032, 6, 18, 12, 0, 0, 0, time.UTC)
	opts := timer.RelativeTimeOptions{Label: prop.Str("Updated")}

	var triggerFocusEvents []bool
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Gap(8)).Children(func() {
			el := timer.RelativeTime(constTime(event), constTime(event.Add(time.Hour)), opts)
			el.OnFocus(func(focused bool) {
				triggerFocusEvents = append(triggerFocusEvents, focused)
			})
		})
	}, testkit.WithSize(360, 260))
	tt.SetLocale("en")

	if err := tt.Click("Updated"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Copy full date") {
		t.Fatal("RelativeTime detail popover did not open")
	}

	// Focus Copy full date via Tab and verify two consecutive Enter activations
	// never bounce focus back through the trigger or onto an internal sentinel.
	for range 6 {
		if tt.Focused("Copy full date") {
			break
		}
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("Copy full date") {
		t.Fatal("could not focus Copy full date button")
	}
	triggerFocusEvents = nil

	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if got := tt.Clipboard(); got != "2032-06-18 12:00:00 +00:00 UTC" {
		t.Fatalf("first Enter copy = %q", got)
	}
	if !tt.Focused("Copy full date") {
		t.Fatal("Copy full date lost focus after first Enter copy")
	}
	tt.SetClipboard("cleared")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if got := tt.Clipboard(); got != "2032-06-18 12:00:00 +00:00 UTC" {
		t.Fatalf("second Enter copy = %q", got)
	}
	if !tt.Focused("Copy full date") {
		t.Fatal("Copy full date lost focus after second Enter copy")
	}
	if len(triggerFocusEvents) != 0 {
		t.Fatalf("copy activation bounced focus through trigger: %v", triggerFocusEvents)
	}
}

func TestRelativeTimeTriggerAndCopyRejectSecondaryButtonHijack(t *testing.T) {
	event := time.Date(2032, 6, 18, 12, 0, 0, 0, time.UTC)
	opts := timer.RelativeTimeOptions{Label: prop.Str("Updated")}
	var other ui.Element

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
			other = ui.Button("Other")
			timer.RelativeTime(constTime(event), constTime(event.Add(time.Hour)), opts)
		})
	}, testkit.WithSize(360, 280), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	otherPt := other.Bounds().Center()
	trigPt := testkit.AccessCenter(tt.MustAccessByRole(ui.RoleButton, "Updated"))

	// 1. Secondary/middle hijack onto RelativeTime trigger must not open detail popover.
	for _, secBtn := range []int{1, 2} {
		tt.Press(otherPt, 0)
		tt.PressButton(trigPt, secBtn, 0)
		tt.Release(trigPt)
		tt.ReleaseButton(trigPt, secBtn)
		tt.Frame()
		if tt.HasText("Copy full date") {
			t.Fatalf("button=%d hijack opened RelativeTime popover", secBtn)
		}
	}

	// 2. Normal click opens popover; secondary/middle hijack onto Copy button must not write clipboard.
	tt.ClickAt(trigPt)
	tt.Frame()
	if !tt.HasText("Copy full date") {
		t.Fatal("normal click did not open RelativeTime popover")
	}
	copyPt := testkit.AccessCenter(tt.MustAccessByRole(ui.RoleButton, "Copy full date"))
	tt.SetClipboard("before")

	for _, secBtn := range []int{1, 2} {
		tt.Press(trigPt, 0)
		tt.PressButton(copyPt, secBtn, 0)
		tt.Release(copyPt)
		tt.ReleaseButton(copyPt, secBtn)
		tt.Frame()
		if got := tt.Clipboard(); got != "before" {
			t.Fatalf("button=%d hijack triggered RelativeTime copy: clipboard=%q", secBtn, got)
		}
	}

	// 3. Normal click on Copy writes the full date.
	tt.ClickAt(copyPt)
	tt.Frame()
	if got := tt.Clipboard(); got != "2032-06-18 12:00:00 +00:00 UTC" {
		t.Fatalf("normal RelativeTime copy = %q", got)
	}
}
